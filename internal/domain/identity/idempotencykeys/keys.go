package idempotencykeys

import (
	"context"
	"time"

	"github.com/getsphericon/sphericon/ent/idempotencykey"
	"github.com/getsphericon/sphericon/ent/organizationidempotencykey"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
)

// workspaceKeys are the keys of the API token tokenID, in its Workspace.
type workspaceKeys struct {
	s       *scoped.Scoped
	tokenID int64
}

func (k workspaceKeys) forget(ctx context.Context, key string, before time.Time) error {
	_, err := k.s.IdempotencyKey().Delete().Where(
		idempotencykey.APITokenID(k.tokenID), idempotencykey.Key(key), idempotencykey.CreatedAtLTE(before),
	).Exec(ctx)
	return err
}

func (k workspaceKeys) claim(ctx context.Context, req Request, now time.Time) (int64, error) {
	return k.s.IdempotencyKey().Create().
		SetAPITokenID(k.tokenID).
		SetKey(req.Key).
		SetRequestHash(req.Hash).
		SetCreatedAt(now).
		SetLeasedAt(now).
		OnConflictColumns(idempotencykey.FieldWorkspaceID, idempotencykey.FieldAPITokenID, idempotencykey.FieldKey).
		DoNothing().
		ID(ctx)
}

func (k workspaceKeys) find(ctx context.Context, key string) (held, error) {
	row, err := k.s.IdempotencyKey().Query().
		Where(idempotencykey.APITokenID(k.tokenID), idempotencykey.Key(key)).
		Only(ctx)
	if err != nil {
		return held{}, err
	}
	found := held{id: row.ID, generation: row.Generation, hash: row.RequestHash}
	if row.CompletedAt != nil {
		found.answer = &Answer{Status: *row.ResponseStatus, Headers: row.ResponseHeaders, Body: row.ResponseBody}
	}
	return found, nil
}

func (k workspaceKeys) takeOver(ctx context.Context, a attempt, lapsed, now time.Time) (int, error) {
	return k.s.IdempotencyKey().Update().
		Where(idempotencykey.ID(a.id), idempotencykey.Generation(a.generation),
			idempotencykey.CompletedAtIsNil(), idempotencykey.LeasedAtLTE(lapsed)).
		AddGeneration(1).
		SetLeasedAt(now).
		Save(ctx)
}

func (k workspaceKeys) complete(ctx context.Context, a attempt, answer Answer, now time.Time) error {
	return lifecycle.Latch(ctx, func(ctx context.Context) (bool, error) {
		n, err := k.s.IdempotencyKey().Update().
			Where(idempotencykey.ID(a.id), idempotencykey.Generation(a.generation), idempotencykey.CompletedAtIsNil()).
			SetCompletedAt(now).
			SetResponseStatus(answer.Status).
			SetResponseHeaders(answer.Headers).
			SetResponseBody(answer.Body).
			Save(ctx)
		return n > 0, err
	})
}

func (k workspaceKeys) abandon(ctx context.Context, a attempt) error {
	_, err := k.s.IdempotencyKey().Delete().
		Where(idempotencykey.ID(a.id), idempotencykey.Generation(a.generation), idempotencykey.CompletedAtIsNil()).
		Exec(ctx)
	return err
}

// organizationKeys are the keys of the Organization token tokenID.
type organizationKeys struct {
	ent     *scoped.Unscoped
	tokenID int64
}

func (k organizationKeys) forget(ctx context.Context, key string, before time.Time) error {
	_, err := k.ent.OrganizationIdempotencyKey.Delete().Where(
		organizationidempotencykey.OrganizationTokenID(k.tokenID), organizationidempotencykey.Key(key),
		organizationidempotencykey.CreatedAtLTE(before),
	).Exec(ctx)
	return err
}

func (k organizationKeys) claim(ctx context.Context, req Request, now time.Time) (int64, error) {
	return k.ent.OrganizationIdempotencyKey.Create().
		SetOrganizationTokenID(k.tokenID).
		SetKey(req.Key).
		SetRequestHash(req.Hash).
		SetCreatedAt(now).
		SetLeasedAt(now).
		OnConflictColumns(organizationidempotencykey.FieldOrganizationTokenID, organizationidempotencykey.FieldKey).
		DoNothing().
		ID(ctx)
}

func (k organizationKeys) find(ctx context.Context, key string) (held, error) {
	row, err := k.ent.OrganizationIdempotencyKey.Query().
		Where(organizationidempotencykey.OrganizationTokenID(k.tokenID), organizationidempotencykey.Key(key)).
		Only(ctx)
	if err != nil {
		return held{}, err
	}
	found := held{id: row.ID, generation: row.Generation, hash: row.RequestHash}
	if row.CompletedAt != nil {
		found.answer = &Answer{Status: *row.ResponseStatus, Headers: row.ResponseHeaders, Body: row.ResponseBody}
	}
	return found, nil
}

func (k organizationKeys) takeOver(ctx context.Context, a attempt, lapsed, now time.Time) (int, error) {
	return k.ent.OrganizationIdempotencyKey.Update().
		Where(organizationidempotencykey.ID(a.id), organizationidempotencykey.Generation(a.generation),
			organizationidempotencykey.CompletedAtIsNil(), organizationidempotencykey.LeasedAtLTE(lapsed)).
		AddGeneration(1).
		SetLeasedAt(now).
		Save(ctx)
}

func (k organizationKeys) complete(ctx context.Context, a attempt, answer Answer, now time.Time) error {
	return lifecycle.Latch(ctx, func(ctx context.Context) (bool, error) {
		n, err := k.ent.OrganizationIdempotencyKey.Update().
			Where(organizationidempotencykey.ID(a.id), organizationidempotencykey.Generation(a.generation), organizationidempotencykey.CompletedAtIsNil()).
			SetCompletedAt(now).
			SetResponseStatus(answer.Status).
			SetResponseHeaders(answer.Headers).
			SetResponseBody(answer.Body).
			Save(ctx)
		return n > 0, err
	})
}

func (k organizationKeys) abandon(ctx context.Context, a attempt) error {
	_, err := k.ent.OrganizationIdempotencyKey.Delete().
		Where(organizationidempotencykey.ID(a.id), organizationidempotencykey.Generation(a.generation), organizationidempotencykey.CompletedAtIsNil()).
		Exec(ctx)
	return err
}
