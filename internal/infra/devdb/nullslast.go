package devdb

import (
	"fmt"

	"ariga.io/atlas/sql/postgres"
	atlas "ariga.io/atlas/sql/schema"

	"github.com/getsphericon/sphericon/internal/vocabulary/contactindex"
)

// nullsLastIndexes are the indexes whose descending nullable columns hold their nulls last, by name. ent
// writes a descending column as Postgres reads it by default, its nulls first, and has no annotation
// for the other place, so the rule is applied here, to the schema the migration is diffed against.
var nullsLastIndexes = []string{contactindex.EmailDescending}

// nullsLast puts the nulls of every descending nullable column of nullsLastIndexes last. A column that
// holds no null keeps the default: Postgres matches an ORDER BY to an index by the place of the nulls
// even where there are none. An index that is not in s is an error: a renamed one would lose its
// order without a word.
func nullsLast(s *atlas.Schema) error {
	indexes := map[string]*atlas.Index{}
	for _, t := range s.Tables {
		for _, i := range t.Indexes {
			indexes[i.Name] = i
		}
	}
	for _, name := range nullsLastIndexes {
		index, ok := indexes[name]
		if !ok {
			return fmt.Errorf("the ent schema has no index %q", name)
		}
		for _, part := range index.Parts {
			if part.Desc && part.C.Type.Null {
				part.Attrs = append(part.Attrs, &postgres.IndexColumnProperty{NullsLast: true})
			}
		}
	}
	return nil
}
