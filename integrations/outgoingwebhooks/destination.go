package outgoingwebhooks

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"net/url"
	"strings"
	"time"
)

var ErrUnsafeDestination = errors.New("use a public HTTPS URL without credentials or a fragment")

var blockedNetworks = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),
	netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("192.0.2.0/24"),
	netip.MustParsePrefix("192.88.99.0/24"),
	netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("198.51.100.0/24"),
	netip.MustParsePrefix("203.0.113.0/24"),
	netip.MustParsePrefix("240.0.0.0/4"),
	netip.MustParsePrefix("2001::/23"),
	netip.MustParsePrefix("2001:db8::/32"),
	netip.MustParsePrefix("2002::/16"),
	netip.MustParsePrefix("3fff::/20"),
}

var publicIPv6 = netip.MustParsePrefix("2000::/3")

func ValidateURL(ctx context.Context, raw string) error {
	target, err := parseURL(raw)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	_, err = resolvePublic(ctx, target.Hostname(), net.DefaultResolver.LookupNetIP)
	return err
}

func parseURL(raw string) (*url.URL, error) {
	target, err := url.Parse(raw)
	if err != nil || target.Scheme != "https" || target.Hostname() == "" ||
		target.User != nil || strings.Contains(raw, "#") || strings.Contains(target.Hostname(), "%") {
		return nil, ErrUnsafeDestination
	}
	host := strings.TrimSuffix(strings.ToLower(target.Hostname()), ".")
	if _, err := netip.ParseAddr(host); err != nil &&
		(!strings.Contains(host, ".") || strings.HasSuffix(host, ".localhost") || strings.HasSuffix(host, ".local")) {
		return nil, ErrUnsafeDestination
	}
	return target, nil
}

type lookupIP func(context.Context, string, string) ([]netip.Addr, error)

func resolvePublic(ctx context.Context, host string, lookup lookupIP) ([]netip.Addr, error) {
	if ip, err := netip.ParseAddr(host); err == nil {
		if !isPublic(ip) {
			return nil, ErrUnsafeDestination
		}
		return []netip.Addr{ip.Unmap()}, nil
	}
	// A trailing dot keeps resolver search domains out of the lookup.
	addresses, err := lookup(ctx, "ip", strings.TrimSuffix(host, ".")+".")
	if err != nil || len(addresses) == 0 {
		return nil, errors.New("the webhook host did not resolve")
	}
	for i, ip := range addresses {
		if !isPublic(ip) {
			return nil, ErrUnsafeDestination
		}
		addresses[i] = ip.Unmap()
	}
	return addresses, nil
}

func isPublic(ip netip.Addr) bool {
	ip = ip.Unmap()
	if !ip.IsGlobalUnicast() || ip.IsPrivate() || ip.Zone() != "" || (ip.Is6() && !publicIPv6.Contains(ip)) {
		return false
	}
	for _, prefix := range blockedNetworks {
		if prefix.Contains(ip) {
			return false
		}
	}
	return true
}
