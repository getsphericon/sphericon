package connections

import (
	"context"
	"errors"

	"github.com/qmuntal/stateless"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connectionproviderstate"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
)

// stopTold is whether the Owners were told of the stop that holds a whole Connection, kept as
// stop_told_at: a machine (ADR 0109), so that the end of a stop is told to those told of it.
type stopTold string

const (
	stopUntold stopTold = "untold"
	stopToldOf stopTold = "told"
)

type stopToldTrigger string

const (
	// triggerNotice is the Notice of a stop queued.
	triggerNotice stopToldTrigger = "notice"
	// triggerOver is the end of the stop published, or new credentials.
	triggerOver stopToldTrigger = "over"
)

// stopToldMachine is the table of it, standing in before and writing through the Write of
// storage. A second reason that stops a Connection already told of is noted again: rewrite is that
// move's write.
func stopToldMachine(before *ent.ConnectionProviderState, storage lifecycle.Storage[stopTold]) *stateless.StateMachine {
	state := stopUntold
	if before.StopToldAt != nil {
		state = stopToldOf
	}
	m, rewrite := lifecycle.Loaded(state, storage.Write)
	m.Configure(stopUntold).
		Permit(triggerNotice, stopToldOf).
		Ignore(triggerOver)
	m.Configure(stopToldOf).
		InternalTransition(triggerNotice, rewrite).
		Permit(triggerOver, stopUntold)
	return m
}

// MarkStopTold records, on the transaction s that queues the Notice of a stop of the whole
// Connection id, held by the reason the predicate of stands names, that its Owners are told, and says
// whether it still holds. The check is the write's own, so a stop that ends at the same moment is
// either marked and its end told, or neither.
func (m *Module) MarkStopTold(ctx context.Context, s *scoped.Scoped, id int64, stands predicate.ConnectionProviderState) (bool, error) {
	before, err := lockState(ctx, s, id)
	if err != nil {
		return false, err
	}
	err = stopToldMachine(before, lifecycle.Storage[stopTold]{
		Write: func(ctx context.Context, _, _ stopTold) (bool, error) {
			n, err := stateOf(s, id).Where(stands).SetStopToldAt(m.now()).Save(ctx)
			return n == 1, err
		},
	}).FireCtx(ctx, triggerNotice)
	if errors.Is(err, lifecycle.ErrInvalidTransition) {
		return false, nil
	}
	return err == nil, err
}

// endStopTold forgets that the stop of before, the state as the transaction s locked it, was told.
func endStopTold(ctx context.Context, s *scoped.Scoped, before *ent.ConnectionProviderState) error {
	return stopToldMachine(before, lifecycle.Storage[stopTold]{
		Write: func(ctx context.Context, _, _ stopTold) (bool, error) {
			n, err := stateOf(s, before.ConnectionID).Where(connectionproviderstate.StopToldAtNotNil()).ClearStopToldAt().Save(ctx)
			return n == 1, err
		},
	}).FireCtx(ctx, triggerOver)
}
