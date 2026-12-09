package outgoingwebhooks

import (
	"context"
	"net"
	"net/http"
	"time"
)

func Send(req *http.Request) (int, error) {
	return send(req, webhookTransport(net.DefaultResolver.LookupNetIP, (&net.Dialer{}).DialContext))
}

func send(req *http.Request, transport *http.Transport) (int, error) {
	if _, err := parseURL(req.URL.String()); err != nil {
		return 0, err
	}
	ctx, cancel := context.WithTimeout(req.Context(), 10*time.Second)
	defer cancel()
	// RoundTrip sends once and leaves even a malformed redirect in the response.
	response, err := transport.RoundTrip(req.WithContext(ctx))
	if err != nil {
		return 0, err
	}
	defer response.Body.Close()
	return response.StatusCode, nil
}

func webhookTransport(lookup lookupIP, dial func(context.Context, string, string) (net.Conn, error)) *http.Transport {
	return &http.Transport{
		DisableKeepAlives: true,
		DialContext: func(ctx context.Context, network, address string) (net.Conn, error) {
			host, port, err := net.SplitHostPort(address)
			if err != nil {
				return nil, err
			}
			addresses, err := resolvePublic(ctx, host, lookup)
			if err != nil {
				return nil, err
			}
			for _, ip := range addresses {
				var conn net.Conn
				conn, err = dial(ctx, network, net.JoinHostPort(ip.String(), port))
				if err == nil {
					return conn, nil
				}
			}
			return nil, err
		},
	}
}
