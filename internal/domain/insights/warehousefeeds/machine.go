package warehousefeeds

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/warehousefeed"
	"github.com/getsphericon/sphericon/ent/warehousefeedtable"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/vocabulary/warehousefeedstate"
)

// A Warehouse feed has two machines (ADR 0109): what a Member asked of it (feed_state), and how far each of
// its tables has come (load_state).

type trigger string

const (
	// triggerPause, triggerResume, triggerTurnOff and triggerTurnOn are what a Member asks for.
	triggerPause   trigger = "pause"
	triggerResume  trigger = "resume"
	triggerTurnOff trigger = "turnOff"
	triggerTurnOn  trigger = "turnOn"
	// triggerComplete is all there was to do in a step of a table having been done.
	triggerComplete trigger = "complete"
	// triggerStartOver is a table being loaded anew, one that is loaded anew already included.
	triggerStartOver trigger = "startOver"
)

func moveFeed(ctx context.Context, s *ent.Scoped, row *ent.WarehouseFeed, on trigger) error {
	storage := lifecycle.Storage[warehousefeedstate.State]{
		Write: func(ctx context.Context, from, to warehousefeedstate.State) (bool, error) {
			n, err := s.WarehouseFeed().Update().Where(warehousefeed.ID(row.ID), warehousefeed.FeedStateEQ(from)).
				SetFeedState(to).Save(ctx)
			return n == 1, err
		},
	}
	m, _ := lifecycle.Loaded(row.FeedState, storage.Write)
	m.Configure(warehousefeedstate.FeedRunning).
		Permit(triggerPause, warehousefeedstate.FeedPaused).
		Permit(triggerTurnOff, warehousefeedstate.FeedOff)
	m.Configure(warehousefeedstate.FeedPaused).
		Permit(triggerResume, warehousefeedstate.FeedRunning).
		Permit(triggerTurnOff, warehousefeedstate.FeedOff)
	m.Configure(warehousefeedstate.FeedOff).Permit(triggerTurnOn, warehousefeedstate.FeedRunning)
	return m.FireCtx(ctx, on)
}

// moveLoad moves the table to its next step, and writes with it what the step changes.
func moveLoad(
	ctx context.Context, s *ent.Scoped, row *ent.WarehouseFeedTable, on trigger, change func(update *ent.WarehouseFeedTableScopedUpdate),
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
