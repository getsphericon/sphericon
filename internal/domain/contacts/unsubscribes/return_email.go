package unsubscribes

import (
	"context"
	"strconv"
	"time"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/unsubscribe"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

// EmailReturn is the return of an email address to a sending source: an opt-out lifted, which the
// Event email.resubscribed records for the Contact the lift names, 0 for none.
type EmailReturn struct {
	ContactID  int64
	Email      string
	Source     sendingsource.Source
	Via        string
	ObservedAt time.Time
	// LiftedID is the opt-out an API token's lift deleted (LiftRecorded): its `unsubscribe.lift`
	// Audit entry is made by Actor and names that row and never the address. 0 for a return that has
	// no Audit entry: a page's or a Confirmation's is the person's own, made without an Actor.
	LiftedID int64
	Actor    events.Actor
	// Captured says the return came through a Captured message's link (ADR 0058): its Event is
	// history.
	Captured bool
}

// PublishEmailReturn records email.resubscribed for an opt-out an email lift deleted, and the Audit
// entry of an API token's lift (ADR 0270). Run it inside the bus transaction s is bound to, after
// the lift.
func (m *Module) PublishEmailReturn(ctx context.Context, s *scoped.Scoped, r EmailReturn) error {
	automationID, _ := r.Source.AutomationID()
	topicID, _ := r.Source.TopicID()
	if r.LiftedID != 0 {
		diff := map[string]any{"channel": string(channels.Email), "sendingSource": string(r.Source.Kind())}
		events.SetNonZero(diff, "automationId", automationID)
		events.SetNonZero(diff, events.TopicIDProperty, topicID)
		if err := m.bus.RecordAuditIn(ctx, s, &events.AuditEntry{
			WorkspaceID: s.WorkspaceID(),
			Actor:       r.Actor,
			Action:      auditaction.UnsubscribeLift,
			TargetType:  unsubscribe.Label,
			TargetID:    strconv.FormatInt(r.LiftedID, 10),
			// Names what was lifted, never the address: the opt-out is keyed by it, and the Audit log keeps no
			// personal data (the Contact import's and export's entries hold counts and names only).
			Diff: diff,
		}); err != nil {
			return err
		}
	}
	if r.Captured {
		ctx = events.WithCause(ctx, events.Backfill())
	}
	return m.bus.PublishIn(ctx, s, &contactevents.EmailResubscribed{
		WorkspaceID: s.WorkspaceID(), ContactID: r.ContactID, Email: r.Email, Source: r.Source.Kind(),
		AutomationID: automationID, TopicID: topicID, Via: r.Via, ObservedAt: r.ObservedAt, Captured: r.Captured,
	})
}
