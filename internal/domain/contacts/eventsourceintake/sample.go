package eventsourceintake

import (
	"context"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/infra/eventintake"
	"github.com/getsphericon/sphericon/internal/infra/trackingattempts"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// sampleDelivery records adapter outcomes without resolving identity or applying any live operation.
func (*Messages) sampleDelivery(ctx context.Context, s *scoped.Scoped, d delivery) error {
	parsedOrIgnored := false
	for item, decodeErr := range d.Items {
		d.Attempt.Call = item.Call
		result := trackingattempts.Result{Outcome: trackingattempts.OutcomeTestParsed}
		switch {
		case decodeErr != nil:
			result.Outcome = trackingattempts.OutcomeTestRejected
			result.Reason = validation.Message(decodeErr)
		case item.Message.Kind == Refusal:
			result.Outcome = trackingattempts.OutcomeTestRejected
			result.Reason = item.Message.Why.In(i18n.Instance())
		case item.Message.Kind == Ignore:
			result.Outcome = trackingattempts.OutcomeTestIgnored
			result.Reason = item.Message.Why.In(i18n.Instance())
		}
		if _, err := d.Attempt.Begin(ctx, s, []map[string]any{item.Payload}, result); err != nil {
			return err
		}
		if decodeErr != nil {
			return decodeErr
		}
		parsedOrIgnored = parsedOrIgnored || result.Outcome != trackingattempts.OutcomeTestRejected
	}
	if !parsedOrIgnored {
		return eventintake.Reject(i18n.Msg(i18n.ErrorsMessageNoSamples, nil))
	}
	return nil
}
