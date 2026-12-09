package app

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
)

func resolveActivityContact(ctx context.Context, tx *ent.Client, s *ent.Scoped, userID int64) (int64, error) {
	live, err := users.NewActivityIdentity().HoldIn(ctx, tx, userID)
	if err != nil || !live {
		return 0, err
	}
	return contacts.NewActivityContacts().ResolveIn(ctx, s, userID)
}
