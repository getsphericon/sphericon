package sources

import (
	"net/http"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/api/problem"
	"github.com/getsphericon/sphericon/internal/infra/eventintake"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/usecase/eventsourceintake"
)

// sampleDelivery reports adapter outcomes before live intake resolves identity or records a message.
func sampleDelivery(w http.ResponseWriter, r *http.Request, s *ent.Scoped, attempt *events.TrackingRequest, results []*v1.EventSourceResult, body []byte) {
	ctx := r.Context()
	parsedOrIgnored := false
	for _, normalized := range results {
		message, decodeErr := toMessage(normalized)
		attempt.Call = callOf(normalized)
		result := events.AttemptResult{Outcome: events.TrackingTestParsed, Reason: message.Reason}
		switch {
		case decodeErr != nil:
			result.Outcome = events.TrackingTestRejected
			result.Reason = validation.Message(errNormalization)
		case message.Kind == eventsourceintake.Refusal:
			result.Outcome = events.TrackingTestRejected
		case message.Kind == eventsourceintake.Ignore:
			result.Outcome = events.TrackingTestIgnored
		}
		if err := recordAttempt(r, s, attempt, item(message, body), result); err != nil {
			problem.ErrorHandler(ctx, w, r, err)
			return
		}
		if decodeErr != nil {
			problem.ErrorHandler(ctx, w, r, errNormalization)
			return
		}
		parsedOrIgnored = parsedOrIgnored || result.Outcome != events.TrackingTestRejected
	}
	if !parsedOrIgnored {
		problem.ErrorHandler(ctx, w, r, eventintake.Reject("No sample messages could be parsed"))
		return
	}
	w.WriteHeader(http.StatusOK)
}
