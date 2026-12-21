package jobs

import (
	"context"

	"github.com/riverqueue/river"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules"
	"github.com/getsphericon/sphericon/internal/infra/webhook"
)

// RunRuleHTTPWorker makes the call of an http Action (sealed URL, headers and secret, signed
// Standard Webhooks, the same SSRF-hardened client as an Automation's HTTP step), rendered for
// the Contact and the Event that fired the Rule, and records how it ended on the Firing.
type RunRuleHTTPWorker struct {
	hookRetries[rules.HTTPArgs]

	ent *ent.Unscoped
	mod *rules.HTTPExecution
}

// NewRunRuleHTTPWorker builds the worker that runs a Firing's HTTP Action through the Rules
// module, which holds the protected HTTP client and the Instance clock, spreading its retries by
// jitter.
func NewRunRuleHTTPWorker(unscoped *ent.Unscoped, mod *rules.HTTPExecution, jitter webhook.HookJitter) *RunRuleHTTPWorker {
	return &RunRuleHTTPWorker{jitter: jitter, ent: unscoped, mod: mod}
}

func (w *RunRuleHTTPWorker) Work(ctx context.Context, job *river.Job[rules.HTTPArgs]) error {
	// Job entry point (ADR 0017): the scope is built from the Workspace of the loaded Firing.
	s, err := firingScope(ctx, w.ent, job.Args.FiringID)
	if err != nil || s == nil {
		return err
	}
	decision, err := w.mod.ExecuteHTTP(ctx, s, rules.ExecuteHTTPInput{FiringID: job.Args.FiringID, Index: job.Args.Index, Attempt: attemptOf(job.JobRow)})
	if err != nil {
		return err
	}
	return riverResult(decision)
}
