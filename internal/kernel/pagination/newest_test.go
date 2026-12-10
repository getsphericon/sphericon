package pagination_test

import (
	"encoding/base64"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

func positionOf(id int64) pagination.Newest {
	return pagination.NewestOf(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), id)
}

func TestNewestPageOfKeepsTheLimitAndPointsAfterTheLastKeptRow(t *testing.T) {
	got := pagination.NewestPageOf([]int64{9, 8, 7}, 2, positionOf)

	assert.Equal(t, []int64{9, 8}, got.Items)
	after, err := pagination.ParseNewest(got.Next)
	require.NoError(t, err)
	assert.Equal(t, positionOf(8), after)
}

func TestNewestPageOfTheLastRowsHasNoNext(t *testing.T) {
	got := pagination.NewestPageOf([]int64{9, 8}, 2, positionOf)

	assert.Equal(t, pagination.NewestPage[int64]{Items: []int64{9, 8}}, got)
}

func TestNewestPageOfNoRowsHasNoNilItems(t *testing.T) {
	got := pagination.NewestPageOf[int64](nil, 2, positionOf)

	assert.NotNil(t, got.Items, "an empty page serializes as [], not null")
	assert.Empty(t, got.Next)
}

func TestANewestCursorReadsBackAsThePositionItWasGivenFor(t *testing.T) {
	at := time.Date(2026, 3, 4, 5, 6, 7, 891_234_567, time.UTC)

	got, err := pagination.ParseNewest(pagination.NewestOf(at, 42).Cursor())

	require.NoError(t, err)
	assert.Equal(t, int64(42), got.ID)
	assert.True(t, at.Truncate(time.Microsecond).Equal(got.At), "the instant to the microsecond")
}

func TestAnEmptyNewestCursorIsTheStartOfTheList(t *testing.T) {
	got, err := pagination.ParseNewest("")

	require.NoError(t, err)
	assert.Equal(t, pagination.Newest{}, got)
}

func TestANewestCursorNoPageHandedOutIsRefused(t *testing.T) {
	encoded := func(raw string) string { return base64.RawURLEncoding.EncodeToString([]byte(raw)) }
	for _, cursor := range []string{"not a cursor!", encoded("123"), encoded("abc:42"), encoded("123:0")} {
		_, err := pagination.ParseNewest(cursor)

		assert.ErrorIs(t, err, pagination.ErrBadCursor, cursor)
	}
}
