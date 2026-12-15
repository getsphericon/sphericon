// Package smtp implements the SMTP email provider on top of wneessen/go-mail.
// It sends the bytes of messaging.BuildSignedMessage, as the SES provider does, so
// the wire message is identical across providers; only the transport differs.
package smtp

import (
	"bytes"
	"cmp"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/textproto"
	"slices"
	"strings"

	"github.com/wneessen/go-mail"
	smtpclient "github.com/wneessen/go-mail/smtp"

	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/cleanup"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// Config is the cleartext credential shape stored (encrypted) for an SMTP
// integration. Password is the only secret; it is never echoed back by the API.
type Config struct {
	Host     string               `json:"host"`
	Port     int                  `json:"port"`
	Username string               `json:"username,omitempty"`
	Password string               `json:"password,omitempty"`
	From     emailaddress.Address `json:"from"`
	FromName string               `json:"fromName,omitempty"`
}

// Descriptor registers the SMTP provider with the messaging catalog, for tenant-supplied
// config: private hosts and unusual ports are refused (see NewDescriptor).
func Descriptor() messaging.ProviderDescriptor { return NewDescriptor(false) }

// NewDescriptor registers the SMTP provider. Unless allowPrivate, a config may only name a
// standard mail port (25, 465, 587, 2525), and the connection is refused at dial time when
// the host resolves to a loopback, private, link-local or otherwise non-public address, so
// the stored password cannot be sent to an internal service nor the server used to probe one.
func NewDescriptor(allowPrivate bool) messaging.ProviderDescriptor {
	return NewDescriptorWith(allowPrivate, Connection{})
}

// NewDescriptorWith is NewDescriptor with the test parameters of Connection.
func NewDescriptorWith(allowPrivate bool, conn Connection) messaging.ProviderDescriptor {
	return messaging.ProviderDescriptor{
		Provider: providers.SMTP,
		Validate: func(raw []byte) error { return validate(raw, allowPrivate) },
		Build: func(raw []byte, _ messaging.Deps) (any, error) {
			return build(raw, allowPrivate, conn)
		},
	}
}

var mailPorts = []uint16{25, 465, 587, 2525}

func validate(raw []byte, allowPrivate bool) error {
	cfg, err := parse(raw)
	if err != nil {
		return err
	}
	switch {
	case cfg.Host == "":
		return errors.New("smtp: host is required")
	case cfg.Port <= 0:
		return errors.New("smtp: port must be positive")
	case cfg.From == "":
		return errors.New("smtp: from is required")
	case !allowPrivate && !slices.ContainsFunc(mailPorts, func(p uint16) bool { return int(p) == cfg.Port }):
		return errors.New("smtp: port must be one of 25, 465, 587, 2525")
	}
	return nil
}

func build(raw []byte, allowPrivate bool, conn Connection) (any, error) {
	cfg, err := parse(raw)
	if err != nil {
		return nil, err
	}
	return &sender{cfg: cfg, allowPrivate: allowPrivate, conn: conn}, nil
}

func parse(raw []byte) (Config, error) {
	var cfg Config
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&cfg); err != nil {
		return Config{}, fmt.Errorf("smtp: invalid config: %w", err)
	}
	return cfg, nil
}

type sender struct {
	cfg          Config
	allowPrivate bool
	conn         Connection
}

// DefaultFrom reports the integration's configured From (see messaging.DefaultFromer).
func (s *sender) DefaultFrom() (address emailaddress.Address, name string) {
	return s.cfg.From, s.cfg.FromName
}

var _ messaging.DefaultFromer = (*sender)(nil)

func (s *sender) Send(ctx context.Context, msg messaging.EmailMessage) (messaging.Receipt, error) {
	msg.From = cmp.Or(msg.From, s.cfg.From)
	msg.FromName = cmp.Or(msg.FromName, s.cfg.FromName)

	wire, err := messaging.BuildSignedMessage(msg)
	if err != nil {
		return messaging.Receipt{}, err
	}

	var dialer *net.Dialer
	if !s.allowPrivate {
		dialer = publicDialer()
	}
	opts := s.conn.Options(s.cfg.Host, s.cfg.Port, dialer)
	// Authenticate whenever a credential is set; an empty pair means an open relay.
	if s.cfg.Username != "" || s.cfg.Password != "" {
		opts = append(opts,
			mail.WithSMTPAuth(mail.SMTPAuthPlain),
			mail.WithUsername(s.cfg.Username),
			mail.WithPassword(s.cfg.Password),
		)
	}

	client, err := mail.NewClient(s.cfg.Host, opts...)
	if err != nil {
		return messaging.Receipt{}, fmt.Errorf("smtp: client: %w: %w", messaging.ErrSenderConfiguration, err)
	}
	if err := deliver(ctx, client, wire); err != nil {
		// Only a transient (4xx) reply can mean "too fast"; a permanent one never does.
		reply, isReply := errors.AsType[*textproto.Error](err)
		transient := isReply && reply.Code/100 == 4
		if transient {
			if busy := messaging.ClassifyReply(err.Error()); busy != nil {
				return messaging.Receipt{}, fmt.Errorf("%w: %w", busy, err)
			}
		}
		return messaging.Receipt{}, err
	}
	return messaging.Receipt{MessageID: wire.MessageID}, nil
}

// implicitTLSPort is the port of SMTPS: the server speaks TLS from the first byte.
const implicitTLSPort = 465

// Connection holds what differs from production in a test. Its zero value is what runs: port 465
// is the implicit TLS port and a server's certificate is checked against the system roots. The
// fields exist so that a test server on a port of its own can stand in for port 465 and a test
// can trust its own certificate; no setting, contract field or environment variable reaches them.
type Connection struct {
	// ImplicitTLSPort, when not zero, is the port treated as 465 is.
	ImplicitTLSPort int
	// RootCAs, when not nil, are the roots a server's certificate is checked against.
	RootCAs *x509.CertPool
}

// ImplicitTLS reports whether a server on port speaks TLS from the first byte.
func (c Connection) ImplicitTLS(port int) bool {
	return port == cmp.Or(c.ImplicitTLSPort, implicitTLSPort)
}

// Options is the one place that decides how a connection to host on port is secured; the sender
// and the doctor's check both take it from here. Port 465 is implicit TLS and never falls back to
// a plain connection; every other port is STARTTLS when the server offers it. dialer, when not
// nil, makes the connections (the guarded dialer); the options carry it for the TLS of port 465
// too, since go-mail dials with a custom dialer as it is given and would leave that connection
// in clear.
func (c Connection) Options(host string, port int, dialer *net.Dialer) []mail.Option {
	tlsConfig := &tls.Config{ServerName: host, MinVersion: tls.VersionTLS12, RootCAs: c.RootCAs}
	opts := []mail.Option{mail.WithPort(port), mail.WithTLSConfig(tlsConfig)}
	switch {
	case c.ImplicitTLS(port):
		tlsDialer := &tls.Dialer{NetDialer: cmp.Or(dialer, &net.Dialer{}), Config: tlsConfig}
		opts = append(opts, mail.WithSSL(), mail.WithDialContextFunc(tlsDialer.DialContext))
	default:
		// Opportunistic STARTTLS: encrypt when the server offers it (prod SMTP), fall back to
		// plaintext for local relays like mailpit that don't advertise it. go-mail defaults to
		// mandatory STARTTLS, which would break dev sends.
		opts = append(opts, mail.WithTLSPortPolicy(mail.TLSOpportunistic))
		if dialer != nil {
			opts = append(opts, mail.WithDialContextFunc(dialer.DialContext))
		}
	}
	return opts
}

// deliver connects as client is configured to (dialer, TLS policy, auth) and sends the bytes of
// wire, signed as they are, in one mail transaction. Ending the session (QUIT) is a cleanup step:
// the server has answered for the message by then, and failing the send over it would send the
// message again.
func deliver(ctx context.Context, client *mail.Client, wire messaging.Wire) error {
	conn, err := client.DialToSMTPClientWithContext(ctx)
	if err != nil {
		return fmt.Errorf("smtp: dial: %w", classifyRefusal(err, nil))
	}
	defer func() {
		quitErr := client.CloseWithSMTPClient(conn)
		cleanup.Report("end the smtp session", quitErr)
	}()

	if err := conn.Mail(wire.Sender); err != nil {
		return fmt.Errorf("smtp: mail from: %w", classifyRefusal(err, messaging.ErrSenderConfiguration))
	}
	for _, rcpt := range wire.Recipients {
		if err := conn.Rcpt(rcpt); err != nil {
			return fmt.Errorf("smtp: rcpt to: %w", classifyRefusal(err, messaging.ErrRecipientRejected))
		}
	}
	data, err := conn.Data()
	if err != nil {
		return fmt.Errorf("smtp: data: %w", classifyRefusal(err, messaging.ErrRecipientRejected))
	}
	if _, err := data.Write(wire.Bytes); err != nil {
		return fmt.Errorf("smtp: write message: %w", err)
	}
	// The server answers the message itself when its data ends: an accepted or refused message
	// is known only here. An error that is no reply (a timeout, a connection broken once the
	// message was sent) leaves it unknown whether the server took it (ADR 0245).
	if err := data.Close(); err != nil {
		if _, isReply := errors.AsType[*textproto.Error](err); !isReply {
			return fmt.Errorf("smtp: end data: %w: %w", messaging.ErrAmbiguous, err)
		}
		return fmt.Errorf("smtp: end data: %w", classifyRefusal(err, messaging.ErrRecipientRejected))
	}
	return nil
}

// classifyRefusal distinguishes a rejected relay configuration from a permanent refusal of one
// message. The failed SMTP command defines the scope unless the relay explicitly demands a change
// to authentication. A connection or 4xx failure stays eligible for retry.
func classifyRefusal(err, permanent error) error {
	// go-mail returns this specific error without a sentinel when EHLO lists no AUTH.
	if strings.HasSuffix(err.Error(), "server does not support SMTP AUTH") ||
		errors.Is(err, mail.ErrPlainAuthNotSupported) || errors.Is(err, smtpclient.ErrUnencrypted) {
		return fmt.Errorf("%w: %w", messaging.ErrSenderConfiguration, err)
	}
	reply, ok := errors.AsType[*textproto.Error](err)
	if !ok || reply.Code/100 != 5 {
		return err
	}
	switch reply.Code {
	case 530, 534, 535, 538:
		return fmt.Errorf("%w: %w", messaging.ErrSenderConfiguration, err)
	}
	if permanent != nil {
		return fmt.Errorf("%w: %w", permanent, err)
	}
	return err
}
