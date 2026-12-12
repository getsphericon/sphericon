// Package visitorsunchecked holds the Visitor part of a Contact's Erasure. It is a step of a
// Contact's Erasure (ADR 0021), which harms a live Contact when it runs alone: the use case
// internal/usecase/contacterasure runs each owner's step in its order, in the one transaction of
// the Erasure; only a use case may import this one (ADR 0110). The visitors module does not import
// it.
package visitorsunchecked

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/visitor"
	"github.com/getsphericon/sphericon/internal/infra/events"
)

// Module holds the Visitor step of a Contact's Erasure. It holds nothing: every call takes the
// scope of the Erasure's transaction.
type Module struct{}

// New builds the module.
func New() *Module { return &Module{} }

// EraseSubject is the Visitor part of a Contact's Erasure (ADR 0021): it deletes the Visitors bound
// to the Contact and the subject's own Visitors (each by its id and its Event source), and their Telegram Bindings and Start
// tokens go with them by their cascading foreign keys. contactID is 0 for an anonymous Visitor
// without a Contact. Run it inside the Erasure's transaction, after the Visitors' Events are gone.
func (m *Module) EraseSubject(ctx context.Context, s *ent.Scoped, contactID int64, visitors []events.VisitorRef) error {
	var matches []predicate.Visitor
	if contactID != 0 {
		matches = append(matches, visitor.ContactID(contactID))
	}
	for _, v := range visitors {
		if v.EventSourceID == nil {
			matches = append(matches, visitor.And(visitor.VisitorID(v.VisitorID), visitor.EventSourceIDIsNil()))
		} else {
			matches = append(matches, visitor.And(visitor.VisitorID(v.VisitorID), visitor.EventSourceID(*v.EventSourceID)))
		}
	}
	if len(matches) == 0 {
		return nil
	}
	_, err := s.Visitor().Delete().Where(visitor.Or(matches...)).Exec(ctx)
	return err
}
