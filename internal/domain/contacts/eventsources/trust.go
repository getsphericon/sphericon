package eventsources

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/eventsourceinput"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
)

func changeTrustIn(ctx context.Context, s *ent.Scoped, input *ent.EventSourceInput, state eventsourceinput.TrustState) error {
	machine := lifecycle.New(lifecycle.Storage[eventsourceinput.TrustState]{
		Read: func(context.Context) (eventsourceinput.TrustState, error) { return input.TrustState, nil },
		Write: func(ctx context.Context, from, to eventsourceinput.TrustState) (bool, error) {
			err := s.EventSourceInput().UpdateOneID(input.ID).
				Where(eventsourceinput.ArchivedAtIsNil(), eventsourceinput.TrustStateEQ(from)).
				SetTrustState(to).Exec(ctx)
			return err == nil, db.NotFoundAs(err, errArchived)
		},
	})
	machine.Configure(eventsourceinput.TrustStateClaim).
		Permit(eventsourceinput.TrustStateServerOnly, eventsourceinput.TrustStateServerOnly)
	machine.Configure(eventsourceinput.TrustStateServerOnly).
		Permit(eventsourceinput.TrustStateClaim, eventsourceinput.TrustStateClaim)
	return machine.FireCtx(ctx, state)
}
