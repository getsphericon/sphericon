// Package sendingsetup names the operations of the Sending setup and where a submission of one
// stands. It is a leaf, so an ent schema can type a column with it.
package sendingsetup

import "github.com/getsphericon/sphericon/internal/vocabulary/closedset"

// Operation is which step of the Sending setup a submission performs.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md): a new member is added by adding
// its constant, then following the lint errors, which name order among the tables and switches
// that do not list it.
type Operation string

const (
	Account     Operation = "account"
	Sender      Operation = "sender"
	KnownSender Operation = "knownSender"
)

// operationOrder is every member of Operation, in the order they are listed.
var operationOrder = closedset.Order[Operation]{Account: 0, Sender: 1, KnownSender: 2}

// AllOperation is every member of Operation, in order.
func AllOperation() []Operation { return operationOrder.Members() }

// Values is every member of Operation, as an ent enum column takes them.
func (Operation) Values() []string { return operationOrder.Values() }

// State is where a Sending setup submission stands.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md): a new member is added by adding
// its constant, then following the lint errors, which name order among the tables and switches
// that do not list it.
type State string

const (
	Claimed       State = "claimed"
	AccountSaved  State = "accountSaved"
	RemotePlanned State = "remotePlanned"
	Connected     State = "connected"
	Rejected      State = "rejected"
)

// stateOrder is every member of State, in the order they are listed.
var stateOrder = closedset.Order[State]{Claimed: 0, AccountSaved: 1, RemotePlanned: 2, Connected: 3, Rejected: 4}

// AllState is every member of State, in order.
func AllState() []State { return stateOrder.Members() }

// Values is every member of State, as an ent enum column takes them.
func (State) Values() []string { return stateOrder.Values() }
