package db

import (
	entsql "entgo.io/ent/dialect/sql"
)

// Batch narrows a delete to at most size of the rows where selects, any of them, so one statement
// deletes a batch: DELETE ... WHERE id IN (SELECT id ... LIMIT size), a single round trip with no
// list of ids. drain.Batches runs the delete until a batch comes back short.
func Batch[P ~func(*entsql.Selector)](size int, where ...P) P {
	return batch(size, "", where)
}

// BatchBy is Batch over the first size rows by the ascending column order, for a table where the
// order has an index and the rows that go first matter (the oldest, should the prune stop).
func BatchBy[P ~func(*entsql.Selector)](size int, order string, where ...P) P {
	return batch(size, order, where)
}

// batch selects the ids from the delete's own table: every table's key column is id.
func batch[P ~func(*entsql.Selector)](size int, order string, where []P) P {
	return func(s *entsql.Selector) {
		rows := entsql.Select("id").From(entsql.Table(s.TableName()))
		for _, p := range where {
			p(rows)
		}
		if order != "" {
			rows.OrderBy(order)
		}
		s.Where(entsql.In(s.C("id"), rows.Limit(size)))
	}
}
