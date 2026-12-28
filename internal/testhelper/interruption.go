package testhelper

import (
	"context"
	"database/sql"

	"github.com/getsphericon/sphericon/ent"
)

// Interrupting is a query that a stopping job client meets: stop cancels the run's context, and the
// query reports only that its transaction is done, as database/sql does once the context that
// opened the transaction is cancelled.
func Interrupting(stop context.CancelFunc) ent.Interceptor {
	return ent.InterceptFunc(func(ent.Querier) ent.Querier {
		return ent.QuerierFunc(func(context.Context, ent.Query) (ent.Value, error) {
			stop()
			return nil, sql.ErrTxDone
		})
	})
}
