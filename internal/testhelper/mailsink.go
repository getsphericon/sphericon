package testhelper

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/mail"
	"slices"
	"strconv"
	"sync"
	"testing"
	"time"

	gosmtp "github.com/emersion/go-smtp"
	"github.com/samber/lo"
	"github.com/stretchr/testify/require"
	gomail "github.com/wneessen/go-mail"

	"github.com/getsphericon/sphericon/internal/kernel/cleanup"
)

// MailSink is an SMTP relay on a loopback port that accepts every message and keeps it, standing
// in for the relay the system mail goes through (mailpit in development). It offers no STARTTLS
// and no AUTH, like a local relay. Set the System sender credentials to point at it.
type MailSink struct {
	// Host and Port are where the relay listens.
	Host string
	Port int

	mu       sync.Mutex
	messages []SunkMail
}

// SunkMail is one message the sink accepted: its envelope recipients, its headers and its decoded
// bodies.
type SunkMail struct {
	Rcpt       []string
	Header     mail.Header
	Text, HTML string
}

// NewMailSink starts a sink that stops when the test ends.
func NewMailSink(t *testing.T) *MailSink {
	t.Helper()
	ln, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)
	addr, ok := ln.Addr().(*net.TCPAddr)
	require.True(t, ok, "a TCP listener has a TCP address")
	sink := &MailSink{Host: addr.IP.String(), Port: addr.Port}

	srv := gosmtp.NewServer(sink)
	srv.Domain = "localhost"
	srv.ReadTimeout = 10 * time.Second
	srv.WriteTimeout = 10 * time.Second
	done := make(chan struct{})
	go func() {
		defer close(done)
		// Closing the server and its listener is how the test stops it.
		if err := srv.Serve(ln); err != nil && !errors.Is(err, gosmtp.ErrServerClosed) && !errors.Is(err, net.ErrClosed) {
			cleanup.Report("serve the mail sink", err)
		}
	}()
	t.Cleanup(func() {
		// Close the listener too: srv.Close() misses it when Serve has not started yet.
		cleanup.Close(ln, "the mail sink listener")
		cleanup.Close(srv, "the mail sink")
		<-done
	})
	return sink
}

// Messages returns what the sink has accepted so far, in order.
func (s *MailSink) Messages() []SunkMail {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]SunkMail(nil), s.messages...)
}

// Account is the SMTP account of the sink, the settings a Connection to it holds.
func (s *MailSink) Account() map[string]string {
	return map[string]string{"host": s.Host, "port": strconv.Itoa(s.Port)}
}

// AccountJSON is Account as SPHERICON_SYSTEM_EMAIL_CREDENTIALS holds it.
func (s *MailSink) AccountJSON(t *testing.T) string {
	t.Helper()
	account, err := json.Marshal(s.Account())
	require.NoError(t, err)
	return string(account)
}

// To returns what the sink has accepted for the envelope recipient address, in order.
func (s *MailSink) To(address string) []SunkMail {
	return lo.Filter(s.Messages(), func(m SunkMail, _ int) bool { return slices.Contains(m.Rcpt, address) })
}

// NewSession implements gosmtp.Backend.
func (s *MailSink) NewSession(*gosmtp.Conn) (gosmtp.Session, error) {
	return &sinkSession{sink: s}, nil
}

// sinkSession is one SMTP conversation with the sink.
type sinkSession struct {
	sink *MailSink
	rcpt []string
}

func (s *sinkSession) Mail(string, *gosmtp.MailOptions) error { return nil }

func (s *sinkSession) Rcpt(to string, _ *gosmtp.RcptOptions) error {
	s.rcpt = append(s.rcpt, to)
	return nil
}

func (s *sinkSession) Data(r io.Reader) error {
	raw, err := io.ReadAll(r)
	if err != nil {
		return err
	}
	sunk, err := ReadMail(raw)
	if err != nil {
		return err
	}
	sunk.Rcpt = s.rcpt
	s.sink.mu.Lock()
	s.sink.messages = append(s.sink.messages, sunk)
	s.sink.mu.Unlock()
	return nil
}

// ReadMail is the headers and the decoded bodies of a raw message, with no envelope recipients: what
// a test looks for in a body may be broken across lines in the encoded bytes.
func ReadMail(raw []byte) (SunkMail, error) {
	msg, err := mail.ReadMessage(bytes.NewReader(raw))
	if err != nil {
		return SunkMail{}, err
	}
	text, html, err := bodiesOf(raw)
	if err != nil {
		return SunkMail{}, err
	}
	return SunkMail{Header: msg.Header, Text: text, HTML: html}, nil
}

// bodiesOf decodes the text and HTML parts of a raw message, "" for a part it lacks.
func bodiesOf(raw []byte) (text, html string, err error) {
	parsed, err := gomail.EMLToMsgFromReader(bytes.NewReader(raw))
	if err != nil {
		return "", "", err
	}
	bodies := map[gomail.ContentType]string{}
	for _, part := range parsed.GetParts() {
		content, err := part.GetContent()
		if err != nil {
			return "", "", err
		}
		bodies[part.GetContentType()] = string(content)
	}
	return bodies[gomail.TypeTextPlain], bodies[gomail.TypeTextHTML], nil
}

func (s *sinkSession) Reset() { s.rcpt = nil }

func (s *sinkSession) Logout() error { return nil }
