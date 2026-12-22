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
func (m *Module) UpdateConnection(ctx context.Context, s *ent.Scoped, id int64, in connections.UpdateInput) (*ent.Connection, error) {
	prepared, err := m.connections.PrepareUpdate(ctx, s, id, in)
	if err != nil {
		return nil, err
	}
	var row *ent.Connection
	err = m.bus.WithinScopedEnqueueTx(ctx, s, func(ts *ent.Scoped, _ events.Publisher, q events.Enqueuer) error {
		var err error
		if row, err = m.connections.ApplyUpdate(ctx, ts, prepared); err != nil || !prepared.ReplacesAuthorization() {
			return err
		}
		if err := m.connections.RewriteSenders(ctx, ts, prepared, SenderSettingsWriter()); err != nil {
			return err
		}
		return m.discoverAccountQuota(ctx, q, row)
	})
	if err != nil {
		return nil, err
	}
	if err := m.connections.WithStanding(ctx, s, row); err != nil {
		return nil, err
	}
	return row, nil
}
