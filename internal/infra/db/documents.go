package db

import (
	"context"
	"fmt"

	entsql "entgo.io/ent/dialect/sql"
)

// document is a JSON column of one row, as its text.
type document struct {
	ID   int64  `json:"id"`
	Text []byte `json:"document"`
}

// Selection is the select of an ent query, ready to be scanned.
type Selection interface {
	Scan(ctx context.Context, into any) error
}

// ExactDocuments reads the JSON column of the rows a query matches, by the ids of the rows, each number as the
// json.Number it is written as. ent reads such a column into map[string]any, where every number is a float64: an
// id above 2^53 or an amount of many digits comes out rounded. A reader that hands the numbers on takes them from
// here, by the Modify of the query:
//
//	properties, err := db.ExactDocuments[map[string]any](ctx, s.Event().Query().Where(event.IDIn(ids...)).Modify, event.FieldProperties)
//
// A row with no document has no entry.
func ExactDocuments[V any, S Selection](ctx context.Context, modify func(...func(*entsql.Selector)) S, column string) (map[int64]V, error) {
	var documents []document
	err := modify(func(sel *entsql.Selector) { sel.Select(sel.C("id"), entsql.As(sel.C(column), "document")) }).Scan(ctx, &documents)
	if err != nil {
		return nil, err
	}
	out := make(map[int64]V, len(documents))
	for _, d := range documents {
		if d.Text == nil {
			continue
		}
		var value V
		if err := UnmarshalNumbers(d.Text, &value); err != nil {
			return nil, fmt.Errorf("db: decode the document of the row %d: %w", d.ID, err)
		}
		out[d.ID] = value
	}
	return out, nil
}
