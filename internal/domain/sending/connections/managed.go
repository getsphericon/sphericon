package connections

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// MemberControls grants Workspace managers actions on an operator-provisioned Connection.
type MemberControls struct {
	ChangeAuthorization bool
	SetPause            bool
	Delete              bool
}

// PreparedManagedVonage holds a sealed account and the controls granted by the operator.
type PreparedManagedVonage struct {
	name     string
	sealed   string
	version  uint32
	controls MemberControls
}

// PrepareManagedVonage validates the account settings and sender before taking the Workspace lock.
func (m *Module) PrepareManagedVonage(ctx context.Context, in ManagedVonageInput) (*PreparedManagedVonage, error) {
	name, err := validation.Name(in.Name)
	if err != nil {
		return nil, err
	}
	setup, err := m.catalog.SMSSetup(ctx, vonageProviderID)
	if err != nil {
		return nil, err
	}
	sealed, err := m.sealSettings(vonageProviderID, setup, in.Authorization)
	if err != nil {
		return nil, err
	}
	err = m.validateSMSSender(ctx, SMSAccount{Provider: vonageProviderID, Version: setup.Version, Setup: setup, Authorization: in.Authorization}, in.Sender)
	if err != nil {
		return nil, err
	}
	return &PreparedManagedVonage{name: name, sealed: sealed, version: setup.Version, controls: in.Controls}, nil
}

type ManagedVonageInput struct {
	Name          string
	Authorization map[string]string
	Sender        VonageSenderOptions
	Controls      MemberControls
}

// InsertManagedVonage saves the prepared account in the same transaction as its initial sender.
func (m *Module) InsertManagedVonage(ctx context.Context, l *ent.WorkspaceLocked, p *PreparedManagedVonage) (*ent.Connection, error) {
	return l.Scope().Connection().Create().
		SetOrderSubscriptionState(connection.OrderSubscriptionStateInactive).SetCustomerImportMode(connection.CustomerImportModeDisabled).
		SetName(p.name).SetProviderID(vonageProviderID).
		SetSettingsVersion(narrow.Int32(int64(p.version))).SetAuthorizationEncrypted(p.sealed).
		SetManaged(true).SetCanChangeAuthorization(p.controls.ChangeAuthorization).
		SetCanSetPause(p.controls.SetPause).SetCanDelete(p.controls.Delete).Save(ctx)
}
