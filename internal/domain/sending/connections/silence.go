package connections

import (
	"context"
	"errors"
	"time"

	"github.com/qmuntal/stateless"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connectionproviderstate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/silence"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
)

// The silence of a provider towards one Connection's account (ADR 0327): the breaker that pauses the
// account's calls lives in the memory of each replica (ADR 0351), so how long it has lasted is kept
// in the Connection's provider state, written by the sends that meet it. What a hearing does to it,
// when it lapses and when the Owners are due to be told is silence's to say; what ends one is here:
// an answer to a send (HeardAnswer), a lapse (lapse) and new credentials (RenewCredentials).

// HeardSilence stores what a send heard of the silence towards the account whose provider state read
// is as the send found it.
func (m *Module) HeardSilence(ctx context.Context, s *scoped.Scoped, read *ent.ConnectionProviderState, heard silence.Hearing) error {
	id, now := read.ConnectionID, m.now()
	move := silence.Hear(silenceOf(read), heard, now)
	if move.Lapse {
		if err := m.lapse(ctx, s, id); err != nil {
			return err
		}
	}
	if move.Start {
		return startSilence(ctx, s, id, move)
	}
	if !move.StartedAt.IsZero() {
		return leaveOut(ctx, s, read, move)
	}
	return writeHeard(ctx, s, id, move)
}

// HeardAnswer ends the silence towards the account whose provider state read is as the caller found
// it, and publishes its end when the Owners were told of it. An account read with no silence costs
// nothing.
func (m *Module) HeardAnswer(ctx context.Context, s *scoped.Scoped, read *ent.ConnectionProviderState) error {
	if read.SilenceStartedAt == nil {
		return nil
	}
	return m.Within(ctx, s, func(ts *scoped.Scoped) error {
		before, err := lockState(ctx, ts, read.ConnectionID)
		if err != nil || before.SilenceStartedAt == nil {
			return err
		}
		// One that lapsed ended then: nobody was waiting to hear that the provider answers.
		told := before.SilenceToldAt != nil && !silenceOf(before).Lapsed(m.now())
		if err := endSilence(ctx, ts, before); err != nil || !told {
			return err
		}
		connection, err := changed(ctx, ts, before.ConnectionID)
		if err != nil {
			return err
		}
		return m.bus.PublishIn(ctx, ts, &sendingevents.ConnectionProviderAnswered{Connection: connection})
	})
}

// SettleSilence ends the silence towards the Connection id that has lapsed, and publishes, once, one
// that is due to be told. A Connection that Needs attention does not show, or that nothing sends
// through, is not told of (Standings).
func (m *Module) SettleSilence(ctx context.Context, s *scoped.Scoped, id int64) error {
	return m.Within(ctx, s, func(ts *scoped.Scoped) error {
		before, err := lockState(ctx, ts, id)
		if err != nil {
			return err
		}
		stored, now := silenceOf(before), m.now()
		if stored.Lapsed(now) {
			return endSilence(ctx, ts, before)
		}
		if !stored.Due(now) {
			return nil
		}
		listed, err := m.StandingsOf(ctx, ts, id)
		if err != nil || len(listed) == 0 || listed[0].Paused {
			return err
		}
		sends, err := m.SendsThrough(ctx, ts, id)
		if err != nil || !sends {
			return err
		}
		err = silenceMachine(before, lifecycle.Storage[silenceState]{
			Write: func(ctx context.Context, _, _ silenceState) (bool, error) {
				n, err := stateOf(ts, id).Where(connectionproviderstate.SilenceReportedAtIsNil()).SetSilenceReportedAt(now).Save(ctx)
				return n == 1, err
			},
		}).FireCtx(ctx, triggerReport)
		if err != nil {
			return err
		}
		connection, err := changed(ctx, ts, id)
		if err != nil {
			return err
		}
		return m.bus.PublishIn(ctx, ts, &sendingevents.ConnectionProviderSilent{Connection: connection, Since: stored.StartedAt})
	})
}

// MarkSilenceTold records, on the transaction s that queues the Notice of the silence that began at
// since, that its Owners are told, and says whether it still runs: the end of one that was marked is
// told, so one that ended meanwhile is not told of at all.
func (m *Module) MarkSilenceTold(ctx context.Context, s *scoped.Scoped, id int64, since time.Time) (bool, error) {
	before, err := lockState(ctx, s, id)
	if err != nil || before.SilenceReportedAt == nil || before.SilenceStartedAt == nil ||
		before.SilenceStartedAt.Sub(since).Abs() >= time.Microsecond {
		return false, err
	}
	err = silenceMachine(before, lifecycle.Storage[silenceState]{
		Write: func(ctx context.Context, _, _ silenceState) (bool, error) {
			n, err := stateOf(s, id).Where(connectionproviderstate.SilenceReportedAtNotNil()).SetSilenceToldAt(m.now()).Save(ctx)
			return n == 1, err
		},
	}).FireCtx(ctx, triggerTell)
	if errors.Is(err, lifecycle.ErrInvalidTransition) {
		return false, nil
	}
	return err == nil, err
}

func lockState(ctx context.Context, s *scoped.Scoped, id int64) (*ent.ConnectionProviderState, error) {
	return s.ConnectionProviderState().Query().Where(connectionproviderstate.ConnectionID(id)).ForUpdate().Only(ctx)
}

// lapse ends the silence towards the Connection id if, under the lock, nothing has waited for it.
func (m *Module) lapse(ctx context.Context, s *scoped.Scoped, id int64) error {
	return m.Within(ctx, s, func(ts *scoped.Scoped) error {
		before, err := lockState(ctx, ts, id)
		if err != nil || !silenceOf(before).Lapsed(m.now()) {
			return err
		}
		return endSilence(ctx, ts, before)
	})
}

// endSilence forgets the silence of before, the state as the transaction s locked it.
func endSilence(ctx context.Context, s *scoped.Scoped, before *ent.ConnectionProviderState) error {
	return silenceMachine(before, lifecycle.Storage[silenceState]{
		Write: func(ctx context.Context, _, _ silenceState) (bool, error) {
			n, err := stateOf(s, before.ConnectionID).Where(connectionproviderstate.SilenceStartedAtNotNil()).
				ClearSilenceStartedAt().ClearSilenceHeardAt().ClearSilenceWaitingUntil().ClearSilenceReportedAt().ClearSilenceToldAt().
				Save(ctx)
			return n == 1, err
		},
	}).FireCtx(ctx, triggerEnd)
}

// startSilence starts the silence of move, unless another replica has: then there is nothing to add.
func startSilence(ctx context.Context, s *scoped.Scoped, id int64, move silence.Move) error {
	// Read as none: the write is the judge of that, being conditional.
	err := silenceMachine(&ent.ConnectionProviderState{}, lifecycle.Storage[silenceState]{
		Write: func(ctx context.Context, _, _ silenceState) (bool, error) {
			update := stateOf(s, id).Where(connectionproviderstate.SilenceStartedAtIsNil()).
				SetSilenceStartedAt(move.HeardAt).SetSilenceHeardAt(move.HeardAt)
			if !move.WaitingUntil.IsZero() {
				update.SetSilenceWaitingUntil(move.WaitingUntil)
			}
			n, err := update.Save(ctx)
			return n == 1, err
		},
	}).FireCtx(ctx, triggerStart)
	return lost(err)
}

// leaveOut moves the start of the silence of read on by the time the executor could not be reached,
// unless it was heard of or reported since, and stores what was heard either way.
func leaveOut(ctx context.Context, s *scoped.Scoped, read *ent.ConnectionProviderState, move silence.Move) error {
	id := read.ConnectionID
	err := silenceMachine(read, lifecycle.Storage[silenceState]{
		Write: func(ctx context.Context, _, _ silenceState) (bool, error) {
			n, err := stateOf(s, id).Where(
				connectionproviderstate.SilenceHeardAt(*read.SilenceHeardAt), connectionproviderstate.SilenceReportedAtIsNil(),
			).SetSilenceStartedAt(move.StartedAt).Save(ctx)
			return n == 1, err
		},
	}).FireCtx(ctx, triggerLeaveOut)
	if err := lost(err); err != nil {
		return err
	}
	return writeHeard(ctx, s, id, move)
}

// writeHeard stores when the running silence was heard of and until when something waits for it.
// Each write is skipped where the row already says as much.
func writeHeard(ctx context.Context, s *scoped.Scoped, id int64, move silence.Move) error {
	if !move.HeardAt.IsZero() {
		_, err := stateOf(s, id).Where(
			connectionproviderstate.SilenceStartedAtNotNil(),
			connectionproviderstate.SilenceHeardAtLT(move.HeardAt),
		).SetSilenceHeardAt(move.HeardAt).Save(ctx)
		if err != nil {
			return err
		}
	}
	if move.WaitingUntil.IsZero() {
		return nil
	}
	_, err := stateOf(s, id).Where(
		connectionproviderstate.SilenceStartedAtNotNil(),
		connectionproviderstate.Or(
			connectionproviderstate.SilenceWaitingUntilIsNil(),
			connectionproviderstate.SilenceWaitingUntilLT(move.WaitingUntil),
		),
	).SetSilenceWaitingUntil(move.WaitingUntil).Save(ctx)
	return err
}

// lost takes a move another writer made first as done.
func lost(err error) error {
	if errors.Is(err, lifecycle.ErrInvalidTransition) {
		return nil
	}
	return err
}

func silenceOf(state *ent.ConnectionProviderState) silence.Silence {
	return silence.Silence{
		StartedAt: lo.FromPtr(state.SilenceStartedAt), HeardAt: lo.FromPtr(state.SilenceHeardAt),
		WaitingUntil: lo.FromPtr(state.SilenceWaitingUntil),
		Reported:     state.SilenceReportedAt != nil, Told: state.SilenceToldAt != nil,
	}
}

// silenceState is how far the silence towards an account has come, kept as silence_started_at,
// silence_reported_at and silence_told_at: a machine (ADR 0109). Sends, the sweep and the Notice's
// job move it at once, so each move is conditioned on the state it judged.
type silenceState string

const (
	silenceNone     silenceState = "none"
	silenceRunning  silenceState = "running"
	silenceReported silenceState = "reported"
	silenceTold     silenceState = "told"
)

type silenceTrigger string

const (
	// triggerStart is a send that met a pause of the account's calls.
	triggerStart silenceTrigger = "start"
	// triggerLeaveOut is time the executor could not be reached, left out of a silence not yet told.
	triggerLeaveOut silenceTrigger = "leave_out"
	// triggerReport is a silence that has become due to be told.
	triggerReport silenceTrigger = "report"
	// triggerTell is its Notice queued.
	triggerTell silenceTrigger = "tell"
	// triggerEnd is an answer to a send, a lapse or new credentials.
	triggerEnd silenceTrigger = "end"
)

// silenceMachine is the table of the silence, standing in before and writing through the Write of
// storage. Time left out of a running silence moves its start and not its state: rewrite is that
// move's write.
func silenceMachine(before *ent.ConnectionProviderState, storage lifecycle.Storage[silenceState]) *stateless.StateMachine {
	state := silenceNone
	switch {
	case before.SilenceToldAt != nil:
		state = silenceTold
	case before.SilenceReportedAt != nil:
		state = silenceReported
	case before.SilenceStartedAt != nil:
		state = silenceRunning
	}
	m, rewrite := lifecycle.Loaded(state, storage.Write)
	m.Configure(silenceNone).
		Permit(triggerStart, silenceRunning).
		Ignore(triggerEnd)
	m.Configure(silenceRunning).
		InternalTransition(triggerLeaveOut, rewrite).
		Permit(triggerReport, silenceReported).
		Permit(triggerEnd, silenceNone)
	m.Configure(silenceReported).
		Permit(triggerTell, silenceTold).
		Permit(triggerEnd, silenceNone)
	m.Configure(silenceTold).
		Permit(triggerEnd, silenceNone).
		Ignore(triggerTell)
	return m
}
