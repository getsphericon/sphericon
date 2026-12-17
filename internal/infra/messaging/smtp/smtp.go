// Package smtp builds app-signed MIME for an SMTP executor.
package smtp

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"

	providerexec "github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	transport "github.com/getsphericon/integrations/smtp"

	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/inboundadapter"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// Config is the cleartext credential shape stored (encrypted) for an SMTP
// integration. Password is the only secret; it is never echoed back by the API.
type Config struct {
	ExecutorProvider string               `json:"executorProvider,omitempty"`
	Host             string               `json:"host"`
	Port             int                  `json:"port"`
	Username         string               `json:"username,omitempty"`
	Password         string               `json:"password,omitempty"`
	From             emailaddress.Address `json:"from"`
	FromName         string               `json:"fromName,omitempty"`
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
	return descriptor(allowPrivate, transport.New(conn, allowPrivate), false)
}

// RoutedDescriptor uses the selected Workspace executor for delivery.
func RoutedDescriptor(allowPrivate bool, executor providerexec.EmailExecutor) messaging.ProviderDescriptor {
	return descriptor(allowPrivate, executor, true)
}

func descriptor(allowPrivate bool, executor providerexec.EmailExecutor, routed bool) messaging.ProviderDescriptor {
	return messaging.ProviderDescriptor{
		Provider: providers.SMTP,
		Validate: func(raw []byte) error { return validate(raw, allowPrivate) },
		Build: func(raw []byte, deps messaging.Deps) (any, error) {
			cfg, err := parse(raw)
			if err != nil {
				return nil, err
			}
			provider := cmp.Or(cfg.ExecutorProvider, transport.ID)
			if routed && cfg.ExecutorProvider == "" {
				switch deps.InboundAdapter {
				case inboundadapter.Postmark:
					provider = transport.PostmarkID
				case inboundadapter.Mailgun:
					provider = transport.MailgunID
				case inboundadapter.SES, inboundadapter.Twilio, inboundadapter.Telegram, "":
				}
			}
			return &sender{cfg: cfg, executor: executor, provider: provider, feedback: deps.InboundAdapter}, nil
		},
	}
}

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
	case !transport.ValidPort(cfg.Port, allowPrivate) && !allowPrivate:
		return errors.New("smtp: port must be one of 25, 465, 587, 2525")
	case !transport.ValidPort(cfg.Port, allowPrivate):
		return errors.New("smtp: port must be at most 65535")
	}
	return nil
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
	cfg      Config
	executor providerexec.EmailExecutor
	provider string
	feedback inboundadapter.Adapter
}

// DefaultFrom reports the integration's configured From (see messaging.DefaultFromer).
func (s *sender) DefaultFrom() (address emailaddress.Address, name string) {
	return s.cfg.From, s.cfg.FromName
}

var _ messaging.DefaultFromer = (*sender)(nil)

func (s *sender) Send(ctx context.Context, msg messaging.EmailMessage) (messaging.Receipt, error) {
	msg.From = cmp.Or(msg.From, s.cfg.From)
	msg.FromName = cmp.Or(msg.FromName, s.cfg.FromName)

	if s.feedback != "" {
		msg.FeedbackAdapter = s.feedback
	}
	wire, err := messaging.BuildSignedMessage(msg)
	if err != nil {
		return messaging.Receipt{}, err
	}

	if s.executor == nil {
		return messaging.Receipt{}, messaging.ErrNoProvider
	}
	response, err := s.executor.SendEmail(ctx, &v1.SendEmailRequest{
		ProviderId: s.provider, SettingsVersion: 1,
		Credentials: map[string]string{
			"host": s.cfg.Host, "port": strconv.Itoa(s.cfg.Port),
			"username": s.cfg.Username, "password": s.cfg.Password,
		},
		EnvelopeFrom: wire.Sender, EnvelopeTo: wire.Recipients, Mime: wire.Bytes,
	})
	if err != nil {
		return messaging.Receipt{}, fmt.Errorf("smtp: acceptance is unknown: %w", messaging.ErrAmbiguous)
	}
	switch response.GetOutcome() {
	case v1.SendOutcome_SEND_OUTCOME_ACCEPTED:
		return messaging.Receipt{MessageID: wire.MessageID}, nil
	case v1.SendOutcome_SEND_OUTCOME_REFUSED:
		return messaging.Receipt{}, refusal(response.GetCode())
	default:
		return messaging.Receipt{}, messaging.ErrAmbiguous
	}
}

func refusal(code string) error {
	switch code {
	case "provider_unavailable", "unsupported_provider":
		return messaging.ErrNoProvider
	case "non_public_address":
		return fmt.Errorf("smtp: refusing to connect to non-public address: %w", messaging.ErrSenderConfiguration)
	case "tls_required":
		return fmt.Errorf("smtp: the relay does not offer TLS (STARTTLS): %w", messaging.ErrSenderConfiguration)
	case "invalid_certificate":
		return fmt.Errorf("smtp: invalid relay certificate: %w", messaging.ErrSenderConfiguration)
	case "authentication_unavailable":
		return fmt.Errorf("smtp: server does not support SMTP AUTH: %w", messaging.ErrSenderConfiguration)
	case "invalid_settings":
		return fmt.Errorf("smtp: client configuration: %w", messaging.ErrSenderConfiguration)
	case "sender_configuration":
		return messaging.ErrSenderConfiguration
	case "recipient_rejected":
		return messaging.ErrRecipientRejected
	case "message_too_large":
		return fmt.Errorf("smtp: message exceeds size limit: %w", messaging.ErrMessageRefused)
	case "invalid_request":
		return messaging.ErrMessageRefused
	case "quota_exceeded":
		return messaging.ErrQuotaExceeded
	case "executor_saturated":
		return messaging.ErrExecutorBusy
	case "throttled", "executor_unavailable":
		return messaging.ErrBusy
	default:
		return errors.New("smtp: relay transaction failed")
	}
}

// Connection configures the shared SMTP transport for local checks and fixtures.
type Connection = transport.Connection
