package instancestates

import (
	"context"
	"errors"
	"fmt"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/instancestate"
	"github.com/getsphericon/sphericon/internal/domain/instance/instanceauditentries"
	"github.com/getsphericon/sphericon/internal/infra/events"
)

// SignUp is the sign-up switch as a Staff member sees it (ADR 0237).
type SignUp struct {
	// Open is whether sign-up is open by the switch: a Staff member's choice, else the Mode's
	// default. Whether the Instance has a User yet is not part of it (SignUpOpenIn is the one
	// answer that counts it).
	Open bool
	// ModeDefault is what the Mode alone decides: open in saas, closed in selfhosted.
	ModeDefault bool
	// Set is whether a Staff member set the switch, as opposed to it following the Mode.
	Set bool
}

// SignUpChange is the outcome of setting the switch: the switch as it now stands, and whether it
// changed.
type SignUpChange struct {
	Changed bool
	SignUp  SignUp
}

// diffSignUp is the Diff key of a change of the switch in the Instance audit log.
const diffSignUp = "sign_up"

func (m *Module) signUpOf(stored instancestate.SignUp) SignUp {
	s := SignUp{ModeDefault: m.env.SignUpOpenByDefault, Set: stored != instancestate.SignUpModeDefault}
	s.Open = s.ModeDefault
	if s.Set {
		s.Open = stored == instancestate.SignUpOpen
	}
	return s
}

// signUpChoice is the stored form of a Staff member's choice.
func signUpChoice(open bool) instancestate.SignUp {
	if open {
		return instancestate.SignUpOpen
	}
	return instancestate.SignUpClosed
}

// SignUpOpenIn is whether a person may sign up with a password now, asked on tx so that the
// answer and what the caller writes after it belong to one transaction (ADR 0237): sign-up is open
// while the Instance has no User, so the first run needs no setting, and otherwise follows the
// switch, a Staff member's choice or else the Mode's default. Invitation accept and
// `sphericon user create-owner` never ask it. Every Sign-up decision asks this one question: the
// password Sign-up, the provider sign-in decision and the completion of a pending sign-up.
func (m *Module) SignUpOpenIn(ctx context.Context, tx *ent.Client) (bool, error) {
	anyone, err := tx.User.Query().Exist(ctx)
	if err != nil {
		return false, fmt.Errorf("sign-up open: look for a user: %w", err)
	}
	if !anyone {
		return true, nil
	}
	// A row not made yet is a switch not set: reading it must not write.
	row, err := tx.InstanceState.Query().Where(instancestate.ID(stateID)).Only(ctx)
	if ent.IsNotFound(err) {
		return m.signUpOf(instancestate.SignUpModeDefault).Open, nil
	}
	if err != nil {
		return false, fmt.Errorf("sign-up open: read the switch: %w", err)
	}
	return m.signUpOf(row.SignUp).Open, nil
}

// SignUpOpen is SignUpOpenIn on the module's own client, for a reader that has no transaction (the
// public answer the auth pages fetch).
func (m *Module) SignUpOpen(ctx context.Context) (bool, error) {
	return m.SignUpOpenIn(ctx, m.ent)
}

// SetSignUp opens or closes sign-up as the Staff member by (ADR 0237). The change is recorded in
// the Instance audit log with the old and the new value, in the same transaction; setting the
// value the switch already holds records nothing.
func (m *Module) SetSignUp(ctx context.Context, by *ent.StaffMember, open bool) (SignUpChange, error) {
	tx, err := m.ent.Tx(ctx)
	if err != nil {
		return SignUpChange{}, fmt.Errorf("set sign-up: %w", err)
	}
	change, err := m.setSignUpIn(ctx, tx.Client(), by, open)
	if err != nil {
		return SignUpChange{}, errors.Join(err, tx.Rollback())
	}
	if err := tx.Commit(); err != nil {
		return SignUpChange{}, fmt.Errorf("set sign-up: %w", err)
	}
	return change, nil
}

func (m *Module) setSignUpIn(ctx context.Context, tx *ent.Client, by *ent.StaffMember, open bool) (SignUpChange, error) {
	if _, err := ensureRow(ctx, tx); err != nil {
		return SignUpChange{}, err
	}
	before, err := tx.InstanceState.Query().Where(instancestate.ID(stateID)).ForUpdate().Only(ctx)
	if err != nil {
		return SignUpChange{}, err
	}
	choice := signUpChoice(open)
	diff, changed := events.ChangeOf(&before.SignUp, &choice)
	if !changed {
		return SignUpChange{SignUp: m.signUpOf(before.SignUp)}, nil
	}
	if err := tx.InstanceState.UpdateOneID(stateID).SetSignUp(choice).Exec(ctx); err != nil {
		return SignUpChange{}, err
	}
	err = m.audit.Record(ctx, tx, instanceauditentries.RecordInput{
		StaffMemberID: by.ID, Action: instanceauditentries.ActionSignUpChange,
		Diff: map[string]any{diffSignUp: diff},
	})
	return SignUpChange{Changed: true, SignUp: m.signUpOf(choice)}, err
}
