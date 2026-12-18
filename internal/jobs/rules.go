package jobs

import (
	"context"
	"errors"
	"time"

	"github.com/riverqueue/river"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/usecase/unsubscriberecording"
)

// EvaluateRulesArgs is the evaluation of one Event against the Workspace's Rules (ADR 0054): the
// Rules consumer queues it, like the Automations consumer queues EvaluateTriggerArgs.
type EvaluateRulesArgs struct {
	jobkind.Workspace

	ContactID  int64          `json:"contact_id"`
	Action     string         `json:"action"`
	SourceID   string         `json:"source_id"`
	RecordedAt time.Time      `json:"recorded_at"`
	Properties map[string]any `json:"properties,omitempty"`
}

func (EvaluateRulesArgs) Kind() string { return jobkind.RuleEvaluate.Kind }

// InsertOpts puts the evaluation, a consumer's job, in the events queue (ADR 0101).
func (EvaluateRulesArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{Queue: events.QueueEvents}
}

// EvaluateRulesWorker loads the Contact and hands the Event to the Rule module, which writes a
// Firing and queues its Actions job for every Rule that fires.
type EvaluateRulesWorker struct {
	river.WorkerDefaults[EvaluateRulesArgs]

	ent *ent.Unscoped
	mod *rules.Module
}

// NewEvaluateRulesWorker builds the worker that hands an Event of a Contact to the Rules
// (rules.Module.Evaluate) over the Unscoped the job entry point scopes from.
func NewEvaluateRulesWorker(unscoped *ent.Unscoped, mod *rules.Module) *EvaluateRulesWorker {
	return &EvaluateRulesWorker{ent: unscoped, mod: mod}
}

func (w *EvaluateRulesWorker) Work(ctx context.Context, job *river.Job[EvaluateRulesArgs]) error {
	// Job entry point (ADR 0017): the scope is built from the loaded Contact's Workspace, not
	// from the job argument. A Contact erased since the Event was recorded fires nothing.
	s, err := contactScope(ctx, w.ent, job.Args.ContactID, job.Args.WorkspaceID)
	if err != nil || s == nil {
		return err
	}
	row, err := s.Event().Query().Where(
		event.SourceID(job.Args.SourceID),
		event.Action(job.Args.Action),
		event.ContactID(job.Args.ContactID),
		event.LinkedOnRecording(true),
		event.RuleCaused(false),
		event.SendLocked(false),
		events.Live(), events.HumanOnly(),
	).Only(ctx)
	if ent.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	_, err = w.mod.Evaluate(ctx, s, rules.Event{
		RowID:      row.ID,
		ContactID:  job.Args.ContactID,
		Action:     row.Action,
		SourceID:   job.Args.SourceID,
		RecordedAt: job.Args.RecordedAt,
		Properties: events.BoundedProperties(row.Properties),
	})
	return err
}

// RunRuleActionsWorker runs a Firing's Actions (rules.Runner.Run), its Enroll Actions through the
// Step execution.
type RunRuleActionsWorker struct {
	river.WorkerDefaults[rules.ActionsArgs]

	ent    *ent.Unscoped
	runner *rules.Runner
}

// NewRunRuleActionsWorker builds the worker that runs the Firings of mod (rules.Runner.Run),
// enrolling through steps (RuleEnroller) and recording opt-outs through unsubscribes (RuleOptOuter).
func NewRunRuleActionsWorker(unscoped *ent.Unscoped, mod *rules.Module, steps *automations.StepExecution, unsubscribes *unsubscriberecording.UseCase) *RunRuleActionsWorker {
	return &RunRuleActionsWorker{ent: unscoped, runner: rules.NewRunner(mod, RuleEnroller(steps), RuleOptOuter(unsubscribes))}
}

func (w *RunRuleActionsWorker) Work(ctx context.Context, job *river.Job[rules.ActionsArgs]) error {
	// Job entry point (ADR 0017): the scope is built from the Workspace of the loaded Firing.
	s, err := firingScope(ctx, w.ent, job.Args.FiringID)
	if err != nil || s == nil {
		return err
	}
	return w.runner.Run(ctx, s, job.Args.FiringID)
}

// RuleEnroller is the Enroller of a Rule's Enroll Actions (rules.Enroller): the Automations import
// the Rules, so the job runner hands their Step execution to the Rules' Runner.
func RuleEnroller(steps *automations.StepExecution) rules.Enroller {
	return ruleEnroller{steps: steps}
}

// ruleEnroller enrolls the Contact in an Automation through the same Enrollment an Automation's
// trigger uses: by its entry checks and Entry policy, fenced (ADR 0046, ADR 0127), beginning when
// the Event the Rule fired on occurred (automations.StepExecution.EnrollOnRule). The Enrollment
// decides under its lock whether the Automation may enroll anybody; the Rule module maps its
// refusal to the Action's Result. An entry the checks refuse is no Enrollment, with the reason they
// recorded, and so is a Firing run again whose Enrollment is there already. The Enrollment and the
// job that starts stepping it commit together, so a retry never finds an enrolled Contact whose run
// never started.
type ruleEnroller struct {
	steps *automations.StepExecution
}

func (e ruleEnroller) Enroll(ctx context.Context, s *ent.Scoped, in rules.EnrollInput) (rules.Enrollment, error) {
	// The Automations the chain of the Event the Rule fired on passed through ride in the job's
	// metadata (events.JobCorrelation): the entry skips one that names the Automation (ADR 0127).
	made, err := e.steps.EnrollOnRule(ctx, s, automations.EnrollOnRuleInput{
		AutomationID: in.AutomationID, ContactID: in.ContactID, FiringID: in.FiringID, SourceID: in.SourceID,
		Chain: events.AutomationsOf(ctx),
	})
	return rules.Enrollment{Enrolled: made.Enrolled, SkipDetail: made.SkipDetail()}, err
}

// RuleOptOuter is the OptOuter of a Rule's Record opt-out Actions (rules.OptOuter): the Rules sit
// below the use case that records an Unsubscribe, so the job runner hands it to the Rules' Runner.
func RuleOptOuter(unsubscribes *unsubscriberecording.UseCase) rules.OptOuter {
	return ruleOptOuter{unsubscribes: unsubscribes}
}

// ruleOptOuter records the opt-out through the use case that records one by hand, as `action`
// (unsubscriberecording.UseCase.OptOutByAction). A Contact with no Destination on the Channel is the
// Action's skip, not a failure.
type ruleOptOuter struct {
	unsubscribes *unsubscriberecording.UseCase
}

func (o ruleOptOuter) OptOut(ctx context.Context, s *ent.Scoped, in rules.OptOutInput) (rules.OptOutOutcome, error) {
	err := o.unsubscribes.OptOutByAction(ctx, s, unsubscriberecording.ActionOptOutInput{ContactID: in.ContactID, Channel: in.Channel, Source: in.Source})
	if errors.Is(err, unsubscriberecording.ErrNoDestination) {
		return rules.OptOutOutcome{NoDestination: true}, nil
	}
	return rules.OptOutOutcome{}, err
}
