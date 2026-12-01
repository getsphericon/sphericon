package automations

import (
	"context"
	"fmt"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/httpcall"
	"github.com/getsphericon/sphericon/internal/infra/webhook"
	"github.com/getsphericon/sphericon/internal/kernel/automationstep"
	"github.com/getsphericon/sphericon/internal/kernel/jobrun"
)

// ExecuteHTTPInput is one attempt at the call of an HTTP step: the Enrollment, the id of the Step
// it is expected to stand on, and the queue's attempt data.
type ExecuteHTTPInput struct {
	RunID   int64
	StepID  automationstep.ID
	Attempt jobrun.Attempt
}

// ExecuteHTTP selects the pinned Step, renders and executes its protected call under the
// Enrollment's exit fence, then advances or fails the Enrollment. The adapter supplies only the
// Workspace scope and the ordinary attempt data. An accepted request whose advancement fails can
// be repeated; external delivery is not exactly-once.
// ExecuteHTTP makes one attempt at the call of an HTTP Step and tells its job what next
// (jobrun.Outcome): zero for completed or stale work. A final failure is recorded on the
// Enrollment before it returns a Cancel or the Err of the last attempt.
func (m *StepExecution) ExecuteHTTP(ctx context.Context, s *ent.Scoped, in ExecuteHTTPInput) (jobrun.Outcome, error) {
	step, attempt := in.StepID, in.Attempt
	run, err := s.AutomationRun().Get(ctx, in.RunID)
	if ent.IsNotFound(err) {
		return jobrun.Outcome{}, nil
	}
	if err != nil {
		return jobrun.Outcome{}, err
	}
	// What the move publishes carries the Enrollment's chain (ADR 0127).
	ctx = events.PassingThrough(ctx, run.Chain...)
	if live, err := isActive(ctx, s, run.ID); err != nil {
		return jobrun.Outcome{}, err
	} else if !live || lo.FromPtr(run.CurrentStepID) != step {
		return jobrun.Outcome{}, nil
	}
	version, err := m.trees.of(ctx, s, run.VersionID)
	if err != nil {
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
		return m.failHTTP(ctx, s, run.ID, failure{Kind: automationrun.FailureKindInvalidBody}, jobrun.Outcome{Cancel: err})
	}
	// An exit committed before this fence prevents the call; an exit during it waits until
	// the call returns. Release it before the lifecycle move, which takes the row's write lock.
	var answer webhook.Answer
	sendErr := m.fence(ctx, s, run.ID, func(ctx context.Context) error {
		var err error
		answer, err = webhook.Exchange(ctx, m.client, webhook.Call{
			URL: opened.URL, Secret: opened.Secret, Headers: opened.Headers, Body: []byte(body), At: m.now(),
			// The run and the id of the Step the Enrollment stands on, which every version keeps
			// (ADR 0122).
			ID: fmt.Sprintf("automation_%d_%s", run.ID, step),
		})
		return err
	})
	if stale(sendErr) {
		return jobrun.Outcome{}, nil
	}
	if sendErr == nil {
		// The response is kept on the Step's record for the Steps after it (ADR 0161).
		return jobrun.Outcome{}, m.advance(ctx, s, run.ID, place{index: version.index, step: step}, stepMove{response: keptAnswer(answer)})
	}
	decision := httpcall.OneOff.Decide(sendErr, attempt, m.now())
	switch {
	case decision.Outcome == httpcall.Wait:
		return jobrun.Outcome{Wait: decision.Wait}, nil
	case decision.Outcome == httpcall.Retry:
		return jobrun.Outcome{Err: sendErr}, nil
	case decision.Reason == httpcall.AttemptsExhausted:
		// The last attempt fails as an ordinary one, and the queue ends it as exhausted.
		return m.failHTTP(ctx, s, run.ID, failureOfDelivery(sendErr), jobrun.Outcome{Err: sendErr})
	}
	return m.failHTTP(ctx, s, run.ID, failureOfDelivery(sendErr), jobrun.Outcome{Cancel: sendErr})
}

func (m *StepExecution) failHTTP(ctx context.Context, s *ent.Scoped, runID int64, f failure, decision jobrun.Outcome) (jobrun.Outcome, error) {
	if err := quiet(m.failIn(ctx, s, runID, f)); err != nil {
		return jobrun.Outcome{}, err
	}
	return decision, nil
}
