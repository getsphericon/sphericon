// Package eventsunchecked holds the Events part of a Contact's Erasure: deleting the subject's
// customer-tracked Events and anonymizing its system Events. It is a step of a Contact's Erasure
// (ADR 0021), which harms a live Contact when it runs alone: the use case
// internal/usecase/contacterasure runs each owner's step in its order, in the one transaction of
// the Erasure. It also holds the deletion of the opens and clicks a refusal's reach-back takes
// back. Only a use case may
// import this one, or an unchecked operation of orchestration that only a use case imports in
// turn, the reach-back (ADR 0110). The events module does not import it.
package eventsunchecked

import (
	"context"
	"encoding/json"
	"slices"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/trackingattempt"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/forgotten"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// eraseChunk bounds how many ids go into one IN (...) list of an Erasure, well below the driver's
// bind-parameter limit.
const eraseChunk = 10_000

// Module holds the Events steps of the operations that remove Events: a Contact's Erasure and a
// refusal's reach-back. It holds nothing: every call takes the scope of its caller's transaction.
type Module struct{ registry *events.Registry }

// New builds the module over the registry that says which Events an Erasure keeps.
func New(registry *events.Registry) *Module { return &Module{registry: registry} }

// Subject is whom an Erasure erases the Events of: the Contact (0 for a subject without one), its
// phone and addresses ("" and empty then) and its Visitors.
type Subject struct {
	SubjectID string
	ContactID int64
	Phone     string
	Addresses []string
	Visitors  []events.VisitorRef
}

// emails is the subject's addresses in the Email case the Events store them in.
func (subj Subject) emails() []emailaddress.Address {
	return lo.FilterMap(subj.Addresses, func(raw string, _ int) (emailaddress.Address, bool) {
		address, err := emailaddress.Parse(raw)
		return address, err == nil
	})
}

// Events is the predicate of the Events that are the subject's, those EraseSubject deletes or
// anonymizes: by contact_id (Identify stitched earlier anonymous Events onto it), by the visitor
// ids (Events not yet stitched, each matched with its Event source), and, of those that name no
// Contact, by the phone and the addresses. false when the subject names nothing an Event is found
// by.
func (subj Subject) Events() (predicate.Event, bool) {
	var matches []predicate.Event
	if subj.ContactID != 0 {
		matches = append(matches, event.ContactID(subj.ContactID))
	}
	if subj.Phone != "" {
		matches = append(matches, event.And(event.ContactIDIsNil(), event.Phone(subj.Phone)))
	}
	if addresses := subj.emails(); len(addresses) > 0 {
		matches = append(matches, event.And(event.ContactIDIsNil(), event.EmailIn(addresses...)))
	}
	for _, v := range subj.Visitors {
		matches = append(matches, v.EventMatch())
	}
	if len(matches) == 0 {
		return nil, false
	}
	return event.Or(matches...), true
}

// EraseSubject is the Events part of a Contact's Erasure (ADR 0021): it deletes the subject's
// customer-tracked Events and anonymizes its system Events in place. Events are found by
// contact_id (Identify stitched earlier anonymous Events onto it), by the subject's visitor ids
// (Events not yet stitched, each matched with its Event source), and, of those that name no Contact,
// by the subject's phone and addresses, whatever their action. An Event that names another Contact,
// who had the phone or the address before, stays that Contact's and loses it. Run it inside the
// Erasure's transaction.
func (m *Module) EraseSubject(ctx context.Context, s *ent.Scoped, subj Subject) error {
	contactID, phone, visitors := subj.ContactID, subj.Phone, subj.Visitors
	addresses := subj.emails()
	var attempts []predicate.TrackingAttempt
	if contactID != 0 {
		attempts = append(attempts, trackingattempt.ContactID(contactID))
	}
	if subj.SubjectID != "" {
		attempts = append(attempts, trackingattempt.And(trackingattempt.ContactIDIsNil(), trackingattempt.SubjectID(subj.SubjectID)))
	}
	if phone != "" {
		attempts = append(attempts, trackingattempt.Phone(phone))
	}
	if len(addresses) > 0 {
		attempts = append(attempts, trackingattempt.EmailIn(addresses...))
	}
	for _, v := range visitors {
		attempts = append(attempts, v.AttemptMatch())
	}
	if len(attempts) > 0 {
		if _, err := s.TrackingAttempt().Delete().Where(trackingattempt.Or(attempts...)).Exec(ctx); err != nil {
			return err
		}
	}
	match, ok := subj.Events()
	if !ok {
		return nil
	}
	keptActions := lo.Filter(m.registry.Names(), func(action string, _ int) bool { return m.registry.KeptOnErasure(action) })
	if _, err := s.Event().Delete().Where(match, event.ActionNotIn(keptActions...)).Exec(ctx); err != nil {
		return err
	}
	rows, err := s.Event().Query().Where(match, event.ActionIn(keptActions...)).Select(event.FieldID, event.FieldAction, event.FieldProperties).All(ctx)
	if err != nil {
		return err
	}

	// Anonymized Events grouped by the properties they keep, so each distinct property
	// set is one bulk update.
	type keptGroup struct {
		props map[string]any
		ids   []int64
	}
	kept := map[string]*keptGroup{}
	for _, e := range rows {
		capability, _ := systemevent.ForAction(e.Action)
		props := lo.PickByKeys(e.Properties, capability.AnonymousProperties)
		key, err := json.Marshal(props) // map keys marshal sorted: a stable group key
		if err != nil {
			return err
		}
		g, ok := kept[string(key)]
		if !ok {
			g = &keptGroup{props: props}
			kept[string(key)] = g
		}
		g.ids = append(g.ids, e.ID)
	}

	for _, g := range kept {
		for _, chunk := range lo.Chunk(g.ids, eraseChunk) {
			if _, err := s.Event().Update().Where(event.IDIn(chunk...)).
				ClearContactID().ClearVisitorID().ClearEventSourceID().ClearEmail().ClearPhone().ClearSubjectID().
				ClearURL().ClearBroadcastID().ClearAutomationID().ClearAutomationVersionID().ClearAutomationStepID().ClearSourceID().
				SetAnonymized(true).
				SetProperties(g.props).
				Save(ctx); err != nil {
				return err
			}
		}
	}
	return forget(ctx, s, phone, addresses)
}

// forget clears phone and addresses from the Events that still carry them once the subject's own are
// deleted or anonymized: another Contact's, of the time it had them. Whatever repeats the value goes
// with the column that holds it: the subject id, the link, the source id and each property.
func forget(ctx context.Context, s *ent.Scoped, phone string, addresses []emailaddress.Address) error {
	var carrying []predicate.Event
	if len(addresses) > 0 {
		carrying = append(carrying, event.EmailIn(addresses...))
	}
	if phone != "" {
		carrying = append(carrying, event.Phone(phone))
	}
	if len(carrying) == 0 {
		return nil
	}
	rows, err := s.Event().Query().Where(event.Or(carrying...)).
		Select(event.FieldID, event.FieldEmail, event.FieldPhone, event.FieldSubjectID, event.FieldURL, event.FieldSourceID, event.FieldProperties).All(ctx)
	if err != nil {
		return err
	}
	values := forgotten.Of(append(lo.Map(addresses, func(a emailaddress.Address, _ int) string { return a.String() }), phone)...)
	for _, e := range rows {
		update := s.Event().UpdateOneID(e.ID).SetProperties(values.Without(e.Properties))
		if e.Email != nil && slices.Contains(addresses, *e.Email) {
			update.ClearEmail()
		}
		if e.Phone != nil && *e.Phone == phone {
			update.ClearPhone()
		}
		if values.In(e.SubjectID) {
			update.ClearSubjectID()
		}
		if values.In(lo.FromPtr(e.URL)) {
			update.ClearURL()
		}
		if values.In(lo.FromPtr(e.SourceID)) {
			update.ClearSourceID()
		}
		if err := update.Exec(ctx); err != nil {
			return err
		}
	}
	return nil
}
