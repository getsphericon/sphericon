package integrations

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/infra/events"
)

// UpdateConnection edits a Connection. A new authorization, which the Provider accepted before the
// save, clears what the provider said of the old one (the connections module does, in the same
// transaction, ADR 0327): every Integration through the Connection is tried at the next send, and
// a read of the account's quota is queued to say what the new credentials allow.
func (m *Module) UpdateConnection(ctx context.Context, s *ent.Scoped, id int64, in connections.UpdateInput) (connections.Account, error) {
	prepared, err := m.connections.PrepareUpdate(ctx, s, id, in)
	if err != nil {
		return connections.Account{}, err
	}
	rewrites, err := m.translateSenders(ctx, s, id, prepared.OutdatedSenders())
	if err != nil {
		return connections.Account{}, err
	}
	err = m.bus.WithinScopedEnqueueTx(ctx, s, func(ts *ent.Scoped, _ events.Publisher, _ events.Enqueuer) error {
		row, err := m.connections.ApplyUpdate(ctx, ts, prepared)
		if err != nil || !prepared.ReplacesAuthorization() {
			return err
		}
		if err := saveRewrites(ctx, ts, rewrites); err != nil {
			return err
		}
		return m.discoverAccountQuota(ctx, ts, row)
	})
	if err != nil {
		return connections.Account{}, err
	}
	return m.connections.Account(ctx, s, id)
}
