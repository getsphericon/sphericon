package automations

import (
	"context"
	"os"
	"sync/atomic"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/deferralcause"
	"github.com/getsphericon/sphericon/internal/vocabulary/runstate"
)

// [DEBUG-4245] Temporary instrumentation of issue #4245: never commit it.

// Debug4245Send is how one run of a send Step ended, as Outbound send answered it.
type Debug4245Send struct {
	AutomationID, RunID int64
	Began, Ended        time.Time
	Result              outboundmessages.Result
	Err                 error
}

var (
	// Debug4245OnSend hears every send a Step made; Debug4245Runs counts every run of a step job.
	Debug4245OnSend func(Debug4245Send)
	// Debug4245OnDefer hears when a deferred send is due again.
	Debug4245OnDefer func(runID int64, due time.Time)
	Debug4245Runs   atomic.Int64

	// debug4245Snooze puts a deferred send off with a snooze of its job, not with a new job.
	debug4245Snooze = os.Getenv("DEBUG4245_SNOOZE") != ""
	// debug4245Turn puts a deferred send off until its turn at 1 a second among the Enrollments of its
	// Automation that still wait on the Step.
	debug4245Turn = os.Getenv("DEBUG4245_TURN") != ""
)

type debug4245SnoozeError struct{ after time.Duration }

func (debug4245SnoozeError) Error() string { return "debug4245: snoozed" }

// debug4245TurnOf is when the deferred send of run has its turn: the wait for a token, and a second for
// each Enrollment before it on the Step.
func debug4245TurnOf(ctx context.Context, s *ent.Scoped, run *ent.AutomationRun, step automationstep.ID, res outboundmessages.Result, after time.Duration) time.Duration {
	if !debug4245Turn || res.Cause != deferralcause.ProviderLimit {
		return after
	}
	ahead, err := s.AutomationRun().Query().Where(automationrun.AutomationID(run.AutomationID), automationrun.CurrentStepID(step),
		automationrun.ProgressStateEQ(runstate.ProgressStateActive), automationrun.IDLT(run.ID)).Count(ctx)
	if err != nil {
		return after
	}
	// Woken a second before its turn, so that it takes its slot and waits for it.
	return max(res.Wait-time.Second, 0) + time.Duration(ahead)*time.Second
}
