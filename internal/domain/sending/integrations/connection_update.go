package integrations

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/integration"
	"github.com/getsphericon/sphericon/ent/integrationproviderstate"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/infra/events"
)

// UpdateConnection edits a Connection. A new authorization, which the Provider accepted before the
// save, lifts the refusal of the old one from every Integration that sends through the Connection,
// in the same transaction.
func (m *Module) UpdateConnection(ctx context.Context, s *ent.Scoped, id int64, in connections.UpdateInput) (*ent.Connection, error) {
	prepared, err := m.accounts.PrepareUpdate(ctx, s, id, in)
	if err != nil {
		return nil, err
	}
	var row *ent.Connection
	err = m.bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped, _ events.Publisher) error {
		var err error
		if row, err = m.accounts.ApplyUpdate(ctx, ts, prepared); err != nil || !prepared.ReplacesAuthorization() {
			return err
		}
		return renewSenders(ctx, ts, row.ID)
	})
	if err != nil {
		return nil, err
	}
	return row, nil
}

// renewSenders lifts the provider's refusal from the Integrations of the Connection id, on the
// transaction s that replaced its authorization. The account is the same one, so its quota and its
// enforcement stay as they were read.
func renewSenders(ctx context.Context, s *ent.Scoped, id int64) error {
	// The write moves updated_at of every state, a state without a refusal too, so a late refusal of
	// the old authorization misses (judged). The read after it sees rows no other save can change.
	if _, err := s.IntegrationProviderState().Update().
		Where(integrationproviderstate.HasIntegrationWith(integration.ConnectionIDEQ(id))).
		Save(ctx); err != nil {
		return err
	}
	senders, err := withState(s).Where(integration.ConnectionIDEQ(id)).All(ctx)
	if err != nil {
		return err
	}
	for _, sender := range senders {
		if err := renewCredentials(ctx, s, sender); err != nil {
			return err
		}
	}
	return nil
}
