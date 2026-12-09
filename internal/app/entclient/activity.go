package entclient

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/infra/events"
)

func scrubActivityIdentity(ctx context.Context, tx *ent.Client, userIDs []int64) error {
	identity := users.NewActivityIdentity()
	for _, id := range userIDs {
		if err := identity.LockIn(ctx, tx, id); err != nil {
			return err
		}
	}
	// Contact erasure also orders Contact writes before Event writes.
	if err := contacts.NewActivityContacts().DeleteIn(ctx, tx, userIDs); err != nil {
		return err
	}
	return events.EraseActivityIdentityIn(ctx, tx, userIDs)
}
