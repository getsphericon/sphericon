package series

import (
	"context"
	"errors"
	"fmt"
	"time"
	"unicode/utf8"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcastseries"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/stateless/occurrenceskip"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/feedreader"
	"github.com/getsphericon/sphericon/internal/kernel/bounds/validationbounds"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/definitionstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/feeditem"
	"github.com/getsphericon/sphericon/internal/vocabulary/seriesdef"
	"github.com/getsphericon/sphericon/internal/vocabulary/timezone"
)

// rereadAfter is how often a feed that could not be read is read again between occurrences, so it leaves
// Needs attention once it is back.
const rereadAfter = time.Hour

// errOvertaken is a decision of an occurrence that a Publish, a Deactivate or another run overtook:
// nothing of it is written.
var errOvertaken = errors.New("series: the occurrence was decided on a series that moved")

// Due returns the active, kept series across Workspaces, each with its id and its Workspace: the
// scheduler's tick queues one job for each. It reads with the raw client, as no Workspace scope covers
// every Workspace (docs/architecture/workspace-scoping.md).
func (*Module) Due(ctx context.Context, client *scoped.Unscoped) ([]*ent.BroadcastSeries, error) {
	return client.BroadcastSeries.Query().
		Where(broadcastseries.ActivityStateEQ(definitionstate.ActivityStateActive), broadcastseries.ArchivedAtIsNil()).
		Select(broadcastseries.FieldID, broadcastseries.FieldWorkspaceID).
		Order(ent.Asc(broadcastseries.FieldID)).
		All(ctx)
}

// run is one tick's decision of a series: the series with its live version and cursor as they were read,
// how far its occurrences are decided, and the clock and the zone they are read on.
type run struct {
	row    *ent.BroadcastSeries
	live   *ent.BroadcastSeriesVersion
	cursor *ent.BroadcastSeriesCursor
	// through is where the cursor stands, as this run moved it.
	through time.Time
	now     time.Time
	zone    *time.Location
}

func (r *run) message() broadcasts.Message { return messageOf(r.row.Channel, r.live) }

// DecideOccurrences decides the series' occurrences from where its cursor stands up to now, each in a
// transaction of its own: it makes an issue and sends it, or keeps why it was skipped. A series that is
// not active is left alone, and one that a Publish or a Deactivate overtakes is left to the next tick.
func (m *Module) DecideOccurrences(ctx context.Context, s *scoped.Scoped, id int64) error {
	s = m.bus.Act(s, events.Actor{Kind: events.ActorSystem})
	r, err := m.read(ctx, s, id)
	if err != nil || r == nil {
		return err
	}
	due, err := r.live.Schedule.Between(r.through, r.now, r.zone)
	if err != nil {
		return err
	}
	for _, at := range due {
		if err := m.decide(ctx, s, r, at); err != nil {
			if errors.Is(err, errOvertaken) {
				return nil
			}
			return fmt.Errorf("decide the occurrence %s: %w", at.Format(time.RFC3339), err)
		}
	}
	if len(due) == 0 {
		if err := m.reread(ctx, s, r); err != nil {
			if errors.Is(err, errOvertaken) {
				return nil
			}
			return err
		}
	}
	// The cursor stands at now, not at the last occurrence: a change of the Workspace time zone moves no
	// occurrence into the past.
	err = moveCursor(ctx, s, r.cursor.ID, cursorTick, r.through, r.now)
	if errors.Is(err, lifecycle.ErrInvalidTransition) {
		return nil // a Publish reset the cursor meanwhile: it stands where the Publish put it
	}
	return err
}

// read is the run of the series' occurrences up to now, nil when none is to be decided.
func (m *Module) read(ctx context.Context, s *scoped.Scoped, id int64) (*run, error) {
	now := m.now()
	row, err := active(s, id).WithCursor().Only(ctx)
	if ent.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	cursor, err := row.Edges.CursorOrErr()
	if err != nil {
		return nil, err
	}
	if !now.After(cursor.DecidedThroughAt) {
		return nil, nil
	}
	zone, err := workspaceZone(ctx, s)
	if err != nil {
		return nil, err
	}
	return &run{row: row, live: row.LiveVersion(), cursor: cursor, through: cursor.DecidedThroughAt, now: now, zone: zone}, nil
}

// active reads the series with its live version while it is active and kept.
func active(s *scoped.Scoped, id int64) *ent.BroadcastSeriesQuery {
	return s.BroadcastSeries().Query().
		Where(broadcastseries.ID(id), broadcastseries.ActivityStateEQ(definitionstate.ActivityStateActive)).
		WithLiveVersion()
}

func workspaceZone(ctx context.Context, s *scoped.Scoped) (*time.Location, error) {
	ws, err := s.Workspace(ctx)
	if err != nil {
		return nil, err
	}
	return timezone.Zone(nil, ws.Timezone)
}

// outcome is what an occurrence comes to: an issue of digest, or why there is none.
type outcome struct {
	skip   seriesdef.SkipReason
	digest feeditem.Digest
	// fresh is every new item of the feed, which the issue marks seen, those over its limit included.
	fresh []feeditem.Item
	// read is whether the feed was read for it, and reads what came of that.
	read, reads bool
}

// decide settles the occurrence at: what it comes to, then the write of it with the move of the cursor.
func (m *Module) decide(ctx context.Context, s *scoped.Scoped, r *run, at time.Time) error {
	out, err := m.outcome(ctx, s, r, at)
	if err != nil {
		return err
	}
	err = m.settle(ctx, s, r, at, out)
	if validation.IsRefusal(err) {
		// The Broadcast's own rules refused the issue under the lock: a row it needs is gone (ADR 0140).
		err = m.settle(ctx, s, r, at, outcome{skip: seriesdef.SkipNotSendable, read: out.read, reads: out.reads})
	}
	if err != nil {
		return err
	}
	r.through = at
	return nil
}

// outcome asks each reason to skip in turn, and reads the feed only when none before it stands.
func (m *Module) outcome(ctx context.Context, s *scoped.Scoped, r *run, at time.Time) (outcome, error) {
	if occurrenceskip.Late(at, r.now) {
		return outcome{skip: seriesdef.SkipLate}, nil
	}
	busy, err := sending(s, r.row.ID).Exist(ctx)
	if err != nil {
		return outcome{}, err
	}
	if busy {
		return outcome{skip: seriesdef.SkipPreviousSending}, nil
	}
	hold, err := m.broadcasts.Hold(ctx, s, r.message())
	if err != nil {
		return outcome{}, err
	}
	if hold != "" {
		return outcome{skip: occurrenceskip.UnderHold(hold)}, nil
	}
	return m.fromFeed(ctx, s, r)
}

// fromFeed is the outcome of an occurrence nothing stops: the newest of the feed's new items, up to the
// series' limit, as its message shows them.
func (m *Module) fromFeed(ctx context.Context, s *scoped.Scoped, r *run) (outcome, error) {
	address := lo.FromPtr(r.live.FeedURL)
	items, err := m.feeds.Read(ctx, address)
	if unreadable(err) {
		return outcome{skip: seriesdef.SkipFeedUnreadable, read: true}, nil
	}
	if err != nil {
		return outcome{}, err
	}
	out := outcome{read: true, reads: true}
	if out.fresh, err = unseen(ctx, s, r.row.ID, address, items); err != nil {
		return outcome{}, err
	}
	if len(out.fresh) == 0 {
		out.skip = seriesdef.SkipNoNewItems
		return out, nil
	}
	err = m.broadcasts.CheckMessageTemplate(ctx, s, r.message())
	if validation.IsRefusal(err) {
		out.skip = seriesdef.SkipNotSendable
		return out, nil
	}
	if err != nil {
		return outcome{}, err
	}
	out.digest, err = m.broadcasts.Digest(ctx, s, r.message(), lo.Slice(out.fresh, 0, r.live.MaxItems))
	if errors.Is(err, broadcasts.ErrTextTooLong) {
		out.skip = seriesdef.SkipTooLong
		return out, nil
	}
	return out, err
}

// settle writes what the occurrence came to in one transaction under the Workspace's lock: the move of
// the cursor past it, the issue with every new item marked seen, or the reason there is none. A series
// that is not as the run read it is errOvertaken.
func (m *Module) settle(ctx context.Context, s *scoped.Scoped, r *run, at time.Time, out outcome) error {
	return m.bus.WithinWorkspaceLockTx(ctx, s, func(l *scoped.WorkspaceLocked) error {
		ts := l.Scope()
		if err := requireCurrent(ctx, ts, r); err != nil {
			return err
		}
		if out.skip == "" {
			// A Hold placed while the feed was read stops the issue as one before it does.
			hold, err := m.broadcasts.Hold(ctx, ts, r.message())
			if err != nil {
				return err
			}
			if hold != "" {
				out.skip = occurrenceskip.UnderHold(hold)
			}
		}
		err := moveCursor(ctx, ts, r.cursor.ID, cursorTick, r.through, at)
		if errors.Is(err, lifecycle.ErrInvalidTransition) {
			return errOvertaken
		}
		if err != nil {
			return err
		}
		if out.read {
			if err := observeFeed(ctx, ts, r.cursor, r.now, out.reads); err != nil {
				return err
			}
		}
		write := ts.BroadcastSeriesOccurrence().Create().SetBroadcastSeriesID(r.row.ID).SetOccursAt(at)
		if out.skip != "" {
			_, err := write.SetSkipReason(out.skip).Save(ctx)
			return err
		}
		issue, err := m.broadcasts.Issue(ctx, l, broadcasts.IssueInput{
			Message: r.message(), Name: issueName(r.row.Name, at.In(r.zone)), Digest: out.digest,
			SegmentID: lo.FromPtr(r.live.SegmentID), SegmentVersion: lo.FromPtr(r.live.SegmentVersion),
		})
		if err != nil {
			return err
		}
		if err := markSeen(ctx, ts, r.row.ID, seenKeys(lo.FromPtr(r.live.FeedURL), out.fresh)); err != nil {
			return err
		}
		_, err = write.SetBroadcastID(issue.ID).Save(ctx)
		return err
	})
}

// requireCurrent is errOvertaken for a series that is no longer active on the version the run read.
func requireCurrent(ctx context.Context, s *scoped.Scoped, r *run) error {
	row, err := active(s, r.row.ID).Only(ctx)
	if ent.IsNotFound(err) || err == nil && row.LiveVersion().ID != r.live.ID {
		return errOvertaken
	}
	return err
}

// issueName is the series' name with the issue's date, within the bound of a name.
func issueName(name string, at time.Time) string {
	date := " (" + at.Format(time.DateOnly) + ")"
	room := validationbounds.NameMaxLength - utf8.RuneCountInString(date)
	return string(lo.Slice([]rune(name), 0, room)) + date
}

// reread reads a feed that could not be read again, about hourly, between the occurrences. What the read
// finds new waits for the next issue.
func (m *Module) reread(ctx context.Context, s *scoped.Scoped, r *run) error {
	if r.cursor.FeedUnreadableSince == nil || r.now.Sub(lo.FromPtr(r.cursor.FeedReadAt)) < rereadAfter {
		return nil
	}
	_, err := m.feeds.Read(ctx, lo.FromPtr(r.live.FeedURL))
	if err != nil && !unreadable(err) {
		return err
	}
	readable := err == nil
	// Under the lock a Publish takes: what this read found is not kept of a series that went on to another
	// feed meanwhile.
	return m.bus.WithinWorkspaceLockTx(ctx, s, func(l *scoped.WorkspaceLocked) error {
		if err := requireCurrent(ctx, l.Scope(), r); err != nil {
			return err
		}
		return observeFeed(ctx, l.Scope(), r.cursor, r.now, readable)
	})
}

// unreadable reports whether the error is a feed that could not be read.
func unreadable(err error) bool {
	_, ok := errors.AsType[*feedreader.Error](err)
	return ok
}
