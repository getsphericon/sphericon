package integrations

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"log/slog"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/integrationkeyrotation"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/hookownership"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// A WhatsApp number is served by its own callback address, and by the app's where it has none of its
// own (ADR 0308, ADR 0309). Setting the number's own takes its messages from whatever answers them,
// so the app reads both addresses before the first write and writes only where neither is another
// system's. Both are set after the sender is saved: Meta checks an address before it takes it, and
// ours answers once the sender is stored. Nothing here refuses the save: a number the app could not
// register is `manual`, with the hook URL and the verify token to paste.

// whatsAppSender is a WhatsApp sender about to be saved: the Integration's id, 0 for a new one, the
// sender as marshalGeneric made it, and the verify token it holds, empty for a new one.
type whatsAppSender struct {
	id          int64
	plaintext   []byte
	verifyToken string
}

// prepareWhatsAppSender claims the number of a WhatsApp sender before the save and answers what to
// store: `manual`, with the verify token, until setWhatsAppCallbacks registers the number.
func (m *Module) prepareWhatsAppSender(ctx context.Context, s *ent.Scoped, sender whatsAppSender) ([]byte, error) {
	var stored messaging.GenericSenderConfig
	if err := json.Unmarshal(sender.plaintext, &stored); err != nil {
		return nil, err
	}
	// The save claims the number again, under its own transaction.
	err := m.bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped, _ events.Publisher) error {
		return m.claimNumber(ctx, ts, sender.id, stored)
	})
	if err != nil {
		return nil, err
	}
	stored.VerifyToken = sender.verifyToken
	if stored.VerifyToken == "" {
		stored.VerifyToken = rand.Text() + rand.Text()
	}
	stored.CallbackSetup = messaging.CallbacksManual
	return json.Marshal(stored)
}

// setWhatsAppCallbacks points the Provider at the saved sender row, a WhatsApp one, and answers the
// sender as it is then. A failure is logged and leaves the address it concerns `manual`.
func (m *Module) setWhatsAppCallbacks(ctx context.Context, s *ent.Scoped, row *ent.Integration) *ent.Integration {
	switch row.Channel {
	case channels.WhatsApp:
	case channels.Email, channels.SMS, channels.Telegram:
		return row
	}
	if row.ConnectionID == nil {
		return row
	}
	// The sender is saved: a caller that goes away does not leave it half set up.
	ctx = context.WithoutCancel(ctx)
	if err := m.registerWhatsAppCallbacks(ctx, s, row); err != nil {
		slog.ErrorContext(ctx, "set the WhatsApp sender's callbacks failed", "integration_id", row.ID, "err", err)
	}
	saved, err := m.Get(ctx, s, row.ID)
	if err != nil {
		slog.WarnContext(ctx, "read the saved WhatsApp sender failed", "integration_id", row.ID, "err", err)
		return row
	}
	return saved
}

func (m *Module) registerWhatsAppCallbacks(ctx context.Context, s *ent.Scoped, row *ent.Integration) error {
	account, err := m.connections.Authorize(ctx, s, *row.ConnectionID, false)
	if err != nil || !account.Setup.HookSetup {
		return err
	}
	cfg, err := storedGeneric(m.cipher, row)
	if err != nil {
		return err
	}
	// Both addresses are read before the first write.
	req := m.numberHookRequest(account, cfg, row.IngestKey)
	number := m.inspectHook(ctx, req)
	app, err := m.appCallback(ctx, s, account)
	if err != nil {
		return err
	}
	m.setAccountCallbackOf(ctx, s, row)
	if !app.allows(number) {
		return nil
	}
	if state, _ := m.registerAddress(ctx, req); state != messaging.CallbacksRegistered {
		return nil
	}
	return m.bus.WithinWorkspaceLockTx(ctx, s, func(wl *ent.WorkspaceLocked, _ events.Publisher) error {
		current, err := m.editable(ctx, wl.Scope(), row.ID)
		if err != nil {
			return err
		}
		// A write that landed meanwhile sets up what it saved itself.
		if !sameSender(row, current) {
			return nil
		}
		return m.storeSMSHookState(ctx, wl.Scope(), current, hookownership.HookOwned)
	})
}

// numberHookRequest is the registration of the number's own address at the hook of key.
func (m *Module) numberHookRequest(account connections.SMSAccount, stored messaging.GenericSenderConfig, key string) *v1.ConfigureHookRequest {
	return &v1.ConfigureHookRequest{
		ProviderId: string(account.Provider), SettingsVersion: account.Version, Credentials: account.SendCredentials(),
		Settings: stored.Values, Capability: providercatalog.ContractSenderCapability(channels.WhatsApp),
		Action: v1.HookAction_HOOK_ACTION_REGISTER, Url: m.hookURL(key), Secret: stored.VerifyToken,
	}
}

// registerAddress asks the Provider to point a number's address, or the account's, at the URL of
// req, and answers the state of it and whether the address is now the app's. A refusal, with a code and no issue among
// them, is manual, and so is an answer that never came, unless a read finds the address set.
func (m *Module) registerAddress(ctx context.Context, req *v1.ConfigureHookRequest) (messaging.CallbackSetup, bool) {
	ctx, cancel := context.WithTimeout(ctx, callbackTimeout)
	defer cancel()
	reply, err := m.hooks.ConfigureHook(ctx, req)
	if err != nil || reply == nil || providerexecutor.Busy(reply.GetIssue()) {
		if m.inspectHook(ctx, req) == hookownership.HookOwned {
			return messaging.CallbacksRegistered, true
		}
		return messaging.CallbacksManual, false
	}
	if reply.GetIssue() == v1.CheckIssue_CHECK_ISSUE_UNSPECIFIED && reply.GetRegistered() {
		return messaging.CallbacksRegistered, true
	}
	return messaging.CallbacksManual, false
}

// appCallback is what holds the app's callback address, which serves a number with none of its own.
type appCallback struct{ ownership hookownership.HookOwnership }

// allows reports whether the number's own address may be set, or is set already, given what holds it:
// a number with the app's address is served by it whatever the app's says, and a free one only where
// the app's address is nobody else's.
func (a appCallback) allows(number hookownership.HookOwnership) bool {
	switch number {
	case hookownership.HookOwned:
		return true
	case hookownership.HookFree:
		return a.ownership == hookownership.HookFree || a.ownership == hookownership.HookOwned
	case hookownership.HookHeld, hookownership.HookUnknown, hookownership.HookManual, hookownership.HookUnavailable:
	}
	return false
}

// appCallback reads the app's callback address: free, the Connection's own, another system's, or
// unknown when the Provider would not say.
func (m *Module) appCallback(ctx context.Context, s *ent.Scoped, account connections.SMSAccount) (appCallback, error) {
	ctx, cancel := context.WithTimeout(ctx, callbackTimeout)
	defer cancel()
	own, err := m.connections.DirectAddress(ctx, s, account.ID, m.ingestURL)
	if err != nil {
		return appCallback{}, err
	}
	reply, err := m.hooks.InspectHook(ctx, &v1.InspectHookRequest{
		ProviderId: string(account.Provider), SettingsVersion: account.Version, Credentials: account.SendCredentials(),
		Capability: providercatalog.ContractSenderCapability(channels.WhatsApp),
	})
	if err != nil || reply == nil || reply.GetIssue() != v1.CheckIssue_CHECK_ISSUE_UNSPECIFIED {
		return appCallback{ownership: hookownership.HookUnknown}, nil
	}
	return appCallback{ownership: hookownership.Inspect(reply.GetUrl(), own, reply.GetHeldElsewhere())}, nil
}

// senderOwnership is who holds the callbacks of the sender row, whose registration req is. A WhatsApp
// number with no address of its own is held by another system's app address.
func (m *Module) senderOwnership(ctx context.Context, s *ent.Scoped, row *ent.Integration, req *v1.ConfigureHookRequest) (hookownership.HookOwnership, error) {
	status := m.inspectHook(ctx, req)
	switch row.Channel {
	case channels.WhatsApp:
	case channels.Email, channels.SMS, channels.Telegram:
		return status, nil
	}
	if status != hookownership.HookFree {
		return status, nil
	}
	account, err := m.connections.Authorize(ctx, s, *row.ConnectionID, false)
	if err != nil {
		return "", err
	}
	app, err := m.appCallback(ctx, s, account)
	if err != nil {
		return "", err
	}
	if app.allows(status) {
		return status, nil
	}
	return app.ownership, nil
}

// numberRegistration is what takes back the callback set for the number stored on the account.
func (m *Module) numberRegistration(account connections.SMSAccount, stored messaging.GenericSenderConfig, key, previousKey string) *hookRegistration {
	sender := hooked{
		provider: account.Provider, channel: channels.WhatsApp,
		capability: providercatalog.ContractSenderCapability(channels.WhatsApp),
		use:        providercatalog.SenderUse{DisplayName: account.Setup.DisplayName},
	}
	return &hookRegistration{
		call: hookCall{
			module: m, sender: sender, version: account.Version, credentials: account.SendCredentials(), values: stored.Values,
			key: key, previousKey: previousKey, secret: stored.VerifyToken,
		},
		connectionID: account.ID, number: stored.Address,
	}
}

// moveNumberCallback moves a registered WhatsApp number to the hook of the key the rotation gave
// the sender row, after the rotation is saved: Meta checks the address before it takes it, and only a
// saved key answers. A refusal takes the rotation back, so the old key stays, and points the number
// at it again, since an answer that never came may hide a move that happened. A number the app did
// not register is not touched.
func (m *Module) moveNumberCallback(ctx context.Context, s *ent.Scoped, row *ent.Integration, rotationID int64, previousKey string) error {
	if row.ConnectionID == nil {
		return nil
	}
	cfg, err := storedGeneric(m.cipher, row)
	if err != nil || cfg.CallbackSetup != messaging.CallbacksRegistered {
		return err
	}
	ctx = context.WithoutCancel(ctx)
	var hook *hookRegistration
	account, err := m.connections.Authorize(ctx, s, *row.ConnectionID, false)
	if err == nil {
		req := m.numberHookRequest(account, cfg, row.IngestKey)
		req.PreviousUrl = m.hookURL(previousKey)
		if state, _ := m.registerAddress(ctx, req); state == messaging.CallbacksRegistered {
			return nil
		}
		hook = m.numberRegistration(account, cfg, row.IngestKey, previousKey)
		refused := hooked{use: providercatalog.SenderUse{DisplayName: account.Setup.DisplayName}}
		err = refused.refusal(v1.CheckIssue_CHECK_ISSUE_SETUP_REQUIRED, 0)
	}
	if revertErr := m.revertRotation(ctx, s, row, rotationID, previousKey); revertErr != nil {
		return errors.Join(err, revertErr)
	}
	m.undoHook(ctx, s, row.ID, hook)
	return err
}

// revertRotation gives the sender row its previous key back and drops the record of the rotation,
// unless another write changed the key meanwhile.
func (m *Module) revertRotation(ctx context.Context, s *ent.Scoped, row *ent.Integration, rotationID int64, previousKey string) error {
	return m.bus.WithinWorkspaceLockTx(ctx, s, func(wl *ent.WorkspaceLocked, _ events.Publisher) error {
		ts := wl.Scope()
		current, err := m.editable(ctx, ts, row.ID)
		if err != nil || current.IngestKey != row.IngestKey {
			return err
		}
		if _, err := ts.IntegrationKeyRotation().Delete().Where(integrationkeyrotation.ID(rotationID)).Exec(ctx); err != nil {
			return err
		}
		return ts.Integration().UpdateOneID(row.ID).SetIngestKey(previousKey).Exec(ctx)
	})
}
