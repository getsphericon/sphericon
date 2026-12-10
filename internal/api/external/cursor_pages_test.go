package external_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
)

// cursorList is a page of a list read by cursor, as every generated list answers it.
type cursorList[T any] interface {
	GetItems() []T
	GetNextCursor() externalapi.NilString
}

// cursorPages reads a list a page at a time, following each page's nextCursor until a page answers
// none, and returns the items of each page. fetch reads the page after the cursor (absent for the
// first).
func cursorPages[T any, L cursorList[T]](t *testing.T, fetch func(cursor externalapi.OptString) (L, error)) [][]T {
	t.Helper()
	var cursor externalapi.OptString
	var pages [][]T
	for range 200 {
		page, err := fetch(cursor)
		require.NoError(t, err)
		pages = append(pages, page.GetItems())
		next := page.GetNextCursor()
		if next.Null {
			return pages
		}
		cursor = externalapi.NewOptString(next.Value)
	}
	require.FailNow(t, "the list never ends")
	return nil
}
