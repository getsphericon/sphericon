package events

import (
	"context"
	"strings"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/trackingattempt"
	"github.com/getsphericon/sphericon/ent/webhookattempt"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/phone"
	"github.com/getsphericon/sphericon/internal/kernel/trackingintake"
	"github.com/getsphericon/sphericon/internal/vocabulary/trackingcall"
)

// AttemptRetention is how long a tracking attempt is kept and listed.
const AttemptRetention = 24 * time.Hour

func PruneAttempts(ctx context.Context, unscoped *ent.Unscoped, now time.Time, batchSize int) error {
	batch := db.BatchBy(batchSize, trackingattempt.FieldCreatedAt, trackingattempt.CreatedAtLT(now.Add(-AttemptRetention)))
	_, err := pruneBatches(ctx, "tracking attempts", batchSize, func(ctx context.Context) (int, error) {
		return unscoped.TrackingAttempt.Delete().Where(batch).Exec(ctx)
	})
	return err
}

type TrackingRequest struct {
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

type AttemptResult struct {
	Outcome, Reason string
	Verification    trackingintake.Verification
	ContactID       int64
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

func (r *TrackingRequest) FinishAttempt(ctx context.Context, s *ent.Scoped, row *ent.TrackingAttempt, result AttemptResult) error {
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
			case r.clean(key) != key:
				delete(v, key)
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

// WebhookAttemptRetention is how long a Webhook attempt is kept and listed (ADR 0345).
const WebhookAttemptRetention = 30 * 24 * time.Hour

// PruneWebhookAttempts deletes the Webhook attempts past their retention, of every Workspace: a
// diagnostic record, which states no fact.
func PruneWebhookAttempts(ctx context.Context, unscoped *ent.Unscoped, now time.Time, batchSize int) (int64, error) {
	batch := db.BatchBy(batchSize, webhookattempt.FieldCreatedAt, webhookattempt.CreatedAtLT(now.Add(-WebhookAttemptRetention)))
	return pruneBatches(ctx, "webhook attempts", batchSize, func(ctx context.Context) (int, error) {
		return unscoped.WebhookAttempt.Delete().Where(batch).Exec(ctx)
	})
}
