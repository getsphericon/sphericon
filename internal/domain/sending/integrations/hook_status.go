package integrations

import (
	"context"
	"errors"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/samber/lo"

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

type HookStatus struct {
	Ownership hookownership.HookOwnership
}

// InspectHook reads ownership without changing the Integration or exposing a foreign URL.
func (m *Module) InspectHook(ctx context.Context, s *ent.Scoped, id int64) (HookStatus, error) {
	row, err := m.editable(ctx, s, id)
	if err != nil {
		return HookStatus{}, err
	}
	req, status, err := m.hookRequest(ctx, s, row)
	if req != nil && err == nil {
		status, err = m.senderOwnership(ctx, s, row, req)
	}
	return HookStatus{Ownership: status}, err
}

// ConfigureHook repairs or releases a callback endpoint after a fresh ownership check. The Provider
// is asked without the Workspace lock; the answer is saved under it, and a sender or an account that
// changed meanwhile is ErrRevisionChanged.
func (m *Module) ConfigureHook(ctx context.Context, s *ent.Scoped, id int64, action hookownership.HookChange) (HookStatus, error) {
	switch action {
	case hookownership.HookRegister, hookownership.HookRelease:
	default:
		return HookStatus{}, validation.RefuseField(fieldname.Action, "integrations: unsupported callback change", i18n.ErrorsProviderSettingsInvalid)
	}
	row, err := m.editable(ctx, s, id)
	if err != nil {
		return HookStatus{}, err
	}
	// Read before the request, so that an authorization replaced between the two is not missed; its
	// failure matters only when there is a request to make, which hookRequest decides.
	basis, basisErr := m.accountBasis(ctx, s, row.ConnectionID)
	req, status, err := m.hookRequest(ctx, s, row)
	if req == nil || err != nil {
		return HookStatus{Ownership: status}, err
	}
	if basisErr != nil {
		return HookStatus{Ownership: status}, basisErr
	}
	// The account's address is repaired with the sender's: the sender's is set only once the account's is
	// free or ours.
	if action == hookownership.HookRegister && row.Enabled {
		m.setAccountCallbackOf(ctx, s, row)
	}
	if status, err = m.senderOwnership(ctx, s, row, req); err != nil {
		return HookStatus{}, err
	}
	if !hookownership.MayChange(action, status, row.Enabled) {
		return HookStatus{Ownership: status}, nil
	}
	switch action {
	case hookownership.HookRegister:
		req.Action = v1.HookAction_HOOK_ACTION_REGISTER
		secret, err := m.hookSecretFor(ctx, row, providers.ID(req.GetProviderId()))
		if err != nil {
			return HookStatus{Ownership: status}, err
		}
		req.Secret = secret
	case hookownership.HookRelease:
		req.Action = v1.HookAction_HOOK_ACTION_RELEASE
	}
	status = m.changeHook(ctx, req)
	err = m.bus.WithinWorkspaceLockTx(ctx, s, func(wl *ent.WorkspaceLocked, _ events.Publisher) error {
		ts := wl.Scope()
		current, err := m.editable(ctx, ts, id)
		if err != nil {
			return err
		}
		if err := m.requireStillAsked(ctx, ts, askedEdit{read: row, basis: basis}, current); err != nil {
			return err
		}
		if current.Channel.KeepsCallbackSetup() && (status == hookownership.HookOwned || status == hookownership.HookFree) {
			return m.storeSMSHookState(ctx, ts, current, status)
		}
		return nil
	})
	if err != nil && action == hookownership.HookRegister && status == hookownership.HookOwned {
		registration, regErr := m.registrationOf(row, req)
		if regErr != nil {
			return HookStatus{Ownership: status}, errors.Join(err, regErr)
		}
		m.undoHook(ctx, s, id, registration)
	}
	return HookStatus{Ownership: status}, err
}

// registrationOf is what takes back the registration req made for the sender row.
func (m *Module) registrationOf(row *ent.Integration, req *v1.ConfigureHookRequest) (*hookRegistration, error) {
	cfg, err := storedGeneric(m.cipher, row)
	if err != nil {
		return nil, err
	}
	out := &hookRegistration{
		call: hookCall{
			module: m, sender: hooked{provider: cfg.ProviderID, channel: row.Channel, capability: req.GetCapability()},
			version: req.GetSettingsVersion(), credentials: req.GetCredentials(), values: req.GetSettings(),
			key: row.IngestKey, secret: req.GetSecret(),
		},
		connectionID: lo.FromPtr(row.ConnectionID),
	}
	if row.Channel.KeepsCallbackSetup() {
		out.number = cfg.Address
	}
	return out, nil
}

func (m *Module) hookRequest(ctx context.Context, s *ent.Scoped, row *ent.Integration) (*v1.ConfigureHookRequest, hookownership.HookOwnership, error) {
	if row.ConnectionID == nil {
		return nil, hookownership.HookManual, nil
	}
	cfg, err := storedGeneric(m.cipher, row)
	if err != nil {
		return nil, hookownership.HookUnknown, err
	}
	use, err := m.providerCatalog.SenderUse(ctx, cfg.ProviderID, row.Channel)
	if errors.Is(err, providercatalog.ErrSetupUnsupported) {
		return nil, hookownership.HookManual, nil
	}
	if refusal, ok := errors.AsType[*validation.RefusalError](err); ok && refusal.Kind() == validation.KindUnavailable {
		return nil, hookownership.HookUnknown, nil
	}
	if err != nil {
		return nil, hookownership.HookUnknown, err
	}
	if !use.Setup.HookSetup || (row.Channel.SetsUpSMSAccount() && !cfg.Claimed) {
		return nil, hookownership.HookManual, nil
	}
	req := &v1.ConfigureHookRequest{
		ProviderId: string(cfg.ProviderID), Settings: cfg.Values,
		Capability: providercatalog.ContractSenderCapability(row.Channel), Url: m.hookURL(row.IngestKey),
	}
	if row.Channel.SetsUpSMSAccount() {
		account, err := m.connections.AuthorizeSMS(ctx, s, *row.ConnectionID, false)
		req.Credentials, req.SettingsVersion = account.SendCredentials(), account.Version
		return req, hookownership.HookUnknown, err
	}
	account, err := m.connections.Authorize(ctx, s, *row.ConnectionID, false)
	req.Credentials, req.SettingsVersion = account.SendCredentials(), account.Version
	return req, hookownership.HookUnknown, err
}

func (m *Module) hookSecretFor(ctx context.Context, row *ent.Integration, provider providers.ID) (string, error) {
	cfg, err := storedGeneric(m.cipher, row)
	if err != nil || cfg.VerifyToken != "" {
		return cfg.VerifyToken, err
	}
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

func (m *Module) inspectHook(ctx context.Context, req *v1.ConfigureHookRequest) hookownership.HookOwnership {
	reply, err := m.hooks.InspectHook(ctx, &v1.InspectHookRequest{
		ProviderId: req.GetProviderId(), SettingsVersion: req.GetSettingsVersion(),
		Credentials: req.GetCredentials(), Settings: req.GetSettings(), Capability: req.GetCapability(),
	})
	switch {
	case err != nil || reply == nil:
		return hookownership.HookUnknown
	case reply.GetIssue().GetKind() == v1.IssueKind_ISSUE_KIND_UNSUPPORTED:
		return hookownership.HookUnavailable
	case reply.GetIssue().GetKind() != v1.IssueKind_ISSUE_KIND_UNSPECIFIED:
		return hookownership.HookUnknown
	default:
		return hookownership.Inspect(reply.GetUrl(), req.GetUrl(), reply.GetHeldElsewhere())
	}
}

func (m *Module) changeHook(ctx context.Context, req *v1.ConfigureHookRequest) hookownership.HookOwnership {
	reply, err := m.hooks.ConfigureHook(ctx, req)
	switch {
	case err != nil || reply == nil || providerexecutor.Busy(reply.GetIssue()):
		return m.inspectHook(ctx, req)
	case reply.GetIssue().GetKind() == v1.IssueKind_ISSUE_KIND_UNSUPPORTED:
		return hookownership.HookUnavailable
	case reply.GetIssue().GetKind() != v1.IssueKind_ISSUE_KIND_UNSPECIFIED:
		return hookownership.HookUnknown
	case reply.GetHeldElsewhere():
		return hookownership.HookHeld
	case reply.GetRegistered():
		return hookownership.HookOwned
	case req.GetAction() == v1.HookAction_HOOK_ACTION_RELEASE:
		return hookownership.HookFree
	default:
		return hookownership.HookManual
	}
}

func (m *Module) storeSMSHookState(ctx context.Context, s *ent.Scoped, row *ent.Integration, status hookownership.HookOwnership) error {
	cfg, err := storedGeneric(m.cipher, row)
	if err != nil {
		return err
	}
	cfg.CallbackSetup = messaging.CallbacksManual
	if status == hookownership.HookOwned {
		cfg.CallbackSetup = messaging.CallbacksRegistered
	}
	sealed, err := secrets.SealJSON(m.cipher, cfg)
	if err != nil {
		return err
	}
	return s.Integration().UpdateOneID(row.ID).SetConfigEncrypted(sealed).Exec(ctx)
}
