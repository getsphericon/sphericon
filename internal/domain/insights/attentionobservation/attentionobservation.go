// Package attentionobservation owns what the Needs attention webhooks diff (ADR 0187): the blocked
// items a Workspace's last observation saw and the mark that it made a first one. A use case reads
// the current blocked items and asks Record to compare them with the previous observation. The
// module publishes the opening and the resolution of each item; which endpoints receive them is the
// webhook endpoints' own rule.
package attentionobservation

import (
	"context"
	"fmt"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/orchestrationevents"
	"github.com/getsphericon/sphericon/internal/vocabulary/closedset"
)

var _ = db.Declare(
	db.Fault("attentionbaseline_workspace_id", "Record establishes the first baseline under the Workspace lock"),
	db.Fault("attentionitem_workspace_id_kind_object_type_object_id", "Record inserts each newly blocked identity once under the Workspace lock"),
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

// Module records observations.
type Module struct {
	bus *events.Bus
	now func() time.Time
}

// New builds the module. now is the Instance clock, which dates a start the source does not record.
func New(bus *events.Bus, now func() time.Time) *Module { return &Module{bus: bus, now: now} }

// Forget drops the previous observation, so that the next one is a silent baseline again. A use
// case runs it while no endpoint subscribes: an observation made by an earlier subscription is none
// for a later one, even if the gap fell between two observations.
func (*Module) Forget(ctx context.Context, l *scoped.WorkspaceLocked) error {
	if _, err := l.AttentionItem().Delete().Exec(ctx); err != nil {
		return err
	}
	_, err := l.AttentionBaseline().Delete().Exec(ctx)
	return err
}

// Record compares this observation with the previous one. The first observation
// establishes the baseline silently, including when it has no items.
func (m *Module) Record(ctx context.Context, l *scoped.WorkspaceLocked, blocked []BlockedItem) error {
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
