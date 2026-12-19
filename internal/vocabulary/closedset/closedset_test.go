package closedset_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"pgregory.net/rapid"

	"github.com/getsphericon/sphericon/internal/vocabulary/closedset"
)

type colour string

// order lists its members out of their order, as a literal may.
var order = closedset.Order[colour]{"blue": 2, "red": 0, "green": 1}

func TestMembersAreInTheirOrder(t *testing.T) {
	members := order.Members()
	values := order.Values()

	assert.Equal(t, []colour{"red", "green", "blue"}, members)
	assert.Equal(t, []string{"red", "green", "blue"}, values)
}

func TestOnlyAMemberIsHad(t *testing.T) {
	assert.True(t, order.Has("green"))
	assert.False(t, order.Has("purple"))
	assert.False(t, order.Has(""))
}

// Counts names every member once, in the order it is given, with the count by holds or zero.
func TestCountsNamesEveryMemberWithItsCount(t *testing.T) {
	members := order.Members()
	rapid.Check(t, func(t *rapid.T) {
		by := rapid.MapOf(rapid.SampledFrom(members), rapid.IntRange(1, 1000)).Draw(t, "by")

		got := closedset.Counts(members, by)

		assert.Equal(t, members, lo.Map(got, func(c closedset.Count[colour], _ int) colour { return c.Member }))
		assert.Equal(t, lo.Map(members, func(m colour, _ int) int { return by[m] }),
			lo.Map(got, func(c closedset.Count[colour], _ int) int { return c.Count }))
	})
}

func TestParseReadsAMemberAndRefusesAValueOutsideTheSet(t *testing.T) {
	members := order.Members()

	got, ok := closedset.Parse("green", members)
	assert.True(t, ok)
	assert.Equal(t, colour("green"), got)

	for _, outside := range []string{"purple", "", "Green"} {
		_, ok := closedset.Parse(outside, members)
		assert.False(t, ok, outside)
	}
}

func TestAnOrderParsesItsOwnMembersOnly(t *testing.T) {
	got, ok := order.Parse("blue")
	assert.True(t, ok)
	assert.Equal(t, colour("blue"), got)

	_, ok = order.Parse("purple")
	assert.False(t, ok)
}

func TestParseValidReadsWhatTheValidatorAccepts(t *testing.T) {
	validate := func(c colour) error {
		if !order.Has(c) {
			return assert.AnError
		}
		return nil
	}

	got, ok := closedset.ParseValid("red", validate)
	assert.True(t, ok)
	assert.Equal(t, colour("red"), got)

	_, ok = closedset.ParseValid("purple", validate)
	assert.False(t, ok)
}
