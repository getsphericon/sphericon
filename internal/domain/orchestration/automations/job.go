package automations

import (
	"context"
	"errors"
	"log/slog"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/kernel/jobrun"
)

// RunQueued is one attempt of a queued step job. The end of one that sends then queues what its account
// has places for: its place goes to the next Enrollment of the backlog (ADR 0419). A fill that fails
// changes nothing of the attempt's outcome: the top-up fills the place.
func (m *StepExecution) RunQueued(ctx context.Context, s *scoped.Scoped, args RunStepArgs, attempt jobrun.Attempt) jobrun.Outcome {
	// Read before the Step, whose move may leave the route of the next one.
	route := m.queuedThrough(ctx, s, args)
	out := m.attempt(ctx, s, args, attempt)
	if interrupted, cause := jobrun.Interrupted(ctx, out.Err); interrupted {
		out.Err = cause
		return out
	}
	if route == nil {
		return out
	}
	var ends int64
	if out.Err == nil {
		ends = args.RunID
	}
	if err := m.fill(ctx, s, *route, ends); err != nil {
		slog.WarnContext(ctx, "automation places not filled", "error", err, "run_id", args.RunID)
	}
	return out
}

// attempt is one attempt at the Step the job names (Step). When it fails and no attempt follows, the
// Step is given up: its message first, then the Enrollment (giveUp).
func (m *StepExecution) attempt(ctx context.Context, s *scoped.Scoped, args RunStepArgs, attempt jobrun.Attempt) jobrun.Outcome {
	err := m.Step(ctx, s, args.RunID, args.StepID)
	if err == nil {
		return jobrun.Outcome{}
	}
	return m.out.AfterFailure(ctx, outboundmessages.FailedAttempt{Err: err, Attempt: attempt, OutcomeOf: outboundmessages.FailureOutcome, GiveUp: func(ctx context.Context) error {
		// The message is settled whatever became of the Enrollment, which may have exited meanwhile: no
		// other job would. A Step that sends nothing has none.
		res, merr := m.out.MarkFailed(ctx, s, messageKey(args.RunID, args.StepID), err)
		if merr != nil {
			return merr
		}
		return m.giveUp(ctx, s, runPosition{runID: args.RunID, step: args.StepID}, res)
	}})
}

// giveUp ends the Enrollment `failed` on the Step at, whose last attempt failed: no other job stands
// behind it, so left `active` it would stand there for good. sent is what the Step's message came to,
// the zero Result for none: an Enrollment whose message went out or may have (ADR 0245) moves on
// instead, as after any such send, and fails only when that move does. An Enrollment that can no longer
// take the Step stays as it is.
func (m *StepExecution) giveUp(ctx context.Context, s *scoped.Scoped, at runPosition, sent outboundmessages.Result) error {
	mv, on := movePast(sent)
	if !on {
		return quiet(m.failIn(ctx, s, at, failure{}))
	}
	ctx, run, version, err := m.standing(ctx, s, at.runID, at.step)
	if err != nil || run == nil {
		return err
	}
	moveErr := m.advance(ctx, s, at.runID, place{index: version.index, step: at.step}, mv)
	if moveErr == nil {
		return nil
	}
	if err := quiet(m.failIn(ctx, s, at, failure{})); err != nil {
		return errors.Join(moveErr, err)
	}
	return nil
}
