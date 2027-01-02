package series

import (
	"context"
	"errors"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/ent/broadcastseriesoccurrence"
	"github.com/getsphericon/sphericon/ent/broadcastseriesversion"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/liveuse"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/stateless/seriescheck"
	"github.com/getsphericon/sphericon/internal/kernel/optional"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/definitionstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/feeditem"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/seriesdef"
	"github.com/getsphericon/sphericon/libs/calendar/localcalendar"
)

// Definition is what a series sends, to whom and when, written whole. A draft may lack its feed and its
// Segment, which Publish asks for.
type Definition struct {
	broadcasts.Refs

	Content  broadcasts.ContentInput
	Schedule seriesdef.Schedule
	FeedURL  *string
	// MaxItems is the most items one issue carries.
	MaxItems int
}

// blankItems is how many items an issue of a series made in the app carries until its author says.
const blankItems = 5

// blank is the draft a series made in the app starts with.
func blank(channel channels.Channel) *Definition {
	return &Definition{
		Content:  broadcasts.Blank(channel),
		Schedule: seriesdef.Schedule{Recurrence: seriesdef.Weekly, LocalTime: "09:00", Weekdays: []localcalendar.Weekday{localcalendar.Monday}},
		MaxItems: blankItems,
	}
}

// body is a checked definition, as a version stores it.
type body struct {
	broadcasts.Written
	broadcasts.Refs

	schedule seriesdef.Schedule
	feedURL  *string
	maxItems int
	// segmentVersion is the latest version of the Segment the definition names: a published version
	// that pinned an older one is not the same definition, so saving it again makes a draft that
	// adopts it.
	segmentVersion *int64
}

// messageOf is what an issue of the version would send.
func messageOf(channel channels.Channel, v *ent.BroadcastSeriesVersion) broadcasts.Message {
	return broadcasts.Message{
		Content: v.Content, FromEmail: v.FromEmail,
		Channel: channel, TopicID: v.TopicID, IntegrationID: v.IntegrationID,
	}
}

// versioned is what the series supplies to the shared lifecycle.
type versioned struct {
	m    *Module
	held []feeditem.Item
}

func (versioned) Store(s *scoped.Scoped) scoped.VersionedStore[ent.BroadcastSeries, ent.BroadcastSeriesVersion] {
	// A version's rules are its Channel's, which its series holds.
	return s.BroadcastSeries().VersionedStore(func(q *ent.BroadcastSeriesVersionQuery) { q.WithBroadcastSeries() })
}

// Merge checks the definition written over base. A row or a From that base names already is kept as it
// stands, as a Broadcast's draft keeps one archived or unverified since.
func (v versioned) Merge(ctx context.Context, l *scoped.WorkspaceLocked, base *ent.BroadcastSeriesVersion, in *Definition) (body, error) {
	if in == nil {
		return storedBody(base), nil
	}
	s := l.Scope()
	stored := lo.FromPtr(base)
	written, err := v.m.broadcasts.WriteContent(ctx, s, broadcasts.WriteContentInput{Content: in.Content, Kept: stored.FromEmail})
	if err != nil {
		return body{}, inDefinition(err)
	}
	set := broadcasts.Refs{
		TopicID: changed(stored.TopicID, in.TopicID), SegmentID: changed(stored.SegmentID, in.SegmentID), IntegrationID: changed(stored.IntegrationID, in.IntegrationID),
	}
	if err := v.m.broadcasts.CheckRefs(ctx, s, in.Content.Channel(), set); err != nil {
		return body{}, inDefinition(err)
	}
	schedule, err := seriescheck.Schedule(in.Schedule)
	if err != nil {
		return body{}, inDefinition(err)
	}
	feed, err := seriescheck.FeedURL(in.FeedURL)
	if err != nil {
		return body{}, inDefinition(err)
	}
	if err := seriescheck.MaxItems(in.MaxItems); err != nil {
		return body{}, inDefinition(err)
	}
	out := body{Written: written, Refs: in.Refs, schedule: schedule, feedURL: feed, maxItems: in.MaxItems}
	if in.SegmentID != nil {
		named, err := v.m.segments.Get(ctx, s, *in.SegmentID)
		if err != nil {
			return body{}, err
		}
		out.segmentVersion = &named.Version
	}
	return out, nil
}

// storedBody is the definition the version holds.
func storedBody(v *ent.BroadcastSeriesVersion) body {
	return body{
		Content: v.Content, FromEmail: v.FromEmail,
		TopicID: v.TopicID, SegmentID: v.SegmentID, IntegrationID: v.IntegrationID,
		schedule: v.Schedule, feedURL: v.FeedURL, maxItems: v.MaxItems, segmentVersion: v.SegmentVersion,
	}
}

// changed is the row an edit points the series at when it is another than the stored one, nil otherwise.
func changed(stored, written *int64) *int64 {
	if optional.Equal(stored, written) {
		return nil
	}
	return written
}

func (versioned) Equal(v *ent.BroadcastSeriesVersion, b body) bool {
	// Content that does not encode is not the stored one, which did.
	same, err := v.Content.Equal(b.Content)
	return err == nil && same && v.Schedule.Equal(b.schedule) && v.MaxItems == b.maxItems &&
		optional.Equal(v.FromEmail, b.FromEmail) && optional.Equal(v.FeedURL, b.feedURL) && optional.Equal(v.SegmentID, b.SegmentID) &&
		optional.Equal(v.TopicID, b.TopicID) && optional.Equal(v.IntegrationID, b.IntegrationID) &&
		(v.SegmentVersion == nil || optional.Equal(v.SegmentVersion, b.segmentVersion))
}

func (versioned) Write(ctx context.Context, l *scoped.WorkspaceLocked, id int64, number int, draft *ent.BroadcastSeriesVersion, b body) (int64, error) {
	if draft == nil {
		v, err := l.BroadcastSeriesVersion().Create().SetBroadcastSeriesID(id).SetVersion(number).
			SetPublicationState(definitionstate.PublicationStateDraft).
			SetContent(b.Content).SetSchedule(b.schedule).SetMaxItems(b.maxItems).
			SetNillableFromEmail(b.FromEmail).SetNillableFeedURL(b.feedURL).SetNillableSegmentID(b.SegmentID).
			SetNillableTopicID(b.TopicID).SetNillableIntegrationID(b.IntegrationID).Save(ctx)
		if err != nil {
			return 0, err
		}
		return v.ID, nil
	}
	write := l.BroadcastSeriesVersion().UpdateOneID(draft.ID).SetContent(b.Content).SetSchedule(b.schedule).SetMaxItems(b.maxItems)
	setOrClear(b.FromEmail, write.SetFromEmail, write.ClearFromEmail)
	setOrClear(b.feedURL, write.SetFeedURL, write.ClearFeedURL)
	setOrClear(b.SegmentID, write.SetSegmentID, write.ClearSegmentID)
	setOrClear(b.TopicID, write.SetTopicID, write.ClearTopicID)
	setOrClear(b.IntegrationID, write.SetIntegrationID, write.ClearIntegrationID)
	return draft.ID, write.Exec(ctx)
}

func setOrClear[T, B any](v *T, set func(T) B, clearIt func() B) {
	if v == nil {
		clearIt()
		return
	}
	set(*v)
}

// Publishable asks what an issue would be refused for: an audience, a feed, and what a Broadcast's Send
// stops at, its rows kept and its From verified under the lock their removals check under (ADR 0140). A
// version that pinned its Segment before goes on with it, archived or not (ADR 0316).
func (v versioned) Publishable(ctx context.Context, l *scoped.WorkspaceLocked, row *ent.BroadcastSeries, version *ent.BroadcastSeriesVersion) error {
	if _, err := v.m.audience(ctx, l.Scope(), version); err != nil {
		if errors.Is(err, broadcasts.ErrAudienceNotChosen) {
			return errAudienceNotChosen
		}
		return err
	}
	if version.FeedURL == nil {
		return errFeedRequired
	}
	return inDefinition(v.m.broadcasts.CheckMessage(ctx, l, messageOf(row.Channel, version)))
}

// Archivable refuses the archive while an issue of the series is sending (ADR 0135).
func (versioned) Archivable(ctx context.Context, l *scoped.WorkspaceLocked, row *ent.BroadcastSeries) error {
	issues, err := sending(l.Scope(), row.ID).
		WithBroadcast(func(q *ent.BroadcastQuery) { q.Select(broadcast.FieldID, broadcast.FieldName) }).
		Order(ent.Asc(broadcastseriesoccurrence.FieldOccursAt)).
		All(ctx)
	if err != nil {
		return err
	}
	if len(issues) > 0 {
		users := lo.Map(issues, func(o *ent.BroadcastSeriesOccurrence, _ int) *ent.Broadcast { return o.Edges.Broadcast })
		return &liveuse.Error{What: liveuse.SubjectBroadcastSeries, Users: liveuse.Broadcasts(users)}
	}
	return nil
}

// sending reads the occurrences of the series whose issue is still sending.
func sending(s *scoped.Scoped, id int64) *ent.BroadcastSeriesOccurrenceQuery {
	return s.BroadcastSeriesOccurrence().Query().
		Where(broadcastseriesoccurrence.BroadcastSeriesID(id), broadcastseriesoccurrence.HasBroadcastWith(broadcast.SendStateEQ(sendstate.Sending)))
}

// Published pins the Segment's version in one published for the first time (ADR 0316), marks what its feed
// held, and starts the occurrences at now when the series becomes active or its schedule changes.
func (v versioned) Published(ctx context.Context, l *scoped.WorkspaceLocked, version, previousLive *ent.BroadcastSeriesVersion, wasActive bool) error {
	s := l.Scope()
	if version.SegmentVersion == nil {
		audience, err := v.m.audience(ctx, s, version)
		if err != nil {
			return err
		}
		if err := l.BroadcastSeriesVersion().UpdateOneID(version.ID).SetSegmentVersion(audience.SegmentVersion).Exec(ctx); err != nil {
			return err
		}
	}
	if err := markSeen(ctx, s, version.BroadcastSeriesID, seenKeys(lo.FromPtr(version.FeedURL), v.held)); err != nil {
		return err
	}
	goesOn := wasActive && previousLive != nil && previousLive.Schedule.Equal(version.Schedule)
	if !goesOn {
		if err := resetCursor(ctx, s, version.BroadcastSeriesID, v.m.now()); err != nil {
			return err
		}
	}
	if !goesOn || !optional.Equal(previousLive.FeedURL, version.FeedURL) {
		// What was last seen of another feed, or of this one while the series was off, says nothing now.
		if err := forgetFeed(ctx, s, version.BroadcastSeriesID); err != nil {
			return err
		}
	}
	owner, err := version.Edges.BroadcastSeriesOrErr()
	if err != nil {
		return err
	}
	return v.m.broadcasts.RecordArmed(ctx, l, owner.Channel)
}

// Publish makes the draft live and the series active (versioneddefinition.Lifecycle.Publish), or an
// inactive live version active again. The first Publish that names a feed marks every item the feed
// holds as seen, so it reads the feed, and refuses one that cannot be read; publishing again with a feed
// the series named before marks nothing, and its items go on waiting for the next issue. The feed, and a
// WhatsApp template, are read before the Workspace's lock is taken: neither call is made under it.
func (m *Module) Publish(ctx context.Context, s *scoped.Scoped, on Address, revision int64) (View, error) {
	if err := requireOn(ctx, s, on); err != nil {
		return View{}, err
	}
	held, err := m.beforePublish(ctx, s, on.ID, revision)
	if err != nil {
		return View{}, err
	}
	row, err := m.lifecycle(held).Publish(ctx, s, on.ID, revision)
	return m.viewed(ctx, s, row, err)
}

// beforePublish makes the calls outside the Instance a Publish of the revision needs, and is what the feed
// it marks holds. A Publish the lifecycle refuses for where the series stands is left to it; a revision
// read here and moved past since is refused there, so what was read is of the version made live.
func (m *Module) beforePublish(ctx context.Context, s *scoped.Scoped, id, revision int64) ([]feeditem.Item, error) {
	row, err := m.load(ctx, s, id)
	if err != nil {
		return nil, err
	}
	version := row.DraftVersion()
	if version == nil && row.ActivityState == definitionstate.ActivityStateInactive {
		version = row.LiveVersion()
	}
	if row.ArchivedAt != nil {
		return nil, errArchived
	}
	if row.Revision != revision {
		return nil, errRevisionChanged
	}
	if version == nil {
		return nil, nil
	}
	if err := m.broadcasts.CheckMessageTemplate(ctx, s, messageOf(row.Channel, version)); err != nil {
		return nil, inDefinition(err)
	}
	if version.FeedURL == nil {
		return nil, nil // refused as unpublishable, in the order every refusal is met
	}
	named, err := s.BroadcastSeriesVersion().Query().Where(published(id), broadcastseriesversion.FeedURL(*version.FeedURL)).Exist(ctx)
	if err != nil || named {
		return nil, err
	}
	held, err := m.feeds.Read(ctx, *version.FeedURL)
	if unreadable(err) {
		return nil, errFeedUnreadable
	}
	return held, err
}

// published are the versions of the series that are or were live.
func published(id int64) predicate.BroadcastSeriesVersion {
	return broadcastseriesversion.And(
		broadcastseriesversion.BroadcastSeriesID(id),
		broadcastseriesversion.PublicationStateIn(definitionstate.PublicationStateLive, definitionstate.PublicationStateSuperseded),
	)
}
