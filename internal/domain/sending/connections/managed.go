package connections

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/customerimportmode"
	"github.com/getsphericon/sphericon/internal/vocabulary/ordersubscription"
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
	// authorization is what the sender is checked against while the account is not saved yet.
	authorization map[string]string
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

// SMSAccount is the account as a sender of it is validated against, before it is saved.
func (p *PreparedAccount) SMSAccount() SMSAccount {
	return SMSAccount{Provider: p.provider, Version: narrow.Uint32(int64(p.settingsVersion)), Setup: p.setup, Authorization: p.authorization}
}

// PrepareAccount checks a Workspace's own account with its Provider and seals it, before any
// transaction opens.
func (m *Module) PrepareAccount(ctx context.Context, input CreateInput) (*PreparedAccount, error) {
	prepared, err := m.prepareCreate(ctx, input)
	if err != nil {
		return nil, err
	}
	return &PreparedAccount{preparedCreate: prepared, controls: ownerControls, authorization: input.Authorization}, nil
}

// ManagedInput is an account an operator provisions for a Workspace, with what its managers may do.
type ManagedInput struct {
	CreateInput

	Controls MemberControls
}

// PrepareManaged validates an operator-provisioned account's settings and seals them, before taking
// the Workspace lock. The operator vouches for the credentials, so the Provider is not asked.
func (m *Module) PrepareManaged(ctx context.Context, in ManagedInput) (*PreparedAccount, error) {
	name, err := validation.Name(in.Name)
	if err != nil {
		return nil, err
	}
	setup, err := m.catalog.AccountSetup(ctx, in.ProviderID)
	if err != nil {
		return nil, err
	}
	sealed, err := m.sealSettings(setup, in.Authorization)
	if err != nil {
		return nil, err
	}
	prepared := preparedCreate{name: name, sealed: sealed, provider: in.ProviderID, settingsVersion: narrow.Int32(int64(setup.Version)), setup: setup}
	if exclusive(setup) {
		prepared.identity = setup.Account.IdentityValue(in.Authorization)
	}
	return &PreparedAccount{preparedCreate: prepared, managed: true, controls: in.Controls, authorization: in.Authorization}, nil
}

// InsertAccount saves the prepared account in the transaction of its first sender. An account that is
// its Provider's only sender holds its identity across the Instance: the check and the write take the
// one lock of that identity, so two Workspaces cannot both pass it.
func (m *Module) InsertAccount(ctx context.Context, l *ent.WorkspaceLocked, p *PreparedAccount) (*ent.Connection, error) {
	scope := l.Scope()
	if p.identity != "" {
		if err := m.bus.LockIn(ctx, scope, identityKey(p.provider, p.identity)); err != nil {
			return nil, err
		}
		if err := m.refuseClaimed(ctx, scope, p.setup, p.authorization, 0); err != nil {
			return nil, err
		}
	}
	row, err := scope.Connection().Create().
		SetOrderSubscriptionState(ordersubscription.Inactive).SetCustomerImportMode(customerimportmode.Disabled).
		SetName(p.name).SetProviderID(p.provider).
		SetSettingsVersion(p.settingsVersion).SetAuthorizationEncrypted(p.sealed).
		SetManaged(p.managed).SetCanChangeAuthorization(p.controls.ChangeAuthorization).
		SetCanSetPause(p.controls.SetPause).SetCanDelete(p.controls.Delete).Save(ctx)
	if err != nil {
		return nil, err
	}
	return row, createState(ctx, scope, row.ID)
}
