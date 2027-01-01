package visitorsunchecked

import (
	"context"
	"time"

	entsql "entgo.io/ent/dialect/sql"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/visitor"
	"github.com/getsphericon/sphericon/internal/domain/contacts/visitors"
)

// TakeUnidentifiedIn locks up to limit of the Visitors nobody identified that were last seen before a moment
// (visitors.Unidentified), the longest unseen first, in the transaction of their deletion. One that an
// Identify or a new visit is writing is passed over, and the lock reads each again, so none taken has a
// Contact or was seen since. What comes to a Visitor taken waits for the deletion and then finds none, so
// it starts a new one.
func (m *Module) TakeUnidentifiedIn(ctx context.Context, s *scoped.Scoped, before time.Time, limit int) ([]*ent.Visitor, error) {
	return s.Visitor().Query().Where(visitors.Unidentified(before)).
		Order(ent.Asc(visitor.FieldLastSeenAt, visitor.FieldID)).Limit(limit).
		ForUpdate(entsql.WithLockAction(entsql.SkipLocked)).
		All(ctx)
}

// DeleteIn deletes the Visitors ids, in the transaction that took them (TakeUnidentifiedIn) and after their
// Events; their Bindings and Start tokens go with them by their cascading foreign keys.
func (m *Module) DeleteIn(ctx context.Context, s *scoped.Scoped, ids []int64) error {
	_, err := s.Visitor().Delete().Where(visitor.IDIn(ids...)).Exec(ctx)
	return err
}
