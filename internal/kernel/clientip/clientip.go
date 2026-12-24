// Package clientip carries the best-effort client address of a request through the
// context, so ogen handlers (which never see the *http.Request) can record it as
// proof, e.g. on a double-opt-in confirmation, and the rate limits can key on it.
package clientip

import (
	"context"
	"net"
	"net/http"
	"net/netip"
	"slices"

	"github.com/realclientip/realclientip-go"
)

// client is what Middleware keeps of a request.
type client struct{ address, userAgent string }

type ctxKey struct{}

// Resolver finds a request's client address behind the Instance's reverse proxies (ADR 0175).
// X-Forwarded-For is read only when the connection comes from a trusted proxy, and then its
// rightmost address outside the trusted ranges is the client's: a client outside those ranges that
// reaches the binary directly cannot name another address, and any number of trusted proxies in front
// of it are skipped rather than taken for the client.
type Resolver struct {
	trusted []netip.Prefix
	xff     realclientip.RightmostTrustedRangeStrategy
}

// New builds a Resolver that trusts the proxies in trusted.
func New(trusted []netip.Prefix) *Resolver {
	ranges := make([]net.IPNet, 0, len(trusted))
	for _, p := range trusted {
		p = p.Masked()
		ranges = append(ranges, net.IPNet{IP: p.Addr().AsSlice(), Mask: net.CIDRMask(p.Bits(), p.Addr().BitLen())})
	}
	xff, err := realclientip.NewRightmostTrustedRangeStrategy("X-Forwarded-For", ranges)
	if err != nil {
		panic(err) // a static header name: cannot fail
	}
	return &Resolver{trusted: trusted, xff: xff}
}

// FromRequest returns the client address of r: the connection's own, or, when that is a trusted
// proxy, the rightmost address of X-Forwarded-For no trusted proxy holds.
func (c *Resolver) FromRequest(r *http.Request) string {
	peer := r.RemoteAddr
	if host, _, err := net.SplitHostPort(peer); err == nil {
		peer = host
	}
	if !PeerIn(c.trusted, r.RemoteAddr) {
		return peer
	}
	if ip := c.xff.ClientIP(r.Header, r.RemoteAddr); ip != "" {
		return ip
	}
	return peer
}

// PeerIn reports whether the peer of a connection, its remoteAddr with or without a port, is inside
// one of ranges.
func PeerIn(ranges []netip.Prefix, remoteAddr string) bool {
	host, _, err := net.SplitHostPort(remoteAddr)
	if err != nil {
		host = remoteAddr
	}
	ip, err := netip.ParseAddr(host)
	if err != nil {
		return false
	}
	ip = ip.Unmap()
	return slices.ContainsFunc(ranges, func(p netip.Prefix) bool { return p.Contains(ip) })
}

// Middleware stores FromRequest and the User-Agent in the request context for
// FromContext and UserAgentFromContext.
func (c *Resolver) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := context.WithValue(r.Context(), ctxKey{}, client{address: c.FromRequest(r), userAgent: r.UserAgent()})
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// UserAgentFromContext returns the request's User-Agent stored by Middleware, or ""
// outside a request.
func UserAgentFromContext(ctx context.Context) string {
	return fromContext(ctx).userAgent
}

// FromContext returns the address stored by Middleware, or "" outside a request.
func FromContext(ctx context.Context) string {
	return fromContext(ctx).address
}

// fromContext is the client Middleware stored, the zero one outside a request.
func fromContext(ctx context.Context) client {
	stored, _ := ctx.Value(ctxKey{}).(client)
	return stored
}
