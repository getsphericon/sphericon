// Package commandline is the driver package of the Enterprise Edition's commands
// (ee/commandline/commands): it reads their arguments and prints their results.
//
// Governed by ee/LICENSE.
package commandline

import (
	"errors"
	"fmt"
	"io"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/getsphericon/sphericon/ee/domain/identity/servicecredentials"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/commandline"
)

// What the `sphericon service-credential` commands print (ADR 0026): each Report function takes
// what the module returned, prints the outcome to w, or says in its error why nothing changed.

// KnownScopes is the scope vocabulary of the service contract, as the commands print it.
func KnownScopes() string {
	return joinScopes(servicecredentials.Scopes, ", ")
}

// ParseScopes reads the `<scope>[,<scope>...]` argument of `service-credential create`; the
// module refuses a scope it does not know.
func ParseScopes(list string) []servicecredentials.Scope {
	var scopes []servicecredentials.Scope
	for part := range strings.SplitSeq(list, ",") {
		if part = strings.TrimSpace(part); part != "" {
			scopes = append(scopes, servicecredentials.Scope(part))
		}
	}
	return scopes
}

// errNoLicense explains servicecredentials.ErrNotLicensed to the operator.
var errNoLicense = commandline.Refuse("this instance has no staff license (feature `staff`)")

// ReportCredentialIssued reports `service-credential create`: the credential and its value,
// shown once.
func ReportCredentialIssued(w io.Writer, c *servicecredentials.Issued, err error) error {
	if err != nil {
		return explainCredential(err, 0)
	}
	writeIssued(w, c)
	return nil
}

// ReportCredentialRotated reports `service-credential rotate` of the credential id: the new
// credential, and that id stays active until it is revoked.
func ReportCredentialRotated(w io.Writer, id int64, c *servicecredentials.Issued, err error) error {
	if err != nil {
		return explainCredential(err, id)
	}
	writeIssued(w, c)
	_, _ = fmt.Fprintf(w, "credential %d stays active until you revoke it: `sphericon service-credential revoke %d`\n", id, id)
	return nil
}

// ReportCredentialRevoked reports `service-credential revoke` of the credential id.
func ReportCredentialRevoked(w io.Writer, id int64, err error) error {
	if err != nil {
		return explainCredential(err, id)
	}
	_, _ = fmt.Fprintf(w, "service credential %d revoked: it is refused from now on\n", id)
	return nil
}

// ReportCredentials reports `service-credential list`: one row per credential with its state
// at now (servicecredentials.StateAt), scopes, expiry and when it was last used.
func ReportCredentials(w io.Writer, list []*ent.ServiceCredential, now time.Time, err error) error {
	if err != nil {
		return explainCredential(err, 0)
	}
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	_, _ = fmt.Fprintln(tw, "ID\tNAME\tSTATE\tSCOPES\tEXPIRES\tLAST USED")
	for _, c := range list {
		_, _ = fmt.Fprintf(tw, "%d\t%s\t%s\t%s\t%s\t%s\n",
			c.ID, c.Name, servicecredentials.StateAt(c, now), strings.Join(c.Scopes, ","), formatTime(c.ExpiresAt), formatTime(c.LastUsedAt))
	}
	_ = tw.Flush()
	return nil
}

func writeIssued(w io.Writer, c *servicecredentials.Issued) {
	_, _ = fmt.Fprintf(w, "service credential %d created for %q\nscopes: %s\nexpires: %s\nvalue (shown once, only a hash is stored): %s\n",
		c.ID, c.Name, joinScopes(c.Scopes, ","), formatTime(c.ExpiresAt), c.Value)
}

func formatTime(t *time.Time) string {
	if t == nil {
		return "never"
	}
	return t.UTC().Format(time.RFC3339)
}

func joinScopes(scopes []servicecredentials.Scope, separator string) string {
	parts := make([]string, len(scopes))
	for i, s := range scopes {
		parts[i] = string(s)
	}
	return strings.Join(parts, separator)
}

// explainCredential says why a command on the credential id changed nothing.
func explainCredential(err error, id int64) error {
	switch {
	case errors.Is(err, servicecredentials.ErrNotLicensed):
		return errNoLicense
	case errors.Is(err, servicecredentials.ErrInvalidScope):
		return commandline.Refuse("a service credential needs one or more known scopes (%s)", KnownScopes())
	case errors.Is(err, servicecredentials.ErrInvalidCredential):
		return commandline.Refuse("a service credential needs an expiry in the future")
	case errors.Is(err, servicecredentials.ErrCredentialNotFound):
		return commandline.Refuse("no service credential %d; nothing changed", id)
	case errors.Is(err, servicecredentials.ErrCredentialInactive):
		return commandline.Refuse("service credential %d is revoked or expired; nothing changed", id)
	}
	return err
}
