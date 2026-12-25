//go:debug x509usefallbackroots=1
package webhook_test

import (
	"crypto/x509"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/doyensec/safeurl"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/infra/webhook"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// trustTestServers makes httptest's one certificate a root of this test process, which may set its
// roots only once. A TLS config of the test's own would replace the transport's, and the protocols it
// offers with it.
var trustTestServers = sync.OnceFunc(func() {
	srv := httptest.NewTLSServer(http.NotFoundHandler())
	defer srv.Close()
	roots := x509.NewCertPool()
	roots.AddCert(srv.Certificate())
	x509.SetFallbackRoots(roots)
})

// A receiver that offers HTTP/2 is spoken to in HTTP/2, and one that does not in HTTP/1.1. NewClient
// refuses loopback, where the receivers of a test listen, so the test puts a safeurl guard that lets it
// through over the same transport.
func TestGuardedClientSpeaksTheProtocolItAgreedOn(t *testing.T) {
	trustTestServers()
	for _, tc := range []struct {
		name  string
		http2 bool
		want  string
	}{
		{name: "HTTP/2 receiver", http2: true, want: "HTTP/2.0"},
		{name: "HTTP/1.1 receiver", http2: false, want: "HTTP/1.1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			spoken := make(chan string, 1)
			srv := httptest.NewUnstartedServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { spoken <- r.Proto }))
			srv.EnableHTTP2 = tc.http2
			srv.StartTLS()
			t.Cleanup(srv.Close)
			u, err := url.Parse(srv.URL)
			require.NoError(t, err)
			port, err := strconv.Atoi(u.Port())
			require.NoError(t, err)
			client := safeurl.Client(safeurl.GetConfigBuilder().SetTimeout(5 * time.Second).
				SetAllowedIPs(u.Hostname()).SetAllowedPorts(port).SetTransport(webhook.Transport()).Build())

			err = webhook.Post(t.Context(), client, webhook.Call{URL: srv.URL, Secret: testSecret, ID: "msg_1", Body: []byte(`{}`), At: time.Now()})
			require.NoError(t, err)
			got := testhelper.Receive(t, spoken, "the receiver got the request")
			assert.Equal(t, tc.want, got)
		})
	}
}
