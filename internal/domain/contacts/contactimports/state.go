package contactimports

import (
	"context"

	"github.com/qmuntal/stateless"

	"github.com/getsphericon/sphericon/ent/contactimport"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/vocabulary/csvimport"
)

// trigger is a move of an import's state.
type trigger string

const (
	// triggerSaveMapping: a Member saves the mapping, which makes the import ready to run.
	triggerSaveMapping trigger = "save_mapping"
	// triggerRun: a Member runs the import, its job queued.
	triggerRun trigger = "run"
	// triggerFinish: the job has read the whole file.
	triggerFinish trigger = "finish"
	// triggerCancel: the run stops early, what it wrote kept: a Member asked it to stop, or its
	// Member left the Workspace or lost contacts:import.
	triggerCancel trigger = "cancel"
	// triggerFail: the run stops early, what it wrote kept: its job failed its last attempt.
	triggerFail trigger = "fail"
)

// machine is the machine of the import id's state (ADR 0046, ADR 0109), written through ts, the
// scope of the transaction the move is made in: a compare-and-swap on the state it leaves, which
// also writes what set sets. uploaded and ready take a mapping, ready runs, a running import
// finishes, is cancelled or fails; nothing moves an import that ended. The table names the refusals
// a Member hears (ADR 0208): a run before a mapping is saved, a mapping or a run once the import
// started.
func (m *Module) machine(ts *scoped.Scoped, id int64, set func(*scoped.ContactImportScopedUpdate)) *stateless.StateMachine {
	mach := lifecycle.New(lifecycle.Storage[csvimport.ProgressState]{
		Read: func(ctx context.Context) (csvimport.ProgressState, error) {
			imp, err := ts.ContactImport().Get(ctx, id)
			if err != nil {
				return "", err
			}
			return imp.ProgressState, nil
		},
		Write: func(ctx context.Context, from, to csvimport.ProgressState) (bool, error) {
			q := ts.ContactImport().Update().
				Where(contactimport.ID(id), contactimport.ProgressStateEQ(from)).
				SetProgressState(to)
			set(q)
			n, err := q.Save(ctx)
			return n == 1, err
		},
	})
	refuse := lifecycle.Refusing(mach)
	mach.Configure(csvimport.ProgressStateUploaded).
		Permit(triggerSaveMapping, csvimport.ProgressStateReady).
		Ignore(triggerRun, refuse.Refuse(ErrNoMapping))
	mach.Configure(csvimport.ProgressStateReady).
		PermitReentry(triggerSaveMapping).
		Permit(triggerRun, csvimport.ProgressStateRunning)
	mach.Configure(csvimport.ProgressStateRunning).
		Permit(triggerFinish, csvimport.ProgressStateDone).
		Permit(triggerCancel, csvimport.ProgressStateCancelled).
		Permit(triggerFail, csvimport.ProgressStateFailed)
	for _, started := range []csvimport.ProgressState{csvimport.ProgressStateRunning, csvimport.ProgressStateDone, csvimport.ProgressStateCancelled, csvimport.ProgressStateFailed} {
		mach.Configure(started).
			Ignore(triggerSaveMapping, refuse.Refuse(ErrStarted)).
			Ignore(triggerRun, refuse.Refuse(ErrStarted))
	}
	return mach
}
