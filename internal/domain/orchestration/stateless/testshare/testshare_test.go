package testshare_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"pgregory.net/rapid"

	"github.com/getsphericon/sphericon/internal/domain/orchestration/stateless/testshare"
)

// place is where a Contact lands.
type place struct {
	inTest  bool
	variant int
}

func placeOf(s testshare.Share, contactID int64) place {
	inTest, variant := s.Assign(contactID)
	return place{inTest, variant}
}

// A test share of 20 percent of 1000 Recipients over 2 Variants is near 100 Recipients each, with
// the other 800 or so left for the Winner.
func TestTheTestShareIsSplitEvenlyBetweenTheVariants(t *testing.T) {
	share := testshare.Share{BroadcastID: 42, Percent: 20, Variants: 2}

	counts := lo.CountValuesBy(lo.RangeFrom(1, 1000), func(contact int) place { return placeOf(share, int64(contact)) })

	assert.InDelta(t, 100, counts[place{true, 0}], 30)
	assert.InDelta(t, 100, counts[place{true, 1}], 30)
	assert.InDelta(t, 800, counts[place{false, 0}], 50)
}

// The places of these Contacts are kept: a change of the rule would move the Recipients of a
// Broadcast that is planned again while it sends.
func TestTheKeptPlaces(t *testing.T) {
	share := testshare.Share{BroadcastID: 42, Percent: 50, Variants: 3}

	places := lo.Map(lo.RangeFrom(1, 8), func(contact int, _ int) place { return placeOf(share, int64(contact)) })

	assert.Equal(t, []place{{}, {}, {true, 1}, {}, {true, 0}, {true, 2}, {true, 1}, {true, 0}}, places)
}

// anyShare draws a Split test as the contract allows one.
func anyShare(t *rapid.T) testshare.Share {
	return testshare.Share{
		BroadcastID: rapid.Int64Min(1).Draw(t, "broadcast"),
		Percent:     rapid.IntRange(10, 100).Draw(t, "percent"),
		Variants:    rapid.IntRange(2, 8).Draw(t, "variants"),
	}
}

// Whatever the ids: the same ids give the same place, and a Contact in the test share gets one of its
// Variants.
func TestAPlaceFollowsFromTheIdsAlone(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		share := anyShare(t)
		contact := rapid.Int64Min(1).Draw(t, "contact")

		first, second := placeOf(share, contact), placeOf(share, contact)

		assert.Equal(t, first, second)
		assert.GreaterOrEqual(t, first.variant, 0)
		assert.Less(t, first.variant, share.Variants)
	})
}

// A larger share keeps whoever a smaller one had, each with the same Variant, and a share of 100
// percent leaves nobody out.
func TestALargerShareKeepsTheSmallerOne(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		small := anyShare(t)
		contacts := rapid.SliceOfN(rapid.Int64Min(1), 1, 50).Draw(t, "contacts")
		large, whole := small, small
		large.Percent = rapid.IntRange(small.Percent, 100).Draw(t, "larger percent")
		whole.Percent = 100

		inSmall := lo.Filter(contacts, func(id int64, _ int) bool { return placeOf(small, id).inTest })
		leftOut := lo.Filter(contacts, func(id int64, _ int) bool { return !placeOf(whole, id).inTest })

		in := func(s testshare.Share) []place {
			return lo.Map(inSmall, func(id int64, _ int) place { return placeOf(s, id) })
		}
		assert.Equal(t, in(small), in(large))
		assert.Empty(t, leftOut)
	})
}
