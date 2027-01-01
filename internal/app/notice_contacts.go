package app

import (
	"context"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
)

// noticeContacts tells Notice delivery whether a Contact is still there, so that nothing about an
// erased one is sent (ADR 0021). Notice delivery is identity's, below the Contacts, and may not
// import them, so the wiring fills its port (ADR 0195).
type noticeContacts struct{ module *contacts.Module }

func (c noticeContacts) Exists(ctx context.Context, s *scoped.Scoped, id int64) (bool, error) {
	return c.module.Exists(ctx, s, id)
}
