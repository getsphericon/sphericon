package db

import (
	"bytes"
	"encoding/json"
	"fmt"

	entsql "entgo.io/ent/dialect/sql"
)

// Document is a JSON column of one row, as its text. ent reads such a column into map[string]any, where
// every number is a float64: an id above 2^53 or an amount of many digits comes out rounded. A reader that
// hands the numbers on reads the text instead:
//
//	var documents []db.Document
//	err := s.Event().Query().Where(event.IDIn(ids...)).Modify(db.SelectDocument(event.FieldProperties)).Scan(ctx, &documents)
//	properties, err := db.ExactDocuments[map[string]any](documents)
type Document struct {
	ID   int64  `json:"id"`
	Text []byte `json:"document"`
}

// SelectDocument selects the id and the JSON column of each row a query matches, to be scanned into Documents.
func SelectDocument(column string) func(*entsql.Selector) {
	return func(sel *entsql.Selector) { sel.Select(sel.C("id"), entsql.As(sel.C(column), "document")) }
}

// ExactDocuments decodes the documents by the ids of their rows, each number as the json.Number it is
// written as. A row with no document has no entry.
func ExactDocuments[V any](documents []Document) (map[int64]V, error) {
	out := make(map[int64]V, len(documents))
	for _, d := range documents {
		if d.Text == nil {
			continue
		}
		decoder := json.NewDecoder(bytes.NewReader(d.Text))
		decoder.UseNumber()
		var value V
		if err := decoder.Decode(&value); err != nil {
			return nil, fmt.Errorf("db: decode the document of the row %d: %w", d.ID, err)
		}
		out[d.ID] = value
	}
	return out, nil
}
