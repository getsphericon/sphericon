package automations

import (
	"context"
	"errors"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/kernel/jobrun"
)

// giveUpTimeout bounds the writes of a give-up, which outlive the attempt's own context. It is
// shorter than the margin a stopping job client leaves its cancelled jobs (jobs.StopTimeout).
const giveUpTimeout = 3 * time.Second

// RunQueued is one attempt of a queued step job: the Step it names (Step). When it fails and no
// attempt follows, the Step is given up: its message first, then the Enrollment (giveUp).
func (m *StepExecution) RunQueued(ctx context.Context, s *ent.Scoped, args RunStepArgs, attempt jobrun.Attempt) jobrun.Outcome {
	err := m.Step(ctx, s, args.RunID, args.StepID)
	if err == nil {
		return jobrun.Outcome{}
	}
	return m.afterFailure(ctx, err, attempt, func(ctx context.Context) error {
		// The message is settled whatever became of the Enrollment, which may have exited meanwhile: no
		// other job would. A Step that sends nothing has none.
		res, merr := m.out.MarkFailed(ctx, s, messageKey(args.RunID, args.StepID), err)
		if merr != nil {
			return merr
		}
		return m.giveUp(ctx, s, runPosition{runID: args.RunID, step: args.StepID}, res)
	})
}

// afterFailure is what the job of a Step does after an attempt that failed with err
// (outboundmessages.AfterFailure). An attempt whose context was cancelled was interrupted, as a
// shutdown does, and is no failure: it yields, and the next run repeats it. One that ran out of time
// failed as any other, so giveUp gets a context that outlives it.
func (m *StepExecution) afterFailure(ctx context.Context, err error, attempt jobrun.Attempt, giveUp func(context.Context) error) jobrun.Outcome {
	if errors.Is(ctx.Err(), context.Canceled) {
		return jobrun.Outcome{Err: err, Yield: true}
	}
	return outboundmessages.AfterFailure(err, attempt, outboundmessages.FailureOutcome, func() error {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), giveUpTimeout)
		defer cancel()
		return giveUp(ctx)
	})
}

// giveUp ends the Enrollment `failed` on the Step at, whose last attempt failed: no other job stands
// behind it, so left `active` it would stand there for good. sent is what the Step's message came to,
// the zero Result for none: an Enrollment whose message went out or may have (ADR 0245) moves on
// instead, as after any such send. An Enrollment that can no longer take the Step stays as it is.
func (m *StepExecution) giveUp(ctx context.Context, s *ent.Scoped, at runPosition, sent outboundmessages.Result) error {
	mv, on := movePast(sent)
	if !on {
		return quiet(m.failIn(ctx, s, at, failure{}))
	}
	ctx, run, version, err := m.standing(ctx, s, at.runID, at.step)
	if err != nil || run == nil {
		return err
	}
	return m.advance(ctx, s, at.runID, place{index: version.index, step: at.step}, mv)
}
