package testhelper

import (
	"context"
	"sync/atomic"

	"github.com/getsphericon/sphericon/ent"
)

// CountQueries counts the queries the env's client runs from now on: a test that a read costs the
// same number of queries whatever the number of rows it answers for compares two counts.
func CountQueries(env *TestEnv) *atomic.Int64 {
	var n atomic.Int64
	env.DB.Intercept(ent.InterceptFunc(func(next ent.Querier) ent.Querier {
		return ent.QuerierFunc(func(ctx context.Context, q ent.Query) (ent.Value, error) {
			n.Add(1)
			return next.Query(ctx, q)
		})
	}))
	return &n
}
