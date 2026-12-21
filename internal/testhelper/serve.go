package testhelper

import (
	"net"
	"net/http"
	"net/http/httptest"
)

// Serve sends one request through the composed server in memory and returns what it answered: for
// a test of the raw HTTP surface (a header, a redirect, a cookie, a body the typed clients do not
// expose). A test of an API operation asks for an actor instead.
func (env *TestEnv) Serve(req *http.Request) *httptest.ResponseRecorder {
	return ServeHandler(env.Server, req)
}

// ProxyAddr is where a request served in memory comes from unless it says otherwise: httptest's
// address, the one the harness trusts as its reverse proxy (TrustedProxyCIDRs).
const ProxyAddr = "192.0.2.1"

// ServeHandler sends one request through h in memory and returns what it answered: for a test of a
// handler or a middleware on its own, outside the composed server. A request with no RemoteAddr,
// as a client builds it, gets ProxyAddr's, as one a server accepts always has.
func ServeHandler(h http.Handler, req *http.Request) *httptest.ResponseRecorder {
	if req.RemoteAddr == "" {
		req = req.Clone(req.Context())
		req.RemoteAddr = net.JoinHostPort(ProxyAddr, "1234")
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}
