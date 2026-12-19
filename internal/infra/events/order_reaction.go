package events

import (
	"context"
	"fmt"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
)

// OrderReaction is what an order Event's stored row says to react to: the Contact and the source id
// the Event was recorded with, and its properties as the producer would have read them off the
// event (ADR 0235).
type OrderReaction struct {
	ContactID  int64
	SourceID   string
	Properties map[string]any
}

// ReactionTo reads the order Event of the row rowID, in the transaction s is bound to. It is nil
// when the Event has nothing to react to: Erasure removed its row, or it never had a Contact or a
// source id.
func ReactionTo(ctx context.Context, s *ent.Scoped, rowID int64) (*OrderReaction, error) {
	row, err := s.Event().Query().Where(event.ID(rowID)).Only(ctx)
	if ent.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read the order Event to queue its reactions: %w", err)
	}
	if row.ContactID == nil || row.SourceID == nil {
		return nil, nil
	}
	return &OrderReaction{ContactID: *row.ContactID, SourceID: *row.SourceID, Properties: BoundedProperties(row.Properties)}, nil
}
