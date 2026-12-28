package integrations

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"log/slog"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/integrationkeyrotation"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/providerhook"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/hookownership"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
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
	hook := m.numberHook(account, cfg, row.IngestKey)
	number := m.hooks.Read(ctx, hook)
	app, err := m.appCallback(ctx, s, account)
	if err != nil {
		return err
	}
	m.setAccountCallbackOf(ctx, s, row)
	if !hookownership.AllowsNumber(number, app) {
		return nil
	}
	if holds, err := m.hooks.Set(ctx, hook); holds != hookownership.HookOwned {
		return err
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
		return m.storeCallbackSetup(ctx, wl.Scope(), current, messaging.CallbacksRegistered)
	})
}

// numberHook is the number's own address at the hook of key.
func (m *Module) numberHook(account connections.SMSAccount, stored messaging.GenericSenderConfig, key string) providerhook.Hook {
	hook := m.hookOf(account, channels.WhatsApp, stored.Values, key)
	hook.Secret = stored.VerifyToken
	return hook
}

// appCallback reads the app's callback address: free, the Connection's own, another system's, or
// unknown when the Provider would not say.
func (m *Module) appCallback(ctx context.Context, s *ent.Scoped, account connections.SMSAccount) (hookownership.HookOwnership, error) {
	own, err := m.connections.DirectAddress(ctx, s, account.ID, m.ingestURL)
	if err != nil {
		return "", err
	}
	return m.hooks.Read(ctx, accountHook(account, own)), nil
}

// senderOwnership is who holds the callbacks of the sender row, whose address hook is. A WhatsApp
// number with no address of its own is held by another system's app address.
func (m *Module) senderOwnership(ctx context.Context, s *ent.Scoped, row *ent.Integration, hook providerhook.Hook) (hookownership.HookOwnership, error) {
	status := m.hooks.Read(ctx, hook)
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
	if hookownership.AllowsNumber(status, app) {
		return status, nil
	}
	return app, nil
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
	var moved *hookRegistration
	account, err := m.connections.Authorize(ctx, s, *row.ConnectionID, false)
	if err == nil {
		hook := m.numberHook(account, cfg, row.IngestKey)
		hook.PreviousURL = m.hookURL(previousKey)
		var holds hookownership.HookOwnership
		if holds, err = m.hooks.Set(ctx, hook); holds == hookownership.HookOwned {
			return nil
		}
		moved = &hookRegistration{hook: hook, connectionID: account.ID, number: cfg.Address}
		err = hookRefusal(account.Setup.DisplayName, err)
	}
	if revertErr := m.revertRotation(ctx, s, row, rotationID, previousKey); revertErr != nil {
		return errors.Join(err, revertErr)
	}
	m.undoHook(ctx, s, row.ID, moved)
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
