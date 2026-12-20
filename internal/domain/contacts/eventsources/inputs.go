package eventsources

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/eventsource"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/inputtrust"
)

// NewInput describes a named feed and its initial trust declaration.
type NewInput struct {
	Platform   Platform
	Name       string
	ServerOnly bool
}

// AddInput makes a named input and its first Key, alongside the platform source if needed.
func (m *Module) AddInput(ctx context.Context, s *ent.Scoped, change NewInput) (Issued, error) {
	name, err := validation.Name(change.Name)
	if err != nil {
		return Issued{}, err
	}
	if err := m.checkPlatform(ctx, change.Platform); err != nil {
		return Issued{}, err
	}
	var out Issued
	err = m.bus.WithinWorkspaceLockTx(ctx, s, func(l *ent.WorkspaceLocked, _ events.Publisher) error {
		ts := l.Scope()
		return constraints.Write(ctx, ts, func() error {
			_, err := db.Inserted(ts.EventSource().Create().SetPlatform(change.Platform).
				OnConflictColumns(eventsource.FieldWorkspaceID, eventsource.FieldPlatform).DoNothing().Exec(ctx))
			if err != nil {
				return err
			}
			source, err := ts.EventSource().Query().Where(eventsource.Platform(change.Platform)).Only(ctx)
			if err != nil {
				return err
			}
			input, err := ts.EventSourceInput().Create().SetEventSourceID(source.ID).
				SetName(name).SetIsDefault(false).SetEnabled(true).SetTrustState(inputTrust(change.ServerOnly)).Save(ctx)
			if err != nil {
				return err
			}
			input.Edges.EventSource = source
			out, err = issueIn(ctx, ts, input, m.now())
			return err
		})
	})
	return out, err
}

func inputTrust(serverOnly bool) inputtrust.State {
	if serverOnly {
		return inputtrust.ServerOnly
	}
	return inputtrust.Claim
}
