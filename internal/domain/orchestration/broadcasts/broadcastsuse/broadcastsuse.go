// Package broadcastsuse reads the use the Broadcasts make of a row: the Definition use of an armed
// Broadcast's pinned Segment version (ADR 0316) and the Live use of the Broadcasts that will still send
// (ADR 0099). It is a reader of the Removal check (internal/domain/orchestration/removalcheck), the
// one package easement lets import it, and which builds its Module, so every removal that checks a
// row reads every holder. The broadcasts module does not import it.
package broadcastsuse

import (
	"context"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/domain/contacts/segments"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/liveuse"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/customfieldtype"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
)

// Module is the Broadcasts' reader of their Definition use and Live use (docs/architecture/modules.md,
// the <module>use readers).
type Module struct{}

// New builds the reader.
func New() *Module { return &Module{} }

// UsingTag returns the armed Broadcasts (scheduled, or sending and so still to be planned) whose
// pinned Segment version names the Tag by its name, in id order (ADR 0316). The Condition keeps the
// name, not an id, so deleting the Tag would change who they reach. A draft follows its Segment, which
// answers for itself; a finished Broadcast resolves nothing any more.
func (m *Module) UsingTag(ctx context.Context, l *scoped.WorkspaceLocked, name string) ([]*ent.Broadcast, error) {
	return armedWhere(ctx, l, func(c conditiontree.Segment) bool { return condition.NamesTag(c.Group, name) })
}

// UnfitForCustomFieldType returns the armed Broadcasts (scheduled, or sending and so still to be
// planned), in id order, whose pinned Segment version tests the Custom field key with a leaf a field of
// type t does not take (ADR 0316), so retyping the field would fail their planning, or names the
// field in an event test's filter (ADR 0153), which any retype would leave naming a field that is
// not there. A draft follows its Segment, which answers for itself.
func (m *Module) UnfitForCustomFieldType(ctx context.Context, l *scoped.WorkspaceLocked, key string, t customfieldtype.Type) ([]*ent.Broadcast, error) {
	return armedWhere(ctx, l, func(c conditiontree.Segment) bool { return condition.HoldsCustomField(c.Group, key, t) })
}

// ScheduledInTopic returns the Workspace's scheduled or sending Broadcasts that belong to the Topic, in
// id order: the Live use that holds a Topic against its archive (ADR 0276), since they send under it
// when they go out. A draft sends nothing until it is scheduled, and its Schedule is refused while the
// Topic is archived; a finished or archived Broadcast is history.
func (m *Module) ScheduledInTopic(ctx context.Context, l *scoped.WorkspaceLocked, topicID int64) ([]*ent.Broadcast, error) {
	return l.Broadcast().Query().
		Where(broadcast.TopicID(topicID), broadcast.SendStateIn(sendstate.Scheduled, sendstate.Sending)).
		Order(ent.Asc(broadcast.FieldID)).
		Select(broadcast.FieldID, broadcast.FieldName).
		All(ctx)
}

// armedWhere returns the armed Broadcasts whose pinned Segment version's Condition satisfies holds,
// in id order.
func armedWhere(ctx context.Context, l *scoped.WorkspaceLocked, holds func(conditiontree.Segment) bool) ([]*ent.Broadcast, error) {
	armed, err := l.Broadcast().Query().
		Where(broadcast.SendStateIn(sendstate.Scheduled, sendstate.Sending), broadcast.SegmentIDNotNil(), broadcast.SegmentVersionNotNil()).
		Order(ent.Asc(broadcast.FieldID)).
		Select(broadcast.FieldID, broadcast.FieldName, broadcast.FieldSegmentID, broadcast.FieldSegmentVersion).
		All(ctx)
	if err != nil {
		return nil, err
	}
	pinOf := func(b *ent.Broadcast, _ int) segments.Pin { return segments.PinOf(b.SegmentID, b.SegmentVersion) }
	held, err := segments.NewVersions().Holding(ctx, l.Scope(), lo.Map(armed, pinOf), holds)
	if err != nil {
		return nil, err
	}
	return lo.Filter(armed, func(b *ent.Broadcast, i int) bool { return held[pinOf(b, i)] }), nil
}

// LiveSends returns the sends of the Broadcasts in Live use (ADR 0099), in id order: one per
// scheduled or sending Broadcast, through the Integration its Send route takes and from its own
// From. A draft sends nothing until it is scheduled (ADR 0065); a sent or failed Broadcast is
// history.
func (m *Module) LiveSends(ctx context.Context, l *scoped.WorkspaceLocked) ([]liveuse.Send, error) {
	live, err := l.Broadcast().Query().
		Where(broadcast.SendStateIn(sendstate.Scheduled, sendstate.Sending)).
		Order(ent.Asc(broadcast.FieldID)).
		Select(broadcast.FieldID, broadcast.FieldName, broadcast.FieldChannel, broadcast.FieldIntegrationID, broadcast.FieldFromEmail).
		All(ctx)
	if err != nil {
		return nil, err
	}
	through := integrations.NewThroughs(l.Scope())
	sends := make([]liveuse.Send, 0, len(live))
	for _, b := range live {
		integ, err := through.Of(ctx, b.Channel, b.IntegrationID)
		if err != nil {
			return nil, err
		}
		sends = append(sends, liveuse.Send{
			User:        liveuse.BroadcastUser(b),
			Channel:     b.Channel,
			Integration: integ,
			From:        lo.FromPtr(b.FromEmail),
		})
	}
	return sends, nil
}
