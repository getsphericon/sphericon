// Package warehousefeedstate names what a Warehouse feed keeps of itself (ADR 0417). It is a leaf, so the ent
// schema types its columns with it.
package warehousefeedstate

import (
	"time"

	"github.com/getsphericon/sphericon/internal/vocabulary/closedset"
)

// State is what a Member last asked of a feed.
//
// It is a closed enum (rule 19 of REVIEW.md).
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
// It is a closed enum (rule 19 of REVIEW.md).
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
// It is a closed enum (rule 19 of REVIEW.md). A new table starts in the contract, the
// warehouse.Tables of the integrations module. Here it needs
//   - its constant and its place in the order below, then `mise run generate`;
//   - its name in both API contracts: WarehouseFeedTableName and SiteWarehouseFeedTableName in typespec/;
//   - a method of warehouserows.Converter, which maps its rows, and a definition in warehousefeeds/tables.go;
//   - for a table read by a cursor, a write stamp in its ent schema (schema.FeedRead);
//   - for a table whose rows are deleted, a kind of analyticsremovalkind.
//
// A feed that was turned on before gains it by itself (warehousefeeds/due.go).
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
	// AdSpend is what each advertising campaign spent on each day (ADR 0427).
	AdSpend Table = "ad_spend"
)

var tables = closedset.Order[Table]{Events: 0, Contacts: 1, Tags: 2, Orders: 3, OrderMovements: 4, Broadcasts: 5, Automations: 6, AdSpend: 7}

// Values is every Table, as an ent enum column takes them.
func (Table) Values() []string { return tables.Values() }

// LoadState is how far a table has come.
//
// It is a closed enum (rule 19 of REVIEW.md).
type LoadState string

const (
	// LoadFirst is a table that does not hold the whole history yet.
	LoadFirst LoadState = "first"
	// LoadFollowing is a table that held everything once, and takes what changed since.
	LoadFollowing LoadState = "following"
	// LoadAgain is a table whose whole history goes into a new one beside it, which readers do not see.
	LoadAgain LoadState = "again"
	// LoadClosing is a new table that has every row, and takes the last removals.
	LoadClosing LoadState = "closing"
	// LoadSwapping is a new table that is full, and is to take the place of the present one.
	LoadSwapping LoadState = "swapping"
)

var loadStates = closedset.Order[LoadState]{LoadFirst: 0, LoadFollowing: 1, LoadAgain: 2, LoadClosing: 3, LoadSwapping: 4}

// Values is every LoadState, as an ent enum column takes them.
func (LoadState) Values() []string { return loadStates.Values() }

// StartOverReason is why a table is loaded anew.
//
// It is a closed enum (rule 19 of REVIEW.md).
type StartOverReason string

const (
	// StoodStill is a table that took no removals for longer than they are kept.
	StoodStill StartOverReason = "stood_still"
	// DatabaseMoved is an Instance whose own database was restored: in another PostgreSQL cluster, or from a
	// backup of an earlier point.
	DatabaseMoved StartOverReason = "database_moved"
	// TableMissing is a table that the customer dropped from their database.
	TableMissing StartOverReason = "table_missing"
	// ByHand is a Member who asked for it.
	ByHand StartOverReason = "by_hand"
	// ColumnsGained is a table that a release of the app gave columns, which the rows sent before lack.
	ColumnsGained StartOverReason = "columns_gained"
)

var startOverReasons = closedset.Order[StartOverReason]{StoodStill: 0, DatabaseMoved: 1, TableMissing: 2, ByHand: 3, ColumnsGained: 4}

// Values is every StartOverReason, as an ent enum column takes them.
func (StartOverReason) Values() []string { return startOverReasons.Values() }

// Known says whether this release has the reason: a later one, which may run beside it, can have stored another.
func (r StartOverReason) Known() bool { return startOverReasons.Has(r) }
