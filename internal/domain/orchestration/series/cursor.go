package series

import (
	"context"
	"errors"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcastseriescursor"
	"github.com/getsphericon/sphericon/ent/broadcastseriesseenitem"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/vocabulary/feeditem"
)

// The cursor of a series (ADR 0135) is a machine (ADR 0109), as an Automation's is: its position is the
// moment the occurrences are decided through, in whole microseconds, as the database keeps it, and every
// move of it is one compare-and-swap. A tick that a Publish overtook moves nothing.

// The moves of a cursor.
const (
	// cursorTick decides the occurrences up to the new position.
	cursorTick = "tick"
	// cursorReset starts the occurrences at a Publish.
	cursorReset = "reset"
)

// moveCursor moves the series' cursor from where it was read to to; one that moved since is
// lifecycle.ErrInvalidTransition.
func moveCursor(ctx context.Context, s *scoped.Scoped, cursorID int64, move string, from, to time.Time) error {
	at, next := from.UnixMicro(), to.UnixMicro()
	if at == next {
		return nil
	}
	machine := lifecycle.New(lifecycle.Storage[int64]{
		Read: func(context.Context) (int64, error) { return at, nil },
		Write: func(ctx context.Context, from, to int64) (bool, error) {
			n, err := s.BroadcastSeriesCursor().Update().
				Where(broadcastseriescursor.ID(cursorID), broadcastseriescursor.DecidedThroughAt(time.UnixMicro(from))).
				SetDecidedThroughAt(time.UnixMicro(to)).
				Save(ctx)
			return n == 1, err
		},
	})
	machine.Configure(at).Permit(move, next)
	return machine.FireCtx(ctx, move)
}

// resetCursor starts the series' occurrences at now: none before it is ever decided. A cursor the series
// has none of yet is made there; a tick that moves it meanwhile is read again.
func resetCursor(ctx context.Context, s *scoped.Scoped, id int64, now time.Time) error {
	start := time.UnixMicro(now.UnixMicro())
	_, err := s.BroadcastSeriesCursor().Create().
		SetBroadcastSeriesID(id).
		SetDecidedThroughAt(start).
		OnConflictColumns(broadcastseriescursor.FieldWorkspaceID, broadcastseriescursor.FieldBroadcastSeriesID).
		DoNothing().
		ID(ctx)
	made, err := db.Inserted(err)
	if err != nil || made {
		return err
	}
	for {
		cursor, err := s.BroadcastSeriesCursor().Query().Where(broadcastseriescursor.BroadcastSeriesID(id)).Only(ctx)
		if err != nil {
			return err
		}
		err = moveCursor(ctx, s, cursor.ID, cursorReset, cursor.DecidedThroughAt, start)
		if !errors.Is(err, lifecycle.ErrInvalidTransition) {
			return err
		}
	}
}

// forgetFeed drops what was last seen of the series' feed.
func forgetFeed(ctx context.Context, s *scoped.Scoped, id int64) error {
	_, err := s.BroadcastSeriesCursor().Update().Where(broadcastseriescursor.BroadcastSeriesID(id)).
		ClearFeedUnreadableSince().ClearFeedReadAt().Save(ctx)
	return err
}

// observeFeed keeps what a read of the feed at now found: that it reads, or that it does not, since the
// first read in a row that failed.
func observeFeed(ctx context.Context, s *scoped.Scoped, cursor *ent.BroadcastSeriesCursor, now time.Time, readable bool) error {
	write := s.BroadcastSeriesCursor().UpdateOneID(cursor.ID).SetFeedReadAt(now)
	if readable {
		return write.ClearFeedUnreadableSince().Exec(ctx)
	}
	return write.SetFeedUnreadableSince(lo.FromPtrOr(cursor.FeedUnreadableSince, now)).Exec(ctx)
}

// seenBatch is how many seen items one statement reads or writes.
const seenBatch = 500

// seenKeys are the keys a series remembers the items of its feed at address by.
func seenKeys(address string, items []feeditem.Item) []string {
	return lo.Map(items, func(i feeditem.Item, _ int) string { return i.SeenKey(address) })
}

// markSeen remembers that the series has seen the items of the keys.
func markSeen(ctx context.Context, s *scoped.Scoped, id int64, keys []string) error {
	for _, batch := range lo.Chunk(keys, seenBatch) {
		rows := lo.Map(batch, func(key string, _ int) *scoped.BroadcastSeriesSeenItemScopedCreate {
			return s.BroadcastSeriesSeenItem().Create().SetBroadcastSeriesID(id).SetItemKey(key)
		})
		err := s.BroadcastSeriesSeenItem().CreateBulk(rows...).
			OnConflictColumns(broadcastseriesseenitem.FieldWorkspaceID, broadcastseriesseenitem.FieldBroadcastSeriesID, broadcastseriesseenitem.FieldItemKey).
			DoNothing().
			Exec(ctx)
		if _, err := db.Inserted(err); err != nil {
			return err
		}
	}
	return nil
}

// unseen are the items of the feed at address that the series has not seen, in their order.
func unseen(ctx context.Context, s *scoped.Scoped, id int64, address string, items []feeditem.Item) ([]feeditem.Item, error) {
	seen := map[string]struct{}{}
	for _, batch := range lo.Chunk(seenKeys(address, items), seenBatch) {
		found, err := s.BroadcastSeriesSeenItem().Query().
			Where(broadcastseriesseenitem.BroadcastSeriesID(id), broadcastseriesseenitem.ItemKeyIn(batch...)).
			Select(broadcastseriesseenitem.FieldItemKey).
			Strings(ctx)
		if err != nil {
			return nil, err
		}
		for _, key := range found {
			seen[key] = struct{}{}
		}
	}
	return lo.Reject(items, func(i feeditem.Item, _ int) bool { return lo.HasKey(seen, i.SeenKey(address)) }), nil
}
