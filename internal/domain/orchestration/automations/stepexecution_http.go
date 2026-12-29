package automations

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/infra/httpcall"
	"github.com/getsphericon/sphericon/internal/infra/webhook"
	"github.com/getsphericon/sphericon/internal/kernel/jobrun"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/runstate"
)

// HTTPStepExecution delivers HTTP calls for Enrollments and advances their Steps.
type HTTPStepExecution struct {
	steps  *StepExecution
	cipher *secrets.Cipher
	client webhook.Doer
}

func NewHTTPStepExecution(steps *StepExecution, cipher *secrets.Cipher, client webhook.Doer) *HTTPStepExecution {
	return &HTTPStepExecution{steps: steps, cipher: cipher, client: client}
}

// ExecuteHTTPInput is one attempt at the call of an HTTP step: the Enrollment, the id of the Step
// it is expected to stand on, and the queue's attempt data.
type ExecuteHTTPInput struct {
	RunID   int64
	StepID  automationstep.ID
	Attempt jobrun.Attempt
}

// ExecuteHTTP makes one attempt at the call of an HTTP Step and tells its job what next
// (jobrun.Outcome): zero for completed or stale work. A final failure of the call is recorded on the
// Enrollment before it returns a Cancel or the Err of the last attempt. A failure of ours around the
// call spends an attempt; when no attempt follows it, it ends the Enrollment too
// (StepExecution.giveUp). The call runs under the Enrollment's exit fence; an accepted request whose
// advancement fails can be repeated, so external delivery is not exactly-once.
func (m *HTTPStepExecution) ExecuteHTTP(ctx context.Context, s *ent.Scoped, in ExecuteHTTPInput) jobrun.Outcome {
	out, err := m.attempt(ctx, s, in)
	if err == nil {
		return out
	}
	return m.steps.out.AfterFailure(ctx, outboundmessages.FailedAttempt{Err: err, Attempt: in.Attempt, OutcomeOf: outboundmessages.FailureOutcome, GiveUp: func(ctx context.Context) error {
		return m.steps.giveUp(ctx, s, runPosition{runID: in.RunID, step: in.StepID}, outboundmessages.Result{})
	}})
}

// attempt is the attempt of ExecuteHTTP: the error is a failure of ours around the call, which
// ExecuteHTTP turns into the Outcome.
func (m *HTTPStepExecution) attempt(ctx context.Context, s *ent.Scoped, in ExecuteHTTPInput) (jobrun.Outcome, error) {
	step, attempt := in.StepID, in.Attempt
	ctx, run, version, err := m.steps.standing(ctx, s, in.RunID, step)
	if err != nil || run == nil {
		return jobrun.Outcome{}, err
	}
	st, ok := version.index.Step(step)
	if !ok {
		return jobrun.Outcome{}, nil
	}
	call, ok := st.Payload.(automationstep.HTTP)
	if !ok {
		return jobrun.Outcome{}, nil
	}
	c, err := s.Contact().Get(ctx, run.ContactID)
	if ent.IsNotFound(err) {
		return jobrun.Outcome{}, nil
	}
	if err != nil {
		return jobrun.Outcome{}, err
	}
	opened, err := httpcall.Open(m.cipher, call.Call)
	if err != nil {
		return jobrun.Outcome{}, err
	}
	kept, err := keptOn(ctx, s, run.ID, version.index)
	if err != nil {
		return jobrun.Outcome{}, err
	}
	body, err := renderBody(call.Body, c, run, kept)
	if err != nil {
		return m.failHTTP(ctx, s, runPosition{runID: run.ID, step: step}, failure{Kind: runstate.FailureKindInvalidBody}, jobrun.Outcome{Cancel: err})
	}
	// The run and the id of the Step the Enrollment stands on, which every version keeps
	// (ADR 0122).
	webhookID := fmt.Sprintf("automation_%d_%s", run.ID, step)
	// An exit committed before this fence prevents the call; an exit during it waits until
	// the call returns. Release it before the lifecycle move, which takes the row's write lock.
	var answer webhook.Answer
	sendErr := m.steps.fence(ctx, s, run.ID, func(ctx context.Context, _ outboundmessages.Pause) error {
		var err error
		answer, err = webhook.Exchange(ctx, m.client, webhook.Call{
			URL: opened.URL, Secret: opened.Secret, Headers: opened.Headers, Body: []byte(body), At: m.steps.now(),
			ID: webhookID,
		})
		return err
	})
	if stale(sendErr) {
		return jobrun.Outcome{}, nil
	}
	if sendErr == nil {
		// The response is kept on the Step's record for the Steps after it (ADR 0161).
		return jobrun.Outcome{}, m.steps.advance(ctx, s, run.ID, place{index: version.index, step: step}, stepMove{response: keptAnswer(answer)})
	}
	if interrupted, cause := jobrun.Interrupted(ctx, sendErr); interrupted {
		return jobrun.Outcome{}, cause
	}
	webhook.LogFailure(ctx, sendErr, slog.String("webhook_id", webhookID), slog.Int("attempt", attempt.Number))
	decision := httpcall.OneOff.Decide(sendErr, attempt, m.steps.now())
	if decision.Outcome != httpcall.GiveUp {
		return decision.JobOutcome(sendErr), nil
	}
	return m.failHTTP(ctx, s, runPosition{runID: run.ID, step: step}, failureOfDelivery(sendErr), decision.JobOutcome(sendErr))
}

func (m *HTTPStepExecution) failHTTP(ctx context.Context, s *ent.Scoped, at runPosition, f failure, decision jobrun.Outcome) (jobrun.Outcome, error) {
	if err := quiet(m.steps.failIn(ctx, s, at, f)); err != nil {
		return jobrun.Outcome{}, err
	}
	return decision, nil
}
