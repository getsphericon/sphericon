package app

import (
	"context"

	"github.com/samber/do/v2"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/usecase/contacterasure"
)

func resolveActivityContact(ctx context.Context, tx *ent.Client, s *ent.Scoped, userID int64) (int64, error) {
	live, err := users.NewActivityIdentity().HoldIn(ctx, tx, userID)
	if err != nil || !live {
		return 0, err
	}
	return contacts.NewInternalContacts().ResolveIn(ctx, s, userID)
}

// internalContactErasure erases the Internal Contacts of a User (ADR 0231) through Contact
// Erasure, which the users module reaches through its seam. The Erasure use case is looked up when
// it is first needed: it is built over modules that need the users module.
type internalContactErasure struct{ injector do.Injector }

func (e internalContactErasure) EraseIn(ctx context.Context, tx *ent.Client, userID int64) error {
	erasure, err := do.Invoke[*contacterasure.UseCase](e.injector)
	if err != nil {
		return err
	}
	held, err := contacts.NewInternalContacts().OfUserIn(ctx, tx, userID)
	if err != nil {
		return err
	}
	for _, c := range held {
		// The Instance erases it, as no actor: the Audit log keeps no entry of it.
		if err := erasure.EraseInternal(ctx, events.Unaudited(tx.Scoped(c.WorkspaceID)), userID); err != nil {
			return err
		}
	}
	return nil
}
