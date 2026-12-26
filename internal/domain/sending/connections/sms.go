package connections

import (
	"context"
	"errors"
	"fmt"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// SMSAccount provides the selected executor and settings for a Connection-backed sender.
type SMSAccount struct {
	ID       int64
	Provider providers.ID
	// Version is the settings version of Authorization, which may be another than the one Setup
	// writes (ADR 0349).
	Version       uint32
	Setup         providercatalog.Setup
	Authorization map[string]string
	// AccountID is the account the Connection is bound to, which every check of it names; empty
	// before the first and for a Provider that names none.
	AccountID string
	sealed    string
	// oauth is the token of a keyed account, nil until authorizeKeyed or issueToken brings it.
	oauth *v1.OAuthConnection
}

func (m *Module) AuthorizeSMS(ctx context.Context, s *ent.Scoped, id int64, forSend bool) (SMSAccount, error) {
	return m.authorize(ctx, s, id, forSend, m.catalog.SMSSetup)
}

// ErrSettingsUnopened means an account's stored settings give no authorization: they do not open, or
// are of a version the adapter does not read. What goes through the account waits for a new one
// (ADR 0349), before any review has judged it too.
var ErrSettingsUnopened = errors.New("connections: stored settings cannot be opened")

// Authorize opens the authorization of an account of any kind a generic sender sends through.
func (m *Module) Authorize(ctx context.Context, s *ent.Scoped, id int64, forSend bool) (SMSAccount, error) {
	return m.authorize(ctx, s, id, forSend, m.catalog.AccountSetup)
}

// AuthorizePrepared is Authorize for an account that is not saved yet, so that its Provider can be
// asked about its first sender before the transaction that inserts both. An account whose identity
// another one holds is refused here, before the Provider is asked; the insert checks it again.
func (m *Module) AuthorizePrepared(ctx context.Context, s *ent.Scoped, p *PreparedAccount) (SMSAccount, error) {
	return m.authorizePrepared(ctx, s, p, m.catalog.AccountSetup)
}

// AuthorizePreparedSMS is AuthorizeSMS for an account that is not saved yet.
func (m *Module) AuthorizePreparedSMS(ctx context.Context, s *ent.Scoped, p *PreparedAccount) (SMSAccount, error) {
	return m.authorizePrepared(ctx, s, p, m.catalog.SMSSetup)
}

func (m *Module) authorizePrepared(ctx context.Context, s *ent.Scoped, p *PreparedAccount, setupOf func(context.Context, providers.ID) (providercatalog.Setup, error)) (SMSAccount, error) {
	if p.identity != "" {
		err := m.bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped, _ events.Publisher) error {
			return m.refuseClaimed(ctx, ts, p.setup, p.authorization, 0)
		})
		if err != nil {
			return SMSAccount{}, err
		}
	}
	return m.openAccount(ctx, p.row(), setupOf)
}

// authorize opens the account's authorization against the setup its Provider's manifest gives.
func (m *Module) authorize(ctx context.Context, s *ent.Scoped, id int64, forSend bool, setupOf func(context.Context, providers.ID) (providercatalog.Setup, error)) (SMSAccount, error) {
	row, err := readAccount(ctx, s, id, forSend)
	if err != nil {
		return SMSAccount{}, err
	}
	return m.openAccount(ctx, row, setupOf)
}

// openAccount is authorize over a row already read with accountFields.
func (m *Module) openAccount(ctx context.Context, row *ent.Connection, setupOf func(context.Context, providers.ID) (providercatalog.Setup, error)) (SMSAccount, error) {
	setup, err := setupOf(ctx, row.ProviderID)
	if err != nil {
		return SMSAccount{}, err
	}
	version := narrow.Uint32(int64(row.SettingsVersion))
	if row.SettingsVersion <= 0 || !setup.Reads(version) {
		return SMSAccount{}, fmt.Errorf("%w: %w %d of connection %d is not read", ErrNotFound, ErrSettingsUnopened, version, row.ID)
	}
	account := SMSAccount{
		ID: row.ID, Provider: row.ProviderID, Version: version, Setup: setup, AccountID: row.ProviderAccountID, sealed: row.AuthorizationEncrypted,
	}
	if setup.AccountFree {
		return account, nil
	}
	account.Authorization, err = secrets.OpenJSON[map[string]string](m.cipher, row.AuthorizationEncrypted)
	if err != nil {
		return SMSAccount{}, fmt.Errorf("%w: connection %d: %w", ErrSettingsUnopened, row.ID, err)
	}
	return account, nil
}

// newAccount is an account of setup with the authorization values, before it is saved.
func newAccount(setup providercatalog.Setup, values map[string]string) SMSAccount {
	return SMSAccount{Provider: setup.ProviderID, Version: setup.Version, Setup: setup, Authorization: values}
}

// SendCredentials are the settings an operation of the adapter takes. The keys of a keyed account are
// none: they bring the token that stands in for them.
func (account SMSAccount) SendCredentials() map[string]string {
	if account.Setup.Account == nil || account.Setup.Keyed {
		return nil
	}
	values := make(map[string]string)
	// Stored settings go as they are saved, for the adapter to read: a field the schema does not name
	// is of another release (ADR 0349).
	for name, value := range account.Authorization {
		if !account.Setup.Account.Properties[name].CallbackOnly {
			values[name] = value
		}
	}
	return values
}

func (account SMSAccount) CallbackCredentials() map[string]string {
	if !account.Setup.DeliveryCallbacks {
		return nil
	}
	// A field only callbacks read is what verifies them: without it every callback would be refused,
	// so the account takes no delivery reports at all.
	written := account.Version == account.Setup.Version
	for name, field := range account.Setup.Account.Properties {
		if written && field.CallbackOnly && account.Authorization[name] == "" {
			return nil
		}
	}
	values := make(map[string]string)
	for name, value := range account.Authorization {
		if (!written || account.Setup.Account.Properties[name].Callback) && value != "" {
			values[name] = value
		}
	}
	return values
}
