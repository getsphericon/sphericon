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
	// triggerComplete is the whole history having gone to the database, and triggerStartOver its going there
	// once more.
	triggerComplete  trigger = "complete"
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

func moveLoad(ctx context.Context, s *ent.Scoped, row *ent.WarehouseFeedTable, on trigger) error {
	storage := lifecycle.Storage[warehousefeedstate.LoadState]{
		Write: func(ctx context.Context, from, to warehousefeedstate.LoadState) (bool, error) {
			n, err := s.WarehouseFeedTable().Update().Where(warehousefeedtable.ID(row.ID), warehousefeedtable.LoadStateEQ(from)).
				SetLoadState(to).Save(ctx)
			return n == 1, err
		},
	}
	m, rewrite := lifecycle.Loaded(row.LoadState, storage.Write)
	m.Configure(warehousefeedstate.LoadFirst).
		Permit(triggerComplete, warehousefeedstate.LoadFollowing).
		InternalTransition(triggerStartOver, rewrite)
	m.Configure(warehousefeedstate.LoadFollowing).Permit(triggerStartOver, warehousefeedstate.LoadFirst)
	return m.FireCtx(ctx, on)
}
