// Package signupswitch is the sign-up switch (ADR 0237): whether a person may sign up with a
// password or a Sign-in provider and become a new User. It is the Instance's setting, a Staff
// member's choice defaulted by the Mode, and it sits in identity, beside the Sign-up that reads it
// inside the transaction that creates the User; the Staff member changes it through the Instance
// states, which record the change in the Instance audit log on the same transaction
// (SetIn), as the default Send cap is changed (suspension.DefaultSendCap).
//
// Its one row belongs to no Workspace, so the package holds the raw ent client.
package signupswitch

import (
	"context"
	"fmt"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/signupsetting"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
)

// settingID is the id of the one row of the switch.
const settingID int64 = 1

// Module is the sign-up switch.
type Module struct {
	ent *ent.Client
	// openByDefault is whether the Mode opens sign-up until a Staff member decides: saas does,
	// selfhosted does not.
	openByDefault bool
}

// New builds the switch over client, for a Mode that opens sign-up by default or not.
func New(client *ent.Client, openByDefault bool) *Module {
	return &Module{ent: client, openByDefault: openByDefault}
}

// State is the switch as a Staff member sees it.
type State struct {
	// Open is whether sign-up is open by the switch: a Staff member's choice, else the Mode's
	// default.
	Open bool
	// ModeDefault is what the Mode alone decides: open in saas, closed in selfhosted.
	ModeDefault bool
	// Set is whether a Staff member set the switch, as opposed to it following the Mode.
	Set bool
}

// State is the switch as it stands.
func (m *Module) State(ctx context.Context) (State, error) {
	choice, err := m.storedIn(ctx, m.ent)
	if err != nil {
		return State{}, err
	}
	return m.stateOf(choice), nil
}

func (m *Module) stateOf(choice signupsetting.Choice) State {
	s := State{ModeDefault: m.openByDefault, Set: choice != signupsetting.ChoiceModeDefault}
	s.Open = s.ModeDefault
	if s.Set {
		s.Open = choice == signupsetting.ChoiceOpen
	}
	return s
}

// OpenIn is whether a person may sign up now, asked on tx so that the answer and what the caller
// writes after it belong to one transaction (ADR 0237): sign-up is open while the Instance has no
// User, so the first run needs no setting, and otherwise follows the switch. Invitation accept and
// `sphericon user create-owner` never ask it. It reads and never writes.
func (m *Module) OpenIn(ctx context.Context, tx *ent.Client) (bool, error) {
	anyone, err := tx.User.Query().Exist(ctx)
	if err != nil {
		return false, fmt.Errorf("sign-up open: look for a user: %w", err)
	}
	if !anyone {
		return true, nil
	}
	choice, err := m.storedIn(ctx, tx)
	if err != nil {
		return false, err
	}
	return m.stateOf(choice).Open, nil
}

// Open is OpenIn on the module's own client, for a reader that has no transaction (the public
// answer the auth pages fetch).
func (m *Module) Open(ctx context.Context) (bool, error) {
	return m.OpenIn(ctx, m.ent)
}

// Change is what a change of the switch did.
type Change struct {
	// Changed is whether the switch changed: setting the value it holds is a no-op.
	Changed bool
	// Diff is the change as an Audit diff value (events.ChangeOf), nil when nothing changed.
	Diff map[string]any
	// State is the switch as it stands afterwards.
	State State
}

// SetIn opens or closes sign-up on tx and reports the Change; the row is locked, so two changes at
// once each see the value the other left. The caller records the change in its Audit log, in the
// same transaction.
func (m *Module) SetIn(ctx context.Context, tx *ent.Client, open bool) (Change, error) {
	err := tx.SignUpSetting.Create().SetID(settingID).OnConflictColumns(signupsetting.FieldID).DoNothing().Exec(ctx)
	if _, err := db.Inserted(err); err != nil {
		return Change{}, fmt.Errorf("set sign-up: %w", err)
	}
	row, err := tx.SignUpSetting.Query().Where(signupsetting.ID(settingID)).ForUpdate().Only(ctx)
	if err != nil {
		return Change{}, fmt.Errorf("set sign-up: %w", err)
	}
	choice := signupsetting.ChoiceClosed
	if open {
		choice = signupsetting.ChoiceOpen
	}
	diff, differs := events.ChangeOf(&row.Choice, &choice)
	if !differs {
		return Change{State: m.stateOf(row.Choice)}, nil
	}
	if err := tx.SignUpSetting.UpdateOneID(settingID).SetChoice(choice).Exec(ctx); err != nil {
		return Change{}, fmt.Errorf("set sign-up: %w", err)
	}
	return Change{Changed: true, Diff: diff, State: m.stateOf(choice)}, nil
}

// storedIn is the stored choice read on client; a row not made yet is a switch not set, so a
// read never writes.
func (m *Module) storedIn(ctx context.Context, client *ent.Client) (signupsetting.Choice, error) {
	row, err := client.SignUpSetting.Query().Where(signupsetting.ID(settingID)).Only(ctx)
	if ent.IsNotFound(err) {
		return signupsetting.ChoiceModeDefault, nil
	}
	if err != nil {
		return "", fmt.Errorf("read the sign-up switch: %w", err)
	}
	return row.Choice, nil
}
