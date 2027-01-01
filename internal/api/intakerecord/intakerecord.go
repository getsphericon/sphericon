// Package intakerecord decides what is recorded of a call that takes Events or an Identify: the
// attempts Live Events lists for it, and the count of the Events of a call that nothing read (ADR
// 0260). The server only attaches it: Recorder.Observe as the ogen middleware of a surface,
// Recorder.Undecoded from the surface's error hook, and Unrouted.Refused for a request refused
// before the router; a body the server read whole is handed on as ReadBody, which Undecoded reads
// again. The Event sources record their own calls (eventsourceintake).
package intakerecord

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/ogen-go/ogen/middleware"
	"github.com/oklog/ulid/v2"

	"github.com/getsphericon/sphericon/ent/scoped"
	collectapi "github.com/getsphericon/sphericon/gen/collect"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/domain/contacts/stateless/visitstart"
	"github.com/getsphericon/sphericon/internal/infra/intakemetrics"
	"github.com/getsphericon/sphericon/internal/infra/trackingattempts"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/trackingintake"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
	"github.com/getsphericon/sphericon/internal/vocabulary/trackingcall"
)

// operation is one that takes Events or an Identify: whose scope it runs under, the source and call
// an attempt records, and the entry its Events are counted under.
type operation struct {
	scoped func(context.Context) *scoped.Scoped
	source string
	entry  intakemetrics.Entry
	call   trackingcall.Call
}

// operations are those operations, by their names in the contracts.
var operations = map[string]operation{
	collectapi.CollectEventsCreateOperation:   {auth.CollectScoped, "browser", intakemetrics.TrackerEntry, trackingcall.Event},
	collectapi.CollectIdentifyCreateOperation: {auth.CollectScoped, "browser", intakemetrics.TrackerEntry, trackingcall.Identify},
	externalapi.EventsCreateOperation:         {auth.TokenScoped, "server", intakemetrics.APIEntry, trackingcall.Event},
}

// Recorder records the calls the surfaces take.
type Recorder struct{ now func() time.Time }

// New is the Recorder that stamps the attempts by now.
func New(now func() time.Time) Recorder { return Recorder{now: now} }

// Observe is the ogen middleware: it stores the attempts of a call before the handler runs and
// settles them with what became of each item.
func (rec Recorder) Observe(req middleware.Request, next middleware.Next) (middleware.Response, error) {
	op, ok := operations[req.OperationName]
	if !ok {
		return next(req)
	}
	s := op.scoped(req.Context)
	if s == nil {
		return next(req)
	}
	r, items := rec.request(req.OperationName, req.RawBody, req.Raw)
	rows, writeErr := r.Begin(req.Context, s, items, trackingattempts.Result{Outcome: trackingattempts.OutcomePending})
	if writeErr != nil {
		slog.WarnContext(req.Context, "could not store tracking attempts", "request_id", r.ID, "error", writeErr)
		return next(req)
	}
	ctx, observation := trackingintake.Observe(req.Context, len(items))
	req.SetContext(ctx)
	answer, err := next(req)
	failed := failedItems(answer.Type)
	settled := make([]trackingattempts.Settlement, len(rows))
	for i, row := range rows {
		result := Settle(observation.Items[i], failed[i], err)
		result.Verification = observation.Verification
		settled[i] = trackingattempts.Settlement{Row: row, Result: result}
	}
	if finishErr := r.Finish(ctx, s, settled); finishErr != nil {
		slog.WarnContext(ctx, "could not finish tracking attempts", "request_id", r.ID, "attempts", len(settled), "error", finishErr)
	}
	return answer, err
}

// Settle is what became of one item of a call the handler took: item is what the modules observed
// of it, refused says the answer of a batch names it as refused, and err is the call's own failure.
// An item committed before the call failed stands.
func Settle(item trackingintake.Item, refused bool, err error) trackingattempts.Result {
	result := trackingattempts.Result{Outcome: trackingattempts.OutcomeAccepted, Reason: item.Note, ContactID: item.ContactID}
	switch {
	case err != nil && !item.Committed:
		result.Outcome, result.Reason = trackingattempts.OutcomeRejected, i18n.T(i18n.ErrorsLiveRequestFailed, nil)
		if shown, ok := validation.Shown(err); ok {
			result.Reason = shown
		}
	case refused:
		result.Outcome = trackingattempts.OutcomeRejected
		result.Reason = cmp.Or(item.RefusedReason, i18n.T(i18n.ErrorsLiveItemFailed, nil))
	case item.Duplicate:
		result.Outcome = trackingattempts.OutcomeDuplicate
	}
	return result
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

// request is the call of the operation name whose body is raw, and the payload of each of its
// items. A syntactically valid batch can fail contract validation as a whole. Its items are still
// attributable to the request. Malformed JSON yields one body-less request error.
func (rec Recorder) request(name string, raw []byte, req *http.Request) (r trackingattempts.Request, items []map[string]any) {
	op := operations[name]
	r = trackingattempts.Request{Source: op.source, ID: ulid.Make().String(), Received: rec.now(), Call: op.call}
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
	if backfill, _ := body["backfill"].(bool); backfill && name == externalapi.EventsCreateOperation {
		r.Source = "backfill"
	}
	values, _ := body["events"].([]any)
	if len(values) == 0 {
		return r, []map[string]any{nil}
	}
	for _, value := range values {
		item, _ := value.(map[string]any)
		clearVisit(item)
		items = append(items, item)
	}
	return r, items
}

// clearVisit leaves of the start of a visit what the visit itself is stored with: the addresses a
// caller sends may carry a token or an email address in the rest of them (ADR 0425). One that names
// no web address keeps none of its properties.
func clearVisit(item map[string]any) {
	action, _ := item["action"].(string)
	if !strings.EqualFold(strings.TrimSpace(action), systemevent.VisitStarted) {
		return
	}
	sent, _ := item["properties"].(map[string]any)
	delete(item, "properties")
	if entry, ok := visitstart.ReadProperties(sent); ok {
		item["properties"] = entry.Properties()
	}
}
