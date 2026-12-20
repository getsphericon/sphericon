// Package ses maps app email and setup operations to the shared SES adapter.
package ses

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"

	providerexec "github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	shared "github.com/getsphericon/integrations/providers/ses"

	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/messagesurface"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// Config is the cleartext credential shape stored (encrypted) for an SES
// integration. SecretAccessKey is the only secret; it is never echoed back.
type Config struct {
	Region          string               `json:"region"`
	AccessKeyID     string               `json:"accessKeyId"`
	SecretAccessKey string               `json:"secretAccessKey,omitempty"`
	From            emailaddress.Address `json:"from"`
	FromName        string               `json:"fromName,omitempty"`
	// Endpoint targets an SES-compatible API (e.g. a self-hosted gateway) instead
	// of AWS. Empty ⇒ AWS default endpoint for Region. Not a secret.
	Endpoint string `json:"endpoint,omitempty"`
	// ConfigurationSet is the SES configuration set every send through the Integration names
	// (ConfigurationSetName), how a customer routes it to a dedicated IP pool; empty names none,
	// and the account's default pool sends.
	ConfigurationSet string `json:"configurationSet,omitempty"`
	// ConfigurationSetMissing records that SES said, when the Integration was last saved, that it
	// has no configuration set of that name (ConfigurationSetMissing); sends name it anyway.
	ConfigurationSetMissing bool `json:"configurationSetMissing,omitempty"`
}

// Descriptor builds an embedded SES sender for system mail.
func Descriptor() messaging.ProviderDescriptor {
	return RoutedDescriptor(shared.New(nil))
}

// NewDescriptor builds an embedded SES sender over a test transport.
func NewDescriptor(client interface {
	Do(req *http.Request) (*http.Response, error)
}) messaging.ProviderDescriptor {
	return RoutedDescriptor(shared.NewWithHTTPClient(client))
}

// RoutedDescriptor sends app-built MIME and reads provider settings using the selected executor.
func RoutedDescriptor(executor providerexec.EmailExecutor) messaging.ProviderDescriptor {
	checker, _ := executor.(providerexec.ConnectionChecker)
	return messaging.ProviderDescriptor{
		Provider: shared.ID,
		Channel:  channels.Email,
		Validate: validate,
		Build: func(raw []byte, _ messaging.Deps) (any, error) {
			cfg, err := parse(raw)
			if err != nil {
				return nil, err
			}
			return &sender{cfg: cfg, executor: executor, checker: checker}, nil
		},
	}
}

func validate(raw []byte) error {
	cfg, err := parse(raw)
	if err != nil {
		return err
	}
	switch {
	case cfg.Region == "":
		return errors.New("ses: region is required")
	case cfg.AccessKeyID == "":
		return errors.New("ses: accessKeyId is required")
	case cfg.From == "":
		return errors.New("ses: from is required")
	}
	if !shared.ValidEndpoint(cfg.Endpoint) {
		return errors.New("ses: endpoint must be an https URL")
	}
	return nil
}

func parse(raw []byte) (Config, error) {
	var cfg Config
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&cfg); err != nil {
		return Config{}, fmt.Errorf("ses: invalid config: %w", err)
	}
	return cfg, nil
}

type sender struct {
	cfg      Config
	executor providerexec.EmailExecutor
	checker  providerexec.ConnectionChecker
}

func (s *sender) DefaultFrom() (address emailaddress.Address, name string) {
	return s.cfg.From, s.cfg.FromName
}

var _ messaging.DefaultFromer = (*sender)(nil)

func (s *sender) credentials() map[string]string {
	return map[string]string{
		"region": s.cfg.Region, "accessKeyId": s.cfg.AccessKeyID, "secretAccessKey": s.cfg.SecretAccessKey,
		"endpoint": s.cfg.Endpoint,
	}
}

func (s *sender) Send(ctx context.Context, msg messaging.EmailMessage) (messaging.Receipt, error) {
	msg.From = cmp.Or(msg.From, s.cfg.From)
	msg.FromName = cmp.Or(msg.FromName, s.cfg.FromName)
	wire, err := messaging.BuildSignedMessage(msg)
	if err != nil {
		return messaging.Receipt{}, err
	}

	if s.executor == nil {
		return messaging.Receipt{}, messaging.ErrNoProvider
	}
	settings := map[string]string{"configurationSet": s.cfg.ConfigurationSet}
	if msg.Origin != nil && msg.Origin.Surface == messagesurface.Test {
		settings["testSend"] = "true"
	}
	out, err := s.executor.SendEmail(ctx, &v1.SendEmailRequest{
		ProviderId: shared.ID, SettingsVersion: 1, Credentials: s.credentials(), Settings: settings,
		EnvelopeFrom: msg.From.String(), EnvelopeTo: []string{msg.To}, Mime: wire.Bytes,
	})
	if err != nil {
		return messaging.Receipt{}, messaging.ErrAmbiguous
	}
	switch out.GetOutcome() {
	case v1.SendOutcome_SEND_OUTCOME_ACCEPTED:
		if out.GetMessageId() != "" {
			return messaging.Receipt{MessageID: out.GetMessageId()}, nil
		}
	case v1.SendOutcome_SEND_OUTCOME_UNCONFIRMED, v1.SendOutcome_SEND_OUTCOME_UNSPECIFIED:
		return messaging.Receipt{}, messaging.ErrAmbiguous
	case v1.SendOutcome_SEND_OUTCOME_REFUSED:
		return messaging.Receipt{}, refusal(out.GetDiagnostic())
	}
	return messaging.Receipt{}, messaging.ErrAmbiguous
}

func refusal(diagnostic v1.Diagnostic) error {
	switch diagnostic {
	case v1.Diagnostic_DIAGNOSTIC_PROVIDER_UNAVAILABLE, v1.Diagnostic_DIAGNOSTIC_UNSUPPORTED_PROVIDER:
		return messaging.ErrNoProvider
	case v1.Diagnostic_DIAGNOSTIC_SENDER_REFUSED:
		return messaging.ErrRefused
	case v1.Diagnostic_DIAGNOSTIC_MESSAGE_REJECTED, v1.Diagnostic_DIAGNOSTIC_MESSAGE_TOO_LARGE:
		return messaging.ErrMessageRefused
	case v1.Diagnostic_DIAGNOSTIC_INVALID_SETTINGS, v1.Diagnostic_DIAGNOSTIC_INVALID_REQUEST,
		v1.Diagnostic_DIAGNOSTIC_INVALID_CERTIFICATE, v1.Diagnostic_DIAGNOSTIC_SENDER_CONFIGURATION:
		return messaging.ErrSenderConfiguration
	case v1.Diagnostic_DIAGNOSTIC_QUOTA_EXCEEDED:
		return messaging.ErrQuotaExceeded
	case v1.Diagnostic_DIAGNOSTIC_EXECUTOR_SATURATED:
		return messaging.ErrExecutorBusy
	case v1.Diagnostic_DIAGNOSTIC_THROTTLED, v1.Diagnostic_DIAGNOSTIC_EXECUTOR_UNAVAILABLE:
		return messaging.ErrBusy
	default:
		return errors.New("ses: provider request failed")
	}
}

func (s *sender) check(ctx context.Context, req *v1.CheckConnectionRequest) (*v1.CheckConnectionResponse, error) {
	if s.checker == nil {
		return nil, messaging.ErrNoProvider
	}
	req.ProviderId, req.SettingsVersion, req.Credentials = shared.ID, 1, s.credentials()
	out, err := s.checker.CheckConnection(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("provider check: %w", err)
	}
	if out.GetAccess() != v1.CheckState_CHECK_STATE_AVAILABLE || out.GetIssue() != v1.CheckIssue_CHECK_ISSUE_UNSPECIFIED {
		return nil, fmt.Errorf("provider check: %w: access %s, issue %s", messaging.ErrAccountUnavailable, out.GetAccess(), out.GetIssue())
	}
	return out, nil
}

func (s *sender) SendQuota(ctx context.Context) (messaging.Quota, error) {
	out, err := s.check(ctx, &v1.CheckConnectionRequest{})
	if err != nil {
		return messaging.Quota{}, fmt.Errorf("ses: get send quota: %w", err)
	}
	if out.GetSendQuota() == nil {
		return messaging.Quota{}, errors.New("ses: get send quota: the check carried no quota")
	}
	report := out.GetSendQuota()
	return messaging.Quota{
		PerSecond: limit(report.PerSecond), PerDay: limit(report.PerDay),
		Enforcement: enforcement(report.GetEnforcement()), Sandbox: report.GetSandbox(),
	}, nil
}

func limit(value *int64) *int {
	if value == nil || *value <= 0 || int64(int(*value)) != *value {
		return nil
	}
	return new(int(*value))
}

func (s *sender) ConfigurationSetMissing(ctx context.Context) (bool, error) {
	if s.cfg.ConfigurationSet == "" {
		return false, nil
	}
	out, err := s.check(ctx, &v1.CheckConnectionRequest{UseSettings: map[string]string{"configurationSet": s.cfg.ConfigurationSet}})
	if err != nil {
		return false, fmt.Errorf("ses: get configuration set: %w", err)
	}
	return slices.ContainsFunc(out.GetWarnings(), func(w *v1.CheckWarning) bool {
		return w.GetCode() == v1.CheckWarningCode_CHECK_WARNING_CODE_SETTING_NOT_FOUND && w.GetProperty() == "configurationSet"
	}), nil
}

const MailFromPermission = "ses:GetEmailIdentity"

func (s *sender) MailFrom(ctx context.Context, domain string) (messaging.MailFrom, error) {
	out, err := s.check(ctx, &v1.CheckConnectionRequest{
		EmailDomain: domain,
	})
	if err != nil {
		return messaging.MailFrom{}, fmt.Errorf("ses: get email identity: %w", err)
	}
	report := out.GetMailFrom()
	if report == nil {
		return messaging.MailFrom{}, errors.New("ses: get email identity: the check carried no MAIL FROM")
	}
	if report.GetDomain() == "" {
		return messaging.MailFrom{Region: report.GetRegion()}, nil
	}
	status, statusKnown := mailFromStatuses[report.GetStatus()]
	behavior, behaviorKnown := mxFailureBehaviors[report.GetMxFailureBehavior()]
	if !statusKnown || !behaviorKnown {
		return messaging.MailFrom{}, errors.New("ses: get email identity returned unknown MAIL FROM settings")
	}
	return messaging.MailFrom{Region: report.GetRegion(), Domain: report.GetDomain(), Status: status, OnMXFailure: behavior}, nil
}

var mailFromStatuses = map[string]providers.MailFromStatus{
	"PENDING": providers.MailFromPending, "SUCCESS": providers.MailFromSuccess,
	"FAILED": providers.MailFromFailed, "TEMPORARY_FAILURE": providers.MailFromTemporaryFailure,
}

var mxFailureBehaviors = map[string]providers.MXFailureBehavior{
	"USE_DEFAULT_VALUE": providers.MXFailureFallBack, "REJECT_MESSAGE": providers.MXFailureReject,
}

func enforcement(status string) providers.Enforcement {
	switch status {
	case "PROBATION":
		return providers.EnforcementProbation
	case "SHUTDOWN":
		return providers.EnforcementShutdown
	default:
		return providers.EnforcementNone
	}
}
