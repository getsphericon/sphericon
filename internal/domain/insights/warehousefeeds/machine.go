package warehousefeeds

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/warehousefeed"
	"github.com/getsphericon/sphericon/ent/warehousefeedtable"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/vocabulary/warehousefeedstate"
)

// A Warehouse feed has two machines (ADR 0109): what a Member asked of it (feed_state), and how far each of
// its tables has come (load_state).

type trigger string

const (
	// triggerPause, triggerResume, triggerTurnOff, triggerTurnOn and triggerLoad are what a Member asks for.
	triggerPause   trigger = "pause"
	triggerResume  trigger = "resume"
	triggerTurnOff trigger = "turnOff"
	triggerTurnOn  trigger = "turnOn"
	// triggerLoad is a load asked for now, of what changed or of everything again. It moves no feed.
	triggerLoad trigger = "load"
	// triggerComplete is all there was to do in a step of a table having been done.
	triggerComplete trigger = "complete"
	// triggerStartOver is a table being loaded anew, one that is loaded anew already included.
	triggerStartOver trigger = "startOver"
)

// hindrance is what of its Connection keeps a feed from loading.
type hindrance struct {
	// paused is a Connection that a Member paused.
	paused bool
	// held is one that takes no calls.
	held bool
	// stopped is every table waiting for a new authorization.
	stopped bool
}

// moveFeed moves the feed, or answers that nothing moved: a feed that stands where the trigger leads stays as it
// is, and so does one that a load is asked of.
func moveFeed(ctx context.Context, s *scoped.Scoped, row *ent.WarehouseFeed, on trigger, by hindrance) (moved bool, err error) {
	storage := lifecycle.Storage[warehousefeedstate.State]{
		Write: func(ctx context.Context, from, to warehousefeedstate.State) (bool, error) {
			n, err := s.WarehouseFeed().Update().Where(warehousefeed.ID(row.ID), warehousefeed.FeedStateEQ(from)).
				SetFeedState(to).Save(ctx)
			moved = n == 1
			return moved, err
		},
	}
	m, _ := lifecycle.Loaded(row.FeedState, storage.Write)
	refusals := lifecycle.Refusing(m)
	m.Configure(warehousefeedstate.FeedRunning).
		Permit(triggerPause, warehousefeedstate.FeedPaused).
		Permit(triggerTurnOff, warehousefeedstate.FeedOff).
		Ignore(triggerResume, refusals.Unless(by.paused, errConnectionPaused)).
		Ignore(triggerLoad, refusals.Unless(by.paused, errConnectionPaused), refusals.Unless(by.held, errConnectionHeld),
			refusals.Unless(by.stopped, errStopped)).
		Ignore(triggerTurnOn, refusals.Refuse(ErrTurnedOn))
	m.Configure(warehousefeedstate.FeedPaused).
		Permit(triggerResume, warehousefeedstate.FeedRunning, refusals.Unless(by.paused, errConnectionPaused)).
		Permit(triggerTurnOff, warehousefeedstate.FeedOff).
		Ignore(triggerPause).
		Ignore(triggerLoad, refusals.Refuse(errPaused)).
		Ignore(triggerTurnOn, refusals.Refuse(ErrTurnedOn))
	m.Configure(warehousefeedstate.FeedOff).Permit(triggerTurnOn, warehousefeedstate.FeedRunning)
	err = m.FireCtx(ctx, on)
	return moved, err
}

// moveLoad moves the table to its next step, and writes with it what the step changes.
func moveLoad(
	ctx context.Context, s *scoped.Scoped, row *ent.WarehouseFeedTable, on trigger, change func(update *scoped.WarehouseFeedTableScopedUpdate),
) error {
	storage := lifecycle.Storage[warehousefeedstate.LoadState]{
		Write: func(ctx context.Context, from, to warehousefeedstate.LoadState) (bool, error) {
			update := s.WarehouseFeedTable().Update().Where(warehousefeedtable.ID(row.ID), warehousefeedtable.LoadStateEQ(from)).
				SetLoadState(to)
			change(update)
			n, err := update.Save(ctx)
			return n == 1, err
		},
	}
	m, rewrite := lifecycle.Loaded(row.LoadState, storage.Write)
	m.Configure(warehousefeedstate.LoadFirst).
		Permit(triggerComplete, warehousefeedstate.LoadFollowing).
		Permit(triggerStartOver, warehousefeedstate.LoadAgain).
		InternalTransition(triggerTurnOn, rewrite)
	m.Configure(warehousefeedstate.LoadFollowing).
		Permit(triggerStartOver, warehousefeedstate.LoadAgain).
		Permit(triggerTurnOn, warehousefeedstate.LoadFirst)
	m.Configure(warehousefeedstate.LoadAgain).
		Permit(triggerComplete, warehousefeedstate.LoadClosing).
		InternalTransition(triggerStartOver, rewrite)
	m.Configure(warehousefeedstate.LoadClosing).
		Permit(triggerComplete, warehousefeedstate.LoadSwapping).
		Permit(triggerStartOver, warehousefeedstate.LoadAgain)
	m.Configure(warehousefeedstate.LoadSwapping).
		Permit(triggerComplete, warehousefeedstate.LoadFollowing).
		Permit(triggerStartOver, warehousefeedstate.LoadAgain)
	return m.FireCtx(ctx, on)
}
