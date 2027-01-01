package instancestates

import (
	"context"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/infra/db"
)

// Starts tells a new database from one an Instance runs on, before the Instance has the keys the
// other operations are built with (ADR 0376).
type Starts struct {
	ent *scoped.Unscoped
}

// NewStarts builds the question over the Instance state row.
func NewStarts(unscoped *scoped.Unscoped) *Starts {
	return &Starts{ent: unscoped}
}

// Any reports whether a server has started on the database: the first start creates the Instance
// state row. A database whose migrations have not run has none.
func (s *Starts) Any(ctx context.Context) (bool, error) {
	started, err := s.ent.InstanceState.Query().Exist(ctx)
	if db.IsUndefinedTable(err) {
		return false, nil
	}
	return started, err
}
