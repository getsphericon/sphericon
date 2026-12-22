package senderattention

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/providerlimit"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

// WithUsage pairs the returned accounts with the sends through each Connection
// over the last 24 hours, shown beside its Provider limit (ADR 0327).
type WithUsage[T any] struct {
	Value T
	Usage map[int64]int
}

func withUsage[T any](ctx context.Context, s *ent.Scoped, limits *providerlimit.Module, value T, err error) (WithUsage[T], error) {
	if err != nil {
		return WithUsage[T]{}, err
	}
	usage, err := limits.Usage(ctx, s)
	if err != nil {
		return WithUsage[T]{}, err
	}
	return WithUsage[T]{Value: value, Usage: usage}, nil
}

// Accounts lists every account for the Workspace settings.
func (u *UseCase) Accounts(ctx context.Context, s *ent.Scoped) (WithUsage[[]*ent.Connection], error) {
	rows, err := u.connections.All(ctx, s)
	return withUsage(ctx, s, u.limits, rows, err)
}

// AccountList reads a page of accounts for the external API, in the order of Accounts.
func (u *UseCase) AccountList(ctx context.Context, s *ent.Scoped, p pagination.Params) (WithUsage[pagination.Page[*ent.Connection]], error) {
	page, err := u.connections.List(ctx, s, p)
	return withUsage(ctx, s, u.limits, page, err)
}

// Connection reads a single account without its authorization details.
func (u *UseCase) Connection(ctx context.Context, s *ent.Scoped, id int64) (WithUsage[*ent.Connection], error) {
	row, err := u.connections.Get(ctx, s, id)
	return withUsage(ctx, s, u.limits, row, err)
}

// CreateAccount provisions an account and its optional first sender.
func (u *UseCase) CreateAccount(ctx context.Context, s *ent.Scoped, input connections.CreateInput, first *integrations.CreateInput) (WithUsage[*ent.Connection], error) {
	row, err := u.senders.CreateAccount(ctx, s, input, first)
	return withUsage(ctx, s, u.limits, row, err)
}

// UpdateConnection returns the standing and usage after an account edit.
func (u *UseCase) UpdateConnection(ctx context.Context, s *ent.Scoped, id int64, input connections.UpdateInput) (WithUsage[*ent.Connection], error) {
	row, err := u.senders.UpdateConnection(ctx, s, id, input)
	return withUsage(ctx, s, u.limits, row, err)
}

// SetPaused pauses or resumes an account and reads its usage.
func (u *UseCase) SetPaused(ctx context.Context, s *ent.Scoped, id int64, paused bool) (WithUsage[*ent.Connection], error) {
	row, err := u.connections.SetPaused(ctx, s, id, paused)
	return withUsage(ctx, s, u.limits, row, err)
}

// CompleteOAuth reads the account's usage after authorization.
func (u *UseCase) CompleteOAuth(ctx context.Context, s *ent.Scoped, callbackQuery string) (WithUsage[*ent.Connection], error) {
	row, err := u.connections.CompleteOAuth(ctx, s, callbackQuery)
	return withUsage(ctx, s, u.limits, row, err)
}
