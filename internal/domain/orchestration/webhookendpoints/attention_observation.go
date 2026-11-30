package webhookendpoints

import (
	"context"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/infra/events"
)

// attentionIdentity distinguishes items by the kind and the object they describe.
type attentionIdentity struct{ kind, objectType, objectID string }

// RecordAttention compares this observation with the previous one. The first observation
// establishes the baseline silently, including when it has no items.
func (m *Module) RecordAttention(ctx context.Context, l *ent.WorkspaceLocked, blocked []events.AttentionChange) error {
	baseline, err := l.AttentionBaseline().Query().Exist(ctx)
	if err != nil {
		return err
	}
	stored, err := l.AttentionItem().Query().All(ctx)
	if err != nil {
		return err
	}
	prior := make(map[attentionIdentity]*ent.AttentionItem, len(stored))
	for _, row := range stored {
		prior[attentionIdentity{row.Kind, row.ObjectType, row.ObjectID}] = row
	}
	// PostgreSQL keeps microseconds. Publish exactly the start that a later resolution will read.
	now := m.now().UTC().Truncate(time.Microsecond)
	for _, item := range blocked {
		key := attentionIdentity{item.Kind, item.ObjectType, item.ObjectID}
		if _, ok := prior[key]; ok {
			delete(prior, key)
			continue
		}
		if item.StartedAt.IsZero() {
			item.StartedAt = now
		}
		item.StartedAt = item.StartedAt.UTC().Truncate(time.Microsecond)
		if err := l.AttentionItem().Create().SetKind(item.Kind).SetObjectType(item.ObjectType).SetObjectID(item.ObjectID).SetStartedAt(item.StartedAt).Exec(ctx); err != nil {
			return err
		}
		if baseline {
			if err := m.bus.PublishIn(ctx, l.Scope(), &item); err != nil {
				return err
			}
		}
	}
	for _, gone := range prior {
		change := events.AttentionChange{WorkspaceID: l.WorkspaceID(), Kind: gone.Kind, ObjectType: gone.ObjectType, ObjectID: gone.ObjectID, StartedAt: gone.StartedAt.UTC(), ResolvedAt: &now}
		if err := m.bus.PublishIn(ctx, l.Scope(), &change); err != nil {
			return err
		}
		if err := l.AttentionItem().DeleteOneID(gone.ID).Exec(ctx); err != nil {
			return err
		}
	}
	if !baseline {
		return l.AttentionBaseline().Create().Exec(ctx)
	}
	return nil
}
