// Package userhold shares the User key lock between users and the Membership and
// Invitation writes that users itself calls when a User joins.
package userhold

import (
	"context"

	"entgo.io/ent/dialect/sql"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/user"
	"github.com/getsphericon/sphericon/internal/infra/events"
)

// Holder takes the key lock for a foreign key before a write checks the acting User's role.
type Holder struct{}

// New builds the holder. Its client belongs to the transaction of the call.
func New() *Holder { return &Holder{} }

// In holds the User a write will refer to before it takes any Membership or Owners'
// lock. A deletion locks the User for update before taking those same locks.
func (h *Holder) In(ctx context.Context, bus *events.Bus, tx events.InTx, id int64) (*ent.User, error) {
	u, err := bus.UnscopedIn(tx)
	if err != nil {
		return nil, err
	}
	return h.KeyShare(ctx, u.User, id)
}

// KeyShare reads the User and holds their row against deletion until the transaction ends.
func (*Holder) KeyShare(ctx context.Context, users *ent.UserClient, id int64) (*ent.User, error) {
	return users.Query().Where(user.ID(id)).
		ForShare(func(options *sql.LockOptions) { options.Strength = sql.LockKeyShare }).Only(ctx)
}
