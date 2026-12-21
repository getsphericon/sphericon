// Package senderattention is the use case that reads and writes the senders (Integrations) and
// accounts (Connections) the APIs show with setup attention and usage against the Provider limit
// (ADR 0102, ADR 0111): the integrations module cannot ask outboundmessages, which sits above it
// (ADR 0305), so the use case combines their results.
package senderattention

import (
	"context"
	"slices"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/providerlimit"
)

// UseCase answers with senders that carry their needs-attention mark. Every call receives the
// Workspace-scoped client built by the entry point.
type UseCase struct {
	senders     *integrations.Module
	connections *connections.Module
	outbound    *outboundmessages.Module
	limits      *providerlimit.Module
}

// New builds the use case over the senders, the accounts and the Outbound send that judges a
// sender's setup.
func New(senders *integrations.Module, accounts *connections.Module, outbound *outboundmessages.Module, limits *providerlimit.Module) *UseCase {
	return &UseCase{senders: senders, connections: accounts, outbound: outbound, limits: limits}
}

// List reads the senders of the Workspace.
func (u *UseCase) List(ctx context.Context, s *ent.Scoped) ([]integrations.View, error) {
	views, err := u.senders.All(ctx, s)
	if err != nil {
		return nil, err
	}
	return views, u.outbound.MarkSetupAttention(ctx, s, views)
}

// Get reads one sender.
func (u *UseCase) Get(ctx context.Context, s *ent.Scoped, id int64) (integrations.View, error) {
	view, err := u.senders.View(ctx, s, id)
	if err != nil {
		return integrations.View{}, err
	}
	return u.marked(ctx, s, view)
}

// Create saves a sender.
func (u *UseCase) Create(ctx context.Context, s *ent.Scoped, in integrations.CreateInput) (integrations.View, error) {
	view, err := u.senders.Create(ctx, s, in)
	if err != nil {
		return integrations.View{}, err
	}
	return u.marked(ctx, s, view)
}

// Update changes a sender, its settings or its account.
func (u *UseCase) Update(ctx context.Context, s *ent.Scoped, id int64, in integrations.UpdateInput) (integrations.View, error) {
	view, err := u.senders.Update(ctx, s, id, in)
	if err != nil {
		return integrations.View{}, err
	}
	return u.marked(ctx, s, view)
}

// RotateKey gives a sender a new hook key, the previous one keeping its overlap.
func (u *UseCase) RotateKey(ctx context.Context, s *ent.Scoped, id int64) (integrations.View, integrations.KeyRotation, error) {
	view, rotation, err := u.senders.RotateKey(ctx, s, id)
	if err != nil {
		return integrations.View{}, integrations.KeyRotation{}, err
	}
	view, err = u.marked(ctx, s, view)
	return view, rotation, err
}

// Account reads an account with its grant metadata; it needs attention when any of its senders does.
func (u *UseCase) Account(ctx context.Context, s *ent.Scoped, id int64) (WithUsage[connections.Details], error) {
	details, err := u.connections.GetWithOAuthMetadata(ctx, s, id)
	if err != nil {
		return WithUsage[connections.Details]{}, err
	}
	views, err := u.senders.OfConnection(ctx, s, details.Connection.ID)
	if err != nil {
		return WithUsage[connections.Details]{}, err
	}
	if err := u.outbound.MarkSetupAttention(ctx, s, views); err != nil {
		return WithUsage[connections.Details]{}, err
	}
	details.NeedsAttention = slices.ContainsFunc(views, func(v integrations.View) bool { return v.NeedsAttention })
	return withUsage(ctx, s, u.limits, details, nil)
}

func (u *UseCase) marked(ctx context.Context, s *ent.Scoped, view integrations.View) (integrations.View, error) {
	views := []integrations.View{view}
	if err := u.outbound.MarkSetupAttention(ctx, s, views); err != nil {
		return integrations.View{}, err
	}
	return views[0], nil
}
