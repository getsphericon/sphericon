package pagination_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

func TestTotalPages(t *testing.T) {
	pages := func(total, pageSize int) int {
		return pagination.NewPage([]int{}, pagination.Params{Page: 1, PageSize: pageSize}, total).TotalPages
	}

	assert.Equal(t, 0, pages(10, 0), "no page size means no pages, not a division by zero")
	assert.Equal(t, 0, pages(0, 10))
	assert.Equal(t, 1, pages(10, 10))
	assert.Equal(t, 2, pages(11, 10), "a partial last page counts")
	assert.Equal(t, 3, pages(30, 10))
}
