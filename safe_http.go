package main

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"syscall"
	"time"
)

// publicIPv6 is the only IPv6 range allocated for public addresses.
var publicIPv6 = netip.MustParsePrefix("2000::/3")

// blockedPrefixes are special-purpose ranges that netip's own checks
// (loopback, private, link-local, multicast) do not cover.
var blockedPrefixes = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),       // this network
	netip.MustParsePrefix("100.64.0.0/10"),   // carrier-grade NAT
	netip.MustParsePrefix("192.0.0.0/24"),    // protocol assignments
	netip.MustParsePrefix("192.0.2.0/24"),    // documentation
	netip.MustParsePrefix("198.18.0.0/15"),   // benchmarking
	netip.MustParsePrefix("198.51.100.0/24"), // documentation
	netip.MustParsePrefix("203.0.113.0/24"),  // documentation
	netip.MustParsePrefix("240.0.0.0/4"),     // reserved
	netip.MustParsePrefix("2001::/23"),       // protocol assignments, including Teredo
	netip.MustParsePrefix("2001:db8::/32"),   // documentation
	netip.MustParsePrefix("2002::/16"),       // 6to4, can embed a private IPv4 address
}

func isPublicIP(ip netip.Addr) bool {
	ip = ip.Unmap()
	if !ip.IsGlobalUnicast() || ip.IsPrivate() {
		return false
	}
	if ip.Is6() && !publicIPv6.Contains(ip) {
		return false
	}
	for _, prefix := range blockedPrefixes {
		if prefix.Contains(ip) {
			return false
		}
	}
	return true
}

// blockNonPublicIPs runs after DNS lookup and before every connection,
// so it also covers redirects and hostnames that resolve to internal addresses.
func blockNonPublicIPs(network, address string, _ syscall.RawConn) error {
	addrPort, err := netip.ParseAddrPort(address)
	if err != nil {
		return err
	}
	if !isPublicIP(addrPort.Addr()) {
		return fmt.Errorf("refusing to connect to non-public address %s", addrPort.Addr())
	}
	return nil
}

// feedClient fetches user-supplied URLs. It ignores proxy settings because a
// proxy would make the connection itself, bypassing the address check.
var feedClient = &http.Client{
	Timeout: 10 * time.Second,
	Transport: &http.Transport{
		Proxy: nil,
		DialContext: (&net.Dialer{
			Timeout: 10 * time.Second,
			Control: blockNonPublicIPs,
		}).DialContext,
		ForceAttemptHTTP2:   true,
		TLSHandshakeTimeout: 10 * time.Second,
		IdleConnTimeout:     30 * time.Second,
	},
}

// validateFeedURL rejects malformed URLs early. The address check
// happens at connection time, in blockNonPublicIPs.
func validateFeedURL(rawURL string) error {
	u, err := url.Parse(rawURL)
	if err != nil {
		return err
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return errors.New("feed URL must start with http:// or https://")
	}
	if u.Hostname() == "" {
		return errors.New("feed URL must include a host")
	}
	return nil
}
