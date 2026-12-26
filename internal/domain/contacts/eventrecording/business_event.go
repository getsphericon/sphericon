package eventrecording

import (
	"cmp"
	"context"
	"fmt"
	"time"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/confirmations"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/domain/contacts/stateless/businessfacts"
	"github.com/getsphericon/sphericon/internal/infra/eventintake"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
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
}

// RecordBusinessEventIn applies a normalized operation within the caller's delivery transaction.
func (m *Module) RecordBusinessEventIn(ctx context.Context, ts *ent.Scoped, item BusinessEvent) (bool, error) {
	event := item.Operation
	if event.GetIgnore() != nil {
		return false, nil
	}
	if event.GetIdentify() != nil {
		person, err := m.IdentifyBusinessEventIn(ctx, ts, item)
		return person != 0, err
	}
	track := event.GetTrack()
	if track == nil || orders.IsOrderAction(track.GetAction()) {
		return false, eventintake.Reject(i18n.Msg(i18n.ErrorsBusinessOperationUnsupported, nil))
	}
	properties, err := businessObject(track.GetPropertiesJson())
	if err != nil {
		return false, err
	}
	at := item.ReceivedAt
	if timestamp := event.GetOccurredAt(); timestamp != nil {
		if err := timestamp.CheckValid(); err != nil {
			return false, eventintake.Reject(i18n.Msg(i18n.ErrorsBusinessTimeInvalid, nil))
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
		return false, err
	}
	keys := contacts.AliasKeys{SubjectID: &in.SubjectID, Email: in.Email, Phone: in.Phone}
	person, err := m.businessContactReference(ctx, ts, keys, item)
	if err != nil || (person == 0 && (in.Backfill || !namesBusinessPerson(keys))) {
		return false, err
	}
	collected := m.collected(ts, in, in.Door.Namespace)
	collected.ContactID = person
	return true, m.acceptBusinessClaim(ctx, ts, in, collected, keys, item.ConsentEvidence)
}

// businessContactReference uses an earlier Identify only when the action does not supply a
// different identity of its own.
func (m *Module) businessContactReference(ctx context.Context, ts *ent.Scoped, keys contacts.AliasKeys, in BusinessEvent) (int64, error) {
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
// checks. A refusal rolls back the receipt and the Contact together.
func (m *Module) acceptBusinessClaim(ctx context.Context, ts *ent.Scoped, in Input, collected *events.CollectedEvent, keys contacts.AliasKeys, consent *confirmations.Evidence) error {
	return ts.Savepoint(ctx, func() error {
		return m.accept(ctx, ts, in, collected, func() error {
			if collected.ContactID == 0 {
				var err error
				collected.ContactID, err = m.claimBusinessContact(ctx, ts, keys, nil)
				if err != nil {
					return err
				}
			}
			if consent == nil || in.Backfill || collected.ContactID == 0 || in.Email == nil {
				return nil
			}
			evidence := *consent
			evidence.OccurredAt = in.OccurredAt
			return m.contacts.ImportSourceEmailConsentIn(ctx, ts, collected.ContactID, contacts.SourceEmailConsent{Address: *in.Email, Evidence: evidence})
		})
	})
}

// IdentifyBusinessEventIn applies a claim and returns the actual Contact it resolved.
func (m *Module) IdentifyBusinessEventIn(ctx context.Context, ts *ent.Scoped, in BusinessEvent) (int64, error) {
	event := in.Operation
	traits, err := businessObject(event.GetIdentify().GetTraitsJson())
	if err != nil {
		return 0, err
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
			return 0, eventintake.Reject(i18n.Msg(i18n.ErrorsBusinessTimeInvalid, nil))
		}
		backfill = at.AsTime().Before(in.ReceivedAt.Add(-m.live.Window))
	}
	if backfill || !namesBusinessPerson(keys) {
		return m.contacts.ResolveID(ctx, ts, keys)
	}
	return m.claimBusinessContact(ctx, ts, keys, traits)
}

func (m *Module) claimBusinessContact(ctx context.Context, ts *ent.Scoped, keys contacts.AliasKeys, traits map[string]any) (int64, error) {
	claim, err := m.contacts.WithReachableEmail(ctx, ts, businessClaim(keys, traits))
	if err != nil {
		return 0, err
	}
	return m.claimContact(ctx, ts, keys, claim)
}

// businessClaim is what a service says of a person: a claim, never proven (ADR 0339).
func businessClaim(keys contacts.AliasKeys, traits map[string]any) contacts.UpsertInput {
	return contacts.UpsertInput{
		SubjectID: keys.SubjectID, Email: keys.Email, Phone: keys.Phone, Traits: traits, Claimed: true,
		// A person types a national number without a country code: it does not cost them the rest.
		LeavesOutBadPhone: true,
	}
}

func businessObject(raw []byte) (map[string]any, error) {
	value, ok := businessfacts.ParseObject(raw)
	if !ok {
		return nil, eventintake.Reject(i18n.Msg(i18n.ErrorsBusinessObjectRequired, nil))
	}
	return value, nil
}
