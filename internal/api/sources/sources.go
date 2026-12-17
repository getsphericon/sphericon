// Package sources is the intake of the Event sources (ADR 0236), a driver beside the API surfaces
// like the Ingest hook (ADR 0111): `POST /sources/segment` and `POST /sources/rudderstack`, each the
// webhook destination of a customer data platform, which sends one message of the Segment spec per
// request with the Event source's Key as `Authorization: Bearer`. It is not a TypeSpec surface: the
// body is the platforms' format, free-form and varying by `type`, and is not sphericon's contract to
// document.
//
// A request is authenticated first (a failed-auth block, the Key, the Workspace's budget of the
// Event sources: auth.EventSourceSecurity), then its body is read by the one parser of the spec
// (kernel/segmentspec) and handed to the use case that records it (usecase/eventsourceintake). The
// answers follow the platforms' retries: 2xx for a message stored, deduplicated or ignored, 401 for a Key that does not
// match, 400 with its reason for a message that can never be valid, 429 over a budget and 5xx only
// for a failure of ours. Every request after the Key is a tracking attempt in Live Events under its
// platform; the Authorization header is never stored.
package sources

import (
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/oklog/ulid/v2"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/trackingattempt"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/api/problem"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventsources"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/kernel/segmentspec"
	"github.com/getsphericon/sphericon/internal/kernel/trackingintake"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/usecase/eventsourceintake"
)

// The Live Events outcomes of a request through an Event source are the contract's.
const (
	outcomePending   = string(siteapi.SiteTrackingOutcomePending)
	outcomeAccepted  = string(siteapi.SiteTrackingOutcomeAccepted)
	outcomeDuplicate = string(siteapi.SiteTrackingOutcomeDuplicate)
	outcomeRejected  = string(siteapi.SiteTrackingOutcomeRejected)
	outcomeIgnored   = string(siteapi.SiteTrackingOutcomeIgnored)
)

// New is the handler of the Event sources' paths.
func New(keys *auth.EventSourceSecurity, intake *eventsourceintake.UseCase, now func() time.Time) http.Handler {
	h := &handler{keys: keys, intake: intake, now: now}
	mux := http.NewServeMux()
	// Both platforms speak the Segment spec, which one parser reads; a quirk of a platform (how it
	// batches, retries or names its time) is a branch of serve on the platform.
	for _, name := range eventsources.Platform("").Values() {
		platform := eventsources.Platform(name)
		mux.HandleFunc(http.MethodPost+" "+paths.Sources+name, func(w http.ResponseWriter, r *http.Request) { h.serve(platform, w, r) })
	}
	return mux
}

type handler struct {
	keys   *auth.EventSourceSecurity
	intake *eventsourceintake.UseCase
	now    func() time.Time
}

func (h *handler) serve(platform eventsources.Platform, w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	authorization := r.Header.Get("Authorization")
	authed, err := h.keys.Authenticate(ctx, platform, authorization)
	if err != nil {
		problem.ErrorHandler(ctx, w, r, err)
		return
	}
	s := authed.Scoped
	attempt := events.TrackingRequest{ID: ulid.Make().String(), Source: string(platform), Received: h.now(), EventSourceID: &authed.Source.ID,
		// A body that is no message names no call: it is recorded as an Event until it is read.
		Call: trackingattempt.CallEvent}
	attempt.OmitCredentials(auth.Bearer(authorization))

	body, err := io.ReadAll(r.Body)
	if err != nil {
		h.record(r, s, &attempt, nil, outcomeRejected, "Could not read the request body")
		h.intake.CountUnreadable(ctx, platform)
		problem.ErrorHandler(ctx, w, r, err)
		return
	}
	message, err := segmentspec.Parse(body)
	if err != nil {
		h.record(r, s, &attempt, item(message, body), outcomeRejected, validation.Message(err))
		h.intake.CountUnreadable(ctx, platform)
		problem.ErrorHandler(ctx, w, r, err)
		return
	}

	attempt.Call = callOfMessage(message.Type)
	rows := h.record(r, s, &attempt, item(message, body), outcomePending, "")
	ctx, observation := trackingintake.Observe(ctx, 1)
	result, err := h.intake.Receive(trackingintake.At(ctx, 0), s, eventsourceintake.Input{Platform: platform, SourceID: authed.Source.ID, ServerOnly: authed.Source.ServerOnly, Message: message})
	settled := events.AttemptResult{Outcome: outcomeAccepted, Verification: observation.Verification, ContactID: observation.Items[0].ContactID}
	switch {
	case err != nil:
		settled.Outcome, settled.Reason = outcomeRejected, "Tracking request failed"
		if shown, ok := validation.Shown(err); ok {
			settled.Reason = shown
		}
	case result.Outcome == eventsourceintake.Ignored:
		settled.Outcome, settled.Reason = outcomeIgnored, result.Reason
	case observation.Items[0].IgnoredReason != "":
		settled.Outcome, settled.Reason = outcomeIgnored, observation.Items[0].IgnoredReason
	case observation.Items[0].Duplicate:
		settled.Outcome = outcomeDuplicate
	default:
		settled.Reason = result.Reason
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

// callOfMessage is the call an attempt records for a message type: track, page and screen are Events.
func callOfMessage(messageType string) trackingattempt.Call {
	switch messageType {
	case segmentspec.TypeIdentify:
		return trackingattempt.CallIdentify
	case segmentspec.TypeGroup:
		return trackingattempt.CallGroup
	case segmentspec.TypeAlias:
		return trackingattempt.CallAlias
	}
	return trackingattempt.CallEvent
}
