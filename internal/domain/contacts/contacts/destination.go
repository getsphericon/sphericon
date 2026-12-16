package contacts

import (
	"context"
	"fmt"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

// HoldsEmail reports whether a Contact in the Workspace currently holds the address.
func (m *Module) HoldsEmail(ctx context.Context, s *ent.Scoped, address emailaddress.Address) (bool, error) {
	found, err := s.Contact().Query().Where(contact.EmailEQ(address)).Exist(ctx)
	if err != nil {
		return false, fmt.Errorf("look up the contact's email: %w", err)
	}
	return found, nil
}

// HoldsPhone reports whether a Contact in the Workspace currently holds the number.
func (m *Module) HoldsPhone(ctx context.Context, s *ent.Scoped, number string) (bool, error) {
	found, err := s.Contact().Query().Where(contact.PhoneEQ(number)).Exist(ctx)
	if err != nil {
		return false, fmt.Errorf("look up the contact's phone: %w", err)
	}
	return found, nil
}
