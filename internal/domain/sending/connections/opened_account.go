package connections

import (
	"context"
	"errors"
	"fmt"

	providerexec "github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// OpenedAccount is the account of a Connection with its settings opened, for the senders that use it.
// What a Provider is called with for anything but sending is an AccountBinding.
type OpenedAccount struct {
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
	// token stands in for the keys of a keyed account, empty until authorizeKeyed or issueToken brings it.
	token string
}

// ErrSettingsUnopened means an account's stored settings give no authorization: they do not open, or
// are of a version the adapter does not read. What goes through the account waits for a new one
// (ADR 0349), before any review has judged it too.
var ErrSettingsUnopened = errors.New("connections: stored settings cannot be opened")

// Authorize opens the account of a Connection, a paused one too.
func (m *Module) Authorize(ctx context.Context, s *scoped.Scoped, id int64) (OpenedAccount, error) {
	return m.authorize(ctx, s, id, false)
}

// AuthorizeToSend is Authorize for a send: a paused Connection is ErrNotFound.
func (m *Module) AuthorizeToSend(ctx context.Context, s *scoped.Scoped, id int64) (OpenedAccount, error) {
	return m.authorize(ctx, s, id, true)
}

func (m *Module) authorize(ctx context.Context, s *scoped.Scoped, id int64, active bool) (OpenedAccount, error) {
	row, err := readAccount(ctx, s, id, active)
	if err != nil {
		return OpenedAccount{}, err
	}
	return m.openAccount(ctx, row)
}

// AuthorizePrepared is Authorize for an account that is not saved yet, so that its Provider can be
// asked about its first sender before the transaction that inserts both. An account whose identity
// another one holds is refused here, before the Provider is asked; the insert checks it again.
func (m *Module) AuthorizePrepared(ctx context.Context, s *scoped.Scoped, p *PreparedAccount) (OpenedAccount, error) {
	if p.identity != "" {
		err := m.bus.WithinScopedTx(ctx, s, func(ts *scoped.Scoped) error {
			return m.refuseClaimed(ctx, ts, p.setup, p.authorization, 0)
		})
		if err != nil {
			return OpenedAccount{}, err
		}
	}
	return m.openAccount(ctx, p.row())
}

// openAccount opens a row read with accountFields against the setup its Provider's manifest gives.
func (m *Module) openAccount(ctx context.Context, row *ent.Connection) (OpenedAccount, error) {
	setup, err := m.catalog.AccountSetup(ctx, row.ProviderID)
	if err != nil {
		return OpenedAccount{}, err
	}
	version := narrow.Uint32(int64(row.SettingsVersion))
	if row.SettingsVersion <= 0 || !setup.Reads(version) {
		return OpenedAccount{}, fmt.Errorf("%w: %w %d of connection %d is not read", ErrNotFound, ErrSettingsUnopened, version, row.ID)
	}
	account := OpenedAccount{
		ID: row.ID, Provider: row.ProviderID, Version: version, Setup: setup, AccountID: row.ProviderAccountID, sealed: row.AuthorizationEncrypted,
	}
	if setup.AccountFree {
		return account, nil
	}
	account.Authorization, err = secrets.OpenJSON[map[string]string](m.cipher, row.AuthorizationEncrypted)
	if err != nil {
		return OpenedAccount{}, fmt.Errorf("%w: connection %d: %w", ErrSettingsUnopened, row.ID, err)
	}
	return account, nil
}

// newAccount is an account of setup with the authorization values, before it is saved.
func newAccount(setup providercatalog.Setup, values map[string]string) OpenedAccount {
	return OpenedAccount{Provider: setup.ProviderID, Version: setup.Version, Setup: setup, Authorization: values}
}

// ForExecutor is the account every operation of the adapter is called with. The keys of a keyed account go to
// none: the token they bring stands in for them. Such an account is named by the client ID of the keys at
// hand and not by the id it is saved with, so that a check of new keys says whose they are.
func (account OpenedAccount) ForExecutor() *v1.Account {
	out := &v1.Account{ProviderId: string(account.Provider), SettingsVersion: account.Version, Id: account.AccountID}
	if account.Setup.Keyed {
		out.Id = keysOf(account.Authorization).clientID
		out.Access = &v1.Account_Oauth{Oauth: &v1.OAuthAccess{AccessToken: account.token, Settings: settingsBesideKeys(account.Authorization)}}
		return out
	}
	out.Access = providerexec.ByCredentials(account.sendCredentials())
	return out
}

// ForCallbacks is the account a callback is verified for, with only the credentials that verify it, nil for an
// account that takes no delivery reports.
func (account OpenedAccount) ForCallbacks() *v1.Account {
	credentials := account.callbackCredentials()
	if len(credentials) == 0 {
		return nil
	}
	return &v1.Account{
		ProviderId: string(account.Provider), SettingsVersion: account.Version, Id: account.AccountID,
		Access: providerexec.ByCredentials(credentials),
	}
}

func (account OpenedAccount) sendCredentials() map[string]string {
	if account.Setup.Account == nil {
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

func (account OpenedAccount) callbackCredentials() map[string]string {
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
