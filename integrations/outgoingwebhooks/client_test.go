package outgoingwebhooks

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
)

func TestWebhookTransportRejectsMixedDNSAnswersBeforeDialling(t *testing.T) {
	transport := webhookTransport(
		func(_ context.Context, _, host string) ([]netip.Addr, error) {
			if host != "hook.example." {
				t.Errorf("DNS query did not use an absolute host: %q", host)
			}
			return []netip.Addr{netip.MustParseAddr("8.8.8.8"), netip.MustParseAddr("169.254.169.254")}, nil
		},
		func(context.Context, string, string) (net.Conn, error) {
			t.Error("the transport dialled a destination with mixed DNS records")
			return nil, errors.New("unexpected dial")
		},
	)
	request, err := http.NewRequest(http.MethodPost, "https://hook.example", nil)
	if err != nil {
		t.Fatal(err)
	}
	_, err = send(request, transport)
	if !errors.Is(err, ErrUnsafeDestination) {
		t.Fatalf("expected blocked destination: %v", err)
	}
}

func TestWebhookTransportPinsDNSAndDoesNotFollowRedirects(t *testing.T) {
	remote := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.Host != "example.com" || req.Method != http.MethodPost {
			t.Errorf("unexpected request %s %s", req.Method, req.Host)
		}
		w.Header().Set("Location", "https://127.0.0.1/%")
		w.WriteHeader(http.StatusTemporaryRedirect)
	}))
	defer remote.Close()

	var lookups, dials int
	transport := webhookTransport(
		func(_ context.Context, _, host string) ([]netip.Addr, error) {
			lookups++
			if host != "example.com." {
				t.Errorf("redirect host was resolved: %s", host)
			}
			return []netip.Addr{netip.MustParseAddr("8.8.8.8")}, nil
		},
		func(ctx context.Context, network, address string) (net.Conn, error) {
			dials++
			if address != "8.8.8.8:443" {
				return nil, errors.New("transport did not dial the checked address")
			}
			return (&net.Dialer{}).DialContext(ctx, network, remote.Listener.Addr().String())
		},
	)
	transport.TLSClientConfig = remote.Client().Transport.(*http.Transport).TLSClientConfig.Clone()
	request, err := http.NewRequest(http.MethodPost, "https://example.com", strings.NewReader("{}"))
	if err != nil {
		t.Fatal(err)
	}
	status, err := send(request, transport)
	if err != nil {
		t.Fatal(err)
	}
	if status != http.StatusTemporaryRedirect || lookups != 1 || dials != 1 {
		t.Fatalf("status %d, DNS lookups %d, dials %d", status, lookups, dials)
	}
}
