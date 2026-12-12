package instancestates

import (
	"context"
	"errors"
	"fmt"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/identity/signupswitch"
	"github.com/getsphericon/sphericon/internal/domain/instance/instanceauditentries"
)

// SignUp is the sign-up switch as a Staff member sees it (ADR 0237), signupswitch's.
type SignUp = signupswitch.State

// diffSignUp is the Diff key of a change of the switch in the Instance audit log.
const diffSignUp = "sign_up"

// SignUpOpen is whether a person may sign up now, for a reader that has no transaction (the public
// answer the auth pages fetch). The switch is signupswitch's, which the Sign-up reads in the
// transaction that creates a User.
func (m *Module) SignUpOpen(ctx context.Context) (bool, error) {
	return m.signUp.Open(ctx)
}

// SetSignUp opens or closes sign-up as the Staff member by (ADR 0237), through signupswitch, which
// owns it. The change is recorded in the Instance audit log with the old and the new value, in the
// same transaction; setting the value the switch already holds records nothing.
func (m *Module) SetSignUp(ctx context.Context, by *ent.StaffMember, open bool) (SignUp, error) {
	tx, err := m.ent.Tx(ctx)
	if err != nil {
		return SignUp{}, fmt.Errorf("set sign-up: %w", err)
	}
	state, err := m.setSignUpIn(ctx, tx.Client(), by, open)
	if err != nil {
		return SignUp{}, errors.Join(err, tx.Rollback())
	}
	if err := tx.Commit(); err != nil {
		return SignUp{}, fmt.Errorf("set sign-up: %w", err)
	}
	return state, nil
}

func (m *Module) setSignUpIn(ctx context.Context, tx *ent.Client, by *ent.StaffMember, open bool) (SignUp, error) {
	change, err := m.signUp.SetIn(ctx, tx, open)
	if err != nil || !change.Changed {
		return change.State, err
	}
	err = m.audit.Record(ctx, tx, instanceauditentries.RecordInput{
		StaffMemberID: by.ID, Action: instanceauditentries.ActionSignUpChange,
		Diff: map[string]any{diffSignUp: change.Diff},
	})
	return change.State, err
}
