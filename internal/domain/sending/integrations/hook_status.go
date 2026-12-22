package integrations

import (
	"context"
	"errors"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/hookownership"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

type HookOwnership = hookownership.HookOwnership

const (
	HookFree        = hookownership.HookFree
	HookOwned       = hookownership.HookOwned
	HookHeld        = hookownership.HookHeld
	HookUnknown     = hookownership.HookUnknown
	HookManual      = hookownership.HookManual
	HookUnavailable = hookownership.HookUnavailable
)

type HookChange = hookownership.HookChange

const (
	HookRegister = hookownership.HookRegister
	HookRelease  = hookownership.HookRelease
)

type HookStatus struct {
	Ownership HookOwnership
}

// InspectHook reads ownership without changing the Integration or exposing a foreign URL.
func (m *Module) InspectHook(ctx context.Context, s *ent.Scoped, id int64) (HookStatus, error) {
	row, err := m.editable(ctx, s, id)
	if err != nil {
		return HookStatus{}, err
	}
	req, status, err := m.hookRequest(ctx, s, row)
	if req != nil && err == nil {
		status = m.inspectHook(ctx, req)
	}
	return HookStatus{Ownership: status}, err
}

// ConfigureHook repairs or releases a callback endpoint after a fresh ownership check.
func (m *Module) ConfigureHook(ctx context.Context, s *ent.Scoped, id int64, action HookChange) (HookStatus, error) {
	switch action {
	case HookRegister, HookRelease:
	default:
		return HookStatus{}, validation.RefuseField(fieldname.Action, "integrations: unsupported callback change", i18n.ErrorsProviderSettingsInvalid)
	}
	var status HookOwnership
	err := m.bus.WithinWorkspaceLockTx(ctx, s, func(wl *ent.WorkspaceLocked, _ events.Publisher) error {
		ts := wl.Scope()
		row, err := m.editable(ctx, ts, id)
		if err != nil {
			return err
		}
		req, initial, err := m.hookRequest(ctx, ts, row)
		status = initial
		if req == nil || err != nil {
			return err
		}
		status = m.inspectHook(ctx, req)
		if !hookownership.MayChange(action, status, row.Enabled) {
			return nil
		}
		switch action {
		case HookRegister:
			req.Action = v1.HookAction_HOOK_ACTION_REGISTER
			secret, err := m.hookSecretFor(ctx, row, providers.ID(req.GetProviderId()))
			if err != nil {
				return err
			}
			req.Secret = secret
		case HookRelease:
			req.Action = v1.HookAction_HOOK_ACTION_RELEASE
		}
		status = m.changeHook(ctx, req)
		if row.Channel.SetsUpSMSAccount() && (status == HookOwned || status == HookFree) {
			return m.storeSMSHookState(ctx, ts, row, status)
		}
		return nil
	})
	return HookStatus{Ownership: status}, err
}

func (m *Module) hookRequest(ctx context.Context, s *ent.Scoped, row *ent.Integration) (*v1.ConfigureHookRequest, HookOwnership, error) {
	if row.ConnectionID == nil {
		return nil, HookManual, nil
	}
	cfg, err := secrets.OpenJSON[messaging.GenericSenderConfig](m.cipher, row.ConfigEncrypted)
	if err != nil {
		return nil, HookUnknown, err
	}
	use, err := m.providerCatalog.SenderUse(ctx, cfg.ProviderID, row.Channel)
	if errors.Is(err, providercatalog.ErrSetupUnsupported) {
		return nil, HookManual, nil
	}
	if refusal, ok := errors.AsType[*validation.RefusalError](err); ok && refusal.Kind() == validation.KindUnavailable {
		return nil, HookUnknown, nil
	}
	if err != nil {
		return nil, HookUnknown, err
	}
	if !use.Setup.HookSetup || (row.Channel.SetsUpSMSAccount() && !cfg.Claimed) {
		return nil, HookManual, nil
	}
	req := &v1.ConfigureHookRequest{
		ProviderId: string(cfg.ProviderID), Settings: cfg.Values,
		Capability: capabilityOf(row.Channel), Url: m.hookURL(row.IngestKey),
	}
	if row.Channel.SetsUpSMSAccount() {
		account, err := m.connections.AuthorizeSMS(ctx, s, *row.ConnectionID, false)
		req.Credentials, req.SettingsVersion = account.SendCredentials(), account.Version
		return req, HookUnknown, err
	}
	account, err := m.connections.Authorize(ctx, s, *row.ConnectionID, false)
	req.Credentials, req.SettingsVersion = account.SendCredentials(), account.Version
	return req, HookUnknown, err
}

func (m *Module) hookSecretFor(ctx context.Context, row *ent.Integration, provider providers.ID) (string, error) {
	takes, err := m.takes(ctx, provider)
	if err != nil {
		return "", err
	}
	field, err := secretFieldOf(takes)
	if err != nil {
		return "", err
	}
	return m.hookSecret(row, field)
}

func (m *Module) inspectHook(ctx context.Context, req *v1.ConfigureHookRequest) HookOwnership {
	reply, err := m.hooks.InspectHook(ctx, &v1.InspectHookRequest{
		ProviderId: req.GetProviderId(), SettingsVersion: req.GetSettingsVersion(),
		Credentials: req.GetCredentials(), Settings: req.GetSettings(), Capability: req.GetCapability(),
	})
	switch {
	case err != nil || reply == nil:
		return HookUnknown
	case reply.GetIssue() == v1.CheckIssue_CHECK_ISSUE_UNSUPPORTED:
		return HookUnavailable
	case reply.GetIssue() != v1.CheckIssue_CHECK_ISSUE_UNSPECIFIED:
		return HookUnknown
	default:
		return hookownership.Inspect(reply.GetUrl(), req.GetUrl(), reply.GetHeldElsewhere())
	}
}

func (m *Module) changeHook(ctx context.Context, req *v1.ConfigureHookRequest) HookOwnership {
	reply, err := m.hooks.ConfigureHook(ctx, req)
	switch {
	case err != nil || reply == nil || providerexecutor.Busy(reply.GetIssue()):
		return m.inspectHook(ctx, req)
	case reply.GetIssue() == v1.CheckIssue_CHECK_ISSUE_UNSUPPORTED:
		return HookUnavailable
	case reply.GetIssue() != v1.CheckIssue_CHECK_ISSUE_UNSPECIFIED:
		return HookUnknown
	case reply.GetHeldElsewhere():
		return HookHeld
	case reply.GetRegistered():
		return HookOwned
	case req.GetAction() == v1.HookAction_HOOK_ACTION_RELEASE:
		return HookFree
	default:
		return HookManual
	}
}

func (m *Module) storeSMSHookState(ctx context.Context, s *ent.Scoped, row *ent.Integration, status HookOwnership) error {
	cfg, err := secrets.OpenJSON[messaging.GenericSenderConfig](m.cipher, row.ConfigEncrypted)
	if err != nil {
		return err
	}
	cfg.CallbackSetup = messaging.CallbacksManual
	if status == HookOwned {
		cfg.CallbackSetup = messaging.CallbacksRegistered
	}
	sealed, err := secrets.SealJSON(m.cipher, cfg)
	if err != nil {
		return err
	}
	return s.Integration().UpdateOneID(row.ID).SetConfigEncrypted(sealed).Exec(ctx)
}
