// Package trackingattemptsunchecked holds the Tracking attempts part of a Contact's Erasure. It is a
// step of a Contact's Erasure (ADR 0021), which harms a live Contact when it runs alone: the use case
// internal/usecase/contacterasure runs each owner's step in its order, in the one transaction of
// the Erasure. Only a use case may import this one (ADR 0110).
package trackingattemptsunchecked

import (
	"context"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/trackingattempt"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/trackingattempts"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

// Module holds the Tracking attempts step of a Contact's Erasure. It holds nothing: every call takes
// the scope of its caller's transaction.
type Module struct{}

// New builds the module.
func New() *Module { return &Module{} }

// Subject is whom an Erasure erases the attempts of: the customer's own id for the person ("" for an
// Internal Contact and for a subject without one), the Contact (0 for a subject without one), its
// phone and addresses ("" and empty then) and its Visitors.
type Subject struct {
	SubjectID string
	ContactID int64
	Phone     string
	Addresses []string
	Visitors  []events.VisitorRef
}

// EraseSubject deletes the subject's Tracking attempts (ADR 0021): those of the Contact, those of
// its Visitors, those that name its phone or one of its addresses, and, of those that name no
// Contact, those of its subject id. Run it inside the Erasure's transaction.
func (m *Module) EraseSubject(ctx context.Context, s *ent.Scoped, subj Subject) error {
	var matches []predicate.TrackingAttempt
	if subj.ContactID != 0 {
		matches = append(matches, trackingattempt.ContactID(subj.ContactID))
	}
	if subj.SubjectID != "" {
		matches = append(matches, trackingattempt.And(trackingattempt.ContactIDIsNil(), trackingattempt.SubjectID(subj.SubjectID)))
	}
	if subj.Phone != "" {
		matches = append(matches, trackingattempt.Phone(subj.Phone))
	}
	addresses := lo.FilterMap(subj.Addresses, func(raw string, _ int) (emailaddress.Address, bool) {
		address, err := emailaddress.Parse(raw)
		return address, err == nil
	})
	if len(addresses) > 0 {
		matches = append(matches, trackingattempt.EmailIn(addresses...))
	}
	for _, v := range subj.Visitors {
		matches = append(matches, trackingattempts.VisitorMatch(v))
	}
	if len(matches) == 0 {
		return nil
	}
	_, err := s.TrackingAttempt().Delete().Where(trackingattempt.Or(matches...)).Exec(ctx)
	return err
}
