// Package emailverifiedvia names how a Contact's email address was verified (ADR 0428). It is a leaf,
// so the ent schema types the column with it.
package emailverifiedvia

import "github.com/getsphericon/sphericon/internal/vocabulary/closedset"

// Via is the way an email address became a Verified address.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md).
type Via string

const (
	// Person is the person's own click in an email sent to the address, by the Workspace or by a connected
	// service that recorded it.
	Person Via = "person"
	// Server is the customer's server, whose own site verified the address.
	Server Via = "server"
	// Import is an import that says its addresses are verified.
	Import Via = "import"
	// Connection is somebody vouching for the subscribers of one Connection.
	Connection Via = "connection"
)

var order = closedset.Order[Via]{Person: 0, Server: 1, Import: 2, Connection: 3}

// Values is every Via as a string, for the ent enum column typed with it.
func (Via) Values() []string { return order.Values() }
