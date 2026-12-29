package webhook_test

import (
	"bufio"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"io"
	"log"
	"log/slog"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/infra/webhook"
	"github.com/getsphericon/sphericon/internal/vocabulary/webhookerror"
)

// listening is a TCP listener on loopback that answers each connection with serve.
func listening(t *testing.T, serve func(net.Conn)) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0") //nolint:noctx // a test's own loopback listener
	require.NoError(t, err)
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			conn, err := l.Accept()
			if err != nil {
				return
			}
			serve(conn)
			assert.NoError(t, conn.Close())
		}
	}()
	t.Cleanup(func() {
		assert.NoError(t, l.Close())
		<-done
	})
	return l.Addr().String()
}

// answering reads the request whole, then writes answer: empty, the connection closes unanswered.
func answering(t *testing.T, answer string) string {
	t.Helper()
	return listening(t, func(conn net.Conn) {
		req, err := http.ReadRequest(bufio.NewReader(conn))
		if !assert.NoError(t, err) {
			return
		}
		_, err = io.Copy(io.Discard, req.Body)
		assert.NoError(t, err)
		_, err = io.WriteString(conn, answer)
		assert.NoError(t, err)
	})
}

// selfSigned is an HTTPS receiver with a certificate of its own, which no root signed. httptest's is
// not used: another test of this package makes it a root of the process.
func selfSigned(t *testing.T) string {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)
	template := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "self-signed"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
		IPAddresses: []net.IP{net.IPv4(127, 0, 0, 1)},
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	require.NoError(t, err)
	srv := httptest.NewUnstartedServer(http.HandlerFunc(ok))
	srv.TLS = &tls.Config{MinVersion: tls.VersionTLS12, Certificates: []tls.Certificate{{Certificate: [][]byte{der}, PrivateKey: key}}}
	srv.Config.ErrorLog = discardLog()
	srv.StartTLS()
	t.Cleanup(srv.Close)
	return srv.Listener.Addr().String()
}

// discardLog drops what a test server writes of the handshakes its client gives up.
func discardLog() *log.Logger { return log.New(io.Discard, "", 0) }

// closedPort is an address nothing listens on.
func closedPort(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0") //nolint:noctx // a test's own loopback listener
	require.NoError(t, err)
	require.NoError(t, l.Close())
	return l.Addr().String()
}

// send posts to target, whose host:port the allowlist permits, and returns the delivery error.
func send(t *testing.T, target string) *webhook.DeliveryError {
	t.Helper()
	_, host, found := strings.Cut(target, "://")
	require.True(t, found)
	allow, err := webhook.ParseAllowlist(host)
	require.NoError(t, err)
	err = webhook.Post(t.Context(), webhook.NewClientAllowing(5*time.Second, allow), webhook.Call{URL: target, Body: []byte(`{}`), At: time.Now()})
	require.Error(t, err) // weak assert: every case fails, and the caller checks the kind
	return webhook.AsDeliveryError(err)
}

func TestATransportFailureIsNamedByWhatFailed(t *testing.T) {
	plain := httptest.NewServer(http.HandlerFunc(ok))
	t.Cleanup(plain.Close)
	for _, tc := range []struct {
		name   string
		target string
		want   webhookerror.Kind
	}{
		{name: "a port nothing listens on", target: "http://" + closedPort(t), want: webhookerror.ConnectionRefused},
		{name: "a connection closed before the answer", target: "http://" + answering(t, ""), want: webhookerror.ConnectionReset},
		{name: "a connection closed inside the answer's head", target: "http://" + answering(t, "HTTP/1.1 200 OK\r\nContent-"), want: webhookerror.ConnectionReset},
		{name: "a self-signed certificate", target: "https://" + selfSigned(t), want: webhookerror.TLS},
		{name: "HTTPS to a receiver that speaks plain HTTP", target: "https://" + plain.Listener.Addr().String(), want: webhookerror.TLS},
		{name: "an answer that is not HTTP", target: "http://" + answering(t, "SSH-2.0-OpenSSH_9.6\r\n\r\n"), want: webhookerror.Protocol},
		{name: "a header that is not HTTP", target: "http://" + answering(t, "HTTP/1.1 200 OK\r\nno colon here\r\n\r\n"), want: webhookerror.Protocol},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := send(t, tc.target)
			assert.Equal(t, tc.want, got.Kind, got.Error())
		})
	}
}

// .invalid resolves nowhere (RFC 6761).
func TestAnUnknownHostIsADNSFailure(t *testing.T) {
	err := webhook.Post(t.Context(), webhook.NewClient(5*time.Second), webhook.Call{URL: "http://receiver.invalid/hook", Body: []byte(`{}`), At: time.Now()})
	require.Error(t, err) // weak assert: the kind below is the fact
	got := webhook.AsDeliveryError(err)
	assert.Equal(t, webhookerror.DNS, got.Kind, got.Error())
}

// The log is the one place the text of a transport error goes, without the URL, a secret.
func TestLogFailureWritesTheErrorWithoutTheURL(t *testing.T) {
	var logs strings.Builder
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, nil)))
	t.Cleanup(func() { slog.SetDefault(previous) })
	failure := send(t, "http://"+closedPort(t)+"/hooks/path-secret?token=query-secret")

	webhook.LogFailure(t.Context(), failure, slog.Int64("webhook_attempt_id", 42))

	line := logs.String()
	assert.Contains(t, line, "kind=connection_refused")
	assert.Contains(t, line, "connection refused")
	assert.Contains(t, line, "webhook_attempt_id=42")
	assert.NotContains(t, line, "secret")
}
