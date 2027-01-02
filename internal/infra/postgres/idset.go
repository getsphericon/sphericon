package postgres

import (
	"context"
	"fmt"
	"strconv"
	"sync/atomic"
	"time"
)

// IDSetColumn is the column of the table CreateIDSet makes.
const IDSetColumn = "id"

// idSets numbers the temporary tables of this process, so two in one session never share a name.
var idSets atomic.Uint64

// IDSetTook adds up the time CreateIDSet took (PROTOTYPE #4619).
var IDSetTook time.Duration

// CreateIDSet makes a temporary table of the ids and analyses it, in the transaction e runs in,
// where it is dropped when the transaction ends. It returns the table's name, whose one column is
// IDSetColumn. A predicate reads the set as `id IN (SELECT id FROM <table>)`.
//
// The ids are sent as one array and unnested. A COPY would stream them, but it needs the driver's
// own connection, which database/sql does not give out for a transaction.
func CreateIDSet(ctx context.Context, e Execer, ids []int64) (string, error) {
	start := time.Now()
	defer func() { IDSetTook += time.Since(start) }()
	table := "idset_" + strconv.FormatUint(idSets.Add(1), 10)
	// raw sql: a temporary table and its ANALYZE are DDL and a server command; ent has neither.
	if _, err := e.ExecContext(ctx, "CREATE TEMPORARY TABLE "+table+" ("+IDSetColumn+" bigint NOT NULL) ON COMMIT DROP"); err != nil {
		return "", fmt.Errorf("create the id set: %w", err)
	}
	// raw sql: unnest turns the array into rows; ent has no table function.
	if _, err := e.ExecContext(ctx, "INSERT INTO "+table+" SELECT unnest($1::bigint[])", ids); err != nil {
		return "", fmt.Errorf("fill the id set: %w", err)
	}
	// raw sql: ANALYZE is a server command, so the planner knows the set's size.
	if _, err := e.ExecContext(ctx, "ANALYZE "+table); err != nil {
		return "", fmt.Errorf("analyse the id set: %w", err)
	}
	return table, nil
}
