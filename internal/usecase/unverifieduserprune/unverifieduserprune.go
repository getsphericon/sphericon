// Package unverifieduserprune is the use case of the prune of Unverified Users (GLOSSARY, ADR
// 0030, ADR 0231): the daily deletion of the Users whose Sign-up link was never used. It spans the
// Users (internal/domain/identity/users) and the Erasure of the Internal Contacts the Instance
// keeps for them (internal/usecase/contacterasure), which must go before the User, so no single
// module owns it.
//
// An Unverified User belongs to no Workspace, so there is no *ent.Scoped to take: this use case
// holds the raw *ent.Client of its transaction (the Users are reached by id), one of the closed list
// of docs/architecture/workspace-scoping.md (Workspace scoping).
package unverifieduserprune

import (
	"context"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/drain"
	"github.com/getsphericon/sphericon/internal/usecase/contacterasure"
)

// UseCase prunes the Unverified Users.
type UseCase struct {
	bus     *events.Bus
	users   *users.Module
	erasure *contacterasure.UseCase
}

// New builds the use case over the bus whose transaction it opens, the Users and the Erasure that
// removes a User's Internal Contacts first.
func New(bus *events.Bus, usersModule *users.Module, erasure *contacterasure.UseCase) *UseCase {
	return &UseCase{bus: bus, users: usersModule, erasure: erasure}
}

// Prune deletes the Users that have no Verified email and no Membership and were created more than
// retention ago, at most batch Users per transaction, and returns how many went. A zero retention
// deletes nothing. Each batch is one transaction: the Users are locked and read again under
// the lock (users.Module.StaleUnverifiedIn), their Internal Contacts are erased in every Workspace
// that holds one (contacterasure.UseCase.EraseInternalIn), and then they are deleted.
func (uc *UseCase) Prune(ctx context.Context, retention time.Duration, batch int) (int64, error) {
	total, err := drain.Batches(batch, func() (int, error) {
		var n int
		err := uc.bus.WithinTx(ctx, func(tx *ent.Client, _ events.Publisher) error {
			ids, err := uc.users.StaleUnverifiedIn(ctx, tx, retention, batch)
			if err != nil || len(ids) == 0 {
				return err
			}
			if err := uc.erasure.EraseInternalIn(ctx, tx, ids...); err != nil {
				return err
			}
			n, err = uc.users.DeleteUnverifiedIn(ctx, tx, ids)
			return err
		})
		return n, err
	})
	return int64(total), err
}
