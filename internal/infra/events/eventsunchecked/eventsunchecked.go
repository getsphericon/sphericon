// Package eventsunchecked holds the Events part of a Contact's Erasure: deleting the subject's
// customer-tracked Events and anonymizing its system Events. It is a step of a Contact's Erasure
// (ADR 0021), which harms a live Contact when it runs alone: the use case
// internal/usecase/contacterasure runs each owner's step in its order, in the one transaction of
// the Erasure. The deletion of the Visitors nobody identified runs the same step for their Events
// (ADR 0215, internal/usecase/visitorretention). It also holds the deletion of the opens and clicks a
// refusal's reach-back takes back. Only a use case may
// import this one, or an unchecked operation of orchestration that only a use case imports in
// turn, the reach-back (ADR 0110). The events module does not import it.
package eventsunchecked

import (
	"context"
	"encoding/json"
	"maps"
	"slices"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/forgotten"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// eraseChunk bounds how many ids go into one IN (...) list of an Erasure, well below the driver's
// bind-parameter limit.
const eraseChunk = 10_000

// Module holds the Events steps of the operations that remove Events: a Contact's Erasure, the deletion of
// the Visitors nobody identified and a refusal's reach-back. It holds nothing: every call
// takes the scope of its caller's transaction.
type Module struct{ registry *events.Registry }

// New builds the module over the registry that says which Events an Erasure keeps.
func New(registry *events.Registry) *Module { return &Module{registry: registry} }

// Subject is whom an Erasure erases the Events of: the Contact (0 for a subject without one), its
// phone and addresses ("" and empty then) and its Visitors.
type Subject struct {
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
// anonymizes: by contact_id (Identify stitched earlier anonymous Events onto it), and, of those that
// name no Contact, by the visitor ids (each matched with its Event source), the phone and the
// addresses. An Event that names another Contact, who used the same browser before, is that Contact's.
// false when the subject names nothing an Event is found by.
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
		matches = append(matches, v.AnonymousEventMatch())
	}
	if len(matches) == 0 {
		return nil, false
	}
	return event.Or(matches...), true
}

// EraseSubject is the Events part of a Contact's Erasure (ADR 0021): it deletes the subject's
// customer-tracked Events and anonymizes its system Events in place. Events are found by
// contact_id (Identify stitched earlier anonymous Events onto it), and, of those that name no Contact,
// by the subject's visitor ids (each matched with its Event source), phone and addresses, whatever their
// action. An Event that names another Contact, who used the browser or had the phone or the address
// before, stays that Contact's and loses the phone and the address. Run it inside the Erasure's
// transaction.
func (m *Module) EraseSubject(ctx context.Context, s *scoped.Scoped, subj Subject) error {
	phone, addresses := subj.Phone, subj.emails()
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
// with the column that holds it: the subject id, the link, the source id and each property. An Event
// none of whose properties repeats a value keeps them unwritten.
func forget(ctx context.Context, s *scoped.Scoped, phone string, addresses []emailaddress.Address) error {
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
		Select(event.FieldID, event.FieldEmail, event.FieldPhone, event.FieldSubjectID, event.FieldURL, event.FieldSourceID).All(ctx)
	if err != nil {
		return err
	}
	// What stays of a property is written back, so its numbers are read as they were written.
	properties := make(map[int64]map[string]any, len(rows))
	for _, chunk := range lo.Chunk(lo.Map(rows, func(e *ent.Event, _ int) int64 { return e.ID }), eraseChunk) {
		read, err := db.ExactDocuments[map[string]any](ctx, s.Event().Query().Where(event.IDIn(chunk...)).Modify, event.FieldProperties)
		if err != nil {
			return err
		}
		maps.Copy(properties, read)
	}
	values := forgotten.Of(append(lo.Map(addresses, func(a emailaddress.Address, _ int) string { return a.String() }), phone)...)
	for _, e := range rows {
		update := s.Event().UpdateOneID(e.ID)
		if values.Within(properties[e.ID]) {
			update.SetProperties(values.Without(properties[e.ID]))
		}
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
