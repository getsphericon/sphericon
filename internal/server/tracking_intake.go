package server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/ogen-go/ogen/middleware"
	"github.com/ogen-go/ogen/ogenerrors"
	"github.com/oklog/ulid/v2"

	"github.com/getsphericon/sphericon/ent"
	collectapi "github.com/getsphericon/sphericon/gen/collect"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/api/problem/response"
	"github.com/getsphericon/sphericon/internal/infra/eventintake"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/intakemetrics"
	"github.com/getsphericon/sphericon/internal/kernel/trackingintake"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/trackingcall"
)

// intakeOperations are the ogen operations that take Events or an Identify: whose scope each runs
// under, the source and call an attempt records, and the entry its Events are counted under.
var intakeOperations = map[string]struct {
	scoped func(context.Context) *ent.Scoped
	source string
	entry  intakemetrics.Entry
	call   trackingcall.Call
}{
	collectapi.CollectEventsCreateOperation:   {auth.CollectScoped, "browser", intakemetrics.TrackerEntry, trackingcall.Event},
	collectapi.CollectIdentifyCreateOperation: {auth.CollectScoped, "browser", intakemetrics.TrackerEntry, trackingcall.Identify},
	externalapi.EventsCreateOperation:         {auth.TokenScoped, "server", intakemetrics.APIEntry, trackingcall.Event},
}

func trackingScope(ctx context.Context, op string) (scope *ent.Scoped, source string) {
	operation, ok := intakeOperations[op]
	if !ok {
		return nil, ""
	}
	return operation.scoped(ctx), operation.source
}

type intakeObserver struct{ now func() time.Time }

func (o intakeObserver) observeTracking(req middleware.Request, next middleware.Next) (middleware.Response, error) {
	s, source := trackingScope(req.Context, req.OperationName)
	if s == nil {
		return next(req)
	}
	r, items := o.request(source, req.OperationName, req.RawBody, req.Raw)
	rows, writeErr := r.BeginAttempts(req.Context, s, items, events.AttemptResult{Outcome: "pending"})
	if writeErr != nil {
		slog.WarnContext(req.Context, "could not store tracking attempts", "request_id", r.ID)
		return next(req)
	}
	ctx, observation := trackingintake.Observe(req.Context, len(items))
	req.SetContext(ctx)
	answer, err := next(req)
	failed := failedItems(answer.Type)
	for i, row := range rows {
		result := events.AttemptResult{
			Outcome: events.TrackingAccepted, Reason: observation.Items[i].Note, Verification: observation.Verification, ContactID: observation.Items[i].ContactID,
		}
		reason, refused := failed[i]
		switch {
		case err != nil && !observation.Items[i].Committed:
			result.Outcome, result.Reason = "rejected", "Tracking request failed"
			if shown, ok := validation.Shown(err); ok {
				result.Reason = shown
			}
		case refused:
			result.Outcome, result.Reason = "rejected", reason
		case observation.Items[i].Duplicate:
			result.Outcome = "duplicate"
		}
		if finishErr := r.FinishAttempt(ctx, s, row, result); finishErr != nil {
			slog.WarnContext(ctx, "could not finish tracking attempt", "request_id", r.ID)
		}
	}
	return answer, err
}

// failedItems is why each refused Event of a batch was refused, by its position in the request.
func failedItems(answer any) map[int]string {
	const unexplained = "Tracking item failed"
	failed := map[int]string{}
	switch batch := answer.(type) {
	case *externalapi.RecordEventsResult:
		for i := range batch.Results {
			if problem, ok := batch.Results[i].Error.Get(); ok {
				failed[i] = problem.Detail.Or(unexplained)
			}
		}
	case *collectapi.CollectEventsResult:
		for i := range batch.Results {
			if problem, ok := batch.Results[i].Error.Get(); ok {
				failed[i] = problem.Detail.Or(unexplained)
			}
		}
	}
	return failed
}

// A syntactically valid batch can fail contract validation as a whole. Its items are
// still attributable to the request. Malformed JSON yields one body-less request error.
func (o intakeObserver) request(source, operation string, raw []byte, req *http.Request) (r events.TrackingRequest, items []map[string]any) {
	r = events.TrackingRequest{Source: source, ID: ulid.Make().String(), Received: o.now(), Call: intakeOperations[operation].call}
	var body map[string]any
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	if !json.Valid(raw) || decoder.Decode(&body) != nil {
		return r, []map[string]any{nil}
	}
	authValue := strings.TrimPrefix(req.Header.Get("Authorization"), "Bearer ")
	identity, _ := body["identityToken"].(string)
	r.OmitCredentials(authValue, req.Header.Get("X-Collect-Key"), identity)
	if r.Call == trackingcall.Identify {
		return r, []map[string]any{body}
	}
	if backfill, _ := body["backfill"].(bool); backfill && operation == externalapi.EventsCreateOperation {
		r.Source = "backfill"
	}
	values, _ := body["events"].([]any)
	if len(values) == 0 {
		return r, []map[string]any{nil}
	}
	for _, value := range values {
		item, _ := value.(map[string]any)
		items = append(items, item)
	}
	return r, items
}

// collectErrors and externalErrors are the tracking surfaces' Handlers whose NewError also keeps,
// as a rejected attempt, a tracking request ogen could not decode: ogen hands that failure to
// NewError (convenient errors) before the middleware above would see the request.
type collectErrors struct {
	collectapi.Handler

	observer intakeObserver
}

func (h collectErrors) NewError(ctx context.Context, err error) *collectapi.ProblemDetailsStatusCodeWithHeaders {
	res := h.Handler.NewError(ctx, err)
	h.observer.rejected(ctx, err, res.Response.Detail.Or("Invalid tracking item"))
	return res
}

type externalErrors struct {
	externalapi.Handler

	observer intakeObserver
}

func (h externalErrors) NewError(ctx context.Context, err error) *externalapi.ProblemDetailsStatusCodeWithHeaders {
	res := h.Handler.NewError(ctx, err)
	h.observer.rejected(ctx, err, res.Response.Detail.Or("Invalid tracking item"))
	return res
}

// rejected stores the tracking request ogen could not decode as rejected, with detail, the
// problem's, as the reason of a body that is JSON. Any other error is the middleware's to record.
func (o intakeObserver) rejected(ctx context.Context, err error, detail string) {
	decode, ok := errors.AsType[*ogenerrors.DecodeRequestError](err)
	if !ok {
		return
	}
	s, source := trackingScope(ctx, decode.Name)
	req := response.Request(ctx)
	if s == nil || req == nil {
		return
	}
	// ogen puts the bounded request body back on the request after reading it.
	var raw []byte
	if req.Body != nil {
		body, readErr := io.ReadAll(req.Body)
		if readErr == nil {
			raw = body
		}
	}
	r, items := o.request(source, decode.Name, raw, req)
	eventintake.Unread(ctx, intakeOperations[decode.Name].entry, eventsOfRequest(ctx, len(items)))
	reason := "Could not decode the tracking request"
	if json.Valid(raw) {
		reason = detail
	}
	if _, writeErr := r.BeginAttempts(ctx, s, items, events.AttemptResult{Outcome: "rejected", Reason: reason}); writeErr != nil {
		slog.WarnContext(ctx, "could not store rejected tracking request", "request_id", r.ID)
	}
}
