package adaudiences

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/adaudience"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/vocabulary/adaudiencestate"
)

// An Ad audience has three machines (ADR 0109): what a Member wants of it (wanted_state), what the
// platform last said of its list (platform_state) and whether the platform answered for the list last
// handed to it (call_state). Each move updates the row it is given.

type trigger string

const (
	// triggerTurnOn and triggerTurnOff are what a Member asks for.
	triggerTurnOn  trigger = "turnOn"
	triggerTurnOff trigger = "turnOff"
	// triggerHandOver hands a list to the platform, or finds that one stays there unnamed, and triggerAnswer
	// records that none may stand there unnamed.
	triggerHandOver trigger = "handOver"
	triggerAnswer   trigger = "answer"
)

// stands is the trigger of the list coming to stand as to: pending when a list is to be sent, and
// otherwise what the platform said of it.
func stands(to adaudiencestate.State) trigger { return trigger("stands " + to) }

func moveWanted(ctx context.Context, s *scoped.Scoped, row *ent.AdAudience, on trigger) error {
	storage := lifecycle.Storage[adaudiencestate.Wanted]{
		Write: func(ctx context.Context, from, to adaudiencestate.Wanted) (bool, error) {
			n, err := s.AdAudience().Update().Where(adaudience.ID(row.ID), adaudience.WantedStateEQ(from)).
				SetWantedState(to).Save(ctx)
			row.WantedState = to
			return n == 1, err
		},
	}
	m, _ := lifecycle.Loaded(row.WantedState, storage.Write)
	m.Configure(adaudiencestate.WantedOn).Permit(triggerTurnOff, adaudiencestate.WantedRemoved)
	m.Configure(adaudiencestate.WantedRemoved).Permit(triggerTurnOn, adaudiencestate.WantedOn)
	return m.FireCtx(ctx, on)
}

func movePlatform(ctx context.Context, s *scoped.Scoped, row *ent.AdAudience, to adaudiencestate.State) error {
	storage := lifecycle.Storage[adaudiencestate.State]{
		Write: func(ctx context.Context, from, to adaudiencestate.State) (bool, error) {
			n, err := s.AdAudience().Update().Where(adaudience.ID(row.ID), adaudience.PlatformStateEQ(from)).
				SetPlatformState(to).Save(ctx)
			row.PlatformState = to
			return n == 1, err
		},
	}
	m, rewrite := lifecycle.Loaded(row.PlatformState, storage.Write)
	states := []adaudiencestate.State{
		adaudiencestate.StatePending, adaudiencestate.StateProcessing, adaudiencestate.StateReady,
		adaudiencestate.StateTooSmall, adaudiencestate.StateFailed,
	}
	for _, from := range states {
		config := m.Configure(from).Permit(stands(adaudiencestate.StateMissing), adaudiencestate.StateMissing)
		for _, next := range states {
			if next == from {
				config.InternalTransition(stands(next), rewrite)
			} else {
				config.Permit(stands(next), next)
			}
		}
	}
	// A list the platform no longer has stays so until a Member turns the audience on again.
	m.Configure(adaudiencestate.StateMissing).Permit(stands(adaudiencestate.StatePending), adaudiencestate.StatePending)
	return m.FireCtx(ctx, stands(to))
}

func moveCall(ctx context.Context, s *scoped.Scoped, row *ent.AdAudience, on trigger) error {
	storage := lifecycle.Storage[adaudiencestate.Call]{
		Write: func(ctx context.Context, from, to adaudiencestate.Call) (bool, error) {
			n, err := s.AdAudience().Update().Where(adaudience.ID(row.ID), adaudience.CallStateEQ(from)).
				SetCallState(to).Save(ctx)
			row.CallState = to
			return n == 1, err
		},
	}
	m, rewrite := lifecycle.Loaded(row.CallState, storage.Write)
	m.Configure(adaudiencestate.CallAnswered).
		Permit(triggerHandOver, adaudiencestate.CallUnanswered).
		InternalTransition(triggerAnswer, rewrite)
	m.Configure(adaudiencestate.CallUnanswered).
		Permit(triggerAnswer, adaudiencestate.CallAnswered).
		InternalTransition(triggerHandOver, rewrite)
	return m.FireCtx(ctx, on)
}
