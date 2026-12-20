package messaging

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"

	providerexec "github.com/getsphericon/integrations"
	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/inboundadapter"
	"github.com/getsphericon/sphericon/internal/vocabulary/messagesurface"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// ExecutorEmailSender sends app-built MIME through the selected provider executor, for a sender of
// any Provider (ADR 0319): the Provider's account supplies the credentials, the sender's values
// are the settings the adapter takes, and the app knows nothing of which Provider it is.
type ExecutorEmailSender struct {
	// Address and Name are the sender's From, the value of its use schema's identity field and of
	// its `fromName`; a message that names its own From keeps it.
	Address emailaddress.Address
	Name    string
	// Settings are the sender's values, as its Provider's use schema describes them.
	Settings      map[string]string
	Authorization SMSAuthorization
	Executor      providerexec.EmailExecutor
	Checker       providerexec.ConnectionChecker
	// Feedback is the Inbound adapter that reads the sender's delivery reports, which a relay that
	// echoes the message's own headers needs the message to name.
	Feedback inboundadapter.Adapter
}

var (
	_ DefaultFromer  = ExecutorEmailSender{}
	_ QuotaReader    = ExecutorEmailSender{}
	_ MailFromReader = ExecutorEmailSender{}
)

// DefaultFrom is the From the sender was saved with.
func (s ExecutorEmailSender) DefaultFrom() (address emailaddress.Address, name string) {
	return s.Address, s.Name
}

// Send hands the signed message to the executor. A message with no id of its own from the Provider
// is known by its Message-ID.
func (s ExecutorEmailSender) Send(ctx context.Context, msg EmailMessage) (Receipt, error) {
	msg.From = cmp.Or(msg.From, s.Address)
	msg.FromName = cmp.Or(msg.FromName, s.Name)
	if s.Feedback != "" {
		msg.FeedbackAdapter = s.Feedback
	}
	wire, err := BuildSignedMessage(msg)
	if err != nil {
		return Receipt{}, err
	}
	if s.Executor == nil {
		return Receipt{}, ErrNoProvider
	}
	settings := make(map[string]string, len(s.Settings)+1)
	maps.Copy(settings, s.Settings)
	if msg.Origin != nil && msg.Origin.Surface == messagesurface.Test {
		settings["testSend"] = "true"
	}
	out, err := s.Executor.SendEmail(ctx, &integrationv1.SendEmailRequest{
		ProviderId: string(s.Authorization.Provider), SettingsVersion: s.Authorization.SettingsVersion,
		Credentials: s.Authorization.Credentials, Settings: settings,
		EnvelopeFrom: wire.Sender, EnvelopeTo: wire.Recipients, Mime: wire.Bytes,
	})
	if err != nil {
		return Receipt{}, fmt.Errorf("email: acceptance is unknown: %w", ErrAmbiguous)
	}
	switch out.GetOutcome() {
	case integrationv1.SendOutcome_SEND_OUTCOME_ACCEPTED:
		return Receipt{MessageID: cmp.Or(out.GetMessageId(), wire.MessageID)}, nil
	case integrationv1.SendOutcome_SEND_OUTCOME_REFUSED:
		return Receipt{}, emailRefusal(out.GetDiagnostic())
	case integrationv1.SendOutcome_SEND_OUTCOME_UNSPECIFIED, integrationv1.SendOutcome_SEND_OUTCOME_UNCONFIRMED:
		// Neither verdict says the Provider took the message.
	}
	return Receipt{}, ErrAmbiguous
}

// emailRefusal is what a refusal's diagnostic means for the send.
func emailRefusal(diagnostic integrationv1.Diagnostic) error {
	switch diagnostic {
	case integrationv1.Diagnostic_DIAGNOSTIC_PROVIDER_UNAVAILABLE, integrationv1.Diagnostic_DIAGNOSTIC_UNSUPPORTED_PROVIDER:
		return ErrNoProvider
	case integrationv1.Diagnostic_DIAGNOSTIC_SENDER_REFUSED:
		return ErrRefused
	case integrationv1.Diagnostic_DIAGNOSTIC_MESSAGE_REJECTED, integrationv1.Diagnostic_DIAGNOSTIC_MESSAGE_TOO_LARGE,
		integrationv1.Diagnostic_DIAGNOSTIC_INVALID_REQUEST:
		return ErrMessageRefused
	case integrationv1.Diagnostic_DIAGNOSTIC_NON_PUBLIC_ADDRESS, integrationv1.Diagnostic_DIAGNOSTIC_TLS_REQUIRED,
		integrationv1.Diagnostic_DIAGNOSTIC_INVALID_CERTIFICATE, integrationv1.Diagnostic_DIAGNOSTIC_AUTHENTICATION_UNAVAILABLE,
		integrationv1.Diagnostic_DIAGNOSTIC_INVALID_SETTINGS, integrationv1.Diagnostic_DIAGNOSTIC_SENDER_CONFIGURATION:
		return ErrSenderConfiguration
	case integrationv1.Diagnostic_DIAGNOSTIC_RECIPIENT_REJECTED:
		return ErrRecipientRejected
	case integrationv1.Diagnostic_DIAGNOSTIC_QUOTA_EXCEEDED:
		return ErrQuotaExceeded
	case integrationv1.Diagnostic_DIAGNOSTIC_EXECUTOR_SATURATED:
		return ErrExecutorBusy
	case integrationv1.Diagnostic_DIAGNOSTIC_THROTTLED, integrationv1.Diagnostic_DIAGNOSTIC_EXECUTOR_UNAVAILABLE:
		return ErrBusy
	default:
		return errors.New("email: the provider request failed")
	}
}

// check asks the executor to inspect the account, for what the report carries beyond access.
func (s ExecutorEmailSender) check(ctx context.Context, req *integrationv1.CheckConnectionRequest) (*integrationv1.CheckConnectionResponse, error) {
	if s.Checker == nil {
		return nil, ErrNoProvider
	}
	req.ProviderId, req.SettingsVersion, req.Credentials = string(s.Authorization.Provider), s.Authorization.SettingsVersion, s.Authorization.Credentials
	out, err := s.Checker.CheckConnection(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("provider check: %w", err)
	}
	if out.GetAccess() != integrationv1.CheckState_CHECK_STATE_AVAILABLE || out.GetIssue() != integrationv1.CheckIssue_CHECK_ISSUE_UNSPECIFIED {
		return nil, fmt.Errorf("provider check: %w: access %s, issue %s", ErrAccountUnavailable, out.GetAccess(), out.GetIssue())
	}
	return out, nil
}

// SendQuota is the quota the account's check reports.
func (s ExecutorEmailSender) SendQuota(ctx context.Context) (Quota, error) {
	out, err := s.check(ctx, &integrationv1.CheckConnectionRequest{})
	if err != nil {
		return Quota{}, fmt.Errorf("email: get send quota: %w", err)
	}
	report := out.GetSendQuota()
	if report == nil {
		return Quota{}, errors.New("email: get send quota: the check carried no quota")
	}
	return Quota{
		PerSecond: quotaLimit(report.PerSecond), PerDay: quotaLimit(report.PerDay),
		Enforcement: quotaEnforcement(report.GetEnforcement()), Sandbox: report.GetSandbox(),
	}, nil
}

func quotaLimit(value *int64) *int {
	if value == nil || *value <= 0 || int64(int(*value)) != *value {
		return nil
	}
	return new(int(*value))
}

func quotaEnforcement(status string) providers.Enforcement {
	switch status {
	case "PROBATION":
		return providers.EnforcementProbation
	case "SHUTDOWN":
		return providers.EnforcementShutdown
	default:
		return providers.EnforcementNone
	}
}

var mailFromStatuses = map[string]providers.MailFromStatus{
	"PENDING": providers.MailFromPending, "SUCCESS": providers.MailFromSuccess,
	"FAILED": providers.MailFromFailed, "TEMPORARY_FAILURE": providers.MailFromTemporaryFailure,
}

var mxFailureBehaviors = map[string]providers.MXFailureBehavior{
	"USE_DEFAULT_VALUE": providers.MXFailureFallBack, "REJECT_MESSAGE": providers.MXFailureReject,
}

// ErrKeepsNoEnvelope is an account whose Provider keeps no envelope to read.
var ErrKeepsNoEnvelope = errors.New("messaging: the provider keeps no envelope")

// MailFrom is the envelope the account's check reports for domain; ErrKeepsNoEnvelope when the
// check carries none, as a Provider that sets none at its side.
func (s ExecutorEmailSender) MailFrom(ctx context.Context, domain string) (MailFrom, error) {
	out, err := s.check(ctx, &integrationv1.CheckConnectionRequest{EmailDomain: domain})
	if err != nil {
		return MailFrom{}, fmt.Errorf("email: get email identity: %w", err)
	}
	report := out.GetMailFrom()
	if report == nil {
		return MailFrom{}, ErrKeepsNoEnvelope
	}
	if report.GetDomain() == "" {
		return MailFrom{Region: report.GetRegion()}, nil
	}
	status, statusKnown := mailFromStatuses[report.GetStatus()]
	behavior, behaviorKnown := mxFailureBehaviors[report.GetMxFailureBehavior()]
	if !statusKnown || !behaviorKnown {
		return MailFrom{}, errors.New("email: get email identity returned unknown MAIL FROM settings")
	}
	return MailFrom{Region: report.GetRegion(), Domain: report.GetDomain(), Status: status, OnMXFailure: behavior}, nil
}

// genericEmailConfig is what a generic email sender's stored config says to the sender: its
// values and the address its use schema's identity field gave.
type genericEmailConfig struct {
	Values  map[string]string    `json:"values"`
	Address emailaddress.Address `json:"address"`
}

// GenericEmailDescriptor builds the sender of any email Provider's sender over the executor: the
// stored config gives its values, the Connection's authorization (Deps.SMSAuthorization, which
// names the account's Provider) the credentials.
func GenericEmailDescriptor(executor providerexec.EmailExecutor) ProviderDescriptor {
	checker, _ := executor.(providerexec.ConnectionChecker)
	return ProviderDescriptor{
		Provider: providers.Generic, Channel: channels.Email,
		Build: func(raw []byte, deps Deps) (any, error) {
			var cfg genericEmailConfig
			if err := json.Unmarshal(raw, &cfg); err != nil {
				return nil, fmt.Errorf("%w: %w", ErrUnusableConfig, err)
			}
			if deps.SMSAuthorization.Provider == "" || executor == nil {
				return nil, ErrUnusableConfig
			}
			return ExecutorEmailSender{
				Address: cfg.Address, Name: cfg.Values["fromName"], Settings: cfg.Values,
				Authorization: deps.SMSAuthorization, Executor: executor, Checker: checker, Feedback: deps.InboundAdapter,
			}, nil
		},
	}
}
