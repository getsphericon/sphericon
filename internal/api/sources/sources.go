// Package sources is the intake of the Event sources (ADR 0236), a driver beside the API surfaces
// like the Ingest hook (ADR 0111): `POST /sources/segment` and `POST /sources/rudderstack`, each the
// webhook destination of a customer data platform, which sends one message of the Segment spec per
// request with the Event source's Key as `Authorization: Bearer`. It is not a TypeSpec surface: the
// body is the platforms' format, free-form and varying by `type`, and is not sphericon's contract to
// document.
//
// A request is authenticated first (a failed-auth block, the Key, the Workspace's budget of the
// Event sources: auth.EventSourceSecurity), then its body is read by the one parser of the spec
// (kernel/segmentspec) and handed to the use case that records it (usecase/eventsourceintake). What
// differs between platforms is a platform's own handler (platform.go); the answers follow the
// platforms' retries: 2xx for a message stored, deduplicated or ignored, 401 for a Key that does not
// match, 400 with its reason for a message that can never be valid, 429 over a budget and 5xx only
// for a failure of ours. Every request after the Key is a tracking attempt in Live Events under its
// platform; the Authorization header is never stored.
package sources

import (
	"errors"
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/oklog/ulid/v2"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/api/problem"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/kernel/segmentspec"
	"github.com/getsphericon/sphericon/internal/kernel/trackingintake"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/usecase/eventsourceintake"
)

// Live Events' outcomes of a request through an Event source.
const (
	outcomePending   = "pending"
	outcomeAccepted  = "accepted"
	outcomeDuplicate = "duplicate"
	outcomeRejected  = "rejected"
	outcomeIgnored   = "ignored"
)

// New is the handler of the Event sources' paths.
func New(keys *auth.EventSourceSecurity, intake *eventsourceintake.UseCase, now func() time.Time) http.Handler {
	h := &handler{keys: keys, intake: intake, now: now}
	mux := http.NewServeMux()
	for _, p := range []platform{segment{}, rudderstack{}} {
		mux.HandleFunc(http.MethodPost+" "+paths.Sources+p.name(), func(w http.ResponseWriter, r *http.Request) { h.serve(p, w, r) })
	}
	return mux
}

type handler struct {
	keys   *auth.EventSourceSecurity
	intake *eventsourceintake.UseCase
	now    func() time.Time
}

func (h *handler) serve(p platform, w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	authorization := r.Header.Get("Authorization")
	authed, err := h.keys.Authenticate(ctx, p.platform(), authorization)
	if err != nil {
		problem.ErrorHandler(ctx, w, r, err)
		return
	}
	s := authed.Scoped
	attempt := events.TrackingRequest{ID: ulid.Make().String(), Source: p.name(), Received: h.now()}
	attempt.OmitCredentials(auth.Bearer(authorization))

	body, err := io.ReadAll(r.Body)
	if err != nil {
		h.record(r, s, &attempt, nil, outcomeRejected, "Could not read the request body")
		problem.ErrorHandler(ctx, w, r, err)
		return
	}
	message, err := p.message(body)
	if err != nil {
		reason := err.Error()
		if refusal, ok := errors.AsType[*segmentspec.Error](err); ok {
			reason = refusal.Reason
			problem.WriteDetail(ctx, w, http.StatusBadRequest, reason)
		} else {
			problem.ErrorHandler(ctx, w, r, err)
		}
		h.record(r, s, &attempt, item(message, body), outcomeRejected, reason)
		return
	}

	// Live Events shows an identify as an Identify attempt, as it does on the other doors.
	attempt.Identify = message.Type == segmentspec.TypeIdentify
	rows := h.record(r, s, &attempt, item(message, body), outcomePending, "")
	ctx, observation := trackingintake.Observe(ctx, 1)
	result, err := h.intake.Receive(trackingintake.At(ctx, 0), s, eventsourceintake.Input{SourceID: authed.Source.ID, ServerOnly: authed.Source.ServerOnly, Message: message})
	settled := events.AttemptResult{Outcome: outcomeAccepted, Verification: observation.Verification, ContactID: observation.Items[0].ContactID}
	switch {
	case err != nil:
		settled.Outcome, settled.Reason = outcomeRejected, "Tracking request failed"
		if shown, ok := validation.Shown(err); ok {
			settled.Reason = shown
		}
	case result.Outcome == eventsourceintake.Ignored:
		settled.Outcome, settled.Reason = outcomeIgnored, result.Reason
	case observation.Items[0].Duplicate:
		settled.Outcome = outcomeDuplicate
	}
	for _, row := range rows {
		if finishErr := attempt.FinishAttempt(ctx, s, row, settled); finishErr != nil {
			slog.WarnContext(ctx, "could not finish tracking attempt", "request_id", attempt.ID)
		}
	}
	if err != nil {
		problem.ErrorHandler(ctx, w, r, err)
		return
	}
	w.WriteHeader(http.StatusOK)
}

// record stores the request as a tracking attempt with outcome; a failure to store it is logged and
// never fails the request, as on the other doors.
func (h *handler) record(r *http.Request, s *ent.Scoped, attempt *events.TrackingRequest, payload map[string]any, outcome, reason string) []*ent.TrackingAttempt {
	rows, err := attempt.BeginAttempts(r.Context(), s, []map[string]any{payload}, events.AttemptResult{Outcome: outcome, Reason: reason})
	if err != nil {
		slog.WarnContext(r.Context(), "could not store tracking attempts", "request_id", attempt.ID)
		return nil
	}
	return rows
}
