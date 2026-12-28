package automations

import (
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/deferralcause"
	"github.com/getsphericon/sphericon/internal/vocabulary/deliverystate"
	"github.com/getsphericon/sphericon/internal/vocabulary/runstate"
)

// TimelineStep is the record of a reached Step, without any of the data its Branch tested.
type TimelineStep struct {
	StepID         automationstep.ID
	Kind           automationstep.Kind
	ReachedAt      time.Time
	LeftAt         *time.Time
	DueAt          *time.Time
	WentOn         *automationstep.WentOn
	PathID         *automationstep.ID
	BranchOutcomes map[string]conditiontree.Truth
	Outcome        *automationstep.Outcome
	// MessageState is where a send Step's message is.
	MessageState *deliverystate.State
	// SkipReason is why the Step, or its message, was skipped.
	SkipReason *automationstep.SkipReason
	// Failure is why the Step's message failed, in the provider's or the renderer's words.
	Failure *string
	// HTTPFailure is why an HTTP step failed the Enrollment.
	HTTPFailure        *runstate.FailureKind
	HTTPStatus         *int32
	DeferredSince      *time.Time
	DeferralCause      *deferralcause.Cause
	RetryAt            *time.Time
	TargetAutomationID *int64
	EntryVerdict       *EntryVerdict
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
			StepID: record.StepID, Kind: step.Kind(), ReachedAt: record.ReachedAt,
			LeftAt: record.LeftAt, DueAt: record.DueAt, WentOn: record.WentOn,
			PathID: record.PathID, BranchOutcomes: branchOutcomes(record.PathOutcomes),
			Outcome: record.Outcome, SkipReason: record.SkipReason, HTTPStatus: record.HTTPStatus,
		}
		switch payload := step.Payload.(type) {
		case automationstep.SetField:
			t.Field = &payload.Field
		case automationstep.Enroll:
			t.TargetAutomationID = &payload.AutomationID
			if record.Outcome != nil {
				t.EntryVerdict = new(EntryEnrolled)
				if record.SkipReason != nil {
					t.EntryVerdict = new(EntrySkipped)
				}
			}
		default: // the record says all there is to show of any other Step
		}
		if record.Effect != nil {
			t.FieldValue = record.Effect.FieldValue
			t.RecipientIDs, t.Notification = record.Effect.RecipientIDs, record.Effect.Notification
		}
		if t.PathID == nil {
			t.PathID = record.DecidedPathID
		}
		if message := messages[record.StepID]; message != nil {
			t.MessageState, t.Failure = &message.DeliveryState, message.Failure
			if message.SkippedReason != nil {
				t.SkipReason = new(sendSkip(*message.SkippedReason))
			}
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
				t.HTTPFailure = run.FailureKind
			}
		}
		out = append(out, t)
	}
	return out
}

func branchOutcomes(outcomes map[automationstep.ID]conditiontree.Truth) map[string]conditiontree.Truth {
	if outcomes == nil {
		return nil
	}
	return lo.MapKeys(outcomes, func(_ conditiontree.Truth, id automationstep.ID) string { return id.String() })
}
