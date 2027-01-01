// Package trackingattempts records the calls intake received and what became of each, for Live
// Events: a diagnostic record with a short retention of its own, which publishes no Event. Credentials
// are redacted before an attempt is stored.
package trackingattempts

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/getsphericon/sphericon/internal/kernel/optional"

	"entgo.io/ent/dialect/sql"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/trackingattempt"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/batch"
	"github.com/getsphericon/sphericon/internal/kernel/drain"
	"github.com/getsphericon/sphericon/internal/kernel/phone"
	"github.com/getsphericon/sphericon/internal/kernel/trackingintake"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/trackingcall"
)

// Retention is how long a tracking attempt is kept and listed.
const Retention = 24 * time.Hour

// Prune deletes the attempts past their Retention, batchSize rows at a time.
func Prune(ctx context.Context, unscoped *scoped.Unscoped, now time.Time, batchSize int) error {
	expired := db.BatchBy(batchSize, trackingattempt.FieldCreatedAt, trackingattempt.CreatedAtLT(now.Add(-Retention)))
	_, err := drain.Batches(batchSize, func() (int, error) {
		return unscoped.TrackingAttempt.Delete().Where(expired).Exec(ctx)
	})
	if err != nil {
		return fmt.Errorf("delete tracking attempts batch: %w", err)
	}
	return nil
}

type Request struct {
	ID, Source string
	Received   time.Time
	// Call is the call the request records; every request names its own.
	Call trackingcall.Call
	// EventSourceID is the Event source the request came through (ADR 0236), nil for the others: with
	// the visitorId of an attempt it names the Visitor, so that an anonymousId is never matched
	// with the tracker's visitor of the same text.
	EventSourceID *int64
	// EventSourceInputID is the authenticated input, independent of the shared Visitor namespace.
	EventSourceInputID *int64
	omit               *strings.Replacer
}

type Result struct {
	Outcome, Reason string
	Verification    trackingintake.Verification
	ContactID       int64
}

// Begin persists sanitized input before intake can race with Erasure. Finishing updates
// only surviving rows, so a completed request cannot recreate an erased diagnostic payload.
func (r *Request) Begin(ctx context.Context, s *scoped.Scoped, items []map[string]any, status Result) ([]*ent.TrackingAttempt, error) {
	builders := make([]*scoped.TrackingAttemptScopedCreate, 0, len(items))
	for _, payload := range items {
		read := func(key string) string { value, _ := payload[key].(string); return strings.TrimSpace(value) }
		present := read("identityToken") != ""
		r.redactTracking(payload)
		action := read("action")
		// The action is the Event's: the other calls have none.
		switch r.Call {
		case trackingcall.Event:
		case trackingcall.Identify, trackingcall.Group, trackingcall.Alias:
			action = ""
		}
		number := read("phone")
		if normalized, err := phone.Normalize(number, ""); err == nil {
			number = normalized
		}
		w := s.TrackingAttempt().Create().SetRequestID(r.ID).SetSource(r.Source).SetCall(r.Call).SetCreatedAt(r.Received).
			SetAction(action).SetOutcome(status.Outcome).SetReason(r.clean(status.Reason)).
			SetVisitorID(read("visitorId")).SetNillableEventSourceID(r.EventSourceID).SetNillableEventSourceInputID(r.EventSourceInputID).
			SetSubjectID(read("subjectId")).SetClientEventID(read("clientEventId")).
			SetPhone(number)
		optional.Set(parsedEmail(read("email")), w.SetEmail)
		if present {
			w.SetIdentityTokenPresent(true).SetIdentityVerification(string(trackingintake.VerificationUnverified))
		}
		if payload != nil {
			w.SetPayload(payload)
		}
		builders = append(builders, w)
	}
	return s.TrackingAttempt().CreateBulk(builders...).Save(ctx)
}

// Settlement is what became of the attempt Row.
type Settlement struct {
	Row    *ent.TrackingAttempt
	Result Result
}

// Finish settles the attempts of a request in one statement, however many they are. It settles
// them whatever became of ctx, within batch.RecordTimeout: a sender that hung up or a request out
// of time would otherwise leave them pending.
func (r *Request) Finish(ctx context.Context, s *scoped.Scoped, settled []Settlement) error {
	if len(settled) == 0 {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), batch.RecordTimeout)
	defer cancel()
	ids := make([]int64, len(settled))
	for i, d := range settled {
		ids[i] = d.Row.ID
	}
	columns := []struct {
		name string
		pick func(Settlement) (any, bool)
	}{
		{trackingattempt.FieldOutcome, func(d Settlement) (any, bool) { return d.Result.Outcome, true }},
		{trackingattempt.FieldReason, func(d Settlement) (any, bool) { return r.clean(d.Result.Reason), true }},
		{trackingattempt.FieldIdentityVerification, func(d Settlement) (any, bool) {
			return string(d.Result.Verification), d.Row.IdentityTokenPresent
		}},
		{trackingattempt.FieldContactID, func(d Settlement) (any, bool) { return d.Result.ContactID, d.Result.ContactID != 0 }},
	}
	return s.TrackingAttempt().Update().Where(trackingattempt.IDIn(ids...)).Modify(func(a *scoped.ScopedAssign) {
		for _, column := range columns {
			if value, found := byRow(column.name, settled, column.pick); found {
				a.Set(column.name, value)
			}
		}
	}).Exec(ctx)
}

// byRow is the value column takes in each row: `CASE id WHEN … THEN … ELSE column END`, where a row
// pick says no of keeps what it has. It is false when pick says no of every row.
func byRow(column string, settled []Settlement, pick func(Settlement) (any, bool)) (sql.Querier, bool) {
	ids, values := make([]int64, 0, len(settled)), make([]any, 0, len(settled))
	for _, d := range settled {
		if value, ok := pick(d); ok {
			ids, values = append(ids, d.Row.ID), append(values, value)
		}
	}
	// raw sql: ent has no CASE, and an update of its own for each row would make a statement for each
	// Event of a batch.
	return sql.ExprFunc(func(b *sql.Builder) {
		b.WriteString("CASE ").Ident(trackingattempt.FieldID)
		for i, id := range ids {
			b.WriteString(" WHEN ").Arg(id).WriteString(" THEN ").Arg(values[i])
		}
		b.WriteString(" ELSE ").Ident(column).WriteString(" END")
	}), len(ids) > 0
}

// parsedEmail is raw in its Email case, so a lookup by address (an Erasure) finds it however it was
// typed; nil when it is blank or does not parse.
func parsedEmail(raw string) *emailaddress.Address {
	address, err := emailaddress.Parse(raw)
	if err != nil {
		return nil
	}
	return &address
}
