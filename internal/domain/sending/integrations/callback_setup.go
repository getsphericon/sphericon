package integrations

import (
	"context"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/providerhook"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/hookownership"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// setSMSCallbacks points an SMS sender's callbacks at the hook before the save and answers its
// Callback setup (ADR 0308). What says the sender cannot send, credentials the Provider does not
// accept or a sender the account does not have, refuses the write; any other address the app could not
// set is the user's to paste.
func (m *Module) setSMSCallbacks(ctx context.Context, account connections.OpenedAccount, hook providerhook.Hook) (messaging.CallbackSetup, error) {
	holds, err := m.hooks.Set(ctx, hook)
	switch holds {
	case hookownership.HookOwned:
		return messaging.CallbacksRegistered, nil
	case hookownership.HookUnavailable:
		return messaging.CallbacksNone, nil
	case hookownership.HookFree, hookownership.HookHeld, hookownership.HookUnknown, hookownership.HookManual:
	}
	switch refusedIssue(err).GetKind() { //nolint:exhaustive // every other issue leaves the address to paste
	case v1.IssueKind_ISSUE_KIND_INVALID_CREDENTIALS, v1.IssueKind_ISSUE_KIND_PERMISSION_DENIED, v1.IssueKind_ISSUE_KIND_SETUP_REQUIRED:
		return "", smsHookRefusal(account, hook.Values, err)
	}
	return messaging.CallbacksManual, nil
}

// smsHookRefusal is hookRefusal for an SMS sender, whose Provider also says that the account has no
// such sender, at the field that names it.
func smsHookRefusal(account connections.OpenedAccount, values map[string]string, err error) error {
	if refusedIssue(err).GetKind() == v1.IssueKind_ISSUE_KIND_SETUP_REQUIRED {
		identity := account.Setup.SMS.AddressField(values)
		return refuse(validation.Nested(fieldname.Config, validation.Nested(fieldname.Values, identity)),
			i18n.ErrorsIntegrationSmsSenderNotFound, map[string]any{providerKey: account.Setup.DisplayName, "From": values[identity]})
	}
	return hookRefusal(account.Setup.DisplayName, err)
}

// repointSMSCallback moves a registered sender to the hook of the new key before the key changes;
// a refusal keeps the old key. A sender the app did not register is not touched: its hook URL is
// shown to paste again.
func (m *Module) repointSMSCallback(ctx context.Context, s *scoped.Scoped, row *ent.Integration, key string) (*string, *hookRegistration, error) {
	if row.ConnectionID == nil {
		return nil, nil, nil
	}
	cfg, err := storedGeneric(m.cipher, row)
	if err != nil || cfg.CallbackSetup != messaging.CallbacksRegistered {
		return nil, nil, err
	}
	account, err := m.connections.Authorize(ctx, s, *row.ConnectionID)
	if err != nil {
		return nil, nil, err
	}
	if err := account.Setup.RequireSMS(); err != nil {
		return nil, nil, err
	}
	sealed, err := secrets.SealJSON(m.cipher, cfg)
	if err != nil {
		return nil, nil, err
	}
	hook := m.hookOf(account, channels.SMS, cfg.Values, key)
	hook.PreviousURL = m.hookURL(row.IngestKey)
	if holds, err := m.hooks.Set(ctx, hook); holds != hookownership.HookOwned {
		return nil, nil, smsHookRefusal(account, cfg.Values, err)
	}
	return &sealed, &hookRegistration{hook: hook, connectionID: account.ID, number: cfg.Address}, nil
}

// repointGeneric moves the callbacks of a generic sender to the hook of the new key before the key
// changes, when it is an SMS sender, whose Provider takes an address without asking it. A WhatsApp
// number moves once the key is saved (moveNumberCallback), and any other generic sender is not
// pointed by the app.
func (m *Module) repointGeneric(ctx context.Context, s *scoped.Scoped, row *ent.Integration, key string) (*string, *hookRegistration, error) {
	switch row.Channel {
	case channels.SMS:
		return m.repointSMSCallback(ctx, s, row, key)
	case channels.Email, channels.Telegram, channels.WhatsApp:
	}
	return nil, nil, nil
}
