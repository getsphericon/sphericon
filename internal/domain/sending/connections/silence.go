package connections

import (
	"context"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connectionproviderstate"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
)

// The silence of a provider towards one Connection's account (ADR 0327): the breaker that pauses the
// account's calls lives in the memory of each replica (ADR 0351), so how long it has lasted is kept
// in the Connection's provider state, written by the sends that meet it. Each write is one statement
// with its condition, so replicas need no lock; only the end of a silence, which may have to be told,
// takes the state's.

const (
	// silentFor is how long a provider is silent before the Owners are told (ADR 0327).
	silentFor = time.Hour
	// silenceGap ends a silence nothing was heard of for so long: three of the longest pauses, after
	// which a send that waits has met the breaker again.
	silenceGap = 15 * time.Minute
	// waitSlack is how long after the moment a send was put off until it still counts as waiting: the
	// time its job takes to be picked up and to try again.
	waitSlack = 10 * time.Minute
	// heardEvery is how often a running silence is written again, so that the many sends of a pause
	// write once.
	heardEvery = time.Minute
)

// Silence is what a send heard of a provider that does not answer.
type Silence struct {
	// Paused is that the calls of the account are paused for it: what starts a silence. A failed
	// call alone only continues one.
	Paused bool
	// WaitingUntil is the moment the send was put off until, zero when nothing of it waits.
	WaitingUntil time.Time
}

// HeardSilence stores what a send heard of the silence towards the account whose provider state read
// is as the send found it. A silence already stored is written again at most once a heardEvery.
func (m *Module) HeardSilence(ctx context.Context, s *ent.Scoped, read *ent.ConnectionProviderState, heard Silence) error {
	id, now := read.ConnectionID, m.now()
	stale := read.SilenceReportedAt == nil && read.SilentHeardAt != nil && read.SilentHeardAt.Before(now.Add(-silenceGap))
	if read.SilentSince == nil || stale {
		if !heard.Paused {
			return nil
		}
		started, err := startSilence(ctx, s, id, now, heard.WaitingUntil)
		if err != nil || started {
			return err
		}
		// Another replica started it: this send continues it.
	}
	return continueSilence(ctx, s, read, now, heard.WaitingUntil)
}

// startSilence stamps the start of a silence of the Connection id at now, unless one runs: started
// says it did.
func startSilence(ctx context.Context, s *ent.Scoped, id int64, now, waitingUntil time.Time) (bool, error) {
	update := stateOf(s, id).Where(connectionproviderstate.Or(
		connectionproviderstate.SilentSinceIsNil(),
		connectionproviderstate.And(
			connectionproviderstate.SilenceReportedAtIsNil(),
			connectionproviderstate.SilentHeardAtLT(now.Add(-silenceGap)),
		),
	)).SetSilentSince(now).SetSilentHeardAt(now)
	if waitingUntil.IsZero() {
		update.ClearSilentWaitingUntil()
	} else {
		update.SetSilentWaitingUntil(waitingUntil)
	}
	n, err := update.Save(ctx)
	return n == 1, err
}

// continueSilence notes that the running silence was heard of at now and that something waits until
// waitingUntil. Each write is skipped while read, or the row, already says as much.
func continueSilence(ctx context.Context, s *ent.Scoped, read *ent.ConnectionProviderState, now, waitingUntil time.Time) error {
	id := read.ConnectionID
	if read.SilentHeardAt == nil || now.Sub(*read.SilentHeardAt) >= heardEvery {
		_, err := stateOf(s, id).Where(
			connectionproviderstate.SilentSinceNotNil(),
			connectionproviderstate.SilentHeardAtLT(now.Add(-heardEvery)),
		).SetSilentHeardAt(now).Save(ctx)
		if err != nil {
			return err
		}
	}
	if waitingUntil.IsZero() || read.SilentWaitingUntil != nil && !waitingUntil.After(read.SilentWaitingUntil.Add(heardEvery)) {
		return nil
	}
	_, err := stateOf(s, id).Where(
		connectionproviderstate.SilentSinceNotNil(),
		connectionproviderstate.Or(
			connectionproviderstate.SilentWaitingUntilIsNil(),
			connectionproviderstate.SilentWaitingUntilLT(waitingUntil.Add(-heardEvery)),
		),
	).SetSilentWaitingUntil(waitingUntil).Save(ctx)
	return err
}

// HeardAnswer ends the silence towards the account whose provider state read is as the caller found
// it, and publishes its end when the Owners were told of it. An account read with no silence costs
// nothing.
func (m *Module) HeardAnswer(ctx context.Context, s *ent.Scoped, read *ent.ConnectionProviderState) error {
	if read.SilentSince == nil {
		return nil
	}
	return m.Within(ctx, s, func(ts *ent.Scoped) error {
		return m.endSilence(ctx, ts, read.ConnectionID)
	})
}

// endSilence clears the silence towards the Connection id in the transaction s. The state is locked
// first, so of two answers one ends it.
func (m *Module) endSilence(ctx context.Context, s *ent.Scoped, id int64) error {
	before, err := s.ConnectionProviderState().Query().Where(connectionproviderstate.ConnectionID(id)).ForUpdate().Only(ctx)
	if err != nil || before.SilentSince == nil {
		return err
	}
	if err := wroteState(clearSilence(stateOf(s, id)).Save(ctx)); err != nil {
		return err
	}
	if before.SilenceToldAt == nil {
		return nil
	}
	connection, err := changed(ctx, s, id)
	if err != nil {
		return err
	}
	return m.bus.PublishIn(ctx, s, &sendingevents.ConnectionProviderAnswered{Connection: connection})
}

func clearSilence(update *ent.ConnectionProviderStateScopedUpdate) *ent.ConnectionProviderStateScopedUpdate {
	return update.ClearSilentSince().ClearSilentHeardAt().ClearSilentWaitingUntil().ClearSilenceReportedAt().ClearSilenceToldAt()
}

// reportSilence publishes, once, that the silence towards the Connection of due has lasted an hour.
// A Connection that Needs attention does not show, or that nothing sends through, is not told of
// (Standings).
func (m *Module) reportSilence(ctx context.Context, s *ent.Scoped, due *ent.ConnectionProviderState) error {
	id := due.ConnectionID
	return m.Within(ctx, s, func(ts *ent.Scoped) error {
		listed, err := m.StandingsOf(ctx, ts, id)
		if err != nil || len(listed) == 0 {
			return err
		}
		sends, err := m.SendsThrough(ctx, ts, id)
		if err != nil || !sends {
			return err
		}
		// Claimed by the write: of the replicas that find the hour passed, one publishes.
		n, err := stateOf(ts, id).Where(
			connectionproviderstate.SilentSince(*due.SilentSince), connectionproviderstate.SilenceReportedAtIsNil(),
		).SetSilenceReportedAt(m.now()).Save(ctx)
		if err != nil || n == 0 {
			return err
		}
		connection, err := changed(ctx, ts, id)
		if err != nil {
			return err
		}
		return m.bus.PublishIn(ctx, ts, &sendingevents.ConnectionProviderSilent{Connection: connection, Since: *due.SilentSince})
	})
}

// MarkSilenceTold records that the Notice of the silence that began at since is issued, and says whether it
// still runs: the end of one that was marked is told, so one that ended meanwhile is not told of at
// all.
func (m *Module) MarkSilenceTold(ctx context.Context, s *ent.Scoped, id int64, since time.Time) (bool, error) {
	n, err := stateOf(s, id).Where(
		connectionproviderstate.SilentSince(since), connectionproviderstate.SilenceReportedAtNotNil(),
	).SetSilenceToldAt(m.now()).Save(ctx)
	return n == 1, err
}

// MarkStopTold records that the Notice of a stop of the whole Connection id is issued, held by the
// reason the predicate of stands names, and says whether it still holds. The check is the write's
// own, so a stop that ends at the same moment is either marked and its end told, or neither.
func (m *Module) MarkStopTold(ctx context.Context, s *ent.Scoped, id int64, stands predicate.ConnectionProviderState) (bool, error) {
	n, err := stateOf(s, id).Where(stands).SetStopToldAt(m.now()).Save(ctx)
	return n == 1, err
}
