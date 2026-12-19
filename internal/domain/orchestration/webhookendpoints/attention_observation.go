package webhookendpoints

import (
	"context"
	"fmt"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events/orchestrationevents"
	"github.com/getsphericon/sphericon/internal/vocabulary/closedset"
)

var _ = db.Declare(
	db.Fault("attentionbaseline_workspace_id", "RecordAttention establishes the first baseline under the Workspace lock"),
	db.Fault("attentionitem_workspace_id_kind_object_type_object_id", "RecordAttention inserts each newly blocked identity once under the Workspace lock"),
)

// attentionIdentity distinguishes items by the kind and the object they describe.
type attentionIdentity struct {
	kind       orchestrationevents.AttentionKind
	objectType orchestrationevents.AttentionObjectType
	objectID   string
}

// BlockedItem is a current source observation. A zero StartedAt means the source does not record it.
type BlockedItem struct {
	Kind       orchestrationevents.AttentionKind
	ObjectType orchestrationevents.AttentionObjectType
	ObjectID   string
	StartedAt  time.Time
	// Bounces are the hard bounces of a Broadcast held for them, when the item is about that.
	Bounces *orchestrationevents.AttentionBounces
}

// RecordAttention compares this observation with the previous one. The first observation
// establishes the baseline silently, including when it has no items.
func (m *Module) RecordAttention(ctx context.Context, l *ent.WorkspaceLocked, blocked []BlockedItem) error {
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
		kind, ok := closedset.Parse(row.Kind, orchestrationevents.AttentionKinds)
		if !ok {
			return fmt.Errorf("attention item %d: %q is no attention kind", row.ID, row.Kind)
		}
		objectType, ok := closedset.Parse(row.ObjectType, orchestrationevents.AttentionObjectTypes)
		if !ok {
			return fmt.Errorf("attention item %d: %q is no attention object type", row.ID, row.ObjectType)
		}
		prior[attentionIdentity{kind, objectType, row.ObjectID}] = row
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
		if err := l.AttentionItem().Create().SetKind(string(item.Kind)).SetObjectType(string(item.ObjectType)).SetObjectID(item.ObjectID).SetStartedAt(item.StartedAt).Exec(ctx); err != nil {
			return err
		}
		if baseline {
			change := orchestrationevents.AttentionChange{WorkspaceID: l.WorkspaceID(), Kind: item.Kind, ObjectType: item.ObjectType, ObjectID: item.ObjectID, StartedAt: item.StartedAt, Bounces: item.Bounces}
			if err := m.bus.PublishIn(ctx, l.Scope(), &change); err != nil {
				return err
			}
		}
	}
	for identity, gone := range prior {
		change := orchestrationevents.AttentionChange{WorkspaceID: l.WorkspaceID(), Kind: identity.kind, ObjectType: identity.objectType, ObjectID: gone.ObjectID, StartedAt: gone.StartedAt.UTC(), ResolvedAt: &now}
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
