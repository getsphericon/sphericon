// Package sources is the intake of the Event sources (ADR 0236), a driver beside the API surfaces
// like the Ingest hook (ADR 0111): `POST /sources/segment` and `POST /sources/rudderstack`, each the
// webhook destination of a customer data platform. Send a single message or a batch with the Event
// source's Key as `Authorization: Bearer`. Each adapter defines its platform's body format.
//
// A request is authenticated first (a failed-auth block, the Key, the Workspace's budget of the
// Event sources: auth.EventSourceSecurity), then the adapter normalizes the body. The use case
// applies operations in input order. A request with at least one accepted or ignored operation
// answers 200 once every operation has a final outcome. A wholly invalid request answers 400.
// A temporary failure interrupts processing and returns 5xx for a retry. The handler records
// each processed operation in Live Events and omits the Authorization header.
//
// Append /test-auth to check access and adapter availability, or /test to parse a
// sample. Neither endpoint passes messages to live intake or records live Key use.
package sources

import (
	"fmt"
	"io"
	"iter"
	"log/slog"
	"net/http"
	"time"

	providerexec "github.com/getsphericon/integrations"
	"github.com/oklog/ulid/v2"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/trackingattempt"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/api/problem"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventsources"
	"github.com/getsphericon/sphericon/internal/infra/eventintake"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/applink"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/usecase/eventsourceintake"
	"github.com/getsphericon/sphericon/internal/vocabulary/visitornamespace"
)

// New is the handler of the Event sources' paths.
func New(keys *auth.EventSourceSecurity, intake *eventsourceintake.UseCase, normalizer providerexec.EventSourceNormalizer, now func() time.Time) http.Handler {
	h := &handler{keys: keys, intake: intake, normalizer: normalizer, now: now}
	mux := http.NewServeMux()
	for mode, endpoint := range map[deliveryMode]applink.Endpoint{
		liveDelivery: paths.EventSourceDelivery, testAuthentication: paths.EventSourceTestAuth, testDelivery: paths.EventSourceTestDelivery,
	} {
		mux.HandleFunc(endpoint.Pattern(http.MethodPost), func(w http.ResponseWriter, r *http.Request) {
			platform := r.PathValue("platform")
			if !visitornamespace.ValidPlatformID(platform) {
				http.NotFound(w, r)
				return
			}
			h.serve(platform, mode, w, r)
		})
	}
	return mux
}

type deliveryMode uint8

const (
	liveDelivery deliveryMode = iota
	testAuthentication
	testDelivery
)

type handler struct {
	keys       *auth.EventSourceSecurity
	intake     *eventsourceintake.UseCase
	normalizer providerexec.EventSourceNormalizer
	now        func() time.Time
}

func (h *handler) serve(platform eventsources.Platform, mode deliveryMode, w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	authorization := r.Header.Get("Authorization")
	authed, err := h.keys.Authenticate(ctx, platform, authorization, mode == liveDelivery)
	if err != nil {
		problem.ErrorHandler(ctx, w, r, err)
		return
	}
	if err := eventsources.CheckDelivery(authed.Input); err != nil {
		problem.ErrorHandler(ctx, w, r, err)
		return
	}
	if mode == testAuthentication {
		// An empty probe exercises the same adapter connection without forwarding sender data.
		if _, err := h.normalize(ctx, platform, nil); err != nil {
			problem.ErrorHandler(ctx, w, r, err)
			return
		}
		w.WriteHeader(http.StatusOK)
		return
	}
	s := authed.Scoped
	attempt := events.TrackingRequest{ID: ulid.Make().String(), Source: platform, Received: h.now(),
		EventSourceID: &authed.Source.ID, EventSourceInputID: &authed.Input.ID,
		// A body that is no message names no call: it is recorded as an Event until it is read.
		Call: trackingattempt.CallEvent}
	attempt.OmitCredentials(auth.Bearer(authorization))
	recordRejection := func(payload map[string]any, reason string) {
		outcome := events.TrackingRejected
		if mode == testDelivery {
			outcome = events.TrackingTestRejected
		}
		if err := recordAttempt(r, s, &attempt, payload, events.AttemptResult{Outcome: outcome, Reason: reason}); err != nil {
			slog.WarnContext(ctx, "could not store tracking attempts", "request_id", attempt.ID)
		}
	}
	countUnreadable := func() {
		if mode == liveDelivery {
			h.intake.CountUnreadable(ctx, platform)
		}
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		recordRejection(nil, "Could not read the request body")
		countUnreadable()
		problem.ErrorHandler(ctx, w, r, err)
		return
	}
	results, err := h.normalize(ctx, platform, body)
	if err != nil {
		recordRejection(item(eventsourceintake.Message{}, body), validation.Message(errNormalization))
		problem.ErrorHandler(ctx, w, r, errNormalization)
		return
	}
	if len(results) > providerexec.MaxEventSourceOperations {
		reason := fmt.Sprintf("batch exceeds the limit of %d messages", providerexec.MaxEventSourceOperations)
		recordRejection(nil, reason)
		countUnreadable()
		problem.ErrorHandler(ctx, w, r, eventintake.Reject(reason))
		return
	}
	// A batch is adapter-defined. Use each normalized result for diagnostics rather
	// than copy the envelope, and with it other items' data, into every attempt.
	if len(results) > 1 {
		body = nil
	}
	if mode == liveDelivery && len(results) == 1 && results[0].GetRefusal().GetInvalidBody() {
		reason := results[0].GetRefusal().GetReason()
		attempt.Call = callOf(results[0])
		recordRejection(item(eventsourceintake.Message{}, body), reason)
		countUnreadable()
		problem.ErrorHandler(ctx, w, r, eventintake.Reject(reason))
		return
	}
	items := iter.Seq2[eventsourceintake.Item, error](func(yield func(eventsourceintake.Item, error) bool) {
		for _, normalized := range results {
			message, err := toMessage(normalized)
			if err != nil {
				err = errNormalization
			}
			in := eventsourceintake.Item{Message: message, Call: callOf(normalized), Payload: item(message, body)}
			if !yield(in, err) {
				return
			}
		}
	})
	if mode == testDelivery {
		if err := h.intake.SampleDelivery(ctx, s, attempt, items); err != nil {
			problem.ErrorHandler(ctx, w, r, err)
			return
		}
		w.WriteHeader(http.StatusOK)
		return
	}
	input := eventsourceintake.Delivery{Source: authed.Source, Input: authed.Input, KeyID: authed.KeyID(), Attempt: attempt, Items: items}
	result, err := h.intake.ReceiveDelivery(ctx, s, input)
	if err != nil {
		problem.ErrorHandler(ctx, w, r, err)
		return
	}
	if result.Refusal != nil {
		status, detail := problem.Of(ctx, result.Refusal)
		if status != http.StatusBadRequest {
			detail = problem.Body(http.StatusBadRequest, detail.Detail.Value)
		}
		problem.Write(ctx, w, http.StatusBadRequest, detail)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func recordAttempt(r *http.Request, s *ent.Scoped, attempt *events.TrackingRequest, payload map[string]any, result events.AttemptResult) error {
	_, err := attempt.BeginAttempts(r.Context(), s, []map[string]any{payload}, result)
	return err
}
