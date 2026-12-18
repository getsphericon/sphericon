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
	"github.com/getsphericon/sphericon/ent/trackingattempt"
	collectapi "github.com/getsphericon/sphericon/gen/collect"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/api/problem"
	"github.com/getsphericon/sphericon/internal/infra/eventintake"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/trackingintake"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

func trackingScope(ctx context.Context, op string) (scope *ent.Scoped, source string) {
	switch op {
	case collectapi.CollectEventsCreateOperation, collectapi.CollectIdentifyCreateOperation:
		return auth.CollectScoped(ctx), "browser"
	case externalapi.EventsCreateOperation:
		return auth.TokenScoped(ctx), "server"
	default:
		return nil, ""
	}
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
	response, err := next(req)
	batch, _ := response.Type.(*externalapi.RecordEventsResult)
	for i, row := range rows {
		result := events.AttemptResult{
			Outcome: events.TrackingAccepted, Reason: observation.Items[i].Note, Verification: observation.Verification, ContactID: observation.Items[i].ContactID,
		}
		switch {
		case err != nil && !observation.Items[i].Committed:
			result.Outcome, result.Reason = "rejected", "Tracking request failed"
			if shown, ok := validation.Shown(err); ok {
				result.Reason = shown
			}
		case batch != nil && i < len(batch.Results) && batch.Results[i].Status == externalapi.EventResultStatusFailed:
			result.Outcome, result.Reason = "rejected", batch.Results[i].Error.Value.Detail.Or("Tracking item failed")
		case observation.Items[i].Duplicate:
			result.Outcome = "duplicate"
		}
		if finishErr := r.FinishAttempt(ctx, s, row, result); finishErr != nil {
			slog.WarnContext(ctx, "could not finish tracking attempt", "request_id", r.ID)
		}
	}
	return response, err
}

// A syntactically valid batch can fail contract validation as a whole. Its items are
// still attributable to the request. Malformed JSON yields one body-less request error.
func (o intakeObserver) request(source, operation string, raw []byte, req *http.Request) (r events.TrackingRequest, items []map[string]any) {
	r = events.TrackingRequest{Source: source, ID: ulid.Make().String(), Received: o.now(), Call: callOfOperation(operation)}
	var body map[string]any
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	if !json.Valid(raw) || decoder.Decode(&body) != nil {
		return r, []map[string]any{nil}
	}
	authValue := strings.TrimPrefix(req.Header.Get("Authorization"), "Bearer ")
	identity, _ := body["identityToken"].(string)
	r.OmitCredentials(authValue, req.Header.Get("X-Collect-Key"), identity)
	if r.Call == trackingattempt.CallIdentify {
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
	req := problem.Request(ctx)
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
	if entry, ok := entryOfOperation(decode.Name); ok {
		eventintake.Unread(ctx, entry, eventsOfRequest(ctx, len(items)))
	}
	reason := "Could not decode the tracking request"
	if json.Valid(raw) {
		reason = detail
	}
	if _, writeErr := r.BeginAttempts(ctx, s, items, events.AttemptResult{Outcome: "rejected", Reason: reason}); writeErr != nil {
		slog.WarnContext(ctx, "could not store rejected tracking request", "request_id", r.ID)
	}
}

// callOfOperation is the call an attempt records for a collect or external operation.
func callOfOperation(operation string) trackingattempt.Call {
	if operation == collectapi.CollectIdentifyCreateOperation {
		return trackingattempt.CallIdentify
	}
	return trackingattempt.CallEvent
}
