package pagination_test

import (
	"testing"

	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/stretchr/testify/assert"
)

func TestPaginateSlicesAnInMemoryCatalogue(t *testing.T) {
	items := []string{"a", "b", "c", "d", "e"}
	p := pagination.Paginate(items, pagination.Params{Page: 2, PageSize: 2})
	assert.Equal(t, []string{"c", "d"}, p.Items)
	assert.Equal(t, 2, p.Page)
	assert.Equal(t, 2, p.PageSize)
	assert.Equal(t, 5, p.TotalItems)
	assert.Equal(t, 3, p.TotalPages)

	last := pagination.Paginate(items, pagination.Params{Page: 3, PageSize: 2})
	assert.Equal(t, []string{"e"}, last.Items)

	beyond := pagination.Paginate(items, pagination.Params{Page: 9, PageSize: 2})
	assert.Empty(t, beyond.Items)
	assert.NotNil(t, beyond.Items, "an empty page serializes as [], not null")
}
