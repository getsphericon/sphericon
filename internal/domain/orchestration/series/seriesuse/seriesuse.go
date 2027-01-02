// Package seriesuse reads the use the Broadcast series make of a row (ADR 0135): the Definition use of
// the Segment version a published series pinned (ADR 0316), and the Live use of an active series, whose
// next issue is not made yet (ADR 0140). It is a reader of the Removal check
// (internal/domain/orchestration/removalcheck), the one package easement lets import it, and which builds
// its Module, so every removal that checks a row reads every holder. The series module does not import it.
package seriesuse

import (
	"context"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcastseries"
	"github.com/getsphericon/sphericon/ent/broadcastseriesversion"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/domain/contacts/segments"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/liveuse"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/customfieldtype"
	"github.com/getsphericon/sphericon/internal/vocabulary/definitionstate"
)

// Module is the series' reader of their Definition use and Live use (docs/architecture/modules.md, the
// <module>use readers).
type Module struct{}

// New builds the reader.
func New() *Module { return &Module{} }

// UsingTag returns the series, in id order, whose live version pinned a Segment version whose Condition
// names the Tag. An archived or inactive one counts: a Publish of the same version keeps its pin. A draft
// pins nothing and follows its Segment, which answers for itself.
func (m *Module) UsingTag(ctx context.Context, l *scoped.WorkspaceLocked, name string) ([]*ent.BroadcastSeries, error) {
	return pinning(ctx, l, func(c conditiontree.Segment) bool { return condition.NamesTag(c.Group, name) })
}

// UnfitForCustomFieldType returns the series, in id order, whose live version pinned a Segment version
// whose Condition tests the Custom field key with a leaf a field of type t does not take, or names it in
// an event test's filter (ADR 0153).
func (m *Module) UnfitForCustomFieldType(ctx context.Context, l *scoped.WorkspaceLocked, key string, t customfieldtype.Type) ([]*ent.BroadcastSeries, error) {
	return pinning(ctx, l, func(c conditiontree.Segment) bool { return condition.HoldsCustomField(c.Group, key, t) })
}

// pinning returns the series whose live version pinned a Segment version that holds.
func pinning(ctx context.Context, l *scoped.WorkspaceLocked, holds func(conditiontree.Segment) bool) ([]*ent.BroadcastSeries, error) {
	pins, err := l.BroadcastSeriesVersion().Query().
		Where(
			broadcastseriesversion.PublicationStateEQ(definitionstate.PublicationStateLive),
			broadcastseriesversion.SegmentIDNotNil(), broadcastseriesversion.SegmentVersionNotNil(),
		).
		Select(broadcastseriesversion.FieldBroadcastSeriesID, broadcastseriesversion.FieldSegmentID, broadcastseriesversion.FieldSegmentVersion).
		All(ctx)
	if err != nil || len(pins) == 0 {
		return nil, err
	}
	pinOf := func(v *ent.BroadcastSeriesVersion, _ int) segments.Pin {
		return segments.PinOf(v.SegmentID, v.SegmentVersion)
	}
	held, err := segments.NewVersions().Holding(ctx, l.Scope(), lo.Map(pins, pinOf), holds)
	if err != nil {
		return nil, err
	}
	ids := lo.FilterMap(pins, func(v *ent.BroadcastSeriesVersion, i int) (int64, bool) {
		return v.BroadcastSeriesID, held[pinOf(v, i)]
	})
	if len(ids) == 0 {
		return nil, nil
	}
	return l.BroadcastSeries().QueryWithArchived().Where(broadcastseries.IDIn(ids...)).Order(ent.Asc(broadcastseries.FieldID)).
		Select(broadcastseries.FieldID, broadcastseries.FieldName).All(ctx)
}

// active reads the active series with their live versions, in id order.
func active(ctx context.Context, l *scoped.WorkspaceLocked) ([]*ent.BroadcastSeries, error) {
	return l.BroadcastSeries().Query().
		Where(broadcastseries.ActivityStateEQ(definitionstate.ActivityStateActive)).
		WithLiveVersion().
		Order(ent.Asc(broadcastseries.FieldID)).
		All(ctx)
}

// ActiveInTopic returns the active series whose issues belong to the Topic, in id order: archiving it would
// put aside a subject people still receive (ADR 0276).
func (m *Module) ActiveInTopic(ctx context.Context, l *scoped.WorkspaceLocked, topicID int64) ([]*ent.BroadcastSeries, error) {
	rows, err := active(ctx, l)
	return lo.Filter(rows, func(row *ent.BroadcastSeries, _ int) bool { return lo.FromPtr(row.LiveVersion().TopicID) == topicID }), err
}

// LiveSends returns the sends of the active series (ADR 0099, ADR 0140), in id order: one for each, through
// the Integration its issues take and from its own From.
func (m *Module) LiveSends(ctx context.Context, l *scoped.WorkspaceLocked) ([]liveuse.Send, error) {
	rows, err := active(ctx, l)
	if err != nil {
		return nil, err
	}
	through := integrations.NewThroughs(l.Scope())
	sends := make([]liveuse.Send, 0, len(rows))
	for _, row := range rows {
		live := row.LiveVersion()
		route, err := through.Of(ctx, row.Channel, live.IntegrationID)
		if err != nil {
			return nil, err
		}
		sends = append(sends, liveuse.Send{
			User: liveuse.BroadcastSeriesUser(row), Channel: row.Channel, Integration: route, From: lo.FromPtr(live.FromEmail),
		})
	}
	return sends, nil
}
