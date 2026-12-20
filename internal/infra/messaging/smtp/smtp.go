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
	transport "github.com/getsphericon/integrations/providers/smtp"

	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/inboundadapter"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// Config is the cleartext credential shape stored (encrypted) for an SMTP
// integration. Password is the only secret; it is never echoed back by the API.
type Config struct {
	ExecutorProvider providers.ID `json:"executorProvider,omitempty"`
	Host             string       `json:"host"`
	Port             int          `json:"port"`
	Username         string       `json:"username,omitempty"`
	Password         string       `json:"password,omitempty"`
	// Account holds a Connection's settings as its Provider's adapter takes them. It is set only for
	// a send and never stored.
	Account  map[string]string    `json:"account,omitempty"`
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
	return descriptor(allowPrivate, transport.New(conn, allowPrivate))
}

// RoutedDescriptor uses the selected Workspace executor for delivery.
func RoutedDescriptor(allowPrivate bool, executor providerexec.EmailExecutor) messaging.ProviderDescriptor {
	return descriptor(allowPrivate, executor)
}

func descriptor(allowPrivate bool, executor providerexec.EmailExecutor) messaging.ProviderDescriptor {
	return messaging.ProviderDescriptor{
		Provider: transport.ID,
		Channel:  channels.Email,
		Validate: func(raw []byte) error { return validate(raw, allowPrivate) },
		Build: func(raw []byte, deps messaging.Deps) (any, error) {
			cfg, err := parse(raw)
			if err != nil {
				return nil, err
			}
			// A config that names its own relay is plain SMTP, whoever reports its deliveries.
			provider := cmp.Or(cfg.ExecutorProvider, transport.ID)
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
	provider providers.ID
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
	credentials := s.cfg.Account
	if credentials == nil {
		credentials = map[string]string{
			"host": s.cfg.Host, "port": strconv.Itoa(s.cfg.Port),
			"username": s.cfg.Username, "password": s.cfg.Password,
		}
	}
	response, err := s.executor.SendEmail(ctx, &v1.SendEmailRequest{
		ProviderId: string(s.provider), SettingsVersion: 1, Credentials: credentials,
		EnvelopeFrom: wire.Sender, EnvelopeTo: wire.Recipients, Mime: wire.Bytes,
	})
	if err != nil {
		return messaging.Receipt{}, fmt.Errorf("smtp: acceptance is unknown: %w", messaging.ErrAmbiguous)
	}
	switch response.GetOutcome() {
	case v1.SendOutcome_SEND_OUTCOME_ACCEPTED:
		return messaging.Receipt{MessageID: wire.MessageID}, nil
	case v1.SendOutcome_SEND_OUTCOME_REFUSED:
		return messaging.Receipt{}, refusal(response.GetDiagnostic())
	default:
		return messaging.Receipt{}, messaging.ErrAmbiguous
	}
}

func refusal(diagnostic v1.Diagnostic) error {
	switch diagnostic {
	case v1.Diagnostic_DIAGNOSTIC_PROVIDER_UNAVAILABLE, v1.Diagnostic_DIAGNOSTIC_UNSUPPORTED_PROVIDER:
		return messaging.ErrNoProvider
	case v1.Diagnostic_DIAGNOSTIC_NON_PUBLIC_ADDRESS:
		return fmt.Errorf("smtp: refusing to connect to non-public address: %w", messaging.ErrSenderConfiguration)
	case v1.Diagnostic_DIAGNOSTIC_TLS_REQUIRED:
		return fmt.Errorf("smtp: the relay does not offer TLS (STARTTLS): %w", messaging.ErrSenderConfiguration)
	case v1.Diagnostic_DIAGNOSTIC_INVALID_CERTIFICATE:
		return fmt.Errorf("smtp: invalid relay certificate: %w", messaging.ErrSenderConfiguration)
	case v1.Diagnostic_DIAGNOSTIC_AUTHENTICATION_UNAVAILABLE:
		return fmt.Errorf("smtp: server does not support SMTP AUTH: %w", messaging.ErrSenderConfiguration)
	case v1.Diagnostic_DIAGNOSTIC_INVALID_SETTINGS:
		return fmt.Errorf("smtp: client configuration: %w", messaging.ErrSenderConfiguration)
	case v1.Diagnostic_DIAGNOSTIC_SENDER_CONFIGURATION:
		return messaging.ErrSenderConfiguration
	case v1.Diagnostic_DIAGNOSTIC_RECIPIENT_REJECTED:
		return messaging.ErrRecipientRejected
	case v1.Diagnostic_DIAGNOSTIC_MESSAGE_TOO_LARGE:
		return fmt.Errorf("smtp: message exceeds size limit: %w", messaging.ErrMessageRefused)
	case v1.Diagnostic_DIAGNOSTIC_INVALID_REQUEST:
		return messaging.ErrMessageRefused
	case v1.Diagnostic_DIAGNOSTIC_QUOTA_EXCEEDED:
		return messaging.ErrQuotaExceeded
	case v1.Diagnostic_DIAGNOSTIC_EXECUTOR_SATURATED:
		return messaging.ErrExecutorBusy
	case v1.Diagnostic_DIAGNOSTIC_THROTTLED, v1.Diagnostic_DIAGNOSTIC_EXECUTOR_UNAVAILABLE:
		return messaging.ErrBusy
	default:
		return errors.New("smtp: relay transaction failed")
	}
}

// Connection configures the shared SMTP transport for local checks and fixtures.
type Connection = transport.Connection
