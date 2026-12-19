package connections

import (
	"context"

	"github.com/getsphericon/integrations/providers/vonage"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/customerimportmode"
	"github.com/getsphericon/sphericon/internal/vocabulary/ordersubscription"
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
	setup, err := m.catalog.SMSSetup(ctx, vonage.ID)
	if err != nil {
		return nil, err
	}
	sealed, err := m.sealSettings(vonage.ID, setup, in.Authorization)
	if err != nil {
		return nil, err
	}
	err = m.validateSMSSender(ctx, SMSAccount{Provider: vonage.ID, Version: setup.Version, Setup: setup, Authorization: in.Authorization}, in.Sender)
	if err != nil {
		return nil, err
	}
	return &PreparedManagedVonage{name: name, sealed: sealed, version: setup.Version, controls: in.Controls}, nil
}

type ManagedVonageInput struct {
	Name          string
	Authorization map[string]string
	Sender        SMSSenderOptions
	Controls      MemberControls
}

// InsertManagedVonage saves the prepared account in the same transaction as its initial sender.
func (m *Module) InsertManagedVonage(ctx context.Context, l *ent.WorkspaceLocked, p *PreparedManagedVonage) (*ent.Connection, error) {
	return l.Scope().Connection().Create().
		SetOrderSubscriptionState(ordersubscription.Inactive).SetCustomerImportMode(customerimportmode.Disabled).
		SetName(p.name).SetProviderID(vonage.ID).
		SetSettingsVersion(narrow.Int32(int64(p.version))).SetAuthorizationEncrypted(p.sealed).
		SetManaged(true).SetCanChangeAuthorization(p.controls.ChangeAuthorization).
		SetCanSetPause(p.controls.SetPause).SetCanDelete(p.controls.Delete).Save(ctx)
}
