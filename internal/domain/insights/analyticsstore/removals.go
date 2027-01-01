package analyticsstore

import (
	"context"

	entsql "entgo.io/ent/dialect/sql"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/analyticsremoval"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/infra/postgres"
	"github.com/getsphericon/sphericon/internal/vocabulary/analyticsremovalkind"
	"github.com/getsphericon/sphericon/internal/vocabulary/tablecolumn"
)

// Removals reads the log of removals for a Warehouse feed (ADR 0417). A removal belongs to no Workspace, so
// it holds the access across them, and every read names the one it is for.
type Removals struct{ unscoped *scoped.Unscoped }

// NewRemovals builds the reader over the access across Workspaces.
func NewRemovals(unscoped *scoped.Unscoped) *Removals { return &Removals{unscoped: unscoped} }

// Mark is a place among what the write stamp orders: the transaction, and the id of the last row of it.
type Mark struct {
	XID  uint64
	Last int64
}

// Span is what was written after a Mark and before a transaction, Limit of it at most.
type Span struct {
	After  Mark
	Before uint64
	Limit  int
}

// Within is the rows of the Span, less its limit, as a predicate of any table with the write stamp.
func Within[P ~func(*entsql.Selector)](span Span) P {
	return func(sel *entsql.Selector) {
		stamp, id := sel.C(tablecolumn.WrittenXID), sel.C(analyticsremoval.FieldID)
		sel.Where(entsql.And(
			// One comparison of the pair, so that the index goes straight to the place, however many rows one
			// transaction wrote.
			entsql.CompositeGT([]string{stamp, id}, span.After.XID, span.After.Last),
			entsql.LT(stamp, span.Before),
		))
	}
}

// Horizon is the oldest transaction still running: nothing appears behind it any more.
func (r *Removals) Horizon(ctx context.Context) (uint64, error) {
	return postgres.SafeHorizon(ctx, r.unscoped)
}

// Cluster names the PostgreSQL cluster whose transactions a Mark counts: Marks of two clusters do not compare.
func (r *Removals) Cluster(ctx context.Context) (int64, error) {
	return postgres.Cluster(ctx, r.unscoped)
}

// Stamp is the id of a new transaction, greater than every one handed out before it: the version of the
// rows of a table that has no write stamp, taken before they are read.
func (r *Removals) Stamp(ctx context.Context) (uint64, error) {
	return postgres.NewTransactionID(ctx, r.unscoped)
}

// List is the removals of the kinds in the span from the Workspace of s, in the order they were written.
func (r *Removals) List(ctx context.Context, s *scoped.Scoped, span Span, kinds []analyticsremovalkind.Kind) ([]*ent.AnalyticsRemoval, error) {
	return r.unscoped.AnalyticsRemoval.Query().
		Where(analyticsremoval.WorkspaceID(s.WorkspaceID()), analyticsremoval.KindIn(kinds...), Within[predicate.AnalyticsRemoval](span)).
		Order(ent.Asc(analyticsremoval.FieldWrittenXid, analyticsremoval.FieldID)).
		Limit(span.Limit).
		All(ctx)
}
