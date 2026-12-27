package integrations

import (
	"context"
	"crypto/rand"
	"encoding/json"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/hookownership"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// A WhatsApp number is served by its own callback address, and by the app's where it has none of its
// own (ADR 0308, ADR 0309). Setting the number's own takes its messages from whatever answers them,
// so the app reads both addresses before the first write and writes only where neither is another
// system's. It never refuses the save: a number it could not register is `manual`, with the hook URL
// and the verify token to paste.

// whatsAppSender is a WhatsApp sender about to be saved: the Integration's id, 0 for a new one, the
// sender as marshalGeneric made it, the key of its hook, and the verify token it holds, empty for a
// new one.
type whatsAppSender struct {
	id          int64
	plaintext   []byte
	key         string
	verifyToken string
}

// prepareWhatsAppSender claims the number of a WhatsApp sender and points its own callback address at
// its hook, before the save. The result is what to store, with what takes the registration back.
func (m *Module) prepareWhatsAppSender(ctx context.Context, s *ent.Scoped, account connections.SMSAccount, sender whatsAppSender) ([]byte, *hookRegistration, error) {
	var stored messaging.GenericSenderConfig
	if err := json.Unmarshal(sender.plaintext, &stored); err != nil {
		return nil, nil, err
	}
	// A number another sender holds is refused before the Provider is asked; the save claims it.
	err := m.bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped, _ events.Publisher) error {
		return m.claimNumber(ctx, ts, sender.id, stored)
	})
	if err != nil {
		return nil, nil, err
	}
	stored.VerifyToken = sender.verifyToken
	if stored.VerifyToken == "" {
		stored.VerifyToken = rand.Text() + rand.Text()
	}
	stored.CallbackSetup = messaging.CallbacksManual
	var hook *hookRegistration
	if account.Setup.HookSetup {
		req := m.numberHookRequest(account, stored, sender.key)
		app, err := m.appCallback(ctx, s, account)
		if err != nil {
			return nil, nil, err
		}
		if app.allows(m.inspectHook(ctx, req)) {
			var wrote bool
			stored.CallbackSetup, wrote = m.registerAddress(ctx, req)
			if wrote {
				hook = m.numberRegistration(account, stored, sender.key, "")
			}
		}
	}
	plaintext, err := json.Marshal(stored)
	return plaintext, hook, err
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

// repointNumberCallback moves a registered WhatsApp number to the hook of the new key before the key
// changes; a refusal keeps the old key. A number the app did not register is not touched.
func (m *Module) repointNumberCallback(ctx context.Context, s *ent.Scoped, row *ent.Integration, key string) (*string, *hookRegistration, error) {
	if row.ConnectionID == nil {
		return nil, nil, nil
	}
	cfg, err := storedGeneric(m.cipher, row)
	if err != nil || cfg.CallbackSetup != messaging.CallbacksRegistered {
		return nil, nil, err
	}
	account, err := m.connections.Authorize(ctx, s, *row.ConnectionID, false)
	if err != nil {
		return nil, nil, err
	}
	sealed, err := secrets.SealJSON(m.cipher, cfg)
	if err != nil {
		return nil, nil, err
	}
	req := m.numberHookRequest(account, cfg, key)
	req.PreviousUrl = m.hookURL(row.IngestKey)
	if state, _ := m.registerAddress(ctx, req); state != messaging.CallbacksRegistered {
		refused := hooked{use: providercatalog.SenderUse{DisplayName: account.Setup.DisplayName}}
		return nil, nil, refused.refusal(v1.CheckIssue_CHECK_ISSUE_SETUP_REQUIRED, 0)
	}
	return &sealed, m.numberRegistration(account, cfg, key, row.IngestKey), nil
}
