// Package sendersetup is the use case behind the screens of a Workspace's sending setup (ADR 0102,
// ADR 0111): it reads and writes the senders and the accounts they send through, and answers each
// with the setup attention only the Workspace knows. A use case, since the sender's own module
// (integrations) sits below outboundmessages, which knows whether a sender's Sending domain is
// verified and the Workspace's business details are filled in.
package sendersetup

import (
	"context"
	"slices"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
)

// UseCase is the sending setup of a Workspace. Every call receives the Workspace-scoped client
// (ADR 0017) built by the entry point.
type UseCase struct {
	senders  *integrations.Module
	accounts *connections.Module
	outbound *outboundmessages.Module
}

// New builds the sending setup use case over the senders, the accounts and the Outbound send.
func New(senders *integrations.Module, accounts *connections.Module, outbound *outboundmessages.Module) *UseCase {
	return &UseCase{senders: senders, accounts: accounts, outbound: outbound}
}

// List is the Workspace's senders, with the attention each needs.
func (u *UseCase) List(ctx context.Context, s *ent.Scoped) ([]integrations.View, error) {
	views, err := u.senders.All(ctx, s)
	if err != nil {
		return nil, err
	}
	return views, u.outbound.MarkSetupAttention(ctx, s, views)
}

// Get is one sender, with the attention it needs.
func (u *UseCase) Get(ctx context.Context, s *ent.Scoped, id int64) (integrations.View, error) {
	view, err := u.senders.View(ctx, s, id)
	if err != nil {
		return integrations.View{}, err
	}
	return u.marked(ctx, s, view)
}

// Create saves a sender, and answers with the attention it needs.
func (u *UseCase) Create(ctx context.Context, s *ent.Scoped, in integrations.CreateInput) (integrations.View, error) {
	view, err := u.senders.Create(ctx, s, in)
	if err != nil {
		return integrations.View{}, err
	}
	return u.marked(ctx, s, view)
}

// Update changes a sender (its settings, or its account and credentials), and answers with the
// attention it needs.
func (u *UseCase) Update(ctx context.Context, s *ent.Scoped, id int64, in integrations.UpdateInput) (integrations.View, error) {
	view, err := u.senders.Update(ctx, s, id, in)
	if err != nil {
		return integrations.View{}, err
	}
	return u.marked(ctx, s, view)
}

// RegenerateKey gives a sender a new hook key, and answers with the attention it needs.
func (u *UseCase) RegenerateKey(ctx context.Context, s *ent.Scoped, id int64) (integrations.View, error) {
	view, err := u.senders.RegenerateKey(ctx, s, id)
	if err != nil {
		return integrations.View{}, err
	}
	return u.marked(ctx, s, view)
}

// CreateAccount saves an account. An account of a Provider that sends is saved with its first sender
// in one write; one that sends nothing takes none (sender is nil).
func (u *UseCase) CreateAccount(ctx context.Context, s *ent.Scoped, account connections.CreateInput, sender *integrations.CreateInput) (*ent.Connection, error) {
	if sender != nil {
		return u.senders.CreateAccount(ctx, s, account, *sender)
	}
	if err := u.senders.RequireFirstSender(ctx, account.ProviderID); err != nil {
		return nil, err
	}
	return u.accounts.Create(ctx, s, account)
}

// Account is an account with its last recorded grant and whether any sender through it needs
// attention.
func (u *UseCase) Account(ctx context.Context, s *ent.Scoped, id int64) (connections.Details, error) {
	details, err := u.accounts.GetWithOAuthMetadata(ctx, s, id)
	if err != nil {
		return connections.Details{}, err
	}
	views, err := u.senders.OfConnection(ctx, s, details.Connection.ID)
	if err != nil {
		return connections.Details{}, err
	}
	if err := u.outbound.MarkSetupAttention(ctx, s, views); err != nil {
		return connections.Details{}, err
	}
	details.NeedsAttention = slices.ContainsFunc(views, func(v integrations.View) bool { return v.NeedsAttention })
	return details, nil
}

// marked is the sender's View with the setup attention only the Workspace knows.
func (u *UseCase) marked(ctx context.Context, s *ent.Scoped, view integrations.View) (integrations.View, error) {
	views := []integrations.View{view}
	if err := u.outbound.MarkSetupAttention(ctx, s, views); err != nil {
		return integrations.View{}, err
	}
	return views[0], nil
}
