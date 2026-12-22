package connections

import "github.com/getsphericon/sphericon/ent"

// Reconcilable tells whether a reconciliation reads the Connection row: an account that is not
// paused and still holds its authorization, and whose subscription, of a stream kept live by one, is
// active. A reconciliation that finds it does not hold reads nothing.
func Reconcilable(row *ent.Connection, active bool) bool {
	return (row.ExternalAccount != nil || row.ProviderAccountID != "") && active &&
		!row.Paused && row.AuthorizationEncrypted != ""
}
