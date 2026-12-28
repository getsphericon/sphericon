// Package trackingattempts records the calls intake received and what became of each, for Live
// Events: a diagnostic record with a short retention of its own, which publishes no Event. Credentials
// are redacted before an attempt is stored.
package trackingattempts

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/trackingattempt"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/drain"
	"github.com/getsphericon/sphericon/internal/kernel/phone"
	"github.com/getsphericon/sphericon/internal/kernel/trackingintake"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/trackingcall"
)

// Retention is how long a tracking attempt is kept and listed.
const Retention = 24 * time.Hour

// Prune deletes the attempts past their Retention, batchSize rows at a time.
func Prune(ctx context.Context, unscoped *ent.Unscoped, now time.Time, batchSize int) error {
	batch := db.BatchBy(batchSize, trackingattempt.FieldCreatedAt, trackingattempt.CreatedAtLT(now.Add(-Retention)))
	_, err := drain.Batches(batchSize, func() (int, error) {
		return unscoped.TrackingAttempt.Delete().Where(batch).Exec(ctx)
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
func (r *Request) Begin(ctx context.Context, s *ent.Scoped, items []map[string]any, status Result) ([]*ent.TrackingAttempt, error) {
	builders := make([]*ent.TrackingAttemptScopedCreate, 0, len(items))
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
			SetPhone(number).SetNillableEmail(parsedEmail(read("email")))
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

func (r *Request) Finish(ctx context.Context, s *ent.Scoped, row *ent.TrackingAttempt, result Result) error {
	w := s.TrackingAttempt().Update().Where(trackingattempt.ID(row.ID)).SetOutcome(result.Outcome).SetReason(r.clean(result.Reason))
	if row.IdentityTokenPresent {
		w.SetIdentityVerification(string(result.Verification))
	}
	if result.ContactID != 0 {
		w.SetContactID(result.ContactID)
	}
	_, err := w.Save(ctx)
	return err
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
