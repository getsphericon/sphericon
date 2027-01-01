// Package segmentuses reads where a Segment is used (ADR 0316): the armed uses that pinned one of its
// versions, each with the version it pinned. A use case, since the Segments module sits below the
// Broadcasts and On-site forms it would have to name.
package segmentuses

import (
	"context"
	"slices"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/adaudience"
	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/ent/broadcastseries"
	"github.com/getsphericon/sphericon/ent/broadcastseriesversion"
	"github.com/getsphericon/sphericon/ent/onsiteform"
	"github.com/getsphericon/sphericon/ent/onsiteformversion"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/segments"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/liveuse"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/vocabulary/adaudiencestate"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/definitionstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
)

// Kind is what a use is: the kind a refused removal names its live work by (liveuse.Kind).
type Kind = liveuse.Kind

// Use is one armed use of a Segment: its kind (liveuse.Broadcast, liveuse.BroadcastSeries,
// liveuse.OnsiteForm or liveuse.AdAudience), the id and name of the Broadcast, series, On-site form or Ad
// audience (an Ad audience is named by its Connection) and the number of the Segment version it pinned.
// Channel is a Broadcast's or a series', nil for the others.
type Use struct {
	Kind    Kind
	ID      int64
	Name    string
	Channel *channels.Channel
	Version int64
}

// UseCase reads the uses of a Segment.
type UseCase struct {
	segments *segments.Module
}

// New builds the reader over the module that answers for the Segment itself.
func New(segs *segments.Module) *UseCase { return &UseCase{segments: segs} }

// Run returns the armed uses of the Segment, a Broadcast before a Broadcast series before an On-site form
// before an Ad audience, and each kind in id order, or segments.ErrNotFound for a Segment the Workspace
// does not have. A Broadcast is armed while it is scheduled or sending; a series while it is active (ADR
// 0135); a form while its live version is published; an Ad audience until it is turned off. A draft pins
// nothing and follows the Segment's latest version, so it is no use; neither is an archived Broadcast,
// series or form.
func (u *UseCase) Run(ctx context.Context, s *scoped.Scoped, segmentID int64) ([]Use, error) {
	if _, err := u.segments.Get(ctx, s, segmentID); err != nil {
		return nil, err
	}
	broadcasts, err := armedBroadcasts(s, segmentID).Order(ent.Asc(broadcast.FieldID)).All(ctx)
	if err != nil {
		return nil, err
	}
	recurring, err := activeSeries(s, segmentID).WithBroadcastSeries().
		Order(ent.Asc(broadcastseriesversion.FieldBroadcastSeriesID)).All(ctx)
	if err != nil {
		return nil, err
	}
	forms, err := liveForms(s, segmentID).WithOnsiteForm().
		Order(ent.Asc(onsiteformversion.FieldOnsiteFormID)).All(ctx)
	if err != nil {
		return nil, err
	}
	uses := lo.Map(broadcasts, func(b *ent.Broadcast, _ int) Use {
		return Use{Kind: liveuse.Broadcast, ID: b.ID, Name: b.Name, Channel: &b.Channel, Version: *b.SegmentVersion}
	})
	audiences, err := atWork(s, segmentID).WithConnection().WithSegmentVersion().Order(ent.Asc(adaudience.FieldID)).All(ctx)
	if err != nil {
		return nil, err
	}
	uses = append(uses, lo.Map(recurring, func(v *ent.BroadcastSeriesVersion, _ int) Use {
		row := v.Edges.BroadcastSeries
		return Use{Kind: liveuse.BroadcastSeries, ID: row.ID, Name: row.Name, Channel: &row.Channel, Version: *v.SegmentVersion}
	})...)
	uses = append(uses, lo.Map(forms, func(v *ent.OnsiteFormVersion, _ int) Use {
		return Use{Kind: liveuse.OnsiteForm, ID: v.OnsiteFormID, Name: v.Edges.OnsiteForm.Name, Version: *v.SegmentVersion}
	})...)
	return append(uses, lo.Map(audiences, func(a *ent.AdAudience, _ int) Use {
		return Use{Kind: liveuse.AdAudience, ID: a.ID, Name: a.Edges.Connection.Name, Version: a.Edges.SegmentVersion.Number}
	})...), nil
}

// atWork is the Ad audiences of the Segments that are not being turned off.
func atWork(s *scoped.Scoped, segmentIDs ...int64) *ent.AdAudienceQuery {
	return s.AdAudience().Query().
		Where(adaudience.SegmentIDIn(segmentIDs...), adaudience.WantedStateEQ(adaudiencestate.WantedOn))
}

// armedBroadcasts is the scheduled and sending Broadcasts that pinned a version of the Segments.
func armedBroadcasts(s *scoped.Scoped, segmentIDs ...int64) *ent.BroadcastQuery {
	return s.Broadcast().Query().
		Where(broadcast.SegmentIDIn(segmentIDs...), broadcast.SegmentVersionNotNil(),
			broadcast.SendStateIn(sendstate.Scheduled, sendstate.Sending))
}

// activeSeries is the live versions of the active Broadcast series that pinned a version of the Segments.
func activeSeries(s *scoped.Scoped, segmentIDs ...int64) *ent.BroadcastSeriesVersionQuery {
	return s.BroadcastSeriesVersion().Query().
		Where(broadcastseriesversion.SegmentIDIn(segmentIDs...), broadcastseriesversion.SegmentVersionNotNil(),
			broadcastseriesversion.PublicationStateEQ(definitionstate.PublicationStateLive),
			broadcastseriesversion.HasBroadcastSeriesWith(broadcastseries.ActivityStateEQ(definitionstate.ActivityStateActive), broadcastseries.ArchivedAtIsNil()))
}

// liveForms is the live versions of the published On-site forms that pinned a version of the Segments.
func liveForms(s *scoped.Scoped, segmentIDs ...int64) *ent.OnsiteFormVersionQuery {
	return s.OnsiteFormVersion().Query().
		Where(onsiteformversion.SegmentIDIn(segmentIDs...), onsiteformversion.SegmentVersionNotNil(),
			onsiteformversion.PublicationStateEQ(definitionstate.PublicationStateLive), onsiteformversion.PublishedAtNotNil(),
			onsiteformversion.HasOnsiteFormWith(onsiteform.ActivityStateEQ(definitionstate.ActivityStateActive), onsiteform.ArchivedAtIsNil()))
}

// Listed is a Segment of the list with how many armed uses it has, the ones Run returns.
type Listed struct {
	Segment *ent.Segment
	Uses    int
}

// List returns one page of the Workspace's Segments that f lets through, in its order, each with the
// number of its armed uses, which one query for each kind of use counts for the whole page.
func (u *UseCase) List(ctx context.Context, s *scoped.Scoped, p pagination.Params, f segments.ListFilter) (pagination.Page[Listed], error) {
	page, err := u.segments.List(ctx, s, p, f)
	if err != nil {
		return pagination.Page[Listed]{}, err
	}
	ids := lo.Map(page.Items, func(seg *ent.Segment, _ int) int64 { return seg.ID })
	var broadcasts, recurring, forms, audiences []segmentCount
	if err := armedBroadcasts(s, ids...).GroupBy(broadcast.FieldSegmentID).Aggregate(ent.Count()).Scan(ctx, &broadcasts); err != nil {
		return pagination.Page[Listed]{}, err
	}
	if err := activeSeries(s, ids...).GroupBy(broadcastseriesversion.FieldSegmentID).Aggregate(ent.Count()).Scan(ctx, &recurring); err != nil {
		return pagination.Page[Listed]{}, err
	}
	if err := liveForms(s, ids...).GroupBy(onsiteformversion.FieldSegmentID).Aggregate(ent.Count()).Scan(ctx, &forms); err != nil {
		return pagination.Page[Listed]{}, err
	}
	if err := atWork(s, ids...).GroupBy(adaudience.FieldSegmentID).Aggregate(ent.Count()).Scan(ctx, &audiences); err != nil {
		return pagination.Page[Listed]{}, err
	}
	uses := map[int64]int{}
	for _, row := range slices.Concat(broadcasts, recurring, forms, audiences) {
		uses[row.SegmentID] += row.Count
	}
	return page.Map(func(seg *ent.Segment) Listed { return Listed{Segment: seg, Uses: uses[seg.ID]} }), nil
}

// segmentCount is how many uses of one kind a Segment has.
type segmentCount struct {
	SegmentID int64 `sql:"segment_id"`
	Count     int   `sql:"count"`
}
