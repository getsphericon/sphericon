package series

import (
	"context"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcastseries"
	"github.com/getsphericon/sphericon/ent/broadcastseriescursor"
	"github.com/getsphericon/sphericon/ent/broadcastseriesoccurrence"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/versioneddefinition"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/definitionstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/seriesdef"
)

// View is a series as its surfaces show it: the row with its live version and draft, and what the
// scheduler and the Segment say of it now.
type View struct {
	Series *ent.BroadcastSeries
	// NextOccurrenceAt is when its next occurrence comes; nil while it is inactive.
	NextOccurrenceAt *time.Time
	// FeedUnreadableSince is since when its feed cannot be read; nil while it can and while the series is
	// inactive.
	FeedUnreadableSince *time.Time
	// LiveSegment is the Segment version its issues go to; nil before the first Publish.
	LiveSegment *LiveSegment
}

// LiveSegment is the version of its Segment a series pinned at Publish (ADR 0316), and the latest there is:
// above Pinned, the Segment was changed since.
type LiveSegment struct {
	ID, Pinned, Latest int64
}

// Shown is the version that says what the series is: the live one, and the draft of one never published.
func (v View) Shown() *ent.BroadcastSeriesVersion {
	live, draft := versioneddefinition.LiveAndDraft(v.Series)
	return lo.CoalesceOrEmpty(live, draft)
}

// Edited is the version an edit starts from: the draft, else the live one.
func (v View) Edited() *ent.BroadcastSeriesVersion {
	return versioneddefinition.Base(v.Series)
}

// query is a read of the series as a View takes them.
func query(q *ent.BroadcastSeriesQuery) *ent.BroadcastSeriesQuery {
	return q.WithLiveAndDraftVersions().WithCursor()
}

// load reads the series with its versions and its cursor, archived or not.
func (*Module) load(ctx context.Context, s *scoped.Scoped, id int64) (*ent.BroadcastSeries, error) {
	row, err := query(s.BroadcastSeries().QueryWithArchived()).Where(broadcastseries.ID(id)).Only(ctx)
	return row, db.NotFoundAs(err, ErrNotFound)
}

// requireOn refuses a series that is not at the address, archived or not.
func requireOn(ctx context.Context, s *scoped.Scoped, on Address) error {
	q := s.BroadcastSeries().QueryWithArchived().Where(broadcastseries.ID(on.ID))
	if on.Channel != "" {
		q.Where(broadcastseries.ChannelEQ(on.Channel))
	}
	found, err := q.Exist(ctx)
	if err == nil && !found {
		return ErrNotFound
	}
	return err
}

// Get reads one series, archived or not.
func (m *Module) Get(ctx context.Context, s *scoped.Scoped, on Address) (View, error) {
	if err := requireOn(ctx, s, on); err != nil {
		return View{}, err
	}
	return m.view(ctx, s, on.ID)
}

// view reads the series as its surfaces show it.
func (m *Module) view(ctx context.Context, s *scoped.Scoped, id int64) (View, error) {
	row, err := m.load(ctx, s, id)
	if err != nil {
		return View{}, err
	}
	views, err := m.views(ctx, s, row)
	if err != nil {
		return View{}, err
	}
	return views[0], nil
}

// viewed is the View of the row a move of the lifecycle returned, or the move's refusal.
func (m *Module) viewed(ctx context.Context, s *scoped.Scoped, row *ent.BroadcastSeries, err error) (View, error) {
	if err != nil {
		return View{}, err
	}
	return m.view(ctx, s, row.ID)
}

// ListInput is a page of the series: the kept ones or the archived, of Channels (every one when empty),
// whose name holds Search.
type ListInput struct {
	Page     pagination.Params
	Archived bool
	Channels []channels.Channel
	Search   string
}

// List returns a page of the series, the newest first.
func (m *Module) List(ctx context.Context, s *scoped.Scoped, in ListInput) (pagination.Page[View], error) {
	q := s.BroadcastSeries().Query()
	if in.Archived {
		q = s.BroadcastSeries().QueryArchived()
	}
	if len(in.Channels) > 0 {
		q.Where(broadcastseries.ChannelIn(in.Channels...))
	}
	if in.Search != "" {
		q.Where(broadcastseries.NameContainsFold(in.Search))
	}
	page, err := pagination.List(ctx, in.Page, query(q).Order(ent.Desc(broadcastseries.FieldID)))
	if err != nil {
		return pagination.Page[View]{}, err
	}
	views, err := m.views(ctx, s, page.Items...)
	if err != nil {
		return pagination.Page[View]{}, err
	}
	return pagination.NewPage(views, in.Page, page.TotalItems), nil
}

// views are the Views of the rows, in their order, with one read of the Workspace and one of the Segments.
func (m *Module) views(ctx context.Context, s *scoped.Scoped, rows ...*ent.BroadcastSeries) ([]View, error) {
	zone, err := workspaceZone(ctx, s)
	if err != nil {
		return nil, err
	}
	named, err := m.segments.ByIDs(ctx, s, lo.Uniq(lo.FilterMap(rows, func(row *ent.BroadcastSeries, _ int) (int64, bool) {
		live := row.LiveVersion()
		return lo.FromPtr(lo.FromPtr(live).SegmentID), live != nil
	})))
	if err != nil {
		return nil, err
	}
	now := m.now()
	views := make([]View, len(rows))
	for i, row := range rows {
		views[i].Series = row
		live := row.LiveVersion()
		if live == nil {
			continue
		}
		segmentID := lo.FromPtr(live.SegmentID)
		views[i].LiveSegment = &LiveSegment{ID: segmentID, Pinned: lo.FromPtr(live.SegmentVersion), Latest: named[segmentID].Version}
		if row.ActivityState != definitionstate.ActivityStateActive {
			continue
		}
		next, err := live.Schedule.Next(now, zone)
		if err != nil {
			return nil, err
		}
		views[i].NextOccurrenceAt = &next
		if cursor := row.Edges.Cursor; cursor != nil {
			views[i].FeedUnreadableSince = cursor.FeedUnreadableSince
		}
	}
	return views, nil
}

// UnreadableFeed is an active series whose feed cannot be read, and since when.
type UnreadableFeed struct {
	Series *ent.BroadcastSeries
	Since  time.Time
}

// UnreadableFeeds returns the active series whose feed cannot be read, the longest first: an item of Needs
// attention (GLOSSARY: Needs attention), which leaves it once the feed reads again.
func (*Module) UnreadableFeeds(ctx context.Context, s *scoped.Scoped) ([]UnreadableFeed, error) {
	cursors, err := s.BroadcastSeriesCursor().Query().
		Where(
			broadcastseriescursor.FeedUnreadableSinceNotNil(),
			broadcastseriescursor.HasBroadcastSeriesWith(broadcastseries.ActivityStateEQ(definitionstate.ActivityStateActive)),
		).
		WithBroadcastSeries().
		Order(ent.Asc(broadcastseriescursor.FieldFeedUnreadableSince, broadcastseriescursor.FieldBroadcastSeriesID)).
		All(ctx)
	if err != nil {
		return nil, err
	}
	return lo.Map(cursors, func(c *ent.BroadcastSeriesCursor, _ int) UnreadableFeed {
		return UnreadableFeed{Series: c.Edges.BroadcastSeries, Since: lo.FromPtr(c.FeedUnreadableSince)}
	}), nil
}

// Occurrence is what an occurrence of a series came to: its issue, or the reason it was skipped.
type Occurrence struct {
	ID         int64
	OccursAt   time.Time
	Issue      *broadcasts.View
	SkipReason *seriesdef.SkipReason
}

// Occurrences reads the occurrences of a series with the figures of their issues, which the Broadcasts
// count.
type Occurrences struct{ issues *broadcasts.Views }

// NewOccurrences builds the reader.
func NewOccurrences(issues *broadcasts.Views) *Occurrences { return &Occurrences{issues: issues} }

// List returns a page of the series' occurrences, the newest first.
func (o *Occurrences) List(ctx context.Context, s *scoped.Scoped, on Address, page pagination.Params) (pagination.Page[Occurrence], error) {
	if err := requireOn(ctx, s, on); err != nil {
		return pagination.Page[Occurrence]{}, err
	}
	rows, err := pagination.List(ctx, page, s.BroadcastSeriesOccurrence().Query().
		Where(broadcastseriesoccurrence.BroadcastSeriesID(on.ID)).
		Order(ent.Desc(broadcastseriesoccurrence.FieldOccursAt)))
	if err != nil {
		return pagination.Page[Occurrence]{}, err
	}
	issues, err := o.issues.ByIDs(ctx, s, lo.FilterMap(rows.Items, func(row *ent.BroadcastSeriesOccurrence, _ int) (int64, bool) {
		return lo.FromPtr(row.BroadcastID), row.BroadcastID != nil
	}))
	if err != nil {
		return pagination.Page[Occurrence]{}, err
	}
	return rows.Map(func(row *ent.BroadcastSeriesOccurrence) Occurrence {
		out := Occurrence{ID: row.ID, OccursAt: row.OccursAt, SkipReason: row.SkipReason}
		if row.BroadcastID != nil {
			out.Issue = new(issues[*row.BroadcastID])
		}
		return out
	}), nil
}
