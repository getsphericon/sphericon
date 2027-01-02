package connections

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// MemberControls grants Workspace managers actions on an operator-provisioned Connection.
type MemberControls struct {
	ChangeAuthorization bool
	SetPause            bool
	Delete              bool
}

// ownerControls is what a Workspace's own account grants its managers: everything.
var ownerControls = MemberControls{ChangeAuthorization: true, SetPause: true, Delete: true}

// PreparedAccount is an account its Provider has answered for, sealed and ready to be saved in the
// transaction of its first sender (InsertAccount): the account and its sender are one write, so a
// refused sender leaves no account behind.
type PreparedAccount struct {
	preparedCreate

	managed  bool
	controls MemberControls
}

// row is what opening the authorization reads of the account, as InsertAccount will write it.
func (p *PreparedAccount) row() *ent.Connection {
	return &ent.Connection{
		ProviderID: p.provider, ProviderAccountID: p.providerAccount, SettingsVersion: p.settingsVersion, AuthorizationEncrypted: p.sealed,
	}
}

// Provider is the account's Provider.
func (p *PreparedAccount) Provider() providers.ID { return p.provider }

// RequireCapability applies the check of the prepared credentials before saving a first sender.
func (p *PreparedAccount) RequireCapability(capability providercatalog.Capability, field string) error {
	if p.managed {
		return nil // The operator vouches for these credentials.
	}
	return p.check.RequireCapability(capability, field)
}

// OpenedAccount is the account as a sender of it is validated against, before it is saved.
func (p *PreparedAccount) OpenedAccount() OpenedAccount {
	return OpenedAccount{Provider: p.provider, Version: narrow.Uint32(int64(p.settingsVersion)), Setup: p.setup, Authorization: p.authorization, AccountID: p.providerAccount}
}

// PrepareAccount checks a Workspace's own account with its Provider and seals it, before any
// transaction opens.
func (m *Module) PrepareAccount(ctx context.Context, input CreateInput) (*PreparedAccount, error) {
	prepared, err := m.prepareCreate(ctx, input)
	if err != nil {
		return nil, err
	}
	return &PreparedAccount{preparedCreate: prepared, controls: ownerControls}, nil
}

// ManagedInput is an account an operator provisions for a Workspace, with what its managers may do.
type ManagedInput struct {
	Name       string
	ProviderID providers.ID
	// Authorization are the account's settings as the operator gives them, its secrets among them.
	Authorization map[string]string
	Controls      MemberControls
}

// PrepareManaged validates an operator-provisioned account's settings and seals them, before taking
// the Workspace lock. The operator vouches for the credentials, so the Provider is not asked.
func (m *Module) PrepareManaged(ctx context.Context, in ManagedInput) (*PreparedAccount, error) {
	prepared, err := m.sealAccount(ctx, in.Name, in.ProviderID, func(providercatalog.Setup) (map[string]string, error) {
		return in.Authorization, nil
	})
	if err != nil {
		return nil, err
	}
	return &PreparedAccount{preparedCreate: prepared, managed: true, controls: in.Controls}, nil
}

// InsertAccount saves the prepared account in the transaction of its first sender.
func (m *Module) InsertAccount(ctx context.Context, l *scoped.WorkspaceLocked, p *PreparedAccount) (*ent.Connection, error) {
	return m.insertAccount(ctx, l.Scope(), p)
}

// insertAccount makes the Connection and its provider state, on the transaction s. An account that is
// its Provider's only sender holds its identity across the Instance: the check and the write take the
// one lock of that identity, so two Workspaces cannot both pass it.
func (m *Module) insertAccount(ctx context.Context, scope *scoped.Scoped, p *PreparedAccount) (*ent.Connection, error) {
	if p.identity != "" {
		if err := m.bus.LockIn(ctx, scope, identityKey(p.provider, p.identity)); err != nil {
			return nil, err
		}
		if err := m.refuseClaimed(ctx, scope, p.setup, p.authorization, 0); err != nil {
			return nil, err
		}
	}
	row, err := scope.Connection().Create().
		SetName(p.name).SetProviderID(p.provider).
		SetProviderAccountID(p.providerAccount).SetSettingsVersion(p.settingsVersion).SetAuthorizationEncrypted(p.sealed).
		SetManaged(p.managed).SetCanChangeAuthorization(p.controls.ChangeAuthorization).
		SetCanSetPause(p.controls.SetPause).SetCanDelete(p.controls.Delete).
		SetReceptionKey(credentials.GenerateIngestKey()).Save(ctx)
	if err != nil {
		return nil, err
	}
	if err := createState(ctx, scope, row.ID); err != nil || p.token == "" {
		return row, err
	}
	return row, writeRefreshedGrant(ctx, scope, row.ID, p.token)
}
