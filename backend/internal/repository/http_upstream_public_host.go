package repository

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"strings"
)

var nonPublicProbePrefixes = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),
	netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("192.0.2.0/24"),
	netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("198.51.100.0/24"),
	netip.MustParsePrefix("203.0.113.0/24"),
	netip.MustParsePrefix("240.0.0.0/4"),
	netip.MustParsePrefix("2001::/23"),
	netip.MustParsePrefix("2001:db8::/32"),
	netip.MustParsePrefix("2002::/16"),
	netip.MustParsePrefix("3fff::/20"),
	netip.MustParsePrefix("64:ff9b::/96"),
	netip.MustParsePrefix("64:ff9b:1::/48"),
	netip.MustParsePrefix("fec0::/10"),
}

func resolvePublicProbeHost(ctx context.Context, host string) (net.IP, error) {
	host = strings.TrimSpace(host)
	if host == "" || strings.Contains(host, "%") {
		return nil, errors.New("invalid public-host probe destination")
	}
	if ip := net.ParseIP(host); ip != nil {
		if !isPublicProbeIP(ip) {
			return nil, errors.New("public-host probe destination is not public")
		}
		return append(net.IP(nil), ip...), nil
	}

	ips, err := net.DefaultResolver.LookupIP(ctx, "ip", host)
	if err != nil {
		return nil, errors.New("failed to resolve public-host probe destination")
	}
	return selectPublicProbeIP(ips)
}

func selectPublicProbeIP(ips []net.IP) (net.IP, error) {
	if len(ips) == 0 {
		return nil, errors.New("public-host probe destination resolved to no addresses")
	}
	for _, ip := range ips {
		if !isPublicProbeIP(ip) {
			return nil, errors.New("public-host probe destination resolved to a non-public address")
		}
	}
	return append(net.IP(nil), ips[0]...), nil
}

func isPublicProbeIP(ip net.IP) bool {
	addr, ok := netip.AddrFromSlice(ip)
	if !ok {
		return false
	}
	addr = addr.Unmap()
	if !addr.IsGlobalUnicast() || addr.IsPrivate() || addr.IsLoopback() || addr.IsLinkLocalUnicast() || addr.IsLinkLocalMulticast() || addr.IsMulticast() || addr.IsUnspecified() {
		return false
	}
	for _, prefix := range nonPublicProbePrefixes {
		if prefix.Contains(addr) {
			return false
		}
	}
	return true
}
