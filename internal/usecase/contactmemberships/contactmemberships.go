// Package contactmemberships reads what a Contact is a part of: the Segments it is in now and its
// Enrollments in the Automations. A use case, since the Contacts module, which answers for the Contact
// and refuses a missing one, sits below the modules it would have to call.
package contactmemberships

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/contacts/segments"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

// UseCase reads the memberships of a Contact.
type UseCase struct {
	contacts    *contacts.Module
	segments    *segments.Module
	automations *automations.Module
}

// New builds the use case over the owners of the Contact, the Segments and the Enrollments.
func New(c *contacts.Module, s *segments.Module, a *automations.Module) *UseCase {
	return &UseCase{contacts: c, segments: s, automations: a}
}

// Segments returns the kept Segments the Contact is in now, by name. contacts.ErrNotFound when the
// Workspace has no such Contact.
func (u *UseCase) Segments(ctx context.Context, s *scoped.Scoped, contactID int64) ([]*ent.Segment, error) {
	if _, err := u.contacts.Get(ctx, s, contactID); err != nil {
		return nil, err
	}
	return u.segments.OfContact(ctx, s, contactID)
}

// Enrollments returns one page of the Contact's Enrollments in every Automation, newest first, each with
// its Automation. contacts.ErrNotFound when the Workspace has no such Contact.
func (u *UseCase) Enrollments(ctx context.Context, s *scoped.Scoped, contactID int64, p pagination.Params) (pagination.Page[*ent.AutomationRun], error) {
	if _, err := u.contacts.Get(ctx, s, contactID); err != nil {
		return pagination.Page[*ent.AutomationRun]{}, err
	}
	return u.automations.ContactEnrollments(ctx, s, contactID, p)
}
