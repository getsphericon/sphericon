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
	"google.golang.org/protobuf/types/known/durationpb"

	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/messagesurface"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// ExecutorEmailSender sends app-built MIME through the selected provider executor, for a sender of
// any Provider (ADR 0319): the Provider's account supplies the credentials, the sender's values
// are the settings the adapter takes, and the app knows nothing of which Provider it is.
type ExecutorEmailSender struct {
	// Address and Name are the From saved from the sender's declared identity and display name.
	// A message that names its own From keeps it.
	Address emailaddress.Address
	Name    string
	// Settings are the sender's values, as its Provider's use schema describes them.
	Settings      map[string]string
	Authorization AccountAuthorization
	Executor      providerexec.EmailExecutor
	Checker       providerexec.ConnectionChecker
	// Echo is what the Inbound adapter that reads the sender's delivery reports needs a message to
	// carry, for a relay that echoes the message's own headers.
	Echo EchoHeaders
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
	msg.Echo = s.Echo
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
		return Receipt{}, emailRefusal(out.GetDiagnostic(), out.GetFailureKind(), out.GetRetryAfter())
	case integrationv1.SendOutcome_SEND_OUTCOME_UNSPECIFIED, integrationv1.SendOutcome_SEND_OUTCOME_UNCONFIRMED:
		// Neither verdict says the Provider took the message.
	}
	return Receipt{}, diagnosticError(ErrAmbiguous, out.GetDiagnostic())
}

// emailRefusal preserves distinctions the email recovery paths use.
func emailRefusal(diagnostic integrationv1.Diagnostic, kind integrationv1.FailureKind, asked *durationpb.Duration) error {
	switch diagnostic {
	case integrationv1.Diagnostic_DIAGNOSTIC_NON_PUBLIC_ADDRESS, integrationv1.Diagnostic_DIAGNOSTIC_TLS_REQUIRED,
		integrationv1.Diagnostic_DIAGNOSTIC_INVALID_CERTIFICATE, integrationv1.Diagnostic_DIAGNOSTIC_AUTHENTICATION_UNAVAILABLE,
		integrationv1.Diagnostic_DIAGNOSTIC_INVALID_SETTINGS, integrationv1.Diagnostic_DIAGNOSTIC_SENDER_CONFIGURATION:
		if kind == integrationv1.FailureKind_FAILURE_KIND_AUTHENTICATION {
			return diagnosticError(ErrRefused, diagnostic)
		}
		return diagnosticError(ErrSenderConfiguration, diagnostic)
	case integrationv1.Diagnostic_DIAGNOSTIC_RECIPIENT_REJECTED:
		return diagnosticError(ErrRecipientRejected, diagnostic)
	default:
		// Other diagnostics follow the common executor policy.
	}
	if err := executorRefusal(diagnostic, kind, asked); err != nil {
		return err
	}
	return diagnosticError(ErrMessageRefused, diagnostic)
}

// ErrAccountProbeUnsupported means the Provider offers no account check.
var ErrAccountProbeUnsupported = errors.New("the Provider does not support a System sender account check")

// Probe checks the configured sender's account and usage settings without sending a message.
func (s ExecutorEmailSender) Probe(ctx context.Context) error {
	if s.Checker == nil {
		return ErrAccountProbeUnsupported
	}
	out, err := s.requestCheck(ctx, &integrationv1.CheckConnectionRequest{UseSettings: s.Settings})
	if err != nil {
		// RPC errors may contain values supplied by the executor.
		return errors.New("could not complete the account check through the selected executor")
	}
	if err := probeIssue(out.GetIssue()); err != nil {
		return err
	}
	if out.GetAccess() != integrationv1.CheckState_CHECK_STATE_AVAILABLE {
		return errors.New("the Provider could not confirm account access")
	}
	for _, feature := range out.GetFeatures() {
		if feature.GetCapability() == integrationv1.Capability_CAPABILITY_EMAIL_SEND &&
			feature.GetAvailability() != integrationv1.CheckState_CHECK_STATE_AVAILABLE {
			return errors.New("email sending is unavailable for this account")
		}
	}
	for _, warning := range out.GetWarnings() {
		if warning.GetCode() == integrationv1.CheckWarningCode_CHECK_WARNING_CODE_SETTING_NOT_FOUND {
			return errors.New("the Provider could not find a resource named in the System sender settings")
		}
	}
	return nil
}

func probeIssue(issue *integrationv1.Issue) error {
	switch issue.GetKind() {
	case integrationv1.IssueKind_ISSUE_KIND_UNSPECIFIED:
		return nil
	case integrationv1.IssueKind_ISSUE_KIND_UNSUPPORTED:
		return ErrAccountProbeUnsupported
	case integrationv1.IssueKind_ISSUE_KIND_INVALID_CREDENTIALS:
		return errors.New("the Provider rejected the System sender credentials")
	case integrationv1.IssueKind_ISSUE_KIND_PERMISSION_DENIED:
		return errors.New("the Provider denied permission to check the System sender account")
	case integrationv1.IssueKind_ISSUE_KIND_TEMPORARILY_UNAVAILABLE, integrationv1.IssueKind_ISSUE_KIND_THROTTLED:
		return errors.New("the Provider is temporarily unavailable")
	case integrationv1.IssueKind_ISSUE_KIND_SETUP_REQUIRED:
		return errors.New("the Provider requires additional System sender setup")
	case integrationv1.IssueKind_ISSUE_KIND_REQUEST_REFUSED:
		return errors.New("the Provider refused the account check")
	}
	return errors.New("the Provider returned an unknown account issue")
}

func (s ExecutorEmailSender) requestCheck(ctx context.Context, req *integrationv1.CheckConnectionRequest) (*integrationv1.CheckConnectionResponse, error) {
	if s.Checker == nil {
		return nil, ErrNoProvider
	}
	req.ProviderId, req.SettingsVersion, req.Credentials = string(s.Authorization.Provider), s.Authorization.SettingsVersion, s.Authorization.Credentials
	req.AccountId = s.Authorization.AccountID
	return s.Checker.CheckConnection(ctx, req)
}

// check asks the executor to inspect the account, for what the report carries beyond access.
func (s ExecutorEmailSender) check(ctx context.Context, req *integrationv1.CheckConnectionRequest) (*integrationv1.CheckConnectionResponse, error) {
	out, err := s.requestCheck(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("provider check: %w", err)
	}
	if out.GetAccess() != integrationv1.CheckState_CHECK_STATE_AVAILABLE || out.GetIssue().GetKind() != integrationv1.IssueKind_ISSUE_KIND_UNSPECIFIED {
		failure := fmt.Errorf("provider check: %w: access %s, issue %s", ErrAccountUnavailable, out.GetAccess(), out.GetIssue().GetKind())
		return nil, providerexecutor.Throttle(out.GetIssue(), failure)
	}
	return out, nil
}

// SendQuota is the quota the account's check reports; the zero Quota when the check succeeds with
// none, which is a Provider that does not tell it.
func (s ExecutorEmailSender) SendQuota(ctx context.Context) (Quota, error) {
	out, err := s.check(ctx, &integrationv1.CheckConnectionRequest{})
	if err != nil {
		return Quota{}, fmt.Errorf("email: get send quota: %w", err)
	}
	report := out.GetSendQuota()
	if report == nil {
		return Quota{}, nil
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

// MailFrom is the envelope the account's check reports for domain; ErrKeepsNoEnvelope when the
// check carries none, as a Provider that sets none at its side.
func (s ExecutorEmailSender) MailFrom(ctx context.Context, domain string) (MailFrom, error) {
	out, err := s.check(ctx, &integrationv1.CheckConnectionRequest{EmailDomain: domain})
	if err != nil {
		return MailFrom{}, fmt.Errorf("email: get email identity: %w", err)
	}
	return mailFromOf(out.GetMailFrom())
}

// GenericEmailDescriptor builds the sender of any email Provider's sender over the executor: the
// stored config gives its values, the Connection's authorization (Deps.AccountAuthorization, which
// names the account's Provider) the credentials.
func GenericEmailDescriptor(executor providerexec.EmailExecutor) ProviderDescriptor {
	checker, _ := executor.(providerexec.ConnectionChecker)
	return ProviderDescriptor{
		Channel: channels.Email,
		Build: func(raw []byte, deps Deps) (any, error) {
			var cfg GenericSenderConfig
			if err := json.Unmarshal(raw, &cfg); err != nil {
				return nil, fmt.Errorf("%w: %w", ErrUnusableConfig, err)
			}
			if deps.AccountAuthorization.Provider == "" || executor == nil {
				return nil, ErrUnusableConfig
			}
			var address emailaddress.Address
			if err := address.UnmarshalText([]byte(cfg.Address)); err != nil {
				return nil, fmt.Errorf("%w: %w", ErrUnusableConfig, err)
			}
			return ExecutorEmailSender{
				Address: address, Name: cfg.FromName, Settings: cfg.Values,
				Authorization: deps.AccountAuthorization, Executor: executor, Checker: checker, Echo: deps.Echo,
			}, nil
		},
	}
}
