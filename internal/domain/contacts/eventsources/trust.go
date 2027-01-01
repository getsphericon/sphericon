package eventsources

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/eventsourceinput"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/vocabulary/inputtrust"
)

func changeTrustIn(ctx context.Context, s *scoped.Scoped, input *ent.EventSourceInput, state inputtrust.State) error {
	machine := lifecycle.New(lifecycle.Storage[inputtrust.State]{
		Read: func(context.Context) (inputtrust.State, error) { return input.TrustState, nil },
		Write: func(ctx context.Context, from, to inputtrust.State) (bool, error) {
			err := s.EventSourceInput().UpdateOneID(input.ID).
				Where(eventsourceinput.ArchivedAtIsNil(), eventsourceinput.TrustStateEQ(from)).
				SetTrustState(to).Exec(ctx)
			return err == nil, db.NotFoundAs(err, errArchived)
		},
	})
	machine.Configure(inputtrust.Claim).
		Permit(inputtrust.ServerOnly, inputtrust.ServerOnly)
	machine.Configure(inputtrust.ServerOnly).
		Permit(inputtrust.Claim, inputtrust.Claim)
	return machine.FireCtx(ctx, state)
}
