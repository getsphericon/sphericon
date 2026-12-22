package connections

import "github.com/getsphericon/sphericon/ent"

// SyncsOrders tells whether the store Connection row takes its orders: a store whose order
// subscription is active, that is not paused and still holds its authorization. A reconciliation
// that finds it does not hold reads nothing.
func SyncsOrders(row *ent.Connection, active bool) bool {
	return (row.ExternalAccount != nil || row.ProviderAccountID != "") && active &&
		!row.Paused && row.AuthorizationEncrypted != ""
}
