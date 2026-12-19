package eventsources

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/eventsource"
	"github.com/getsphericon/sphericon/ent/eventsourceinput"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/inputtrust"
)

// AddInput gives a connected platform another input with its own initial Key.
func (m *Module) AddInput(ctx context.Context, s *ent.Scoped, platform Platform, name string) (Issued, error) {
	name, err := validation.Name(name)
	if err != nil {
		return Issued{}, err
	}
	var out Issued
	err = m.bus.WithinWorkspaceLockTx(ctx, s, func(l *ent.WorkspaceLocked, _ events.Publisher) error {
		ts := l.Scope()
		return constraints.Write(ctx, ts, func() error {
			source, err := ts.EventSource().Query().Where(eventsource.Platform(platform)).Only(ctx)
			if err != nil {
				return db.NotFoundAs(err, ErrNotFound)
			}
			input, err := createInput(ctx, ts, source, name, false)
			if err != nil {
				return err
			}
			out, err = issueIn(ctx, ts, input, m.now())
			return err
		})
	})
	return out, err
}

func createInput(ctx context.Context, s *ent.Scoped, source *ent.EventSource, name string, isDefault bool) (*ent.EventSourceInput, error) {
	input, err := s.EventSourceInput().Create().SetEventSourceID(source.ID).
		SetName(name).SetIsDefault(isDefault).SetEnabled(true).SetTrustState(inputtrust.Claim).Save(ctx)
	if err != nil {
		return nil, err
	}
	input.Edges.EventSource = source
	return input, nil
}

// InputRef identifies an input on the platform in the request path.
type InputRef struct {
	Platform Platform
	InputID  int64
}

// RenameInput changes the display name while preserving the input's identity.
func (m *Module) RenameInput(ctx context.Context, s *ent.Scoped, ref InputRef, name string) (InputView, error) {
	name, err := validation.Name(name)
	if err != nil {
		return InputView{}, err
	}
	var out InputView
	err = m.bus.WithinWorkspaceLockTx(ctx, s, func(l *ent.WorkspaceLocked, _ events.Publisher) error {
		ts := l.Scope()
		input, err := findInput(ctx, ts, ref.Platform, ref.InputID, m.now())
		if err != nil {
			return err
		}
		if err := ts.EventSourceInput().UpdateOneID(input.ID).Where(eventsourceinput.ArchivedAtIsNil()).SetName(name).Exec(ctx); err != nil {
			return db.NotFoundAs(err, errArchived)
		}
		input.Name = name
		out = inputView(input)
		return nil
	})
	return out, err
}
