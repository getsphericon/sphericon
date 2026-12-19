package eventsourceintake

import (
	"context"
	"errors"
	"iter"
	"log/slog"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventsources"
	"github.com/getsphericon/sphericon/internal/infra/events"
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

// Delivery is one authenticated Event source request.
type Delivery struct {
	Source  *ent.EventSource
	Input   *ent.EventSourceInput
	KeyID   int64
	Attempt events.TrackingRequest
	Items   iter.Seq2[Item, error]
}

// DeliveryResult reports the first permanent refusal if every item was refused.
type DeliveryResult struct {
	Refusal error
}

// ReceiveDelivery settles each item in input order. A temporary failure stops
// the delivery, leaving prior effects committed and available for replay.
func (u *UseCase) ReceiveDelivery(ctx context.Context, s *ent.Scoped, d Delivery) (DeliveryResult, error) {
	var firstRefusal error
	accepted := false
	for item, decodeErr := range d.Items {
		in := Input{Platform: d.Source.Platform, SourceInput: d.Input, KeyID: d.KeyID, Message: item.Message}
		if decodeErr != nil || item.Message.Kind == Ignore || item.Message.Kind == Refusal {
			if err := u.checkAdmission(ctx, s, in); err != nil {
				return DeliveryResult{}, err
			}
		}
		d.Attempt.Call = item.Call
		err := u.receiveItem(ctx, s, in, &d.Attempt, item.Payload, decodeErr)
		if err == nil {
			accepted = true
			continue
		}
		if eventsources.IsAdmissionRefusal(err) || !validation.IsRefusal(err) {
			return DeliveryResult{}, err
		}
		if refused, ok := errors.AsType[*validation.RefusalError](err); ok && refused.Kind() == validation.KindUnavailable {
			return DeliveryResult{}, err
		}
		if firstRefusal == nil {
			firstRefusal = err
		}
	}
	if accepted {
		return DeliveryResult{}, nil
	}
	return DeliveryResult{Refusal: firstRefusal}, nil
}

func (u *UseCase) receiveItem(ctx context.Context, s *ent.Scoped, in Input, attempt *events.TrackingRequest, payload map[string]any, decodeErr error) error {
	rows, err := attempt.BeginAttempts(ctx, s, []map[string]any{payload}, events.AttemptResult{Outcome: events.TrackingPending})
	if err != nil {
		slog.WarnContext(ctx, "could not store tracking attempts", "request_id", attempt.ID)
	}
	ctx, observation := trackingintake.Observe(ctx, 1)
	var result Result
	err = decodeErr
	if err == nil {
		result, err = u.receive(trackingintake.At(ctx, 0), s, in)
	}
	observed := observation.Items[0]
	settled := events.AttemptResult{Outcome: events.TrackingAccepted, Verification: observation.Verification, ContactID: observed.ContactID}
	switch {
	case err != nil:
		// Intake can observe a Contact whose creation rolled back with the item.
		settled.ContactID = 0
		settled.Outcome, settled.Reason = events.TrackingRejected, "Tracking request failed"
		if shown, ok := validation.Shown(err); ok {
			settled.Reason = shown
		}
	case result.Outcome == Ignored:
		settled.Outcome, settled.Reason = events.TrackingIgnored, result.Reason
	case observed.IgnoredReason != "":
		settled.Outcome, settled.Reason = events.TrackingIgnored, observed.IgnoredReason
	case observed.Duplicate:
		settled.Outcome = events.TrackingDuplicate
	default:
		settled.Reason = result.Reason
	}
	// Record delivery after intake settles so a financial Event ignored by its order rules
	// leaves live activity unchanged. A failure to record activity cannot undo an applied item.
	if settled.Outcome == events.TrackingAccepted || settled.Outcome == events.TrackingDuplicate {
		if deliveryErr := u.sources.RecordDelivery(ctx, s, in.SourceInput.ID); deliveryErr != nil {
			slog.WarnContext(ctx, "could not record the delivery of an Event source", "event_source_input_id", in.SourceInput.ID, "error", deliveryErr)
		}
	}
	for _, row := range rows {
		if finishErr := attempt.FinishAttempt(ctx, s, row, settled); finishErr != nil {
			slog.WarnContext(ctx, "could not finish tracking attempt", "request_id", attempt.ID)
		}
	}
	return err
}
