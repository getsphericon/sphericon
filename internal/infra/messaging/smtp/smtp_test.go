package smtp_test

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"code.dny.dev/ssrf"
	"github.com/emersion/go-sasl"
	"github.com/foxcpp/go-mockdns"

	gosmtp "github.com/emersion/go-smtp"
	sharedsmtp "github.com/getsphericon/integrations/providers/smtp"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/wneessen/go-mail"

	"github.com/getsphericon/sphericon/internal/dnstest"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/messaging/dkimtest"
	"github.com/getsphericon/sphericon/internal/infra/messaging/smtp"
	"github.com/getsphericon/sphericon/internal/kernel/cleanup"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// capture is one message accepted by the test server.
type capture struct {
	from, rcpt, data string
	// username and password are what the client authenticated with, empty when it did not.
	username, password string
	// encrypted is whether the connection the message came over was TLS.
	encrypted bool
}

// testServer is a go-smtp server on a loopback port. Unless it is given a certificate, it never
// offers STARTTLS, like a local relay, and it records every accepted message.
type testServer struct {
	port int

	mu       sync.Mutex
	messages []capture
	// rejectData makes the server refuse DATA with a 554.
	rejectData bool
	// dataReply, when set, is the full reply line the server gives to DATA.
	dataReply string
	mailReply string
	rcptReply string
	authReply string
	noAuth    bool
	// dropAfterData makes the server close the connection once it has read the message, without a
	// reply to its end.
	dropAfterData bool
}

func newTestServer(ctx context.Context, t *testing.T, rejectData bool) *testServer {
	t.Helper()
	return newTestServerOn(ctx, t, "127.0.0.1:0", rejectData)
}

// newTestServerOn is newTestServer listening on addr, a host and port such as "[::1]:0".
func newTestServerOn(ctx context.Context, t *testing.T, addr string, rejectData bool) *testServer {
	t.Helper()
	return newTLSTestServer(ctx, t, addr, rejectData, nil, 0)
}

// tlsMode is how a test server with a certificate serves TLS.
type tlsMode int

const (
	// startTLS offers STARTTLS on a plain connection.
	startTLS tlsMode = iota + 1
	// implicitTLS speaks TLS from the first byte.
	implicitTLS
)

// newTLSServer is a test server on the loopback that serves cert the way mode says.
func newTLSServer(ctx context.Context, t *testing.T, cert tls.Certificate, mode tlsMode) *testServer {
	t.Helper()
	return newTLSTestServer(ctx, t, "127.0.0.1:0", false, &cert, mode)
}

// newUnixTestServer is a test server that listens on a UNIX domain socket, and the path of it.
func newUnixTestServer(ctx context.Context, t *testing.T) (srv *testServer, path string) {
	t.Helper()
	// A socket path is short (104 bytes at most on macOS), which t.TempDir's is not.
	dir, err := os.MkdirTemp("", "smtp")
	require.NoError(t, err)
	t.Cleanup(func() { cleanup.Report("remove the socket directory", os.RemoveAll(dir)) })
	path = filepath.Join(dir, "s")
	ln, err := (&net.ListenConfig{}).Listen(ctx, "unix", path)
	require.NoError(t, err)
	return serveOn(t, ln, &testServer{}, nil, 0), path
}

// newTLSTestServer listens on addr, a TCP host and port, and serves cert as mode says; without a
// cert, mode is not read.
func newTLSTestServer(ctx context.Context, t *testing.T, addr string, rejectData bool, cert *tls.Certificate, mode tlsMode) *testServer {
	t.Helper()
	ln, err := (&net.ListenConfig{}).Listen(ctx, "tcp", addr)
	require.NoError(t, err)
	ts := &testServer{port: ln.Addr().(*net.TCPAddr).Port, rejectData: rejectData}
	return serveOn(t, ln, ts, cert, mode)
}

func serveOn(t *testing.T, ln net.Listener, ts *testServer, cert *tls.Certificate, mode tlsMode) *testServer {
	t.Helper()

	srv := gosmtp.NewServer(ts)
	srv.Domain = "localhost"
	srv.AllowInsecureAuth = true
	srv.ReadTimeout = 10 * time.Second
	srv.WriteTimeout = 10 * time.Second
	if cert != nil {
		tlsConfig := &tls.Config{Certificates: []tls.Certificate{*cert}, MinVersion: tls.VersionTLS12}
		switch mode {
		case implicitTLS:
			ln = tls.NewListener(ln, tlsConfig)
		case startTLS:
			srv.TLSConfig = tlsConfig
		}
	}

	done := make(chan struct{})
	go func() {
		defer close(done)
		// Closing the server and its listener is how the test stops it.
		if err := srv.Serve(ln); err != nil && !errors.Is(err, gosmtp.ErrServerClosed) && !errors.Is(err, net.ErrClosed) {
			cleanup.Report("serve smtp", err)
		}
	}()
	t.Cleanup(func() {
		// Close the listener too: srv.Close() misses it when Serve has not started yet.
		cleanup.Close(ln, "ln")
		cleanup.Close(srv, "srv")
		<-done
	})
	return ts
}

func (s *testServer) NewSession(c *gosmtp.Conn) (gosmtp.Session, error) {
	return &session{srv: s, conn: c}, nil
}

func (s *testServer) captured() []capture {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]capture(nil), s.messages...)
}

// recipients is the envelope recipient of each captured message, in the order they arrived.
func recipients(got []capture) []string {
	return lo.Map(got, func(c capture, _ int) string { return c.rcpt })
}

// session is one SMTP conversation; it implements gosmtp.AuthSession.
type session struct {
	srv  *testServer
	conn *gosmtp.Conn
	cur  capture
}

func (s *session) AuthMechanisms() []string {
	if s.srv.noAuth {
		return nil
	}
	return []string{sasl.Plain}
}

func (s *session) Auth(string) (sasl.Server, error) {
	return sasl.NewPlainServer(func(_, username, password string) error {
		if reply := s.srv.authReply; reply != "" {
			return parseReply(reply)
		}
		s.cur.username, s.cur.password = username, password
		return nil
	}), nil
}

func (s *session) Mail(from string, _ *gosmtp.MailOptions) error {
	if reply := s.srv.mailReply; reply != "" {
		return parseReply(reply)
	}
	s.cur.from = from
	return nil
}

func (s *session) Rcpt(to string, _ *gosmtp.RcptOptions) error {
	if reply := s.srv.rcptReply; reply != "" {
		return parseReply(reply)
	}
	s.cur.rcpt = to
	return nil
}

func (s *session) Data(r io.Reader) error {
	if reply := s.srv.dataReply; reply != "" {
		return parseReply(reply)
	}
	if s.srv.rejectData {
		return &gosmtp.SMTPError{Code: 554, EnhancedCode: gosmtp.EnhancedCode{5, 0, 0}, Message: "rejected"}
	}
	body, err := io.ReadAll(r)
	if err != nil {
		return err
	}
	s.cur.data = string(body)
	_, s.cur.encrypted = s.conn.TLSConnectionState()
	if s.srv.dropAfterData {
		return s.conn.Conn().Close()
	}
	s.srv.mu.Lock()
	s.srv.messages = append(s.srv.messages, s.cur)
	s.srv.mu.Unlock()
	return nil
}

// parseReply turns a "454 4.7.0 text" reply line into the error go-smtp sends back.
func parseReply(reply string) error {
	var code, class, subject, detail int
	if _, err := fmt.Sscanf(reply, "%d %d.%d.%d", &code, &class, &subject, &detail); err != nil {
		return fmt.Errorf("bad dataReply %q: %w", reply, err)
	}
	parts := strings.SplitN(reply, " ", 3)
	return &gosmtp.SMTPError{Code: code, EnhancedCode: gosmtp.EnhancedCode{class, subject, detail}, Message: parts[2]}
}

// Reset keeps the credentials: AUTH happens once per connection, before each message.
func (s *session) Reset() {
	s.cur = capture{username: s.cur.username, password: s.cur.password}
}

func (s *session) Logout() error { return nil }

func build(t *testing.T, cfg smtp.Config) messaging.EmailSender {
	t.Helper()
	return buildWith(t, cfg, messaging.Deps{})
}

func buildWith(t *testing.T, cfg smtp.Config, deps messaging.Deps) messaging.EmailSender {
	t.Helper()
	return buildOver(t, cfg, deps, smtp.Connection{})
}

func buildOver(t *testing.T, cfg smtp.Config, deps messaging.Deps, conn smtp.Connection) messaging.EmailSender {
	t.Helper()
	raw := fmt.Sprintf(`{"host":%q,"port":%d,"username":%q,"password":%q,"from":%q,"fromName":%q}`,
		cfg.Host, cfg.Port, cfg.Username, cfg.Password, cfg.From, cfg.FromName)
	built, err := smtp.NewDescriptorWith(true, conn).Build([]byte(raw), deps)
	require.NoError(t, err)
	sender, ok := built.(messaging.EmailSender)
	require.True(t, ok)
	return sender
}

func TestSendDeliversWithConfiguredDefaults(t *testing.T) {
	srv := newTestServer(t.Context(), t, false)
	sender := build(t, smtp.Config{Host: "127.0.0.1", Port: srv.port, From: "noreply@acme.com", FromName: "Acme"})

	receipt, err := sender.Send(t.Context(), messaging.EmailMessage{
		Unsigned: true,
		To:       "rcpt@example.com", Subject: "Hello", Text: "plain body",
	})
	require.NoError(t, err)
	assert.NotEmpty(t, receipt.MessageID)

	got := srv.captured()
	require.Equal(t, []string{"rcpt@example.com"}, recipients(got))
	assert.Contains(t, got[0].from, "noreply@acme.com", "envelope sender falls back to the integration From")
	assert.Contains(t, got[0].data, "From: \"Acme\" <noreply@acme.com>")
	assert.Contains(t, got[0].data, "Subject: Hello")
	assert.Contains(t, got[0].data, "plain body")
	assert.Contains(t, got[0].data, strings.Trim(receipt.MessageID, "<>"))
	assert.Empty(t, got[0].username, "no credentials configured means no AUTH")
}

// Port 465 expects TLS from the first byte. The test server listens on a port of its own, which
// the sender is told to treat as 465, and trusts the server's certificate for its host.
func TestSendDeliversOverImplicitTLS(t *testing.T) {
	cert, roots := testhelper.SelfSignedCert(t, "127.0.0.1")
	srv := newTLSServer(t.Context(), t, cert, implicitTLS)
	sender := buildOver(t, smtp.Config{Host: "127.0.0.1", Port: srv.port, Username: "user", Password: "secret", From: "noreply@acme.com"},
		messaging.Deps{}, smtp.Connection{ImplicitTLSPort: srv.port, RootCAs: roots})

	_, err := sender.Send(t.Context(), messaging.EmailMessage{Unsigned: true, To: "rcpt@example.com", Subject: "Over TLS", Text: "x"})
	require.NoError(t, err)

	got := srv.captured()
	require.Equal(t, []string{"rcpt@example.com"}, recipients(got))
	assert.True(t, got[0].encrypted, "the server saw an encrypted connection")
	assert.Equal(t, "user", got[0].username)
}

func TestSendRefusesACertificateForAnotherName(t *testing.T) {
	cert, roots := testhelper.SelfSignedCert(t, "mail.other.example")
	srv := newTLSServer(t.Context(), t, cert, implicitTLS)
	sender := buildOver(t, smtp.Config{Host: "127.0.0.1", Port: srv.port, From: "noreply@acme.com"},
		messaging.Deps{}, smtp.Connection{ImplicitTLSPort: srv.port, RootCAs: roots})

	_, err := sender.Send(t.Context(), messaging.EmailMessage{Unsigned: true, To: "rcpt@example.com", Subject: "s", Text: "x"})
	require.ErrorContains(t, err, "certificate")
	assert.Empty(t, srv.captured())
}

// Port 465 never falls back to a plain connection: a server that speaks no TLS there gets nothing.
func TestSendOnTheImplicitTLSPortNeverFallsBackToClear(t *testing.T) {
	srv := newTestServer(t.Context(), t, false)
	sender := buildOver(t, smtp.Config{Host: "127.0.0.1", Port: srv.port, From: "noreply@acme.com"},
		messaging.Deps{}, smtp.Connection{ImplicitTLSPort: srv.port})

	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	_, err := sender.Send(ctx, messaging.EmailMessage{Unsigned: true, To: "rcpt@example.com", Subject: "s", Text: "x"})
	require.Error(t, err)
	assert.Empty(t, srv.captured())
}

// A server that offers STARTTLS gets it, on any port but 465.
func TestSendUsesSTARTTLSWhenOffered(t *testing.T) {
	cert, roots := testhelper.SelfSignedCert(t, "127.0.0.1")
	srv := newTLSServer(t.Context(), t, cert, startTLS)
	sender := buildOver(t, smtp.Config{Host: "127.0.0.1", Port: srv.port, From: "noreply@acme.com"},
		messaging.Deps{}, smtp.Connection{RootCAs: roots})

	_, err := sender.Send(t.Context(), messaging.EmailMessage{Unsigned: true, To: "rcpt@example.com", Subject: "s", Text: "x"})
	require.NoError(t, err)

	got := srv.captured()
	require.Equal(t, []string{"rcpt@example.com"}, recipients(got))
	assert.True(t, got[0].encrypted)
}

// Only port 465 is implicit TLS; the other mail ports are STARTTLS.
func TestImplicitTLSIsDecidedByPort(t *testing.T) {
	tests := []struct {
		port     int
		implicit bool
	}{
		{port: 25}, {port: 465, implicit: true}, {port: 587}, {port: 2525}, {port: 4650},
	}
	for _, tt := range tests {
		implicit := smtp.Connection{}.ImplicitTLS(tt.port)
		assert.Equal(t, tt.implicit, implicit, "port %d", tt.port)
	}
	testPort := smtp.Connection{ImplicitTLSPort: 40465}
	atTestPort, atRealPort := testPort.ImplicitTLS(40465), testPort.ImplicitTLS(465)
	assert.True(t, atTestPort)
	assert.False(t, atRealPort)
}

// A host given as an IPv6 literal, bare as a user types it, is dialed in brackets: the message
// reaches a server listening on the IPv6 loopback.
func TestSendDeliversToAnIPv6LiteralHost(t *testing.T) {
	srv := newTestServerOn(t.Context(), t, "[::1]:0", false)
	sender := build(t, smtp.Config{Host: "::1", Port: srv.port, From: "noreply@acme.com"})

	_, err := sender.Send(t.Context(), messaging.EmailMessage{Unsigned: true, To: "rcpt@example.com", Subject: "Over IPv6", Text: "x"})
	require.NoError(t, err)

	got := srv.captured()
	require.Equal(t, []string{"rcpt@example.com"}, recipients(got))
	assert.Contains(t, got[0].data, "Subject: Over IPv6")
}

// A Workspace's marketing message reaches the server DKIM-signed, its one-click headers in the
// signed set, and the signature verifies on the bytes the server received.
func TestSendDeliversTheMessageDKIMSigned(t *testing.T) {
	srv := newTestServer(t.Context(), t, false)
	keys := dkimtest.New(t, "acme.com")
	sender := buildWith(t, smtp.Config{Host: "127.0.0.1", Port: srv.port, From: "news@acme.com", FromName: "Acme"},
		messaging.Deps{})

	receipt, err := sender.Send(t.Context(), messaging.EmailMessage{
		DKIMKey: keys.Key(),
		To:      "rcpt@example.com", Subject: "Hello", HTML: `<p><a href="https://acme.com/e/c/click-token">hi</a></p>`, Text: "hi",
		ListUnsubscribeURL: "https://acme.com/e/u/tok",
	})
	require.NoError(t, err)

	got := srv.captured()
	require.Equal(t, []string{"rcpt@example.com"}, recipients(got))
	assert.Contains(t, got[0].from, "news@acme.com")
	assert.Contains(t, got[0].data, receipt.MessageID)
	assert.Contains(t, got[0].data, "https://acme.com/e/c/click-token")
	signed := keys.Verify(t, []byte(got[0].data))
	assert.Subset(t, signed, []string{"From", "Subject", "List-Unsubscribe", "List-Unsubscribe-Post"})
}

// A Workspace's message from a domain that is not a verified Sending domain never reaches the
// server.
func TestSendRefusesAnUnverifiedFromDomain(t *testing.T) {
	srv := newTestServer(t.Context(), t, false)
	sender := buildWith(t, smtp.Config{Host: "127.0.0.1", Port: srv.port, From: "news@other.com"},
		messaging.Deps{})

	_, err := sender.Send(t.Context(), messaging.EmailMessage{To: "rcpt@example.com", Subject: "s", Text: "x"})
	require.ErrorIs(t, err, messaging.ErrUnverifiedSendingDomain)
	assert.Empty(t, srv.captured())
}

func TestSendMessageFromOverridesDefault(t *testing.T) {
	srv := newTestServer(t.Context(), t, false)
	sender := build(t, smtp.Config{Host: "127.0.0.1", Port: srv.port, From: "noreply@acme.com", FromName: "Acme"})

	_, err := sender.Send(t.Context(), messaging.EmailMessage{
		Unsigned: true,
		From:     "news@acme.com", FromName: "News", To: "rcpt@example.com", Subject: "s", HTML: "<p>x</p>",
	})
	require.NoError(t, err)

	got := srv.captured()
	require.Equal(t, []string{"rcpt@example.com"}, recipients(got))
	assert.Contains(t, got[0].from, "news@acme.com")
	assert.Contains(t, got[0].data, "News")
}

func TestSendAuthenticatesWhenCredentialsSet(t *testing.T) {
	srv := newTestServer(t.Context(), t, false)
	sender := build(t, smtp.Config{
		Host: "127.0.0.1", Port: srv.port, Username: "user", Password: "secret", From: "noreply@acme.com",
	})

	_, err := sender.Send(t.Context(), messaging.EmailMessage{Unsigned: true, To: "rcpt@example.com", Subject: "s", Text: "x"})
	require.NoError(t, err)

	got := srv.captured()
	require.Equal(t, []string{"rcpt@example.com"}, recipients(got))
	assert.Equal(t, "user", got[0].username)
	assert.Equal(t, "secret", got[0].password)
}

func TestSendErrors(t *testing.T) {
	ctx := t.Context()
	msg := messaging.EmailMessage{Unsigned: true, To: "rcpt@example.com", Subject: "s", Text: "x"}

	t.Run("invalid message", func(t *testing.T) {
		srv := newTestServer(ctx, t, false)
		sender := build(t, smtp.Config{Host: "127.0.0.1", Port: srv.port, From: "noreply@acme.com"})
		_, err := sender.Send(ctx, messaging.EmailMessage{Unsigned: true, To: "not-an-address", Text: "x"})
		require.ErrorContains(t, err, "invalid to address")
		assert.Empty(t, srv.captured())
	})

	t.Run("server rejects DATA", func(t *testing.T) {
		srv := newTestServer(ctx, t, true)
		sender := build(t, smtp.Config{Host: "127.0.0.1", Port: srv.port, From: "noreply@acme.com"})
		_, err := sender.Send(ctx, msg)
		require.Error(t, err)
		assert.Empty(t, srv.captured())
	})

	t.Run("transient too-fast reply is busy", func(t *testing.T) {
		srv := newTestServer(ctx, t, false)
		srv.dataReply = "454 4.7.0 Throttling failure: Maximum sending rate exceeded."
		sender := build(t, smtp.Config{Host: "127.0.0.1", Port: srv.port, From: "noreply@acme.com"})
		_, err := sender.Send(ctx, msg)
		require.ErrorIs(t, err, messaging.ErrBusy)
		assert.NotErrorIs(t, err, messaging.ErrQuotaExceeded)
	})

	t.Run("transient daily quota reply is quota exceeded", func(t *testing.T) {
		srv := newTestServer(ctx, t, false)
		srv.dataReply = "454 4.7.0 Throttling failure: Daily message quota exceeded."
		sender := build(t, smtp.Config{Host: "127.0.0.1", Port: srv.port, From: "noreply@acme.com"})
		_, err := sender.Send(ctx, msg)
		assert.ErrorIs(t, err, messaging.ErrQuotaExceeded)
	})

	t.Run("permanent reply is never busy", func(t *testing.T) {
		srv := newTestServer(ctx, t, false)
		srv.dataReply = "554 5.7.1 rate limit policy violation, rejected"
		sender := build(t, smtp.Config{Host: "127.0.0.1", Port: srv.port, From: "noreply@acme.com"})
		_, err := sender.Send(ctx, msg)
		require.Error(t, err)
		assert.NotErrorIs(t, err, messaging.ErrBusy)
	})

	t.Run("unreachable host", func(t *testing.T) {
		ln, err := (&net.ListenConfig{}).Listen(ctx, "tcp", "127.0.0.1:0")
		require.NoError(t, err)
		port := ln.Addr().(*net.TCPAddr).Port
		require.NoError(t, ln.Close())
		sender := build(t, smtp.Config{Host: "127.0.0.1", Port: port, From: "noreply@acme.com"})
		_, err = sender.Send(ctx, msg)
		assert.Error(t, err)
	})

	t.Run("invalid client options", func(t *testing.T) {
		// A port outside 1..65535 is rejected before dialing the relay.
		sender := build(t, smtp.Config{Host: "127.0.0.1", Port: 70000, From: "noreply@acme.com"})
		_, err := sender.Send(ctx, msg)
		assert.ErrorContains(t, err, "smtp: client")
	})
}

// Only the answer to the message itself can be lost: a connection that breaks once the message was
// sent leaves it unknown whether the server took it, so the error is ambiguous. A reply, whether it
// accepts or refuses, and a failure before the message was sent, are not (ADR 0245).
func TestSendClassifiesTransportErrorsByWhetherTheMessageWasSent(t *testing.T) {
	ctx := t.Context()
	msg := messaging.EmailMessage{Unsigned: true, To: "rcpt@example.com", Subject: "s", Text: "x"}
	cfg := func(srv *testServer) smtp.Config {
		return smtp.Config{Host: "127.0.0.1", Port: srv.port, From: "noreply@acme.com"}
	}

	t.Run("a connection closed after the message was sent is ambiguous", func(t *testing.T) {
		srv := newTestServer(ctx, t, false)
		srv.dropAfterData = true
		_, err := build(t, cfg(srv)).Send(ctx, msg)
		assert.ErrorIs(t, err, messaging.ErrAmbiguous)
	})

	for name, tc := range map[string]func(*testServer){
		"a permanent refusal of the message": func(s *testServer) { s.dataReply = "554 5.7.1 rejected" },
		"a transient refusal of the message": func(s *testServer) { s.dataReply = "451 4.3.0 try again later" },
		"a refused recipient":                func(s *testServer) { s.rcptReply = "550 5.1.1 no such user" },
		"a refused sender":                   func(s *testServer) { s.mailReply = "451 4.3.0 try again later" },
	} {
		t.Run(name+" is an answer, not ambiguous", func(t *testing.T) {
			srv := newTestServer(ctx, t, false)
			tc(srv)
			_, err := build(t, cfg(srv)).Send(ctx, msg)
			require.Error(t, err)
			assert.NotErrorIs(t, err, messaging.ErrAmbiguous)
		})
	}

	t.Run("a refused connection is not ambiguous", func(t *testing.T) {
		ln, err := (&net.ListenConfig{}).Listen(ctx, "tcp", "127.0.0.1:0")
		require.NoError(t, err)
		port := ln.Addr().(*net.TCPAddr).Port
		require.NoError(t, ln.Close())
		_, err = build(t, smtp.Config{Host: "127.0.0.1", Port: port, From: "noreply@acme.com"}).Send(ctx, msg)
		require.Error(t, err)
		assert.NotErrorIs(t, err, messaging.ErrAmbiguous)
	})
}

func TestSendDistinguishesSMTPSenderAndRecipientRefusals(t *testing.T) {
	for name, tc := range map[string]struct {
		auth, from, to string
		want           error
	}{
		"bad account credentials":     {auth: "535 5.7.8 Authentication credentials invalid", want: messaging.ErrSenderConfiguration},
		"sender address rejected":     {from: "550 5.7.1 Sender address rejected", want: messaging.ErrSenderConfiguration},
		"authentication required":     {to: "530 5.7.0 Authentication required", want: messaging.ErrSenderConfiguration},
		"recipient does not exist":    {to: "550 5.1.1 No such mailbox", want: messaging.ErrRecipientRejected},
		"temporary recipient failure": {to: "450 4.2.0 Mailbox temporarily unavailable"},
	} {
		t.Run(name, func(t *testing.T) {
			srv := newTestServer(t.Context(), t, false)
			srv.authReply, srv.mailReply, srv.rcptReply = tc.auth, tc.from, tc.to
			sender := build(t, smtp.Config{
				Host: "127.0.0.1", Port: srv.port, From: "noreply@acme.com", Username: "user", Password: "secret",
			})

			_, err := sender.Send(t.Context(), messaging.EmailMessage{Unsigned: true, To: "rcpt@example.com", Subject: "s", Text: "x"})

			require.Error(t, err)
			senderRefused := errors.Is(err, messaging.ErrSenderConfiguration)
			recipientRefused := errors.Is(err, messaging.ErrRecipientRejected)
			assert.Equal(t, errors.Is(tc.want, messaging.ErrSenderConfiguration), senderRefused, "%v", err)
			assert.Equal(t, errors.Is(tc.want, messaging.ErrRecipientRejected), recipientRefused, "%v", err)
			require.NotErrorIs(t, err, messaging.ErrRefused)
			assert.NotErrorIs(t, err, messaging.ErrMessageRefused)
		})
	}
}

func TestSMTPWithCredentialsRequiresRelayAuthentication(t *testing.T) {
	srv := newTestServer(t.Context(), t, false)
	srv.noAuth = true
	sender := build(t, smtp.Config{
		Host: "127.0.0.1", Port: srv.port, From: "noreply@acme.com", Username: "user", Password: "secret",
	})
	_, err := sender.Send(t.Context(), messaging.EmailMessage{Unsigned: true, To: "rcpt@example.com", Text: "x"})
	require.ErrorContains(t, err, "server does not support SMTP AUTH")
	require.ErrorIs(t, err, messaging.ErrSenderConfiguration)
	assert.NotErrorIs(t, err, messaging.ErrRefused)
}

func TestDefaultFrom(t *testing.T) {
	sender := build(t, smtp.Config{Host: "h", Port: 25, From: "noreply@acme.com", FromName: "Acme"})
	df, ok := sender.(messaging.DefaultFromer)
	require.True(t, ok)
	addr, name := df.DefaultFrom()
	assert.Equal(t, "noreply@acme.com", addr.String())
	assert.Equal(t, "Acme", name)
}

func TestDescriptorValidate(t *testing.T) {
	d := smtp.Descriptor()
	assert.Equal(t, channels.Email, d.Provider.Channel())
	assert.Equal(t, providers.SMTP, d.Provider)

	cases := map[string]struct {
		cfg     string
		wantErr string
	}{
		"valid":        {`{"host":"h","port":25,"from":"a@b.com"}`, ""},
		"malformed":    {`{`, "invalid config"},
		"missing host": {`{"port":25,"from":"a@b.com"}`, "host is required"},
		"bad port":     {`{"host":"h","port":0,"from":"a@b.com"}`, "port must be positive"},
		"missing from": {`{"host":"h","port":25}`, "from is required"},
		"bad from":     {`{"host":"h","port":25,"from":"not an address"}`, "invalid config"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			err := d.Validate([]byte(tc.cfg))
			testhelper.ErrorContainsOrNone(t, err, tc.wantErr)
		})
	}
}

func TestBuildRejectsMalformedConfig(t *testing.T) {
	for _, raw := range []string{`{`, `{"host":"h","port":25,"from":"not an address"}`} {
		_, err := smtp.Descriptor().Build([]byte(raw), messaging.Deps{})
		assert.ErrorContains(t, err, "invalid config", raw)
	}
}

// A From a config holds on the Unicode form of its domain is read in its Email case.
func TestADefaultFromInUnicodeIsReadAsASCII(t *testing.T) {
	sender := build(t, smtp.Config{Host: "h", Port: 25, From: "Noreply@bücher.example"})
	addr, _ := sender.(messaging.DefaultFromer).DefaultFrom()
	assert.Equal(t, "noreply@xn--bcher-kva.example", addr.String())
}

func TestDescriptorRefusesNonMailPortsUnlessPrivateAllowed(t *testing.T) {
	cfg := []byte(`{"host":"smtp.example.com","port":6379,"from":"a@b.com"}`)
	require.ErrorContains(t, smtp.Descriptor().Validate(cfg), "port must be one of")
	assert.NoError(t, smtp.NewDescriptor(true).Validate(cfg))
}

func TestSendRefusesAPrivateHostUnlessAllowed(t *testing.T) {
	srv := newTestServer(t.Context(), t, false)
	raw := fmt.Sprintf(`{"host":"127.0.0.1","port":%d,"username":"u","password":"p","from":"a@b.com"}`, srv.port)
	// Keep the address guard enabled on the fixture's ephemeral port.
	conn := smtp.Connection{Public: ssrf.New(ssrf.WithAnyPort())}
	built, err := smtp.NewDescriptorWith(false, conn).Build([]byte(raw), messaging.Deps{})
	require.NoError(t, err)

	_, err = built.(messaging.EmailSender).Send(t.Context(), messaging.EmailMessage{Unsigned: true, To: "r@example.com", Subject: "s", Text: "t"})
	require.ErrorContains(t, err, "non-public address")
	assert.Empty(t, srv.captured())
}

func TestSendRefusesSpecialPurposeAddresses(t *testing.T) {
	// The IANA special-purpose ranges netip does not classify: documentation (TEST-NET-1/2/3) and
	// the deprecated 6to4 relay anycast. The refusal comes before any packet, so the deadline only
	// bounds a dial that was let through.
	for _, host := range []string{"192.0.2.1", "198.51.100.7", "203.0.113.9", "192.88.99.1"} {
		raw := fmt.Sprintf(`{"host":%q,"port":587,"from":"a@b.com"}`, host)
		built, err := smtp.Descriptor().Build([]byte(raw), messaging.Deps{})
		require.NoError(t, err)

		ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
		_, err = built.(messaging.EmailSender).Send(ctx, messaging.EmailMessage{Unsigned: true, To: "r@example.com", Subject: "s", Text: "t"})
		cancel()
		require.ErrorContains(t, err, "non-public address", host)
	}
}

func TestBuildRefusesAReplyToInTheConfigAsAnUnknownField(t *testing.T) {
	raw := `{"host":"127.0.0.1","port":25,"from":"noreply@acme.com","replyTo":"help@acme.com"}`
	_, err := smtp.NewDescriptor(true).Build([]byte(raw), messaging.Deps{})
	require.ErrorContains(t, err, "replyTo")
}

func TestSendInventsNoReplyToAndKeepsTheMessagesOwn(t *testing.T) {
	srv := newTestServer(t.Context(), t, false)
	sender := build(t, smtp.Config{Host: "127.0.0.1", Port: srv.port, From: "noreply@acme.com"})

	_, err := sender.Send(t.Context(), messaging.EmailMessage{Unsigned: true, To: "rcpt@example.com", Subject: "s", Text: "x"})
	require.NoError(t, err)
	_, err = sender.Send(t.Context(), messaging.EmailMessage{
		Unsigned: true,
		To:       "rcpt@example.com", Subject: "s", Text: "x", ReplyTo: "other@acme.com",
	})
	require.NoError(t, err)

	got := srv.captured()
	require.Equal(t, []string{"rcpt@example.com", "rcpt@example.com"}, recipients(got))
	assert.NotContains(t, got[0].data, "Reply-To")
	assert.Contains(t, got[1].data, "Reply-To: <other@acme.com>")
}

// The Message-ID is the Outbound message's: two attempts of one message carry the same one, and
// two messages carry different ones, so a mailbox provider that receives one message twice can tell.
func TestSendDerivesTheMessageIDFromTheOutboundMessage(t *testing.T) {
	srv := newTestServer(t.Context(), t, false)
	sender := build(t, smtp.Config{Host: "127.0.0.1", Port: srv.port, From: "noreply@acme.com"})
	send := func(id int64) messaging.Receipt {
		t.Helper()
		receipt, err := sender.Send(t.Context(), messaging.EmailMessage{
			Unsigned: true, To: "rcpt@example.com", Subject: "Hello", Text: "x",
			Origin: &messaging.Origin{OutboundMessageID: id, Surface: "broadcast"},
		})
		require.NoError(t, err)
		return receipt
	}

	first, again, other := send(41), send(41), send(42)

	assert.Equal(t, first.MessageID, again.MessageID)
	assert.NotEqual(t, first.MessageID, other.MessageID)
	assert.Contains(t, first.MessageID, "@acme.com>")
	for _, c := range srv.captured() {
		assert.Contains(t, c.data, "Message-ID: ")
	}
}

// To an address the sender takes for public, TLS is mandatory (ADR 0271). The test server listens on
// loopback, so the sender is told that the loopback addresses are public.
var loopbackIsPublic = ssrf.New(ssrf.WithAnyPort(),
	ssrf.WithAllowedV4Prefixes(netip.MustParsePrefix("127.0.0.0/8")),
	ssrf.WithAllowedV6Prefixes(netip.MustParsePrefix("::1/128")))

func TestSendToAPublicAddressUsesSTARTTLS(t *testing.T) {
	cert, roots := testhelper.SelfSignedCert(t, "127.0.0.1")
	srv := newTLSServer(t.Context(), t, cert, startTLS)
	sender := buildOver(t, smtp.Config{Host: "127.0.0.1", Port: srv.port, From: "noreply@acme.com"},
		messaging.Deps{}, smtp.Connection{RootCAs: roots, Public: loopbackIsPublic})

	_, err := sender.Send(t.Context(), messaging.EmailMessage{Unsigned: true, To: "rcpt@example.com", Subject: "s", Text: "x"})
	require.NoError(t, err)

	got := srv.captured()
	require.Equal(t, []string{"rcpt@example.com"}, recipients(got))
	assert.True(t, got[0].encrypted)
}

func TestSendToAPublicAddressWithoutSTARTTLSFailsAndSendsNothing(t *testing.T) {
	srv := newTestServer(t.Context(), t, false)
	sender := buildOver(t, smtp.Config{Host: "127.0.0.1", Port: srv.port, From: "noreply@acme.com"},
		messaging.Deps{}, smtp.Connection{Public: loopbackIsPublic})

	_, err := sender.Send(t.Context(), messaging.EmailMessage{Unsigned: true, To: "rcpt@example.com", Subject: "s", Text: "x"})

	require.ErrorContains(t, err, "does not offer TLS")
	// The class of a sender that is misconfigured: no bounce, no rejection of the recipient, no retry
	// of the message into a Destination's suppression.
	require.ErrorIs(t, err, messaging.ErrSenderConfiguration)
	require.NotErrorIs(t, err, messaging.ErrRecipientRejected)
	require.NotErrorIs(t, err, messaging.ErrBusy)
	assert.Empty(t, srv.captured())
}

// A certificate that is not for the host is refused over STARTTLS to a public address as it is over
// implicit TLS: the send fails, and the server receives nothing.
func TestSendToAPublicAddressRefusesACertificateForAnotherName(t *testing.T) {
	cert, roots := testhelper.SelfSignedCert(t, "mail.other.example")
	srv := newTLSServer(t.Context(), t, cert, startTLS)
	sender := buildOver(t, smtp.Config{Host: "127.0.0.1", Port: srv.port, From: "noreply@acme.com"},
		messaging.Deps{}, smtp.Connection{RootCAs: roots, Public: loopbackIsPublic})

	_, err := sender.Send(t.Context(), messaging.EmailMessage{Unsigned: true, To: "rcpt@example.com", Subject: "s", Text: "x"})

	require.ErrorContains(t, err, "certificate")
	assert.Empty(t, srv.captured())
}

// A relay on a UNIX domain socket is on this machine: no TLS is needed, as for a loopback address.
func TestSendToAUnixSocketWithoutSTARTTLSIsDelivered(t *testing.T) {
	srv, path := newUnixTestServer(t.Context(), t)
	sender := buildOver(t, smtp.Config{Host: "unix://" + path, Port: 25, From: "noreply@acme.com"}, messaging.Deps{}, smtp.Connection{})

	_, err := sender.Send(t.Context(), messaging.EmailMessage{Unsigned: true, To: "rcpt@example.com", Subject: "s", Text: "x"})
	require.NoError(t, err)

	got := srv.captured()
	require.Equal(t, []string{"rcpt@example.com"}, recipients(got))
	assert.False(t, got[0].encrypted)
}

// Loopback is private by the real ranges, which the zero Connection holds.
func TestSendToAPrivateAddressWithoutSTARTTLSIsDelivered(t *testing.T) {
	srv := newTestServer(t.Context(), t, false)
	sender := buildOver(t, smtp.Config{Host: "127.0.0.1", Port: srv.port, From: "noreply@acme.com"},
		messaging.Deps{}, smtp.Connection{})

	_, err := sender.Send(t.Context(), messaging.EmailMessage{Unsigned: true, To: "rcpt@example.com", Subject: "s", Text: "x"})
	require.NoError(t, err)
	got := srv.captured()
	require.Equal(t, []string{"rcpt@example.com"}, recipients(got))
	assert.False(t, got[0].encrypted)
}

// The decision is made for the address connected to, not from a lookup of the name. A name that
// resolves to a private and a public address is connected to in public when the one reached is the
// public one: TLS is mandatory then, as the other way round it is not. The names resolve through a
// zone of the test, so the result does not depend on the machine's own.
func TestTheDecisionIsMadeForTheAddressConnectedTo(t *testing.T) {
	// The server listens on 127.0.0.1; the name resolves to ::1 as well, where nothing listens, so
	// the connection is made to 127.0.0.1 after ::1 is refused.
	resolver := dnstest.Resolver(t, map[string]mockdns.Zone{
		"mail.example.test.": {A: []string{"127.0.0.1"}, AAAA: []string{"::1"}},
	})
	tests := []struct {
		name    string
		public  *ssrf.Guardian
		wantErr string
	}{
		{
			name:    "the one connected to is public, the other private",
			public:  ssrf.New(ssrf.WithAnyPort(), ssrf.WithAllowedV4Prefixes(netip.MustParsePrefix("127.0.0.0/8"))),
			wantErr: "does not offer TLS",
		},
		{
			name:   "the one connected to is private, the other public",
			public: ssrf.New(ssrf.WithAnyPort(), ssrf.WithAllowedV6Prefixes(netip.MustParsePrefix("::1/128"))),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := newTestServer(t.Context(), t, false)
			conn := smtp.Connection{Public: tt.public}
			client, err := mail.NewClient("mail.example.test", conn.Options("mail.example.test", srv.port, &net.Dialer{Resolver: resolver})...)
			require.NoError(t, err)

			err = client.DialWithContext(t.Context())

			testhelper.ErrorContainsOrNone(t, sharedsmtp.ExplainDialError(err), tt.wantErr)
		})
	}
}

func TestPublicAddressByTheRealRanges(t *testing.T) {
	tests := []struct {
		addr   string
		public bool
	}{
		{"8.8.8.8", true},
		{"93.184.216.34", true},
		{"2606:4700:4700::1111", true},
		{"127.0.0.1", false},
		{"::1", false},
		{"10.0.0.5", false},
		{"172.16.3.4", false},
		{"192.168.1.1", false},
		{"169.254.169.254", false},
		{"100.64.0.1", false},
		{"0.0.0.0", false},
		{"fd00::1", false},
		{"fe80::1", false},
		{"::ffff:10.0.0.1", false},
		{"::ffff:8.8.8.8", true},
		{"192.0.2.1", false},
		// NAT64 (RFC 6052): a public IPv4 relay behind it is public, a private one is not.
		{"64:ff9b::808:808", true},
		{"64:ff9b::a00:5", false},
		{"64:ff9b::7f00:1", false},
		{"64:ff9b::c0a8:101", false},
		{"64:ff9b::a9fe:a9fe", false},
		// Local-use NAT64 (RFC 8215) holds no embedded address to judge.
		{"64:ff9b:1::808:808", false},
	}
	for _, tt := range tests {
		public := smtp.Connection{}.PublicAddress(netip.MustParseAddr(tt.addr))
		assert.Equal(t, tt.public, public, tt.addr)
	}
}

// A server on port 25 is dialled on port 25, and on no other: go-mail's own TLS-port policy would
// move it to 587 and keep 25 as a fallback in clear.
func TestThePortConfiguredIsThePortDialled(t *testing.T) {
	for _, conn := range []smtp.Connection{{}, {Public: loopbackIsPublic}} {
		var mu sync.Mutex
		var dialled []string
		dialer := &net.Dialer{Control: func(_, address string, _ syscall.RawConn) error {
			mu.Lock()
			defer mu.Unlock()
			dialled = append(dialled, address)
			return errors.New("refused by the test")
		}}
		client, err := mail.NewClient("127.0.0.1", conn.Options("127.0.0.1", 25, dialer)...)
		require.NoError(t, err)
		serverAddr := client.ServerAddr()
		assert.Equal(t, "127.0.0.1:25", serverAddr)

		dialErr := client.DialWithContext(t.Context())
		require.Error(t, dialErr)
		mu.Lock()
		assert.Equal(t, []string{"127.0.0.1:25"}, dialled, "public: %v", conn.Public != nil)
		mu.Unlock()
	}
}

// Implicit TLS through the guarded dialer, the path of every tenant's Integration. The guard allows
// the loopback a test server listens on, as the real one allows a public address.
func TestImplicitTLSThroughTheGuardedDialer(t *testing.T) {
	cert, roots := testhelper.SelfSignedCert(t, "127.0.0.1")
	srv := newTLSServer(t.Context(), t, cert, implicitTLS)
	sender := buildGuarded(t, smtp.Config{Host: "127.0.0.1", Port: srv.port, From: "noreply@acme.com"},
		smtp.Connection{ImplicitTLSPort: srv.port, RootCAs: roots, Public: loopbackIsPublic})

	_, err := sender.Send(t.Context(), messaging.EmailMessage{Unsigned: true, To: "rcpt@example.com", Subject: "s", Text: "x"})
	require.NoError(t, err)

	got := srv.captured()
	require.Equal(t, []string{"rcpt@example.com"}, recipients(got))
	assert.True(t, got[0].encrypted)
}

// The rule holds with the guarded dialer too, and a public address that offers STARTTLS gets it.
func TestAPublicAddressNeedsTLSThroughTheGuardedDialer(t *testing.T) {
	plain := newTestServer(t.Context(), t, false)
	sender := buildGuarded(t, smtp.Config{Host: "127.0.0.1", Port: plain.port, From: "noreply@acme.com"}, smtp.Connection{Public: loopbackIsPublic})
	_, err := sender.Send(t.Context(), messaging.EmailMessage{Unsigned: true, To: "rcpt@example.com", Subject: "s", Text: "x"})
	require.ErrorContains(t, err, "does not offer TLS")
	assert.Empty(t, plain.captured())

	cert, roots := testhelper.SelfSignedCert(t, "127.0.0.1")
	srv := newTLSServer(t.Context(), t, cert, startTLS)
	sender = buildGuarded(t, smtp.Config{Host: "127.0.0.1", Port: srv.port, From: "noreply@acme.com"}, smtp.Connection{Public: loopbackIsPublic, RootCAs: roots})
	_, err = sender.Send(t.Context(), messaging.EmailMessage{Unsigned: true, To: "rcpt@example.com", Subject: "s", Text: "x"})
	require.NoError(t, err)
	got := srv.captured()
	require.Equal(t, []string{"rcpt@example.com"}, recipients(got))
	assert.True(t, got[0].encrypted)
}

// buildGuarded is a sender the way a Workspace's Integration is built: behind the guarded dialer.
func buildGuarded(t *testing.T, cfg smtp.Config, conn smtp.Connection) messaging.EmailSender {
	t.Helper()
	raw := fmt.Sprintf(`{"host":%q,"port":%d,"from":%q}`, cfg.Host, cfg.Port, cfg.From)
	built, err := smtp.NewDescriptorWith(false, conn).Build([]byte(raw), messaging.Deps{})
	require.NoError(t, err)
	sender, ok := built.(messaging.EmailSender)
	require.True(t, ok)
	return sender
}
