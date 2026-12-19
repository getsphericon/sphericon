package connections

import (
	"context"
	"errors"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/sendingsetupsubmission"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsetup"
)

type setupTransition string

const (
	saveSetupAccount   setupTransition = "save account"
	planSetupRemote    setupTransition = "plan remote change"
	connectSetupSender setupTransition = "connect sender"
	rejectSetup        setupTransition = "reject settings"
)

func (m *Module) moveSetup(ctx context.Context, s *ent.Scoped, attempt SetupAttempt, trigger setupTransition, effects func(*ent.SendingSetupSubmissionScopedUpdate)) error {
	now := m.now()
	machine := lifecycle.New(lifecycle.Storage[sendingsetup.State]{
		Read: func(ctx context.Context) (sendingsetup.State, error) {
			row, err := s.SendingSetupSubmission().Query().Where(attempt.owned(now)...).
				Select(sendingsetupsubmission.FieldSetupState).Only(ctx)
			if ent.IsNotFound(err) {
				return "", errSetupInUse
			}
			if err != nil {
				return "", err
			}
			return row.SetupState, nil
		},
		Write: func(ctx context.Context, from, to sendingsetup.State) (bool, error) {
			update := attempt.update(s, now).Where(sendingsetupsubmission.SetupStateEQ(from)).SetSetupState(to)
			effects(update)
			n, err := update.Save(ctx)
			return n == 1, err
		},
	})
	machine.Configure(sendingsetup.Claimed).
		Permit(saveSetupAccount, sendingsetup.AccountSaved).
		Permit(planSetupRemote, sendingsetup.RemotePlanned).
		Permit(connectSetupSender, sendingsetup.Connected).
		Permit(rejectSetup, sendingsetup.Rejected)
	machine.Configure(sendingsetup.AccountSaved).
		Permit(planSetupRemote, sendingsetup.RemotePlanned).
		Permit(connectSetupSender, sendingsetup.Connected).
		Permit(rejectSetup, sendingsetup.Rejected)
	machine.Configure(sendingsetup.RemotePlanned).
		Permit(connectSetupSender, sendingsetup.Connected).
		Permit(rejectSetup, sendingsetup.Rejected)
	err := machine.FireCtx(ctx, trigger)
	if errors.Is(err, lifecycle.ErrInvalidTransition) {
		return errSetupInUse
	}
	return err
}
