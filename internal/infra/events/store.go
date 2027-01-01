package events

import (
	"context"
	"fmt"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

// The unique constraint of the Event log (ADR 0106): one Event per source id.
var _ = db.Declare(
	db.Fault("events_contacts_events", "a producer links an Event only to a Contact it holds in the publishing transaction"),
	db.Fault("event_workspace_id_source_id", "storeEvent inserts ON CONFLICT (workspace_id, source_id) DO NOTHING, and an Erasure only clears a source id"),
	db.Fault("event_receipts_receipt_key_key", "claimExternal inserts ON CONFLICT (receipt_key) DO NOTHING so an external fact is consumed once"),
)

// storeEvent writes the Event row of a projected domain event, on client, the producer's
// transaction: it is the one place the Event log is written. It decodes nothing: the row is
// the event's own projection p, so any event type projects faithfully without this function
// knowing its fields.
//
// It returns the ID of the new row; stored is false for a repeat. An event whose source id (Envelope.SourceID) is already a
// row is a repeat: a provider's redelivery, a client's retried event id, a job that published
// again. The row stays as it was and the caller publishes nothing more. The insert skips the
// conflict rather than failing on it, because a failed statement would abort the producer's
// whole transaction.
func storeEvent(ctx context.Context, unscoped *scoped.Unscoped, env Envelope, p Projection) (id int64, stored bool, err error) {
	// A repeat is told from a first write by the insert its conflict skipped.
	id, err = eventCreate(unscoped, env, p).OnConflictColumns(event.FieldWorkspaceID, event.FieldSourceID).DoNothing().ID(ctx)
	stored, err = db.Inserted(err)
	if err != nil {
		return 0, false, fmt.Errorf("store event %q: %w", env.Name, err)
	}
	return id, stored, nil
}

// eventCreate is the insert of the Event row of the projection p, stamped with env: the one place
// the row's columns are set, for the row of one event (storeEvent) and for the rows of many
// (publishMany).
func eventCreate(unscoped *scoped.Unscoped, env Envelope, p Projection) *ent.EventCreate {
	create := unscoped.Event.Create().
		SetWorkspaceID(env.WorkspaceID).
		SetSubjectID(p.Subject).
		SetNillableContactID(lo.EmptyableToPtr(p.ContactID)).
		SetAction(p.Action).
		SetProperties(p.Properties).
		SetOccurredAt(env.OccurredAt).
		SetNillableEmailRunAt(lo.EmptyableToPtr(p.EmailRunAt)).
		SetEmailInComplaintRate(p.EmailInComplaintRate).
		SetBackfill(IsHistory(env)).
		SetSendLocked(env.SendLocked).
		SetLinkedOnRecording(p.ContactID != 0).
		SetRuleCaused(env.CausedBy != "").
		SetReactionSuppressed(p.ReactionSuppressed).
		SetMachine(p.Machine).
		SetCaptured(p.Captured).
		SetNillableBroadcastID(lo.EmptyableToPtr(p.BroadcastID)).
		SetNillableAutomationID(lo.EmptyableToPtr(p.AutomationID)).
		SetNillableURL(lo.EmptyableToPtr(p.URL)).
		SetNillableVisitorID(lo.EmptyableToPtr(p.VisitorID)).
		SetNillableEventSourceID(lo.EmptyableToPtr(p.EventSourceID)).
		SetNillableEventSourceInputID(lo.EmptyableToPtr(p.EventSourceInputID)).
		// The address is parsed into its Email case, as every stored address is, so a lookup by
		// address (an erasure) finds it however it was typed. One that does not parse is no
		// Contact's address and is not stored.
		SetNillableEmail(parsedEmail(p.Email)).
		SetNillablePhone(lo.EmptyableToPtr(p.Phone)).
		// Envelope.SourceID is never empty: the DedupKey, else the envelope's own id.
		SetSourceID(env.SourceID())
	if st := p.AutomationStep; st != nil {
		create.SetAutomationVersionID(st.VersionID).SetAutomationStepID(st.StepID)
	}
	return create
}

// parsedEmail is raw in its Email case, nil when it is blank or does not parse.
func parsedEmail(raw string) *emailaddress.Address {
	address, err := emailaddress.Parse(raw)
	if err != nil {
		return nil
	}
	return &address
}
