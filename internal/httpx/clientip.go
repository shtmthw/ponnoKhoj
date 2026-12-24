package httpx

import (
	"net"
	"net/http"
	"net/netip"
	"strings"
)

// ClientIPResolver determines the client address of a request. It honors
// X-Forwarded-For only when the direct peer is in the configured
// trusted-proxy list, and trusts nothing else. On a host whose own proxy
// always overwrites a header with the client's address, FromHeader names it.
type ClientIPResolver struct {
	trusted []netip.Prefix
	header  string
}

// NewClientIPResolver builds a resolver for the given trusted proxy CIDRs.
func NewClientIPResolver(trusted []netip.Prefix) *ClientIPResolver {
	return &ClientIPResolver{trusted: trusted}
}

// FromHeader makes the resolver read the address from a header the host
// guarantees (CLIENT_IP_HEADER). A missing or malformed value falls back to
// the peer address.
func (c *ClientIPResolver) FromHeader(name string) *ClientIPResolver {
	c.header = name
	return c
}

// ClientKey identifies a client for rate limits and for counting distinct
// reporters. An IPv6 customer is handed a whole /64, so every address in it
// counts as one client; otherwise one person could be thousands of them.
func (c *ClientIPResolver) ClientKey(r *http.Request) string {
	ip := c.ClientIP(r)
	addr, err := netip.ParseAddr(ip)
	if err != nil || addr.Is4() {
		return ip
	}
	prefix, err := addr.WithZone("").Prefix(64)
	if err != nil {
		return ip
	}
	return prefix.String()
}

func (c *ClientIPResolver) isTrusted(addr netip.Addr) bool {
	addr = addr.Unmap()
	for _, p := range c.trusted {
		if p.Contains(addr) {
			return true
		}
	}
	return false
}

// ClientIP returns the client's IP as a string. When the peer is a trusted
// proxy, it walks X-Forwarded-For from the right and returns the first
// address that is not itself a trusted proxy.
func (c *ClientIPResolver) ClientIP(r *http.Request) string {
	if c.header != "" {
		if addr, err := netip.ParseAddr(strings.TrimSpace(r.Header.Get(c.header))); err == nil {
			return addr.Unmap().String()
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	peer, err := netip.ParseAddr(host)
	if err != nil {
		return host
	}
	peer = peer.Unmap()
	if !c.isTrusted(peer) {
		return peer.String()
	}
	var hops []string
	for _, header := range r.Header.Values("X-Forwarded-For") {
		hops = append(hops, strings.Split(header, ",")...)
	}
	for i := len(hops) - 1; i >= 0; i-- {
		addr, err := netip.ParseAddr(strings.TrimSpace(hops[i]))
		if err != nil {
			break // garbage in the chain: stop trusting it
		}
		addr = addr.Unmap()
		if !c.isTrusted(addr) {
			return addr.String()
		}
	}
	return peer.String()
}
