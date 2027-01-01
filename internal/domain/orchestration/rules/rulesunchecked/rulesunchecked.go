// Package rulesunchecked holds the part of an Erasure that reaches the copy of an Event's properties
// a Rule Firing keeps for a Contact who stays. It is a step of an Erasure (ADR 0021), which harms a
// live Contact when it runs alone: the use case internal/usecase/contacterasure runs each owner's
// step in its order, in the one transaction of the Erasure; only a use case may import this one
// (ADR 0110). The rules module does not import it.
package rulesunchecked

import (
	"context"

	"github.com/getsphericon/sphericon/ent/rulefiring"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/kernel/forgotten"
)

// Module holds the step; the use case that runs it builds its own in its constructor
// (docs/architecture/modules.md, the unchecked operations).
type Module struct{}

// New builds the unchecked operations; they need nothing but the scope each call is given.
func New() *Module { return &Module{} }

// Forget takes values out of the copies kept for the Contacts of contactIDs. The Firings stay and go
// on with what is left. Run it inside the Erasure's transaction.
func (m *Module) Forget(ctx context.Context, s *scoped.Scoped, contactIDs []int64, values forgotten.Values) error {
	if len(contactIDs) == 0 {
		return nil
	}
	firings, err := s.RuleFiring().Query().
		Where(rulefiring.ContactIDIn(contactIDs...), rulefiring.PropertiesNotNil()).
		Select(rulefiring.FieldID, rulefiring.FieldProperties).All(ctx)
	if err != nil {
		return err
	}
	for _, f := range firings {
		if err := s.RuleFiring().UpdateOneID(f.ID).SetProperties(values.Without(f.Properties)).Exec(ctx); err != nil {
			return err
		}
	}
	return nil
}
