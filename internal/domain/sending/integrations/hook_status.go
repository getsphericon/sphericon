package integrations

import (
	"context"
	"errors"
	"log/slog"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/domain/sending/providerhook"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/hookownership"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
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
	hook, status, err := m.storedHook(ctx, s, row)
	if hook != nil && err == nil {
		status, err = m.senderOwnership(ctx, s, row, *hook)
	}
	return HookStatus{Ownership: status}, err
}

// ConfigureHook repairs or releases a callback endpoint after a fresh ownership check, and records
// what a phone number's Provider holds now. The Provider is asked without the Workspace lock; the
// answer is saved under it, and a sender or an account that changed meanwhile is ErrRevisionChanged.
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
	// failure matters only when there is a request to make, which storedHook decides.
	basis, basisErr := m.accountBasis(ctx, s, row.ConnectionID)
	hook, status, err := m.storedHook(ctx, s, row)
	if hook == nil || err != nil {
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
	if status, err = m.senderOwnership(ctx, s, row, *hook); err != nil {
		return HookStatus{}, err
	}
	changes := hookownership.MayChange(action, status, row.Enabled)
	var registered *hookRegistration
	if changes {
		if status, registered, err = m.changeHook(ctx, row, *hook, action); err != nil {
			return HookStatus{Ownership: status}, err
		}
	}
	setup, known := callbackSetupAt(row.Channel, status)
	if !changes && !known {
		return HookStatus{Ownership: status}, nil
	}
	err = m.bus.WithinWorkspaceLockTx(ctx, s, func(wl *ent.WorkspaceLocked, _ events.Publisher) error {
		ts := wl.Scope()
		current, err := m.editable(ctx, ts, id)
		if err != nil {
			return err
		}
		if err := m.requireStillAsked(ctx, ts, askedEdit{read: row, basis: basis}, current); err != nil {
			return err
		}
		if !known {
			return nil
		}
		return m.storeCallbackSetup(ctx, ts, current, setup)
	})
	if err != nil {
		m.undoHook(ctx, s, id, registered)
	}
	return HookStatus{Ownership: status}, err
}

// changeHook asks the Provider for the change and answers who holds the address after it, with what
// takes a registration back.
func (m *Module) changeHook(ctx context.Context, row *ent.Integration, hook providerhook.Hook, action hookownership.HookChange) (hookownership.HookOwnership, *hookRegistration, error) {
	cfg, err := storedGeneric(m.cipher, row)
	if err != nil {
		return hookownership.HookUnknown, nil, err
	}
	if action == hookownership.HookRelease {
		status, err := m.hooks.Release(ctx, hook)
		logUnchanged(ctx, row, err)
		return status, nil, nil
	}
	if hook.Secret, err = m.hookSecretFor(ctx, row, cfg); err != nil {
		return hookownership.HookUnknown, nil, err
	}
	status, err := m.hooks.Set(ctx, hook)
	logUnchanged(ctx, row, err)
	if status != hookownership.HookOwned {
		return status, nil, nil
	}
	registered := &hookRegistration{hook: hook, connectionID: lo.FromPtr(row.ConnectionID)}
	if row.Channel.KeepsCallbackSetup() {
		registered.number = cfg.Address
	}
	return status, registered, nil
}

// logUnchanged keeps the reason of a change the Provider did not make: the Member is told only who
// holds the address.
func logUnchanged(ctx context.Context, row *ent.Integration, err error) {
	if err != nil {
		slog.WarnContext(ctx, "the Provider did not change the sender's hook", "integration_id", row.ID, "err", err)
	}
}

// callbackSetupAt is the Callback setup a sender of the Channel has when status holds its address, and
// whether status says it at all.
func callbackSetupAt(channel channels.Channel, status hookownership.HookOwnership) (messaging.CallbackSetup, bool) {
	if !channel.KeepsCallbackSetup() {
		return "", false
	}
	switch status {
	case hookownership.HookOwned:
		return messaging.CallbacksRegistered, true
	case hookownership.HookFree, hookownership.HookHeld:
		return messaging.CallbacksManual, true
	case hookownership.HookUnknown, hookownership.HookManual, hookownership.HookUnavailable:
	}
	return "", false
}

// storedHook is the address of the sender row as it is stored, nil for one whose address the app does
// not set, with who holds it as far as that is known without asking the Provider.
func (m *Module) storedHook(ctx context.Context, s *ent.Scoped, row *ent.Integration) (*providerhook.Hook, hookownership.HookOwnership, error) {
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
	authorize := m.connections.Authorize
	if row.Channel.SetsUpSMSAccount() {
		authorize = m.connections.AuthorizeSMS
	}
	account, err := authorize(ctx, s, *row.ConnectionID, false)
	if err != nil {
		return nil, hookownership.HookUnknown, err
	}
	hook := m.hookOf(account, row.Channel, cfg.Values, row.IngestKey)
	return &hook, hookownership.HookUnknown, nil
}

func (m *Module) hookSecretFor(ctx context.Context, row *ent.Integration, cfg messaging.GenericSenderConfig) (string, error) {
	if cfg.VerifyToken != "" {
		return cfg.VerifyToken, nil
	}
	takes, err := m.takes(ctx, cfg.ProviderID)
	if err != nil {
		return "", err
	}
	field, err := secretFieldOf(takes)
	if err != nil {
		return "", err
	}
	return m.hookSecret(row, field)
}

// storeCallbackSetup records the Callback setup of a phone number, when it is not the stored one.
func (m *Module) storeCallbackSetup(ctx context.Context, s *ent.Scoped, row *ent.Integration, setup messaging.CallbackSetup) error {
	cfg, err := storedGeneric(m.cipher, row)
	if err != nil || cfg.CallbackSetup == setup {
		return err
	}
	cfg.CallbackSetup = setup
	sealed, err := secrets.SealJSON(m.cipher, cfg)
	if err != nil {
		return err
	}
	return s.Integration().UpdateOneID(row.ID).SetConfigEncrypted(sealed).Exec(ctx)
}
