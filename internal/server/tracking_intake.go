package server

import (
	"bytes"
	"cmp"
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
	"github.com/getsphericon/sphericon/internal/infra/intakemetrics"
	"github.com/getsphericon/sphericon/internal/infra/trackingattempts"
	"github.com/getsphericon/sphericon/internal/kernel/batch"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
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
	rows, writeErr := r.Begin(req.Context, s, items, trackingattempts.Result{Outcome: "pending"})
	if writeErr != nil {
		slog.WarnContext(req.Context, "could not store tracking attempts", "request_id", r.ID)
		return next(req)
	}
	ctx, observation := trackingintake.Observe(req.Context, len(items))
	req.SetContext(ctx)
	answer, err := next(req)
	failed := failedItems(answer.Type)
	settled := make([]trackingattempts.Settlement, len(rows))
	for i, row := range rows {
		result := trackingattempts.Result{
			Outcome: trackingattempts.OutcomeAccepted, Reason: observation.Items[i].Note, Verification: observation.Verification, ContactID: observation.Items[i].ContactID,
		}
		refused := failed[i]
		switch {
		case err != nil && !observation.Items[i].Committed:
			result.Outcome, result.Reason = "rejected", i18n.T(i18n.ErrorsLiveRequestFailed, nil)
			if shown, ok := validation.Shown(err); ok {
				result.Reason = shown
			}
		case refused:
			result.Outcome = "rejected"
			result.Reason = cmp.Or(observation.Items[i].RefusedReason, i18n.T(i18n.ErrorsLiveItemFailed, nil))
		case observation.Items[i].Duplicate:
			result.Outcome = "duplicate"
		}
		settled[i] = trackingattempts.Settlement{Row: row, Result: result}
	}
	// The attempts are settled whatever became of the request's context.
	finishing, cancel := context.WithTimeout(context.WithoutCancel(ctx), batch.RecordTimeout)
	defer cancel()
	if finishErr := r.Finish(finishing, s, settled); finishErr != nil {
		slog.WarnContext(ctx, "could not finish tracking attempts", "request_id", r.ID, "error", finishErr)
	}
	return answer, err
}

// failedItems is which Events of a batch were refused, by their position in the request.
func failedItems(answer any) map[int]bool {
	failed := map[int]bool{}
	switch batch := answer.(type) {
	case *externalapi.RecordEventsResult:
		for i := range batch.Results {
			_, failed[i] = batch.Results[i].Error.Get()
		}
	case *collectapi.CollectEventsResult:
		for i := range batch.Results {
			_, failed[i] = batch.Results[i].Error.Get()
		}
	}
	return failed
}

// A syntactically valid batch can fail contract validation as a whole. Its items are
// still attributable to the request. Malformed JSON yields one body-less request error.
func (o intakeObserver) request(source, operation string, raw []byte, req *http.Request) (r trackingattempts.Request, items []map[string]any) {
	r = trackingattempts.Request{Source: source, ID: ulid.Make().String(), Received: o.now(), Call: intakeOperations[operation].call}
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
	h.observer.rejected(ctx, err, res.Response.Detail.Or(""))
	return res
}

type externalErrors struct {
	externalapi.Handler

	observer intakeObserver
}

func (h externalErrors) NewError(ctx context.Context, err error) *externalapi.ProblemDetailsStatusCodeWithHeaders {
	res := h.Handler.NewError(ctx, err)
	h.observer.rejected(ctx, err, res.Response.Detail.Or(""))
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
	reason := i18n.T(i18n.ErrorsLiveRequestUndecoded, nil)
	if json.Valid(raw) {
		reason = decodeReason(ctx, err, cmp.Or(detail, reason))
	}
	if _, writeErr := r.Begin(ctx, s, items, trackingattempts.Result{Outcome: "rejected", Reason: reason}); writeErr != nil {
		slog.WarnContext(ctx, "could not store rejected tracking request", "request_id", r.ID)
	}
}

// decodeReason is why a body that is JSON was not decoded, as Live events says it: the problem's
// detail on an English Instance, and elsewhere each refused property with the catalog's words for
// its failure, or the catalog's words for the whole body when the failure names no property: the
// decoder's own are English.
func decodeReason(ctx context.Context, err error, detail string) string {
	if i18n.Instance() == i18n.English {
		return detail
	}
	if reason, ok := response.DecodeReason(ctx, i18n.Instance(), err); ok {
		return reason
	}
	return i18n.T(i18n.ErrorsLiveRequestUndecoded, nil)
}
