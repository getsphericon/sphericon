package integrations

import (
	"context"
	"errors"
	"log/slog"

	"entgo.io/ent/dialect/sql"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/integration"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/inbound/smscallback"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/domain/sending/providerhook"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/hookownership"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/inboundfacts"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// A Meta app has one callback address of its own, which gets what no number's address does (the
// marketing preference above all) and the messages of a number that has none (ADR 0309). The
// Connection's endpoint is that address, and its Callback setup is the Connection's: every number of
// the account shows the same one.

// setAccountCallbackOf points the account's own callback address of the sender row at the
// Connection's endpoint, unless another system holds it, and records which of the two it is. It runs
// after the sender is saved, since the Provider checks the address before it answers and the address
// of a new Connection receives only once the Connection is saved. It never refuses the save: a
// failure is logged, and an address not set is `manual`.
func (m *Module) setAccountCallbackOf(ctx context.Context, s *scoped.Scoped, row *ent.Integration) {
	if !postsToAccount(row.Channel) || row.ConnectionID == nil {
		return
	}
	if err := m.setAccountCallback(context.WithoutCancel(ctx), s, *row.ConnectionID); err != nil {
		slog.ErrorContext(ctx, "set the account's callback address failed", "connection_id", *row.ConnectionID, "err", err)
	}
}

// postsToAccount reports whether a Provider of the Channel sends some callbacks of its senders to the
// account's own address.
func postsToAccount(ch channels.Channel) bool {
	switch ch {
	case channels.WhatsApp:
		return true
	case channels.Email, channels.SMS, channels.Telegram:
		return false
	}
	return false
}

func (m *Module) setAccountCallback(ctx context.Context, s *scoped.Scoped, connectionID int64) error {
	account, err := m.connections.Authorize(ctx, s, connectionID)
	if err != nil {
		return err
	}
	if !account.Setup.SenderCallbacksByAccount || !account.Setup.HookSetup {
		return nil
	}
	address, err := m.connections.DirectAddress(ctx, s, connectionID, m.ingestURL)
	if err != nil || address == "" {
		return err
	}
	// The adapter reads before it writes: another system's address stays, and ours is written again
	// only when it would not deliver what is needed. The verify token is the account's.
	setup := providers.AccountCallbackManual
	holds, err := m.hooks.Set(ctx, accountHook(account, address))
	if err != nil && !providerhook.Refused(err) {
		slog.WarnContext(ctx, "the Provider did not set the account's callback address", "connection_id", connectionID, "err", err)
	}
	if holds == hookownership.HookOwned {
		setup = providers.AccountCallbackRegistered
	}
	return m.connections.RecordAccountCallback(ctx, s, connectionID, setup)
}

// accountHook is the address of the whole account at url: a hook with no sender's values.
func accountHook(account connections.OpenedAccount, url string) providerhook.Hook {
	return providerhook.Hook{
		Account:    account.ForExecutor(),
		Capability: providercatalog.ContractSenderCapability(channels.WhatsApp), URL: url,
	}
}

// AccountCallback is the Callback setup of the account's own address a sender's Provider also posts
// to (ADR 0309).
type AccountCallback struct {
	Setup messaging.CallbackSetup
	// URL and VerifyToken are what to paste into the Provider, empty unless Setup is manual.
	URL, VerifyToken string
}

// accountCallbackOf is what a read of the sender row shows of the account's address, nil where the
// Provider has none or was not asked yet. A read never fails for it: what cannot be read is blank.
func (m *Module) accountCallbackOf(ctx context.Context, s *scoped.Scoped, row *ent.Integration) *AccountCallback {
	account := row.Edges.Connection
	if !postsToAccount(row.Channel) || account == nil || account.Edges.ProviderState == nil {
		return nil
	}
	setup := account.Edges.ProviderState.AccountCallback
	if setup == nil {
		return nil
	}
	switch *setup {
	case providers.AccountCallbackRegistered:
		return &AccountCallback{Setup: messaging.CallbacksRegistered}
	case providers.AccountCallbackManual:
	}
	out := &AccountCallback{Setup: messaging.CallbacksManual}
	address, err := m.connections.DirectAddress(ctx, s, account.ID, m.ingestURL)
	if err == nil {
		var opened connections.OpenedAccount
		opened, err = m.connections.Authorize(ctx, s, account.ID)
		out.URL, out.VerifyToken = address, opened.ForExecutor().GetCredentials().GetValues()[verifyTokenSetting]
	}
	// A deleted Connection has no address to paste.
	if err != nil && !errors.Is(err, connections.ErrNotFound) {
		slog.WarnContext(ctx, "read the account's callback address failed", "connection_id", account.ID, "err", err)
	}
	return out
}

// AccountCallbackVerification is what the adapter needs to verify a callback at the address of the
// Connection row, zero for a Provider whose senders get none there. An account that nothing verifies a callback
// for is inboundfacts.ErrUnauthentic.
func (m *Ingest) AccountCallbackVerification(ctx context.Context, s *scoped.Scoped, row *ent.Connection) (smscallback.Provider, error) {
	account, err := m.connections.SenderCallbacksAccount(ctx, s, row.ID, row.ProviderID)
	if err != nil || account.Provider == "" {
		return smscallback.Provider{}, err
	}
	verifying := account.ForCallbacks()
	if verifying == nil {
		return smscallback.Provider{}, inboundfacts.ErrUnauthentic
	}
	return smscallback.Provider{Account: verifying, Headers: account.Setup.RequestHeaders}, nil
}

// ByNumber is the Integration of the Connection on the business phone number, among the live ones
// first: a deleted one still reads the callbacks of what was sent through it. It is ErrNotFound
// where the Connection has none.
func (m *Ingest) ByNumber(ctx context.Context, s *scoped.Scoped, connectionID int64, number string) (*ent.Integration, error) {
	rows, err := s.Integration().QueryWithDiscarded().
		Where(integration.ConnectionID(connectionID), integration.ChannelEQ(channels.WhatsApp)).
		Order(integration.ByDiscardedAt(sql.OrderDesc(), sql.OrderNullsFirst())).All(ctx)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		cfg, err := storedGeneric(m.cipher, row)
		if err != nil {
			return nil, err
		}
		if cfg.Address == number {
			return row, nil
		}
	}
	return nil, ErrNotFound
}

// appIDSetting is the field of an account's authorization that names the Provider's app.
const appIDSetting = "appId"

// ReleaseAccountCallback lets the Provider go of the callback address of a deleted Connection, best
// effort: a refusal is logged and not retried. It is the work of the job
// connections.ReleaseAccountCallbackArgs. An app that a kept Connection of the Instance holds keeps its
// subscription. The adapter reads the address first and leaves another system's alone.
func (m *Module) ReleaseAccountCallback(ctx context.Context, u *scoped.Unscoped, args connections.ReleaseAccountCallbackArgs) error {
	kept, err := m.connections.KeptAuthorizations(ctx, u, args.ProviderID)
	if err != nil {
		return err
	}
	account, err := m.connections.Released(ctx, args)
	if err != nil {
		slog.WarnContext(ctx, "open the deleted account to release its callback address failed", "err", err)
		return nil
	}
	app := account.Authorization[appIDSetting]
	for _, sealed := range kept {
		other, err := secrets.OpenJSON[map[string]string](m.cipher, sealed)
		if err == nil && app != "" && other[appIDSetting] == app {
			return nil
		}
	}
	_, err = m.hooks.Release(ctx, accountHook(account, args.URL))
	if _, held := providerexecutor.Postponed(err); held {
		// The release was not tried: the job that asked for it waits and tries then.
		return err
	}
	if err != nil && !providerhook.Refused(err) {
		slog.WarnContext(ctx, "release the account's callback address failed", "provider", account.Provider, "err", err)
	}
	return nil
}
