package events

import (
	"context"
	"strings"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/trackingattempt"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/kernel/phone"
)

const attemptRetention = 24 * time.Hour

type AttemptFilter struct{ Source, Outcome, Action, Identifier, Call string }

func ListAttempts(ctx context.Context, s *ent.Scoped, now time.Time, f AttemptFilter, p pagination.Params) (pagination.Page[*ent.TrackingAttempt], error) {
	q := s.TrackingAttempt().Query().Where(trackingattempt.CreatedAtGTE(now.Add(-attemptRetention))).Order(ent.Desc(trackingattempt.FieldCreatedAt, trackingattempt.FieldID))
	if f.Source != "" {
		q.Where(trackingattempt.Source(f.Source))
	}
	if f.Call != "" {
		q.Where(trackingattempt.CallEQ(trackingattempt.Call(f.Call)))
	}
	if f.Action != "" {
		q.Where(trackingattempt.Action(f.Action))
	}
	if f.Outcome != "" {
		q.Where(trackingattempt.Outcome(f.Outcome))
	}
	if f.Identifier != "" {
		q.Where(trackingattempt.Or(trackingattempt.VisitorID(f.Identifier), trackingattempt.SubjectID(f.Identifier), trackingattempt.ClientEventID(f.Identifier)))
	}
	return pagination.List(ctx, p, q)
}

func PruneAttempts(ctx context.Context, unscoped *ent.Unscoped, now time.Time, batchSize int) error {
	batch := db.BatchBy(batchSize, trackingattempt.FieldCreatedAt, trackingattempt.CreatedAtLT(now.Add(-attemptRetention)))
	_, err := pruneBatches(ctx, "tracking attempts", batchSize, func(ctx context.Context) (int, error) {
		return unscoped.TrackingAttempt.Delete().Where(batch).Exec(ctx)
	})
	return err
}

type TrackingRequest struct {
	ID, Source string
	Received   time.Time
	// Call is the call the request records; every request names its own.
	Call trackingattempt.Call
	// EventSourceID is the Event source the request came through (ADR 0236), nil for the others: with
	// the visitorId of an attempt it names the Visitor, so that an anonymousId is never matched
	// with the tracker's visitor of the same text.
	EventSourceID *int64
	omit          *strings.Replacer
}

type AttemptResult struct {
	Outcome, Reason, Verification string
	ContactID                     int64
}

// BeginAttempts persists sanitized input before intake can race with Erasure. Finishing updates
// only surviving rows, so a completed request cannot recreate an erased diagnostic payload.
func (r *TrackingRequest) BeginAttempts(ctx context.Context, s *ent.Scoped, items []map[string]any, status AttemptResult) ([]*ent.TrackingAttempt, error) {
	builders := make([]*ent.TrackingAttemptScopedCreate, 0, len(items))
	for _, payload := range items {
		read := func(key string) string { value, _ := payload[key].(string); return strings.TrimSpace(value) }
		present := read("identityToken") != ""
		r.redactTracking(payload)
		action := read("action")
		// The action is the Event's: the other calls have none.
		switch r.Call {
		case trackingattempt.CallEvent:
		case trackingattempt.CallIdentify, trackingattempt.CallGroup, trackingattempt.CallAlias:
			action = ""
		}
		number := read("phone")
		if normalized, err := phone.Normalize(number, ""); err == nil {
			number = normalized
		}
		w := s.TrackingAttempt().Create().SetRequestID(r.ID).SetSource(r.Source).SetCall(r.Call).SetCreatedAt(r.Received).
			SetAction(action).SetOutcome(status.Outcome).SetReason(r.clean(status.Reason)).
			SetVisitorID(read("visitorId")).SetNillableEventSourceID(r.EventSourceID).SetSubjectID(read("subjectId")).SetClientEventID(read("clientEventId")).
			SetPhone(number).SetNillableEmail(parsedEmail(read("email")))
		if present {
			w.SetIdentityTokenPresent(true).SetIdentityVerification("unverified")
		}
		if payload != nil {
			w.SetPayload(payload)
		}
		builders = append(builders, w)
	}
	return s.TrackingAttempt().CreateBulk(builders...).Save(ctx)
}

func (r *TrackingRequest) FinishAttempt(ctx context.Context, s *ent.Scoped, row *ent.TrackingAttempt, result AttemptResult) error {
	w := s.TrackingAttempt().Update().Where(trackingattempt.ID(row.ID)).SetOutcome(result.Outcome).SetReason(r.clean(result.Reason))
	if row.IdentityTokenPresent {
		w.SetIdentityVerification(result.Verification)
	}
	if result.ContactID != 0 {
		w.SetContactID(result.ContactID)
	}
	_, err := w.Save(ctx)
	return err
}

var keySeparators = strings.NewReplacer("_", "", "-", "", ".", "")

// OmitCredentials also removes copies of the actual transport or identity credential
// when the sender included one under an unrelated property name.
func (r *TrackingRequest) OmitCredentials(values ...string) {
	var pairs []string
	for _, v := range values {
		if v != "" {
			pairs = append(pairs, v, "[redacted]")
		}
	}
	if len(pairs) > 0 {
		r.omit = strings.NewReplacer(pairs...)
	}
}

func (r *TrackingRequest) clean(value string) string {
	if r.omit != nil {
		return r.omit.Replace(value)
	}
	return value
}

func (r *TrackingRequest) redactTracking(value any) any {
	switch v := value.(type) {
	case map[string]any:
		for key, child := range v {
			name := strings.ToLower(keySeparators.Replace(key))
			switch {
			case strings.HasSuffix(name, "token"), strings.HasSuffix(name, "password"), strings.HasSuffix(name, "secret"),
				strings.HasSuffix(name, "authorization"), strings.HasSuffix(name, "credential"), strings.HasSuffix(name, "credentials"),
				strings.HasSuffix(name, "apikey"), strings.HasSuffix(name, "collectkey"), strings.HasSuffix(name, "cookie"),
				name == "privatekey", name == "passphrase":
				delete(v, key)
			default:
				v[key] = r.redactTracking(child)
			}
		}
	case []any:
		for i, child := range v {
			v[i] = r.redactTracking(child)
		}
	case string:
		return r.clean(v)
	}
	return value
}
