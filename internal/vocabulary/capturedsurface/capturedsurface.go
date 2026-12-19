// Package capturedsurface names the surfaces a Test inbox keeps a captured message for: the ones of
// messagesurface a send can come from there, which are all but a preference message. It is a leaf, so
// an ent schema can type a column with it.
package capturedsurface

import "github.com/getsphericon/sphericon/internal/vocabulary/closedset"

// Surface is the part of the product that asked for a send a Test inbox kept.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md): a new surface is added by adding
// its constant, then following the lint errors, which name order among the tables and switches that
// do not list it.
type Surface string

const (
	Broadcast     Surface = "broadcast"
	Automation    Surface = "automation"
	Transactional Surface = "transactional"
	Confirmation  Surface = "confirmation"
	Test          Surface = "test"
)

// order is every surface kept, in the order they are listed.
var order = closedset.Order[Surface]{Broadcast: 0, Automation: 1, Transactional: 2, Confirmation: 3, Test: 4}

// All is every surface kept, in order.
func All() []Surface { return order.Members() }

// Values is every surface kept, as an ent enum column takes them.
func (Surface) Values() []string { return order.Values() }
