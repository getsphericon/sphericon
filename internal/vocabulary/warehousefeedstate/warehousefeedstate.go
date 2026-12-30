// Package warehousefeedstate names what a Warehouse feed keeps of itself (ADR 0417). It is a leaf, so the ent
// schema types its columns with it.
package warehousefeedstate

import (
	"time"

	"github.com/getsphericon/sphericon/internal/vocabulary/closedset"
)

// State is what a Member last asked of a feed.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md).
type State string

const (
	// FeedRunning is a feed whose tables are loaded at its interval.
	FeedRunning State = "running"
	// FeedPaused is a feed that loads nothing until it is resumed, and then goes on from where it was.
	FeedPaused State = "paused"
	// FeedOff is a feed that is turned off. The customer keeps its tables, so what was removed from them is
	// kept too, for the case that it is turned on again.
	FeedOff State = "off"
)

var states = closedset.Order[State]{FeedRunning: 0, FeedPaused: 1, FeedOff: 2}

// Values is every State, as an ent enum column takes them.
func (State) Values() []string { return states.Values() }

// Interval is how often a feed loads its tables.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md).
type Interval string

const (
	Every30Minutes Interval = "30m"
	EveryHour      Interval = "1h"
	Every3Hours    Interval = "3h"
	Every6Hours    Interval = "6h"
	Every12Hours   Interval = "12h"
	Every24Hours   Interval = "24h"
)

var intervals = closedset.Order[Interval]{
	Every30Minutes: 0, EveryHour: 1, Every3Hours: 2, Every6Hours: 3, Every12Hours: 4, Every24Hours: 5,
}

// Values is every Interval, as an ent enum column takes them.
func (Interval) Values() []string { return intervals.Values() }

// Duration is the time between the end of one load and the start of the next.
func (i Interval) Duration() time.Duration {
	switch i {
	case Every30Minutes:
		return 30 * time.Minute
	case EveryHour:
		return time.Hour
	case Every3Hours:
		return 3 * time.Hour
	case Every6Hours:
		return 6 * time.Hour
	case Every12Hours:
		return 12 * time.Hour
	case Every24Hours:
	}
	return 24 * time.Hour
}

// Table is a table of a feed, by the name it has in every database.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md): a new table is added by adding its
// constant and its definition in internal/domain/insights/warehousefeeds, then following the lint errors.
type Table string

const (
	// Events is the Events of the Workspace.
	Events Table = "events"
	// Contacts is the people as they are now.
	Contacts Table = "contacts"
	// Tags is the names of the Tags, by the ids the rows of Contacts carry.
	Tags Table = "tags"
	// Orders is the Orders of the Workspace, without an amount.
	Orders Table = "orders"
	// OrderMovements is the changes of the Orders' revenue, which revenue is the sum of (ADR 0064).
	OrderMovements Table = "order_movements"
	// Broadcasts is the names of the Broadcasts, by the ids the other tables carry.
	Broadcasts Table = "broadcasts"
	// Automations is the names of the Automations, by the ids the other tables carry.
	Automations Table = "automations"
)

var tables = closedset.Order[Table]{Events: 0, Contacts: 1, Tags: 2, Orders: 3, OrderMovements: 4, Broadcasts: 5, Automations: 6}

// Values is every Table, as an ent enum column takes them.
func (Table) Values() []string { return tables.Values() }

// LoadState is how far a table has come.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md).
type LoadState string

const (
	// LoadFirst is a table that does not hold the whole history yet.
	LoadFirst LoadState = "first"
	// LoadFollowing is a table that held everything once, and takes what changed since.
	LoadFollowing LoadState = "following"
)

var loadStates = closedset.Order[LoadState]{LoadFirst: 0, LoadFollowing: 1}

// Values is every LoadState, as an ent enum column takes them.
func (LoadState) Values() []string { return loadStates.Values() }
