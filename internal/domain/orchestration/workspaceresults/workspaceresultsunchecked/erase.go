// Package workspaceresultsunchecked holds the Result credits' part of a Contact's Erasure
// (ADR 0021, ADR 0404): run for a Contact nobody erases, it would take figures from the reports.
// Only a use case may import it (ADR 0110).
package workspaceresultsunchecked

import (
	"context"
	"fmt"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/resultcredit"
	"github.com/getsphericon/sphericon/ent/scoped"
)

// chunk bounds how many ids go into one IN (...) list, well below the driver's bind-parameter limit.
const chunk = 10_000

// Module holds the step. It holds nothing: every call takes the scope of its caller's transaction.
type Module struct{}

// New builds the module.
func New() *Module { return &Module{} }

// EraseEventCredits removes the credits of the Events which matches: those an Erasure deletes or
// anonymizes. Run it in the Erasure's transaction, before the Events lose what they are matched by.
// The credits of the Contact's own go with its row besides.
func (m *Module) EraseEventCredits(ctx context.Context, s *scoped.Scoped, which predicate.Event) error {
	// The Events are held first: a credit being made of one holds it FOR SHARE, so it has committed
	// by now, and the delete below reads it.
	ids, err := s.Event().Query().Where(which).Order(ent.Asc(event.FieldID)).ForUpdate().IDs(ctx)
	if err != nil {
		return fmt.Errorf("hold the Events of the subject: %w", err)
	}
	for _, part := range lo.Chunk(ids, chunk) {
		if _, err := s.ResultCredit().Delete().Where(resultcredit.EventIDIn(part...)).Exec(ctx); err != nil {
			return fmt.Errorf("delete the Result credits of the subject's Events: %w", err)
		}
	}
	return nil
}
