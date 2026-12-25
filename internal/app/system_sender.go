package app

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"time"

	providerexec "github.com/getsphericon/integrations"
	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

// SystemSender is the Instance's own sender, with no dependency on a Workspace or its Provider routes.
type SystemSender struct {
	messaging.EmailSender

	connection io.Closer
	probe      func(context.Context) error
}

// NewSystemSender builds the operator's sender and validates its settings against the selected catalog.
// now is the clock its pauses run on.
func NewSystemSender(ctx context.Context, cfg *config.Config, now Clock) (SystemSender, error) {
	return newSystemSender(ctx, cfg, func(registry *providerexec.Registry) providerexec.Executor { return registry }, now)
}

// Shutdown closes an explicitly configured remote System sender connection.
func (s SystemSender) Shutdown() error {
	if s.connection != nil {
		return s.connection.Close()
	}
	return nil
}

// Probe checks account access through the configured executor. An unconfigured sender has no account to check.
func (s SystemSender) Probe(ctx context.Context) error {
	if s.probe == nil {
		return nil
	}
	return s.probe(ctx)
}

func newSystemSender(ctx context.Context, cfg *config.Config, embedded EmbeddedProviders, now Clock) (SystemSender, error) {
	if !cfg.SystemMailConfigured() {
		if cfg.SystemEmailCredentials != "" || cfg.SystemEmailSettings != "" || cfg.SystemEmailExecutor != "" {
			return SystemSender{}, fmt.Errorf("%w: set SPHERICON_SYSTEM_EMAIL_URL or SPHERICON_SYSTEM_EMAIL_PROVIDER to use system email credentials, settings or an executor", messaging.ErrSenderConfiguration)
		}
		return SystemSender{}, nil
	}
	policy, err := readProviderExecution(cfg)
	if err != nil {
		return SystemSender{}, err
	}
	id := string(cfg.SystemEmailProvider)
	if policy.Allowed != nil && !slices.Contains(policy.Allowed, id) {
		return SystemSender{}, fmt.Errorf("%w: System sender Provider %q is outside the allowed catalog", messaging.ErrSenderConfiguration, id)
	}
	executor, err := systemProviderExecutor(cfg, policy, embedded)
	if err != nil {
		return SystemSender{}, err
	}
	closer, _ := executor.(io.Closer)
	sender, err := buildSystemSender(ctx, cfg, executor, policy, now)
	if err != nil {
		return SystemSender{}, errors.Join(err, (SystemSender{connection: closer}).Shutdown())
	}
	return SystemSender{EmailSender: sender, connection: closer, probe: sender.Probe}, nil
}

func systemProviderExecutor(cfg *config.Config, policy providerExecutionConfig, embedded EmbeddedProviders) (providerexec.Executor, error) {
	name := cmp.Or(cfg.SystemEmailExecutor, providerexecutor.Embedded)
	if name == providerexecutor.Embedded {
		registry, err := newEmbeddedCatalog(cfg)
		if err != nil {
			return nil, err
		}
		return embedded(registry), nil
	}
	service, ok := policy.Services[name]
	if !ok || !providerexecutor.ValidName(name) {
		return nil, fmt.Errorf("%w: SPHERICON_SYSTEM_EMAIL_EXECUTOR names an unknown service %q", messaging.ErrSenderConfiguration, name)
	}
	executor, err := newRemoteProviderExecutor(service)
	if err != nil {
		return nil, fmt.Errorf("SPHERICON_SYSTEM_EMAIL_EXECUTOR %q: %w", name, err)
	}
	return executor, nil
}

func buildSystemSender(ctx context.Context, cfg *config.Config, executor providerexec.Executor, policy providerExecutionConfig, now Clock) (systemEmailSender, error) {
	from, err := emailaddress.Parse(cfg.SystemEmailFrom)
	if err != nil {
		return systemEmailSender{}, fmt.Errorf("%w: SPHERICON_SYSTEM_EMAIL_FROM must be one bare address", messaging.ErrSenderConfiguration)
	}
	replyTo := cfg.SystemEmailReplyTo
	if replyTo != "" {
		address, err := emailaddress.Parse(replyTo)
		if err != nil {
			return systemEmailSender{}, fmt.Errorf("%w: SPHERICON_SYSTEM_EMAIL_REPLY_TO must be one bare address", messaging.ErrSenderConfiguration)
		}
		replyTo = address.String()
	}

	accountValues, err := systemEmailValues(cfg.SystemEmailCredentials, "SPHERICON_SYSTEM_EMAIL_CREDENTIALS")
	if err != nil {
		return systemEmailSender{}, err
	}
	settings, err := systemEmailValues(cfg.SystemEmailSettings, "SPHERICON_SYSTEM_EMAIL_SETTINGS")
	if err != nil {
		return systemEmailSender{}, err
	}
	id := string(cfg.SystemEmailProvider)
	source := cmp.Or(cfg.SystemEmailExecutor, providerexecutor.Embedded)
	discoverCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	manifests, err := executor.ListProviders(discoverCtx)
	if errors.Is(err, providerexec.ErrIncompatibleProtocol) {
		return systemEmailSender{}, fmt.Errorf("%w: System sender executor %q: %w", messaging.ErrSenderConfiguration, source, err)
	}
	if err != nil {
		return systemEmailSender{}, fmt.Errorf("system mail: cannot discover Provider %q at executor %q", id, source)
	}
	index := slices.IndexFunc(manifests, func(manifest *integrationv1.ProviderManifest) bool {
		return manifest.GetProviderId() == id
	})
	if index < 0 {
		return systemEmailSender{}, fmt.Errorf("%w: unknown System sender Provider %q at executor %q", messaging.ErrSenderConfiguration, id, source)
	}
	manifest := manifests[index]
	if manifest.GetMaturity() == integrationv1.Maturity_MATURITY_EXPERIMENTAL && !slices.Contains(policy.Experimental, id) {
		return systemEmailSender{}, fmt.Errorf("%w: the experimental System sender Provider %q requires opt-in", messaging.ErrSenderConfiguration, id)
	}
	send, ok := executor.(providerexec.EmailExecutor)
	if !ok {
		return systemEmailSender{}, fmt.Errorf("%w: System sender executor %q cannot send email", messaging.ErrSenderConfiguration, source)
	}
	checker, _ := executor.(providerexec.ConnectionChecker)
	name := cmp.Or(cfg.SystemEmailFromName, "sphericon")
	if err := providercatalog.ValidateSystemEmail(manifest, accountValues, settings, from.String(), name); err != nil {
		if cfg.SystemEmailURL != "" {
			err = fmt.Errorf("from SPHERICON_SYSTEM_EMAIL_URL: %w", err)
		}
		return systemEmailSender{}, fmt.Errorf("%w: System sender Provider %q: %w", messaging.ErrSenderConfiguration, id, err)
	}
	account := providerexecutor.NewOperatorAccount(send, checker, now)
	// A sender with no Checker says that its Provider offers no check of the account.
	if checker != nil {
		checker = account
	}
	return systemEmailSender{
		Address: from, Name: name, Settings: settings, Executor: account, Checker: checker,
		Authorization: messaging.AccountAuthorization{
			Provider: cfg.SystemEmailProvider, SettingsVersion: manifest.GetSettingsVersion(), Credentials: accountValues,
		},
		replyTo: replyTo,
	}, nil
}

func systemEmailValues(raw, variable string) (map[string]string, error) {
	values := make(map[string]string)
	if raw == "" {
		return values, nil
	}
	invalid := fmt.Errorf("%w: %s must be a JSON object of string values", messaging.ErrSenderConfiguration, variable)
	var fields map[string]*string
	if err := json.Unmarshal([]byte(raw), &fields); err != nil || fields == nil {
		return nil, invalid
	}
	for name, value := range fields {
		if value == nil {
			return nil, invalid
		}
		values[name] = *value
	}
	return values, nil
}

type systemEmailSender struct {
	messaging.ExecutorEmailSender

	replyTo string
}

func (s systemEmailSender) Send(ctx context.Context, msg messaging.EmailMessage) (messaging.Receipt, error) {
	msg.From = s.Address
	msg.FromName = s.Name
	msg.Unsigned = true
	msg.ReplyTo = cmp.Or(msg.ReplyTo, s.replyTo)
	return s.ExecutorEmailSender.Send(ctx, msg)
}
