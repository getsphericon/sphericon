package users

import (
	"fmt"
	"strings"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// The rules that refuse a User deletion (ADR 0050). A deletion answers each as a
// *DeletionRefusedError, whose answer names the Workspaces the User solely owns.
var (
	// ErrDeletionUsePassword: a deletion link asked for a User who has a password, which
	// confirms the deletion instead.
	ErrDeletionUsePassword = validation.Refuse("users: the user confirms the deletion with the password", i18n.ErrorsDeleteUserUsePassword)
	// ErrProofStale: the proof no longer fits the User: the User's password was set or removed
	// between the proof and the transaction that locked the row.
	ErrProofStale = validation.Refuse("users: the deletion proof no longer fits the user", i18n.ErrorsDeleteUserProofStale)
	// ErrSoleOwner: the User is the only Owner of a live Workspace, the rule of any Owner change.
	ErrSoleOwner = validation.Refuse("users: the user is the only owner of live workspaces", i18n.ErrorsDeleteUserOnlyOwner)
	// ErrSoleOrganizationOwner: the User is the last Organization Owner of an Organization (ADR 0411).
	ErrSoleOrganizationOwner = validation.Refuse("users: the user is the only owner of organizations", i18n.ErrorsDeleteUserOnlyOrganizationOwner)
	// ErrSoleOwnerOfBoth is both of the above at once.
	ErrSoleOwnerOfBoth = validation.Refuse("users: the user is the only owner of organizations and live workspaces", i18n.ErrorsDeleteUserOnlyOwnerOfBoth)
)

// DeletionRefusedError is a User deletion refused by Reason, one of the rules above: nothing is
// deleted. For the sole-owner reasons, Workspaces and Organizations say which to hand over or
// delete first. errors.Is matches Reason.
type DeletionRefusedError struct {
	Reason *validation.RefusalError
	// Workspaces are the live Workspaces the User solely owns, in ascending id order.
	Workspaces []*ent.Workspace
	// Organizations are those the User is the last Organization Owner of, in ascending id order.
	Organizations []*ent.Organization
}

func (e *DeletionRefusedError) Error() string {
	names := lo.Map(e.Organizations, func(o *ent.Organization, _ int) string { return o.Name })
	names = append(names, lo.Map(e.Workspaces, func(w *ent.Workspace, _ int) string { return w.Name })...)
	if len(names) == 0 {
		return e.Reason.Error()
	}
	return fmt.Sprintf("%s: %s", e.Reason.Error(), strings.Join(names, ", "))
}

// Unwrap is the rule that refused the deletion.
func (e *DeletionRefusedError) Unwrap() error { return e.Reason }

// refuseDeletion is the deletion refused by reason.
func refuseDeletion(reason *validation.RefusalError) error {
	return &DeletionRefusedError{Reason: reason}
}

// RefuseSoleOwner is the deletion refused because the User solely owns the live Workspaces or the
// Organizations listed, at least one of either, for the use case that reads them under its locks.
func RefuseSoleOwner(live []*ent.Workspace, organizations []*ent.Organization) error {
	reason := ErrSoleOwner
	switch {
	case len(organizations) > 0 && len(live) > 0:
		reason = ErrSoleOwnerOfBoth
	case len(organizations) > 0:
		reason = ErrSoleOrganizationOwner
	}
	return &DeletionRefusedError{Reason: reason, Workspaces: live, Organizations: organizations}
}
