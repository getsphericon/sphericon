package eventsourceintake

import (
	"context"
	"iter"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/infra/eventintake"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// SampleDelivery records adapter outcomes without resolving identity or applying any live operation.
func (*UseCase) SampleDelivery(ctx context.Context, s *ent.Scoped, attempt events.TrackingRequest, items iter.Seq2[Item, error]) error {
	parsedOrIgnored := false
	for item, decodeErr := range items {
		attempt.Call = item.Call
		result := events.AttemptResult{Outcome: events.TrackingTestParsed, Reason: item.Message.Reason}
		switch {
		case decodeErr != nil:
			result.Outcome = events.TrackingTestRejected
			result.Reason = validation.Message(decodeErr)
		case item.Message.Kind == Refusal:
			result.Outcome = events.TrackingTestRejected
		case item.Message.Kind == Ignore:
			result.Outcome = events.TrackingTestIgnored
		}
		if _, err := attempt.BeginAttempts(ctx, s, []map[string]any{item.Payload}, result); err != nil {
			return err
		}
		if decodeErr != nil {
			return decodeErr
		}
		parsedOrIgnored = parsedOrIgnored || result.Outcome != events.TrackingTestRejected
	}
	if !parsedOrIgnored {
		return eventintake.Reject("No sample messages could be parsed")
	}
	return nil
}
