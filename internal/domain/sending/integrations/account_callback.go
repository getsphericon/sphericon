package integrations

import (
	"context"
	"errors"
	"log/slog"

	"entgo.io/ent/dialect/sql"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/integration"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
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
func (m *Module) setAccountCallbackOf(ctx context.Context, s *ent.Scoped, row *ent.Integration) {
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

func (m *Module) setAccountCallback(ctx context.Context, s *ent.Scoped, connectionID int64) error {
	account, err := m.connections.Authorize(ctx, s, connectionID, false)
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
	state := m.registerAddress(ctx, &v1.ConfigureHookRequest{
		ProviderId: string(account.Provider), SettingsVersion: account.Version, Credentials: account.SendCredentials(),
		Capability: providercatalog.ContractSenderCapability(channels.WhatsApp),
		Action:     v1.HookAction_HOOK_ACTION_REGISTER, Url: address,
	})
	setup := providers.AccountCallbackManual
	if state == messaging.CallbacksRegistered {
		setup = providers.AccountCallbackRegistered
	}
	return m.connections.RecordAccountCallback(ctx, s, connectionID, setup)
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
func (m *Module) accountCallbackOf(ctx context.Context, s *ent.Scoped, row *ent.Integration) *AccountCallback {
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
		var opened connections.SMSAccount
		opened, err = m.connections.Authorize(ctx, s, account.ID, false)
		out.URL, out.VerifyToken = address, opened.SendCredentials()[verifyTokenSetting]
	}
	// A deleted Connection has no address to paste.
	if err != nil && !errors.Is(err, connections.ErrNotFound) {
		slog.WarnContext(ctx, "read the account's callback address failed", "connection_id", account.ID, "err", err)
	}
	return out
}

// AccountCallbackVerification is what the adapter needs to verify a callback at the address of the
// Connection row, zero for a Provider whose senders get none there.
func (m *Ingest) AccountCallbackVerification(ctx context.Context, s *ent.Scoped, row *ent.Connection) (CallbackVerification, error) {
	account, err := m.connections.SenderCallbacksAccount(ctx, s, row.ID, row.ProviderID)
	if err != nil || account.Provider == "" {
		return CallbackVerification{}, err
	}
	return CallbackVerification{
		Provider: account.Provider, Version: account.Version,
		Credentials: account.CallbackCredentials(), Headers: account.Setup.RequestHeaders,
	}, nil
}

// ByNumber is the Integration of the Connection on the business phone number, among the live ones
// first: a deleted one still reads the callbacks of what was sent through it. It is ErrNotFound
// where the Connection has none.
func (m *Ingest) ByNumber(ctx context.Context, s *ent.Scoped, connectionID int64, number string) (*ent.Integration, error) {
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
func (m *Module) ReleaseAccountCallback(ctx context.Context, u *ent.Unscoped, args connections.ReleaseAccountCallbackArgs) error {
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
	ctx, cancel := context.WithTimeout(ctx, callbackTimeout)
	defer cancel()
	reply, err := m.hooks.ConfigureHook(ctx, &v1.ConfigureHookRequest{
		ProviderId: string(account.Provider), SettingsVersion: account.Version, Credentials: account.SendCredentials(),
		Capability: providercatalog.ContractSenderCapability(channels.WhatsApp),
		Action:     v1.HookAction_HOOK_ACTION_RELEASE, Url: args.URL,
	})
	if err != nil || reply == nil || providerexecutor.Busy(reply.GetIssue()) {
		err = providerexecutor.Throttle(reply.GetIssue(), err)
		if _, held := providerexecutor.Postponed(err); held {
			// The release was not tried: the job that asked for it waits and tries then.
			return err
		}
	}
	if err != nil || reply.GetIssue().GetKind() != v1.IssueKind_ISSUE_KIND_UNSPECIFIED {
		slog.WarnContext(ctx, "release the account's callback address failed", "provider", account.Provider, "issue", reply.GetIssue(), "err", err)
	}
	return nil
}
