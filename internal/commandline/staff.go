package commandline

import (
	"errors"
	"fmt"
	"io"

	"github.com/getsphericon/sphericon/internal/domain/identity/staffmembers"
)

// What the `sphericon staff` commands print (ADR 0226): each Report function takes
// what the module returned, prints the outcome to w, or says in its error why nothing changed.

// ReportStaffCreated reports `staff create`: the one-time password, shown once.
func ReportStaffCreated(w io.Writer, email, password string, err error) error {
	switch {
	case errors.Is(err, staffmembers.ErrAlreadyBootstrapped):
		return refuse("staff access is already bootstrapped")
	case errors.Is(err, staffmembers.ErrSignInOff):
		return refuse("staff sign-in is off: set SPHERICON_STAFF_JWT_SECRET (e.g. `openssl rand -hex 32`, distinct from SPHERICON_JWT_SECRET) and restart; nothing changed")
	case err != nil:
		return err
	}
	_, _ = fmt.Fprintf(w, "staff %q created\npassword (shown once): %s\nthe staff enrols a TOTP at first login\n", email, password)
	return nil
}

// ReportStaffPasswordReset reports `staff reset-password`: the replacement password, shown once.
func ReportStaffPasswordReset(w io.Writer, email, password string, err error) error {
	if err := reportStaffRecoveryError(email, err); err != nil {
		return err
	}
	_, _ = fmt.Fprintf(w, "password of staff %q reset: every session has ended\npassword (shown once): %s\n", email, password)
	return nil
}

// ReportTOTPReset reports `staff reset-totp`.
func ReportTOTPReset(w io.Writer, email string, err error) error {
	if err := reportStaffRecoveryError(email, err); err != nil {
		return err
	}
	_, _ = fmt.Fprintf(w, "totp of staff %q reset: every session has ended and the staff must re-enrol at next login\n", email)
	return nil
}

func reportStaffRecoveryError(email string, err error) error {
	if errors.Is(err, staffmembers.ErrNotFound) {
		return refuse("no staff with email %q; nothing changed", email)
	}
	return err
}
