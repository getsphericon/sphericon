package commandline

import (
	"errors"
	"fmt"
	"io"

	"github.com/getsphericon/sphericon/internal/domain/identity/signup"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
)

// ReportOwnerCreated reports `sphericon user create-owner` (ADR 0042): the Owner, its first
// Workspace, its Organization and the one-time password, or that the email is taken and nothing changed.
func ReportOwnerCreated(w io.Writer, email string, owner signup.CreatedOwner, err error) error {
	switch {
	case errors.Is(err, users.ErrEmailTaken):
		return Refuse("a user with email %q already exists; nothing changed", email)
	case errors.Is(err, signup.ErrOrganizationExists):
		return Refuse("this installation's organization exists already, so --organization cannot name it; nothing changed")
	case err != nil:
		return err
	}
	_, _ = fmt.Fprintf(w, "owner %q created with its first workspace %q in the organization %q\npassword (shown once): %s\nsign in and change it\n",
		email, owner.Workspace, owner.Organization, owner.Password)
	return nil
}
