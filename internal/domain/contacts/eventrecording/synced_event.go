package eventrecording

import (
	"context"
	"strings"
	"time"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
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
	// LiveSince is from when an occurrence is news, nil when all of it is history.
	LiveSince *time.Time
	// Deals says that the won deals of the stream's account are Orders, nil when they are not.
	Deals *DealOrders
}

// past says whether the occurrence is history of the people already known.
func (e SyncedEvent) past() bool {
	return e.LiveSince == nil || e.Track.GetOccurredAt().AsTime().Before(*e.LiveSince)
}

// RecordSynced records one of the occurrences it was prepared for, in the transaction ts is bound to.
type RecordSynced func(ctx context.Context, ts *scoped.Scoped, item SyncedEvent) (bool, error)

// PrepareSyncedEvents reads the mail domains of the people items may create, all together, so call it
// before the transaction that records them. That transaction starts with LockDealsIn, and tells
// what an item says of a deal by RecordSyncedDeal, whatever became of its Event.
func (m *Module) PrepareSyncedEvents(ctx context.Context, items []SyncedEvent) RecordSynced {
	reachable := m.contacts.PrepareReachable(ctx, lo.FilterMap(items, func(item SyncedEvent, _ int) (string, bool) {
		return item.Track.GetEmail(), !item.past()
	}))
	return func(ctx context.Context, ts *scoped.Scoped, item SyncedEvent) (bool, error) {
		return m.recordSynced(ctx, ts, item, reachable)
	}
}

// RecordSyncedDeal makes or cancels the Orders of the deal that item tells of, also when its Event was not
// recorded: for want of a person, as a repeat, or refused. It reports whether it changed one. A deal told in
// another currency than its Order returns orders.ErrConflictingFact beside what it changed.
func (m *Module) RecordSyncedDeal(ctx context.Context, ts *scoped.Scoped, item SyncedEvent) (bool, error) {
	return m.recordDeal(ctx, ts, item.Deals, ProviderOrder{
		Historical: item.LiveSince == nil, LiveSince: item.LiveSince,
		Delivery: BusinessEvent{Operation: item.Track, ReceivedAt: m.live.Now()},
	})
}

// recordSynced records an occurrence a stream was read for, once. One from before LiveSince is
// a Backfill of a Contact the Workspace knows, and is ignored of anyone else (ADR 0339). A later one
// also claims its person, as a Business event does; read after the live window it still does, and is
// history to all else (ADR 0399). It reports false when nothing is recorded.
func (m *Module) recordSynced(ctx context.Context, ts *scoped.Scoped, item SyncedEvent, reachable contacts.Reachable) (bool, error) {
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
	past := item.past()
	in := m.settled(Input{
		SubjectID: event.GetUserId(), Email: lo.EmptyableToPtr(event.GetEmail()), Phone: lo.EmptyableToPtr(event.GetPhone()),
		Action: track.GetAction(), Properties: properties, OccurredAt: event.GetOccurredAt().AsTime(), Backfill: past,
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
	_, err = m.accept(ctx, ts, in, collected, func() error {
		recorded = true
		if past || (person != 0 && len(traits) == 0) {
			return nil
		}
		claim, err := reachable(ctx, ts, claimOf(keys, traits))
		if err != nil {
			return err
		}
		claimant, err := m.claimContact(causedBy(ctx, in), ts, keys, claim)
		if person == 0 {
			collected.ContactID = claimant.ContactID
		}
		return err
	})
	return recorded, err
}
