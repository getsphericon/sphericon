package adspendreadings

import (
	"context"
	"time"

	"github.com/riverqueue/river"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/adspendreading"
	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/vocabulary/syncrun"
)

// ReadArgs is the job that reads the page due of a Connection's ad spend.
type ReadArgs struct {
	jobkind.Workspace

	ReadingID int64 `json:"reading_id"`
}

func (ReadArgs) Kind() string { return "ad_spend_read" }

// InsertOpts gives a reading one job at a time (jobkind.QueuedOnce).
func (ReadArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{UniqueOpts: jobkind.QueuedOnce(), Queue: jobkind.QueueStreamReads}
}

func (m *Module) enqueue(ctx context.Context, s *scoped.Scoped, id int64) error {
	return m.bus.EnqueueNowIn(ctx, s, ReadArgs{WorkspaceID: s.WorkspaceID(), ReadingID: id}, nil)
}

// Due lists, across Workspaces, the jobs of the readings with a page due.
func (m *Module) Due(ctx context.Context, u *scoped.Unscoped) ([]ReadArgs, error) {
	rows, err := u.AdSpendReading.Query().Where(m.due()).
		Order(ent.Asc(adspendreading.FieldNextReadAt, adspendreading.FieldID)).
		Select(adspendreading.FieldID, adspendreading.FieldWorkspaceID).
		All(ctx)
	if err != nil {
		return nil, err
	}
	due := make([]ReadArgs, len(rows))
	for i, row := range rows {
		due[i] = ReadArgs{WorkspaceID: row.WorkspaceID, ReadingID: row.ID}
	}
	return due, nil
}

func (m *Module) due() predicate.AdSpendReading {
	return adspendreading.And(adspendreading.NextReadAtLTE(m.now()), adspendreading.OverlapFoundAtIsNil(), readable())
}

// readable is a reading in a live Workspace whose Connection takes calls.
func readable() predicate.AdSpendReading {
	return adspendreading.HasConnectionWith(connections.TakesCalls(), connection.HasWorkspaceWith(workspaces.Live()))
}

const (
	day = 24 * time.Hour
	// rereadDays is how many days are read anew each day: a platform corrects its figures for that long.
	rereadDays = 30
	// longestHistoryDays is the first read of a platform that names no limit to its history.
	longestHistoryDays = 3650
	// firstPause doubles with every failure in a row, up to a day.
	firstPause = 5 * time.Minute
	// eastmost and westmost are how far a day of an ad account may be from UTC's.
	eastmost = 14 * time.Hour
	westmost = 12 * time.Hour
)

// dayOf is the calendar day of at in UTC, as midnight of it.
func dayOf(at time.Time) time.Time { return at.UTC().Truncate(day) }

// period is the days a new read takes, by the ad account's own calendar, whose time zone the app does not know: the
// last is that of the eastmost zone, since a day that has not begun has no rows, and the first counts back from that of
// the westmost. readUntil is the last day of the last whole read, nil before the first. A Connection that stood
// still goes back as far as the days its last read may have had corrected since. No read goes past the history
// the platform tells, historyDays, 0 for one with no limit.
func period(now time.Time, readUntil *time.Time, historyDays int) (first, last time.Time) {
	if historyDays == 0 {
		historyDays = longestHistoryDays
	}
	last = dayOf(now.Add(eastmost))
	oldest := last.AddDate(0, 0, 1-historyDays)
	if readUntil == nil {
		return oldest, last
	}
	first = dayOf(now.Add(-westmost)).AddDate(0, 0, 1-rereadDays)
	if stood := readUntil.AddDate(0, 0, 1-rereadDays); stood.Before(first) {
		first = stood
	}
	if first.Before(oldest) {
		first = oldest
	}
	return first, last
}

// nextDaily is when the next period is due: a day after the last, at the time of day the reading was turned on.
// So the reads of the Workspaces stay spread over the day, also after the Instance stood still.
func nextDaily(now, turnedOn time.Time) time.Time {
	next := turnedOn.Add(now.Sub(turnedOn).Truncate(day) + day)
	if next.Sub(now) < time.Hour {
		return next.Add(day)
	}
	return next
}

// needsPerson says whether someone has to act before another try can help: the Connection is authorized again
// (GoOn), or a Member says that it is mended (ReadNow).
func needsPerson(code syncrun.ErrorCode) bool { return code.Action() != syncrun.Wait }

// pause is the time to the next try after that many failures in a row. A page may cost one of the few calls a
// platform allows in a day, so one that nothing but a person mends is tried once a day.
func pause(code syncrun.ErrorCode, failures int) time.Duration {
	if needsPerson(code) {
		return day
	}
	wait := firstPause
	for range failures - 1 {
		wait = min(wait*2, day)
	}
	return wait
}
