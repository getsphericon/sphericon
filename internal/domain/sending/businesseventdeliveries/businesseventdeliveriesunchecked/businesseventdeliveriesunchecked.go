// Package businesseventdeliveriesunchecked holds the Business event delivery part of a Contact's Erasure.
// It is a step of a Contact's Erasure (ADR 0021, ADR 0337), which harms a live customer's delivery when
// it runs alone: the use case internal/usecase/contacterasure runs each owner's step in its order, in
// the one transaction of the Erasure; only a use case may import this one (ADR 0110). The
// businesseventdeliveries module does not import it.
package businesseventdeliveriesunchecked

import (
	"context"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/businesseventdelivery"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/businesseventdeliveries"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/deliveryperson"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

// Module holds the Business event delivery part of a Contact's Erasure; the use case that runs it builds
// its own in its constructor (docs/architecture/modules.md, the unchecked operations).
type Module struct {
	deliveries *businesseventdeliveries.Module
}

// New builds the unchecked operations over the module that moves a delivery it settles.
func New(deliveries *businesseventdeliveries.Module) *Module { return &Module{deliveries: deliveries} }

// Subject is whom an Erasure takes from the deliveries: the names of the person, and its Contact (0 for an
// address no Contact holds).
type Subject struct {
	ContactID int64
	Person    deliveryperson.Person
}

// Hold locks the unsettled deliveries of the subject to the end of the Erasure's transaction, before the
// Erasure reads or locks a Contact. The processing locks a delivery before the Contact it records for, too:
// so an Erasure waits for the operation being recorded, finds the Contact it made, and never waits for it
// in a cycle.
func (m *Module) Hold(ctx context.Context, s *scoped.Scoped, subject Subject) error {
	_, err := held(ctx, s, subject)
	return err
}

// held reads and locks the deliveries that name the subject or whose last Identify was recorded as its
// Contact, in the order of their ids.
func held(ctx context.Context, s *scoped.Scoped, subject Subject) ([]*ent.BusinessEventDelivery, error) {
	matching := []predicate.BusinessEventDelivery{businesseventdeliveries.UnsettledDeliveriesOf(s.WorkspaceID(), subject.Person)}
	if subject.ContactID != 0 {
		matching = append(matching, businesseventdelivery.IdentifiedContact(subject.ContactID))
	}
	return s.BusinessEventDelivery().Query().Where(businesseventdelivery.Or(matching...)).
		Order(ent.Asc(businesseventdelivery.FieldID)).ForUpdate().All(ctx)
}

// ErasePerson is the Business event delivery part of a Contact's Erasure (ADR 0337): every delivery of the
// Workspace that waits or has failed and names the person loses them (businesseventdeliveries.ForgetPerson)
// and keeps its state. It settles as any other, an Order in it then one of no known Contact (ADR 0064). The
// delivery of a Notification reference about the person that is left with nothing to process is settled here,
// its facts dropped. The
// digests of the person's names go too, so the names find it no more. A settled delivery keeps neither
// its body nor a digest, so it is never found. Run it inside the Erasure's transaction, after Hold.
func (m *Module) ErasePerson(ctx context.Context, s *scoped.Scoped, subject Subject) error {
	deliveries, err := held(ctx, s, subject)
	if err != nil || len(deliveries) == 0 {
		return err
	}
	people := lo.FlatMap(deliveries, func(delivery *ent.BusinessEventDelivery, _ int) []deliveryperson.Person {
		return businesseventdeliveries.PeopleOf(delivery)
	})
	staying, err := stayingAmong(ctx, s, subject, people)
	if err != nil {
		return err
	}
	erased := businesseventdeliveries.Erased{ContactID: subject.ContactID, Person: subject.Person, Staying: staying}
	for _, delivery := range deliveries {
		update := s.BusinessEventDelivery().UpdateOneID(delivery.ID)
		left, ok := businesseventdeliveries.ForgetPerson(delivery, erased)
		if left.Settled != "" {
			if err := m.deliveries.SettleErasedIn(ctx, s, delivery, left); err != nil {
				return err
			}
			continue
		}
		if ok {
			update.SetNormalizedDelivery(left.Body).SetOperations(left.Operations)
		} else {
			// An unreadable delivery must not retain any personal data.
			update.ClearNormalizedDelivery().ClearNotificationFactsEncrypted()
		}
		if len(left.Digests) != 0 {
			update.SetPersonDigests(left.Digests)
		} else {
			update.ClearPersonDigests()
		}
		if err := update.Exec(ctx); err != nil {
			return err
		}
	}
	return nil
}

// stayingAmong is the Contacts among the people named that the Erasure does not erase, by the names each
// has today.
func stayingAmong(ctx context.Context, s *scoped.Scoped, subject Subject, people []deliveryperson.Person) ([]deliveryperson.Person, error) {
	names := func(of func(deliveryperson.Person) string) []string {
		return lo.Uniq(lo.Compact(lo.Map(people, func(person deliveryperson.Person, _ int) string { return of(person) })))
	}
	addresses := lo.Map(names(func(p deliveryperson.Person) string { return p.Email }), func(address string, _ int) emailaddress.Address {
		return emailaddress.Address(address)
	})
	rows, err := s.Contact().Query().
		Where(contact.IDNEQ(subject.ContactID), contact.Or(
			contact.SubjectIDIn(names(func(p deliveryperson.Person) string { return p.SubjectID })...),
			contact.EmailIn(addresses...),
			contact.PhoneIn(names(func(p deliveryperson.Person) string { return p.Phone })...),
		)).
		Select(contact.FieldSubjectID, contact.FieldEmail, contact.FieldPhone).All(ctx)
	if err != nil {
		return nil, err
	}
	return lo.Map(rows, func(row *ent.Contact, _ int) deliveryperson.Person {
		return deliveryperson.Person{SubjectID: lo.FromPtr(row.SubjectID), Email: lo.FromPtr(row.Email).String(), Phone: lo.FromPtr(row.Phone)}
	}), nil
}
