// Package visitorsunchecked holds the Visitor part of a Contact's Erasure (ADR 0021) and of the deletion
// of the Visitors nobody identified (ADR 0215). Each is a step that leaves a Visitor's Events behind when it
// runs alone: the use cases internal/usecase/contacterasure and internal/usecase/visitorretention run each
// owner's step in its order, in one transaction; only a use case may import this one (ADR 0110). The
// visitors module does not import it.
package visitorsunchecked

import (
	"context"

	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/visitor"
	"github.com/getsphericon/sphericon/internal/domain/contacts/visitors"
	"github.com/getsphericon/sphericon/internal/infra/events"
)

// Module holds the Visitor steps of a deletion. It holds nothing: every call takes the
// scope of its caller's transaction.
type Module struct{}

// New builds the module.
func New() *Module { return &Module{} }

// HoldIn locks the Visitor ref names to the end of the transaction, before its Events are touched. Every
// writer of both takes the Visitor first, as an Identify, a visit and the deletion of the Visitors nobody
// identified do (TakeUnidentifiedIn), so none waits for an Event of a Visitor another has. A Visitor that is
// not there, or that a deletion took meanwhile, leaves nothing to lock.
func (m *Module) HoldIn(ctx context.Context, s *scoped.Scoped, ref events.VisitorRef) error {
	_, err := s.Visitor().Query().
		Where(visitors.Ref{EventSourceID: ref.EventSourceID, VisitorID: ref.VisitorID}.Match()...).
		ForUpdate().All(ctx)
	return err
}

// EraseSubject is the Visitor part of a Contact's Erasure (ADR 0021): it deletes the Visitors bound
// to the Contact and the subject's own Visitors (each by its id and its Event source), and their Telegram Bindings and Start
// tokens go with them by their cascading foreign keys. contactID is 0 for an anonymous Visitor
// without a Contact. Run it inside the Erasure's transaction, after the Visitors' Events are gone.
func (m *Module) EraseSubject(ctx context.Context, s *scoped.Scoped, contactID int64, refs []events.VisitorRef) error {
	var matches []predicate.Visitor
	if contactID != 0 {
		matches = append(matches, visitor.ContactID(contactID))
	}
	for _, v := range refs {
		matches = append(matches, visitor.And(visitors.Ref{EventSourceID: v.EventSourceID, VisitorID: v.VisitorID}.Match()...))
	}
	if len(matches) == 0 {
		return nil
	}
	_, err := s.Visitor().Delete().Where(visitor.Or(matches...)).Exec(ctx)
	return err
}
