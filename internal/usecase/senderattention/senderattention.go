// Package senderattention is the use case that reads and writes the senders (Integrations) the APIs show
// with their setup attention (ADR 0102, ADR 0111): the integrations module cannot ask outboundmessages,
// which sits above it (ADR 0305), so the use case combines their results.
package senderattention

import (
	"context"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
)

// UseCase answers with senders that carry their needs-attention mark. Every call receives the
// Workspace-scoped client built by the entry point.
type UseCase struct {
	senders  *integrations.Module
	outbound *outboundmessages.Module
}

// New builds the use case over the senders and the Outbound send that judges a sender's setup.
func New(senders *integrations.Module, outbound *outboundmessages.Module) *UseCase {
	return &UseCase{senders: senders, outbound: outbound}
}

// List reads the senders of the Workspace.
func (u *UseCase) List(ctx context.Context, s *scoped.Scoped) ([]integrations.View, error) {
	views, err := u.senders.All(ctx, s)
	if err != nil {
		return nil, err
	}
	return views, u.outbound.MarkSetupAttention(ctx, s, views)
}

// Get reads one sender.
func (u *UseCase) Get(ctx context.Context, s *scoped.Scoped, id int64) (integrations.View, error) {
	view, err := u.senders.View(ctx, s, id)
	if err != nil {
		return integrations.View{}, err
	}
	return u.marked(ctx, s, view)
}

// Create saves a sender.
func (u *UseCase) Create(ctx context.Context, s *scoped.Scoped, in integrations.CreateInput) (integrations.View, error) {
	view, err := u.senders.Create(ctx, s, in)
	if err != nil {
		return integrations.View{}, err
	}
	return u.marked(ctx, s, view)
}

// Update changes a sender, its settings or its account.
func (u *UseCase) Update(ctx context.Context, s *scoped.Scoped, id int64, in integrations.UpdateInput) (integrations.View, error) {
	view, err := u.senders.Update(ctx, s, id, in)
	if err != nil {
		return integrations.View{}, err
	}
	return u.marked(ctx, s, view)
}

// RotateKey gives a sender a new hook key, the previous one keeping its overlap.
func (u *UseCase) RotateKey(ctx context.Context, s *scoped.Scoped, id int64) (integrations.KeyRotation, error) {
	rotation, err := u.senders.RotateKey(ctx, s, id)
	if err != nil {
		return integrations.KeyRotation{}, err
	}
	rotation.View, err = u.marked(ctx, s, rotation.View)
	return rotation, err
}

func (u *UseCase) marked(ctx context.Context, s *scoped.Scoped, view integrations.View) (integrations.View, error) {
	views := []integrations.View{view}
	if err := u.outbound.MarkSetupAttention(ctx, s, views); err != nil {
		return integrations.View{}, err
	}
	return views[0], nil
}
