//go:build e2e

package e2e

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net"
	"net/http"
	"time"

	"github.com/getsphericon/sphericon/internal/testhelper"
)

// serveTLS wraps the application's listener in TLS with a certificate for 127.0.0.1 made for this
// run, and makes every client of the process trust it. The suite serves https, as a deployed
// Instance does: one-click unsubscribe (RFC 8058) is offered only on an https URL.
func serveTLS(ln net.Listener) (net.Listener, error) {
	cert, err := testhelper.NewSelfSignedCert(24*time.Hour, "127.0.0.1")
	if err != nil {
		return nil, fmt.Errorf("e2e: %w", err)
	}
	roots, err := x509.SystemCertPool()
	if err != nil {
		return nil, fmt.Errorf("e2e: read the system roots: %w", err)
	}
	roots.AddCert(cert.Leaf)
	transport, ok := http.DefaultTransport.(*http.Transport)
	if !ok {
		return nil, fmt.Errorf("e2e: http.DefaultTransport is a %T", http.DefaultTransport)
	}
	transport.TLSClientConfig = &tls.Config{RootCAs: roots, MinVersion: tls.VersionTLS12}
	return tls.NewListener(ln, &tls.Config{
		Certificates: []tls.Certificate{cert},
		MinVersion:   tls.VersionTLS12,
	}), nil
}
