package eventsourceintake

import (
	"context"
	"errors"
	"iter"
	"log/slog"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventsources"
	"github.com/getsphericon/sphericon/internal/infra/eventintake"
	"github.com/getsphericon/sphericon/internal/infra/trackingattempts"
	"github.com/getsphericon/sphericon/internal/kernel/batch"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/trackingintake"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/trackingcall"
)

// Item is a normalized operation and the data Live Events records for it.
type Item struct {
	Message Message
	Call    trackingcall.Call
	Payload map[string]any
}

// delivery is one authenticated Event source request.
type delivery struct {
	Input    *ent.EventSourceInput
	Platform eventsources.Platform
	KeyID    int64
	Attempt  trackingattempts.Request
	Items    iter.Seq2[Item, error]
}

// receiveDelivery settles each item in input order. A temporary failure stops
// the delivery, leaving prior effects committed and available for replay. A sender
// waits for the answer, so the items are done in the request's time as a batch's are
// (batch.Deadline): none is started once it ends, and one it cut off (batch.CutOff) ends the
// delivery as batch.OutOfTime answers.
func (u *Messages) receiveDelivery(ctx context.Context, s *scoped.Scoped, d delivery) (Answer, error) {
	var firstRefusal error
	accepted := false
	itemsCtx, cancel := batch.Deadline(ctx)
	defer cancel()
	for item, decodeErr := range d.Items {
		if itemsCtx.Err() != nil {
			return Answer{}, batch.OutOfTime(ctx)
		}
		if decodeErr != nil || item.Message.Kind == Ignore || item.Message.Kind == Refusal {
			if err := u.checkAdmission(itemsCtx, s, d.input(item)); err != nil {
				if batch.CutOff(itemsCtx, err) {
					return Answer{}, batch.OutOfTime(ctx)
				}
				return Answer{}, err
			}
		}
		d.Attempt.Call = item.Call
		err := u.receiveItem(ctx, itemsCtx, s, &d, item, decodeErr)
		if err == nil {
			accepted = true
			continue
		}
		if eventsources.IsAdmissionRefusal(err) || !validation.IsRefusal(err) {
			if batch.CutOff(itemsCtx, err) {
				return Answer{}, batch.OutOfTime(ctx)
			}
			return Answer{}, err
		}
		if refused, ok := errors.AsType[*validation.RefusalError](err); ok && refused.Kind() == validation.KindUnavailable {
			return Answer{}, err
		}
		if firstRefusal == nil {
			firstRefusal = err
		}
	}
	if accepted {
		return Answer{}, nil
	}
	return Answer{Refusal: firstRefusal}, nil
}

func (d *delivery) input(item Item) Input {
	return Input{SourceInput: d.Input, Platform: d.Platform, KeyID: d.KeyID, Message: item.Message, Call: item.Call}
}

// receiveItem applies one item of d under itemsCtx and records it under ctx, the request's own,
// which outlasts the time of the items.
func (u *Messages) receiveItem(ctx, itemsCtx context.Context, s *scoped.Scoped, d *delivery, item Item, decodeErr error) error {
	in, attempt := d.input(item), &d.Attempt
	rows, err := attempt.Begin(ctx, s, []map[string]any{item.Payload}, trackingattempts.Result{Outcome: trackingattempts.OutcomePending})
	if err != nil {
		slog.WarnContext(ctx, "could not store tracking attempts", "request_id", attempt.ID)
	}
	intakeCtx, observation := trackingintake.Observe(itemsCtx, 1)
	var result Result
	err = decodeErr
	if err == nil {
		result, err = u.receive(trackingintake.At(intakeCtx, 0), s, in)
	}
	observed := observation.Items[0]
	settled := trackingattempts.Result{Outcome: trackingattempts.OutcomeAccepted, Verification: observation.Verification, ContactID: observed.ContactID}
	switch {
	case err != nil:
		// Intake can observe a Contact whose creation rolled back with the item.
		settled.ContactID = 0
		settled.Outcome, settled.Reason = trackingattempts.OutcomeRejected, i18n.T(i18n.ErrorsLiveRequestFailed, nil)
		if shown, ok := validation.Shown(err); ok {
			settled.Reason = shown
		}
		// The refusal answers the sender with the adapter's reason; Live events keep the app's words.
		if in.Message.Kind == Refusal {
			settled.Reason = validation.Message(eventintake.Reject(in.Message.Why))
		}
	case result.Outcome == Ignored:
		settled.Outcome, settled.Reason = trackingattempts.OutcomeIgnored, result.Reason
	case observed.IgnoredReason != "":
		settled.Outcome, settled.Reason = trackingattempts.OutcomeIgnored, observed.IgnoredReason
	case observed.Duplicate:
		settled.Outcome = trackingattempts.OutcomeDuplicate
	default:
		settled.Reason = result.Reason
	}
	// Record delivery after intake settles so a financial Event ignored by its order rules
	// leaves live activity unchanged. A failure to record activity cannot undo an applied item.
	if settled.Outcome == trackingattempts.OutcomeAccepted || settled.Outcome == trackingattempts.OutcomeDuplicate {
		if deliveryErr := u.sources.RecordDelivery(ctx, s, in.SourceInput); deliveryErr != nil {
			slog.WarnContext(ctx, "could not record the delivery of an Event source", "event_source_input_id", in.SourceInput.ID, "error", deliveryErr)
		}
	}
	finished := make([]trackingattempts.Settlement, len(rows))
	for i, row := range rows {
		finished[i] = trackingattempts.Settlement{Row: row, Result: settled}
	}
	if finishErr := attempt.Finish(ctx, s, finished); finishErr != nil {
		slog.WarnContext(ctx, "could not finish tracking attempt", "request_id", attempt.ID, "attempts", len(finished), "error", finishErr)
	}
	return err
}
