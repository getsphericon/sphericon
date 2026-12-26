package eventrecording

import (
	"context"
	"strings"
	"time"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/infra/eventintake"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
)

// SyncedEvent is an occurrence an Import stream was read for.
type SyncedEvent struct {
	Track *v1.EventSourceResult
	// Identify is what the service says of the person of Track, nil when it says nothing more.
	Identify *v1.EventSourceResult
	// Namespace is the space of the stream's message ids, one for its import and its reconciliations.
	Namespace string
	// LiveSince is from when an occurrence is news, nil in an import, where all of it is history.
	LiveSince *time.Time
}

// RecordSyncedEventIn records an occurrence a stream was read for, once. One from before LiveSince is
// a Backfill of a Contact the Workspace knows, and is ignored of anyone else (ADR 0339). A later one
// also claims its person, as a Business event does; read after the live window it still does, and is
// history to all else (ADR 0399). It reports false when nothing is recorded.
func (m *Module) RecordSyncedEventIn(ctx context.Context, ts *ent.Scoped, item SyncedEvent) (bool, error) {
	event := item.Track
	if event.GetIgnore() != nil {
		return false, nil
	}
	track := event.GetTrack()
	if track == nil || orders.IsOrderAction(track.GetAction()) {
		return false, eventintake.Reject(i18n.Msg(i18n.ErrorsHistoryOperationUnsupported, nil))
	}
	if strings.TrimSpace(event.GetMessageId()) == "" || event.GetOccurredAt().CheckValid() != nil {
		return false, eventintake.Reject(i18n.Msg(i18n.ErrorsHistoryIdentityRequired, nil))
	}
	properties, err := businessObject(track.GetPropertiesJson())
	if err != nil {
		return false, err
	}
	traits, err := businessObject(item.Identify.GetIdentify().GetTraitsJson())
	if err != nil {
		return false, err
	}
	at := event.GetOccurredAt().AsTime()
	past := item.LiveSince == nil || at.Before(*item.LiveSince)
	in := m.settled(Input{
		SubjectID: event.GetUserId(), Email: lo.EmptyableToPtr(event.GetEmail()), Phone: lo.EmptyableToPtr(event.GetPhone()),
		Action: track.GetAction(), Properties: properties, OccurredAt: at, Backfill: past,
		ClientEventID: event.GetMessageId(), Door: &Door{Namespace: item.Namespace, LateAsBackfill: true},
	})
	if strings.TrimSpace(in.SubjectID) == "" && in.Email == nil && in.Phone == nil {
		return false, nil
	}
	if err := m.validateEvent(in); err != nil {
		return false, err
	}
	keys := in.keys()
	person, err := m.contacts.ResolveID(ctx, ts, keys)
	if err != nil || (person == 0 && (past || !namesBusinessPerson(keys))) {
		return false, err
	}
	collected := m.collected(ts, in, in.Door.namespace())
	collected.ContactID = person
	recorded := false
	err = m.accept(ctx, ts, in, collected, func() error {
		recorded = true
		if past || (person != 0 && len(traits) == 0) {
			return nil
		}
		claimed, err := m.claimBusinessContact(causedBy(ctx, in), ts, keys, traits)
		if person == 0 {
			collected.ContactID = claimed
		}
		return err
	})
	return recorded, err
}
