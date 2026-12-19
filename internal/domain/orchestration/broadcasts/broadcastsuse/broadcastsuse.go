// Package broadcastsuse reads the use the Broadcasts make of a row: the Definition use of an armed
// Broadcast's copied Condition (ADR 0065) and the Live use of the Broadcasts that will still send
// (ADR 0099). It is a reader of the Removal check (internal/domain/orchestration/removalcheck), the
// one package easement lets import it, and which builds its Module, so every removal that checks a
// row reads every holder. The broadcasts module does not import it.
package broadcastsuse

import (
	"context"

	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/liveuse"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/vocabulary/customfieldtype"
)

// Module is the Broadcasts' reader of their Definition use and Live use (docs/architecture/modules.md,
// the <module>use readers).
type Module struct{}

// New builds the reader.
func New() *Module { return &Module{} }

// UsingTag returns the armed Broadcasts (scheduled, or sending and so still to be planned) whose
// copied Condition names the Tag by its name, in id order (ADR 0065). The copy keeps the name, not
// an id, so deleting the Tag would change who they reach. A draft follows its Segment, which
// answers for itself; a finished Broadcast resolves nothing any more.
func (m *Module) UsingTag(ctx context.Context, l *ent.WorkspaceLocked, name string) ([]*ent.Broadcast, error) {
	armed, err := armedWithCondition(ctx, l)
	if err != nil {
		return nil, err
	}
	return lo.Filter(armed, func(b *ent.Broadcast, _ int) bool {
		return condition.NamesTag(b.Condition.Group, name)
	}), nil
}

// UnfitForCustomFieldType returns the armed Broadcasts (scheduled, or sending and so still to be
// planned), in id order, whose copied Condition tests the Custom field key with a leaf a field of
// type t does not take (ADR 0065), so retyping the field would fail their planning, or names the
// field in an event test's filter (ADR 0153), which any retype would leave naming a field that is
// not there. A draft follows its Segment, which answers for itself.
func (m *Module) UnfitForCustomFieldType(ctx context.Context, l *ent.WorkspaceLocked, key string, t customfieldtype.Type) ([]*ent.Broadcast, error) {
	armed, err := armedWithCondition(ctx, l)
	if err != nil {
		return nil, err
	}
	return lo.Filter(armed, func(b *ent.Broadcast, _ int) bool {
		return condition.HoldsCustomField(b.Condition.Group, key, t)
	}), nil
}

// ScheduledInTopic returns the Workspace's scheduled or sending Broadcasts that belong to the Topic, in
// id order: the Live use that holds a Topic against its archive (ADR 0276), since they send under it
// when they go out. A draft sends nothing until it is scheduled, and its Schedule is refused while the
// Topic is archived; a finished or archived Broadcast is history.
func (m *Module) ScheduledInTopic(ctx context.Context, l *ent.WorkspaceLocked, topicID int64) ([]*ent.Broadcast, error) {
	return l.Broadcast().Query().
		Where(broadcast.TopicID(topicID), broadcast.SendStateIn(sendstate.SendStateScheduled, sendstate.SendStateSending)).
		Order(ent.Asc(broadcast.FieldID)).
		All(ctx)
}

// armedWithCondition returns the armed Broadcasts that hold a copied Condition, in id order.
func armedWithCondition(ctx context.Context, l *ent.WorkspaceLocked) ([]*ent.Broadcast, error) {
	return l.Broadcast().Query().
		Where(broadcast.SendStateIn(sendstate.SendStateScheduled, sendstate.SendStateSending), broadcast.ConditionNotNil()).
		Order(ent.Asc(broadcast.FieldID)).
		All(ctx)
}

// LiveSends returns the sends of the Broadcasts in Live use (ADR 0099), in id order: one per
// scheduled or sending Broadcast, through the Integration its Send route takes and from its own
// From. A draft sends nothing until it is scheduled (ADR 0065); a sent or failed Broadcast is
// history.
func (m *Module) LiveSends(ctx context.Context, l *ent.WorkspaceLocked) ([]liveuse.Send, error) {
	live, err := l.Broadcast().Query().
		Where(broadcast.SendStateIn(sendstate.SendStateScheduled, sendstate.SendStateSending)).
		Order(ent.Asc(broadcast.FieldID)).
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
