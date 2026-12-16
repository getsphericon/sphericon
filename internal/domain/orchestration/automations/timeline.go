package automations

import (
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/deferralcause"
)

// TimelineStep is the record of a reached Step, without any of the data its Branch tested.
type TimelineStep struct {
	StepID             automationstep.ID
	Kind               string
	ReachedAt          time.Time
	LeftAt             *time.Time
	DueAt              *time.Time
	WentOn             *string
	PathID             *automationstep.ID
	BranchOutcomes     map[string]string
	Outcome            *string
	Reason             *string
	HTTPStatus         *int32
	DeferredSince      *time.Time
	DeferralCause      *deferralcause.Cause
	RetryAt            *time.Time
	TargetAutomationID *int64
	EntryVerdict       *string
	Field              *string
	FieldValue         map[string]any
	RecipientIDs       []int64
	Notification       *string
}

// Timeline reads the Enrollment's reached Steps and their Outbound outcomes.
func Timeline(run *ent.AutomationRun) []TimelineStep {
	if run.Edges.Version == nil {
		return nil
	}
	index := automationstep.NewIndex(run.Edges.Version.Steps)
	messages := make(map[automationstep.ID]*ent.OutboundMessage, len(run.Edges.OutboundMessages))
	for _, message := range run.Edges.OutboundMessages {
		if message.AutomationStepID != nil {
			messages[*message.AutomationStepID] = message
		}
	}
	out := make([]TimelineStep, 0, len(run.Edges.StepRecords))
	for _, record := range run.Edges.StepRecords {
		step, ok := index.Step(record.StepID)
		if !ok {
			continue
		}
		t := TimelineStep{
			StepID: record.StepID, Kind: string(step.Kind()), ReachedAt: record.ReachedAt,
			LeftAt: record.LeftAt, DueAt: record.DueAt, WentOn: stringOf(record.WentOn),
			PathID: record.PathID, BranchOutcomes: branchOutcomes(record.PathOutcomes),
			Outcome: stringOf(record.Outcome), Reason: stringOf(record.SkipReason), HTTPStatus: record.HTTPStatus,
		}
		switch payload := step.Payload.(type) {
		case automationstep.SetField:
			t.Field = &payload.Field
		case automationstep.Enroll:
			t.TargetAutomationID = &payload.AutomationID
			if record.Outcome != nil {
				t.EntryVerdict = t.Reason
				if t.EntryVerdict == nil {
					t.EntryVerdict = new("enrolled")
				}
			}
		}
		if record.Effect != nil {
			t.FieldValue = record.Effect.FieldValue
			t.RecipientIDs, t.Notification = record.Effect.RecipientIDs, record.Effect.Notification
		}
		if t.PathID == nil {
			t.PathID = record.DecidedPathID
		}
		if message := messages[record.StepID]; message != nil {
			t.Outcome = new(string(message.DeliveryState))
			t.Reason = lo.CoalesceOrEmpty(stringOf(message.SkippedReason), message.Failure)
			t.DeferredSince, t.DeferralCause = message.DeferredSince, message.DeferralCause
		}
		if run.CurrentStepID != nil && *run.CurrentStepID == record.StepID {
			if run.DeferredSince != nil {
				t.DeferredSince, t.DeferralCause, t.RetryAt = run.DeferredSince, run.DeferralCause, run.ResumeAt
			}
			if run.FailureKind != nil && step.Kind() == automationstep.KindHTTP {
				if run.FailureStatus != nil {
					t.HTTPStatus = new(narrow.Int32(*run.FailureStatus))
				}
				t.Reason = stringOf(run.FailureKind)
			}
		}
		out = append(out, t)
	}
	return out
}

func stringOf[T ~string](value *T) *string {
	if value == nil {
		return nil
	}
	return new(string(*value))
}

func branchOutcomes(outcomes map[automationstep.ID]conditiontree.Truth) map[string]string {
	if outcomes == nil {
		return nil
	}
	out := make(map[string]string, len(outcomes))
	for id, truth := range outcomes {
		out[id.String()] = string(truth)
	}
	return out
}
