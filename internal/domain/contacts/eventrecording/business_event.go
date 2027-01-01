package eventrecording

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"time"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/confirmations"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/domain/contacts/stateless/businessfacts"
	"github.com/getsphericon/sphericon/internal/infra/eventintake"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/businesseventprocessing"
)

// BusinessEvent is one normalized operation of a verified Business event.
type BusinessEvent struct {
	ConnectionID int64
	DeliveryKey  string
	Position     int
	Operation    *v1.EventSourceResult
	ReceivedAt   time.Time
	// IdentifiedContact carries the accepted Identify in this delivery to a Track.
	IdentifiedContact int64
	IdentifiedSubject string
	// ConsentEvidence is supplied only for a selected, optional native form answer.
	ConsentEvidence *confirmations.Evidence
	// Deals says that the won deals of the Connection are Orders, nil when they are not.
	Deals *DealOrders
}

// BusinessRecord is what became of a normalized operation that was not refused.
type BusinessRecord struct {
	// Taken is false when nothing of the operation is recorded.
	Taken bool
	// LeftOut names what its claim of a person was written without.
	LeftOut []businesseventprocessing.LeftOut
	// Consented is the Contact whose answer to a consent question it carried for its email address, 0 when none.
	Consented int64
	// corrected says that a report changed the purchase of an Order known before it.
	corrected bool
}

// BusinessPerson is whom a claim or a Business event's Identify came to.
type BusinessPerson struct {
	// ContactID is 0 when it resolved no Contact.
	ContactID int64
	// LeftOut names what its claim of the person was written without.
	LeftOut []businesseventprocessing.LeftOut
}

// RecordBusinessEventIn applies a normalized operation within the caller's delivery transaction. A won
// deal is an Order beside its Event when item.Deals says so, and one that left Won cancels it, also when
// its Event names nobody and is not recorded, or is refused: the refusal is returned beside it. A report of a deal in another currency than its Order returns
// orders.ErrConflictingFact beside what is recorded all the same.
func (m *Module) RecordBusinessEventIn(ctx context.Context, ts *scoped.Scoped, item BusinessEvent) (BusinessRecord, error) {
	if item.Deals.dealOf(item.Operation) != nil {
		// Before the first Contact write, as the other order intake paths do.
		if err := m.orders.LockIntake(ctx, ts); err != nil {
			return BusinessRecord{}, err
		}
	}
	var record BusinessRecord
	refused := ts.Savepoint(ctx, func() (err error) {
		record, err = m.recordOperation(ctx, ts, item)
		return err
	})
	if refused != nil && !Refuses(refused) {
		return record, refused
	}
	changed, err := m.recordDeal(ctx, ts, item.Deals, ProviderOrder{Delivery: item})
	if err != nil && !errors.Is(err, orders.ErrConflictingFact) {
		return BusinessRecord{}, err
	}
	record.Taken = record.Taken || changed
	return record, cmp.Or(err, refused)
}

// Refuses tells whether err says that what was reported cannot be taken, as another report of the same
// would be told again.
func Refuses(err error) bool {
	if refusal, ok := errors.AsType[*validation.RefusalError](err); ok && refusal.Kind() == validation.KindUnavailable {
		return false
	}
	return errors.Is(err, events.ErrRejected) || validation.IsRefusal(err)
}

func (m *Module) recordOperation(ctx context.Context, ts *scoped.Scoped, item BusinessEvent) (BusinessRecord, error) {
	event := item.Operation
	var none BusinessRecord
	if event.GetIgnore() != nil {
		return none, nil
	}
	if event.GetIdentify() != nil {
		person, err := m.IdentifyBusinessEventIn(ctx, ts, item)
		return BusinessRecord{Taken: person.ContactID != 0, LeftOut: person.LeftOut}, err
	}
	track := event.GetTrack()
	if track == nil || orders.IsOrderAction(track.GetAction()) {
		return none, eventintake.Reject(i18n.Msg(i18n.ErrorsBusinessOperationUnsupported, nil))
	}
	properties, err := businessObject(track.GetPropertiesJson())
	if err != nil {
		return none, err
	}
	at := item.ReceivedAt
	if timestamp := event.GetOccurredAt(); timestamp != nil {
		if err := timestamp.CheckValid(); err != nil {
			return none, eventintake.Reject(i18n.Msg(i18n.ErrorsBusinessTimeInvalid, nil))
		}
		at = timestamp.AsTime()
	}
	in := m.settled(Input{
		SubjectID: event.GetUserId(), Email: lo.EmptyableToPtr(event.GetEmail()), Phone: lo.EmptyableToPtr(event.GetPhone()),
		Action: track.GetAction(), Properties: properties, OccurredAt: at,
		ClientEventID: fmt.Sprintf("%s:%d", item.DeliveryKey, item.Position),
		Door:          &Door{Namespace: fmt.Sprintf("business:%d", item.ConnectionID), LateAsBackfill: true, ReceivedAt: item.ReceivedAt},
	})
	if err := m.validateEvent(in); err != nil {
		return none, err
	}
	keys := in.keys()
	person, err := m.businessContactReference(ctx, ts, keys, item)
	if err != nil || (person == 0 && (in.Backfill || !namesBusinessPerson(keys))) {
		return none, err
	}
	collected := m.collected(ts, in, in.Door.Namespace)
	collected.ContactID = person
	return m.acceptBusinessClaim(ctx, ts, in, collected, keys, item.ConsentEvidence)
}

// businessContactReference uses an earlier Identify only when the action does not supply a
// different identity of its own.
func (m *Module) businessContactReference(ctx context.Context, ts *scoped.Scoped, keys contacts.AliasKeys, in BusinessEvent) (int64, error) {
	if in.IdentifiedContact != 0 && businessfacts.UsesIdentify(lo.FromPtr(keys.SubjectID), in.IdentifiedSubject,
		in.Operation.GetAnonymousId(), keys.Email, keys.Phone) {
		return m.contacts.ReferenceID(ctx, ts, in.IdentifiedContact)
	}
	return m.contacts.ResolveID(ctx, ts, keys)
}

func namesBusinessPerson(keys contacts.AliasKeys) bool {
	return businessfacts.NamesPerson(lo.FromPtr(keys.SubjectID), lo.FromPtr(keys.Email), lo.FromPtr(keys.Phone))
}

// acceptBusinessClaim creates a Contact only after the action passes its replay and financial
// checks. A refusal rolls back the receipt and the Contact together. It names what a Contact it
// created was written without.
func (m *Module) acceptBusinessClaim(ctx context.Context, ts *scoped.Scoped, in Input, collected *events.CollectedEvent, keys contacts.AliasKeys, consent *confirmations.Evidence) (BusinessRecord, error) {
	record := BusinessRecord{Taken: true}
	err := ts.Savepoint(ctx, func() error {
		_, err := m.accept(ctx, ts, in, collected, func() error {
			if collected.ContactID == 0 {
				person, err := m.claimBusinessContact(ctx, ts, keys, nil)
				collected.ContactID, record.LeftOut = person.ContactID, person.LeftOut
				if err != nil {
					return err
				}
			}
			if consent == nil || in.Backfill || collected.ContactID == 0 || in.Email == nil {
				return nil
			}
			evidence := *consent
			evidence.OccurredAt = in.OccurredAt
			recorded, err := m.contacts.ImportSourceEmailConsentIn(ctx, ts, collected.ContactID, contacts.SourceEmailConsent{Address: *in.Email, Evidence: evidence})
			if recorded {
				record.Consented = collected.ContactID
			}
			return err
		})
		return err
	})
	return record, err
}

// IdentifyBusinessEventIn applies a claim and returns the actual Contact it resolved.
func (m *Module) IdentifyBusinessEventIn(ctx context.Context, ts *scoped.Scoped, in BusinessEvent) (BusinessPerson, error) {
	var none BusinessPerson
	event := in.Operation
	traits, err := businessObject(event.GetIdentify().GetTraitsJson())
	if err != nil {
		return none, err
	}
	email, _ := traits["email"].(string)
	phone, _ := traits["phone"].(string)
	keys := contacts.AliasKeys{
		SubjectID: lo.EmptyableToPtr(event.GetUserId()),
		Email:     lo.EmptyableToPtr(cmp.Or(event.GetEmail(), email)),
		Phone:     lo.EmptyableToPtr(cmp.Or(event.GetPhone(), phone)),
	}
	var backfill bool
	if at := event.GetOccurredAt(); at != nil {
		if err := at.CheckValid(); err != nil {
			return none, eventintake.Reject(i18n.Msg(i18n.ErrorsBusinessTimeInvalid, nil))
		}
		backfill = at.AsTime().Before(in.ReceivedAt.Add(-m.live.Window))
	}
	if backfill || !namesBusinessPerson(keys) {
		id, err := m.contacts.ResolveID(ctx, ts, keys)
		return BusinessPerson{ContactID: id}, err
	}
	return m.claimBusinessContact(ctx, ts, keys, traits)
}

func (m *Module) claimBusinessContact(ctx context.Context, ts *scoped.Scoped, keys contacts.AliasKeys, traits map[string]any) (BusinessPerson, error) {
	claim, err := m.contacts.WithReachableEmail(ctx, ts, claimOf(keys, traits))
	if err != nil {
		return BusinessPerson{}, err
	}
	return m.claimContact(ctx, ts, keys, claim)
}

// claimOf is what a service says of a person: a claim, never proven (ADR 0339, ADR 0396).
func claimOf(keys contacts.AliasKeys, traits map[string]any) contacts.UpsertInput {
	return contacts.UpsertInput{
		SubjectID: keys.SubjectID, Email: keys.Email, Phone: keys.Phone, Traits: traits, Claimed: true,
		// A person types a national number without a country code: it does not cost them the rest.
		LeavesOutBadPhone: true,
		// The keys hold a phone when the Event carries one of its own: the trait then says nothing.
		PhoneNotText: businessfacts.PhoneNotText(keys.Phone, traits["phone"]),
	}
}

func businessObject(raw []byte) (map[string]any, error) {
	value, ok := businessfacts.ParseObject(raw)
	if !ok {
		return nil, eventintake.Reject(i18n.Msg(i18n.ErrorsBusinessObjectRequired, nil))
	}
	return value, nil
}
