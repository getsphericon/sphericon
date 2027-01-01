// Package series owns the Broadcast series (ADR 0135, GLOSSARY: Broadcast series): a Versioned definition
// that makes an ordinary Broadcast, an issue, at each occurrence of its schedule, from the new items of
// one feed. What an issue says, whom it reaches and how it is armed are the Broadcasts' own rules
// (broadcasts.Module.Issue); what is here is the definition, its schedule, what the series has seen of
// its feed, and what each occurrence came to.
package series

import (
	"context"
	"errors"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/segments"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/versioneddefinition"
	"github.com/getsphericon/sphericon/internal/domain/sending/knownhosts"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/contenthosts"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/authortable"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/definitionstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/feeditem"
)

var (
	// ErrNotFound: the Workspace has no such series, or none on the Channel asked for.
	ErrNotFound         = validation.NotFound("series: broadcast series not found", i18n.ErrorsBroadcastSeriesNotFound)
	errArchived         = validation.Conflict("series: broadcast series archived", i18n.ErrorsBroadcastSeriesArchived)
	errNothingToPublish = validation.Conflict("series: no version to publish", i18n.ErrorsBroadcastSeriesNothingToPublish)
	errNothingToRevert  = validation.Conflict("series: no draft to revert", i18n.ErrorsBroadcastSeriesNothingToRevert)
	errRevisionChanged  = validation.Conflict("series: revision changed", i18n.ErrorsBroadcastSeriesRevisionChanged).Coded(validation.CodeRevisionChanged)

	errAudienceNotChosen = validation.RefuseField(at(fieldname.SegmentID), "series: the audience is not chosen", i18n.ErrorsBroadcastSeriesAudienceNotChosen)
	errFeedRequired      = validation.RefuseField(at(fieldname.FeedURL), "series: no feed", i18n.ErrorsBroadcastSeriesFeedRequired)
	errFeedUnreadable    = validation.RefuseField(at(fieldname.FeedURL), "series: the feed cannot be read", i18n.ErrorsBroadcastSeriesFeedUnreadable)
)

// at is a request field of the definition, as both contracts hold it.
func at(field string) string { return validation.Nested(fieldname.Definition, field) }

// inDefinition is a refusal of a Broadcast's rules on the field of the definition it is about: one that
// names no field stays as it is.
func inDefinition(err error) error {
	if fields, ok := errors.AsType[*validation.FieldsError](err); ok {
		return fields.Under(fieldname.Definition)
	}
	if refused, ok := errors.AsType[*validation.RefusalError](err); ok && refused.Field() != "" {
		return refused.On(at(refused.Field()))
	}
	return err
}

// Feeds reads what a feed holds now, newest first (feedreader.Reader).
type Feeds interface {
	Read(ctx context.Context, address string) ([]feeditem.Item, error)
}

// Module owns the series, their feed's seen items and their occurrences.
type Module struct {
	bus        *events.Bus
	broadcasts *broadcasts.Module
	segments   *segments.Module
	feeds      Feeds
	approval   *versioneddefinition.Approval[ent.BroadcastSeries, ent.BroadcastSeriesVersion]
	now        func() time.Time
}

// New builds the module: issues go out through the Broadcasts, feeds reads the series' feeds, and now is
// the Instance clock the occurrences are decided on.
func New(bus *events.Bus, sending *broadcasts.Module, hosts *knownhosts.Module, audiences *segments.Module, feeds Feeds, now func() time.Time) *Module {
	approval := versioneddefinition.NewApproval[ent.BroadcastSeries, ent.BroadcastSeriesVersion](
		func(s *scoped.Scoped) versioneddefinition.Authors { return s.BroadcastSeriesAuthor() },
		hostsOf, hosts, now,
	)
	return &Module{bus: bus, broadcasts: sending, segments: audiences, feeds: feeds, approval: approval, now: now}
}

// hostsOf is every host the version's own content reaches. The feed's are not among them: nobody knows
// them before the issue.
func hostsOf(_, version *ent.BroadcastSeriesVersion) ([]contenthosts.Host, error) {
	owner, err := version.Edges.BroadcastSeriesOrErr()
	if err != nil {
		return nil, err
	}
	return broadcasts.MessageHosts(messageOf(owner.Channel, version))
}

type definitionLifecycle = versioneddefinition.Lifecycle[ent.BroadcastSeries, ent.BroadcastSeriesVersion, *Definition, body]

// lifecycle is the lifecycle of the series; held is what the feed of the version a Publish makes live
// held when it was read before it, nil when that Publish marks nothing.
func (m *Module) lifecycle(held []feeditem.Item) *definitionLifecycle {
	return versioneddefinition.New(m.bus, versioned{m: m, held: held}, m.approval, versioneddefinition.Errors{
		NotFound: ErrNotFound, Archived: errArchived, NothingToPublish: errNothingToPublish,
		NothingToRevert: errNothingToRevert, RevisionChanged: errRevisionChanged,
	}, m.now)
}

// CreateInput is a new series: its name, its Channel, fixed from then on, and its draft.
type CreateInput struct {
	Name    string
	Channel channels.Channel
	// Definition is the draft; nil is the one a series made in the app starts with: nothing written, no
	// feed and no audience, on Mondays at nine.
	Definition *Definition
}

// Create makes an inactive series whose definition is its draft. A Channel the Workspace has no
// Integration of is refused where a Broadcast's would be (broadcasts.ErrChannelNoIntegration).
func (m *Module) Create(ctx context.Context, s *scoped.Scoped, in CreateInput) (View, error) {
	name, err := validation.Name(in.Name)
	if err != nil {
		return View{}, err
	}
	if err := m.broadcasts.CheckChannel(ctx, s, in.Channel); err != nil {
		return View{}, err
	}
	definition := in.Definition
	if definition == nil {
		definition = blank(in.Channel)
	}
	create := func(ctx context.Context, ts *scoped.Scoped) (int64, error) {
		row, err := ts.BroadcastSeries().Create().SetName(name).SetChannel(in.Channel).
			SetActivityState(definitionstate.ActivityStateInactive).Save(ctx)
		if err != nil {
			return 0, err
		}
		return row.ID, nil
	}
	row, err := m.lifecycle(nil).Create(ctx, s, create, definition)
	return m.viewed(ctx, s, row, err)
}

// Address names a series: its id and, at a Channel's own pages and contract (ADR 0210), the Channel it
// must be on, so a series of another Channel is ErrNotFound through them. An empty Channel is any.
type Address struct {
	ID      int64
	Channel channels.Channel
}

// UpdateInput is an edit of a series: nil keeps the name or the definition, which is written whole.
type UpdateInput struct {
	// Revision is the one the edit was made on (ADR 0119); nil names none, and the last write wins.
	Revision   *int64
	Name       *string
	Definition *Definition
}

// Update renames the series and writes its draft. What is published does not change.
func (m *Module) Update(ctx context.Context, s *scoped.Scoped, on Address, in UpdateInput) (View, error) {
	name, err := validation.NameOpt(in.Name)
	if err != nil {
		return View{}, err
	}
	if err := requireOn(ctx, s, on); err != nil {
		return View{}, err
	}
	row, err := m.lifecycle(nil).Edit(ctx, s, on.ID, versioneddefinition.EditInput[ent.BroadcastSeries, ent.BroadcastSeriesVersion, *Definition]{
		Revision: in.Revision, Name: name, Edit: in.Definition,
	})
	return m.viewed(ctx, s, row, err)
}

// PublicationDecision describes the saved series' publication action.
func PublicationDecision(row *ent.BroadcastSeries) versioneddefinition.PublicationDecision {
	return versioneddefinition.PublicationDecisionFor(row.VersionState().VersionPosition)
}

// Review is what a Publish of a series would approve (ADR 0132), and how many an issue would reach now.
type Review struct {
	versioneddefinition.Review

	// SegmentVersion is the version of the Segment Recipients counts: the one a draft's Publish pins, and
	// the one the live version keeps when a stopped series is published again.
	SegmentVersion int64
	Recipients     int
}

// Review reads what the next Publish would approve, and refuses what it would refuse, the feed excepted:
// only the Publish reads it.
func (m *Module) Review(ctx context.Context, s *scoped.Scoped, on Address) (Review, error) {
	if err := requireOn(ctx, s, on); err != nil {
		return Review{}, err
	}
	result, err := m.lifecycle(nil).Review(ctx, s, on.ID)
	if err != nil {
		return Review{}, err
	}
	owner, err := result.Version.Edges.BroadcastSeriesOrErr()
	if err != nil {
		return Review{}, err
	}
	audience, err := m.audience(ctx, s, result.Version)
	if err != nil {
		return Review{}, err
	}
	recipients, err := m.broadcasts.Reach(ctx, s, messageOf(owner.Channel, result.Version), audience)
	return Review{Review: result.Review, SegmentVersion: audience.SegmentVersion, Recipients: recipients}, err
}

// audience is whom the issues of the version go to: the version of the Segment it pinned, or the latest
// while it is not published, whose Publish pins that one.
func (m *Module) audience(ctx context.Context, s *scoped.Scoped, v *ent.BroadcastSeriesVersion) (broadcasts.Audience, error) {
	if v.SegmentID != nil && v.SegmentVersion != nil {
		return broadcasts.Audience{SegmentID: *v.SegmentID, SegmentVersion: *v.SegmentVersion}, nil
	}
	segment, err := m.broadcasts.Segment(ctx, s, v.SegmentID)
	if err != nil {
		return broadcasts.Audience{}, inDefinition(err)
	}
	return broadcasts.Audience{SegmentID: segment.ID, SegmentVersion: segment.Version}, nil
}

// Revert drops the draft and its Authors; the live version goes on. revision is the one of what the
// editor shows; nil names none.
func (m *Module) Revert(ctx context.Context, s *scoped.Scoped, on Address, revision *int64) (View, error) {
	if err := requireOn(ctx, s, on); err != nil {
		return View{}, err
	}
	row, err := m.lifecycle(nil).Revert(ctx, s, on.ID, revision)
	return m.viewed(ctx, s, row, err)
}

// Deactivate stops the occurrences. An issue that is sending finishes, as a Broadcast does.
func (m *Module) Deactivate(ctx context.Context, s *scoped.Scoped, on Address) (View, error) {
	if err := requireOn(ctx, s, on); err != nil {
		return View{}, err
	}
	row, err := m.lifecycle(nil).Deactivate(ctx, s, on.ID)
	return m.viewed(ctx, s, row, err)
}

// Archive puts the series aside, inactive. It is refused with a *liveuse.Error while an issue of it is
// sending.
func (m *Module) Archive(ctx context.Context, s *scoped.Scoped, on Address) (View, error) {
	if err := requireOn(ctx, s, on); err != nil {
		return View{}, err
	}
	row, err := m.lifecycle(nil).Archive(ctx, s, on.ID)
	return m.viewed(ctx, s, row, err)
}

// Unarchive brings the series back to the list, inactive until it is published.
func (m *Module) Unarchive(ctx context.Context, s *scoped.Scoped, on Address) (View, error) {
	if err := requireOn(ctx, s, on); err != nil {
		return View{}, err
	}
	row, err := m.lifecycle(nil).Unarchive(ctx, s, on.ID)
	return m.viewed(ctx, s, row, err)
}

// The unique constraints of the series (ADR 0106): no client can break one.
var _ = db.Declare(
	db.Fault(authortable.UnapprovedIndex("BroadcastSeries"), authortable.UnapprovedFault),
	db.Fault("broadcast_series_versions_workspace_id_broadcast_series_id_version", "the shared lifecycle numbers versions under the Workspace lock"),
	db.Fault("broadcast_series_versions_one_live", "the shared lifecycle demotes the old live version before promoting a draft"),
	db.Fault("broadcast_series_versions_one_draft", "the shared lifecycle creates a draft only if the series has none"),
	db.Fault("broadcast_series_cursors_workspace_id_broadcast_series_id", "a series' cursor is created with ON CONFLICT DO NOTHING on this index, then moved by its machine"),
	db.Fault("broadcast_series_cursors_broadcast_series_id_key", "the series' one cursor, the same key as the Workspace's index"),
	db.Fault("broadcast_series_occurrences_occurs_at", "an occurrence is written in the move of the cursor past it"),
	db.Fault("broadcast_series_occurrences_broadcast_id", "an issue is made in the transaction of its one occurrence"),
	db.Fault("broadcast_series_seen_items_item_key", "a seen item is written with ON CONFLICT DO NOTHING on this index"),
)
