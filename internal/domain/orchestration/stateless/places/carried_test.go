package places_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"pgregory.net/rapid"

	"github.com/getsphericon/sphericon/internal/domain/orchestration/stateless/places"
)

func TestARefusalLowersWhatAnAccountQueues(t *testing.T) {
	now := time.Now()
	var carried places.Carried
	assert.Equal(t, 25, carried.Of(25), "no refusal, no bound")

	carried = carried.Refused(25, now)

	lowered := carried.Of(25)
	soon := carried.Refused(25, now.Add(time.Second)).Of(25)
	later := carried.Refused(25, now.Add(2*time.Second)).Of(25)
	assert.Equal(t, 20, lowered)
	assert.Equal(t, 20, soon, "the refusals of jobs queued before it lower nothing")
	assert.Equal(t, 16, later)
}

func TestABoundNeverFallsUnderAnAccountsPlaces(t *testing.T) {
	now := time.Now()
	var carried places.Carried
	for i := range 20 {
		carried = carried.Refused(25, now.Add(time.Duration(i)*time.Minute))
	}

	assert.Equal(t, places.PerAccount, carried.Of(25))
}

func TestSendsRaiseABoundAgain(t *testing.T) {
	carried := places.Carried{}.Refused(25, time.Now())

	for range 45 {
		carried = carried.Answered()
	}

	assert.Equal(t, 21, carried.Of(25))
	assert.Equal(t, places.Carried{}, places.Carried{}.Answered(), "nothing to raise")
}

func TestAnAccountQueuesNeitherMoreThanItsWindowNorFewerThanItsPlaces(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		window := rapid.IntRange(places.PerAccount, places.MaxWindow).Draw(t, "window")
		var carried places.Carried
		now := time.Now()
		sends := []func(places.Carried) places.Carried{
			func(c places.Carried) places.Carried { return c.Refused(window, now) },
			places.Carried.Answered,
		}
		for _, send := range rapid.SliceOf(rapid.SampledFrom([]int{0, 1})).Draw(t, "sends") {
			now = now.Add(time.Second)
			carried = sends[send](carried)

			queued := carried.Of(window)

			assert.GreaterOrEqual(t, queued, places.PerAccount)
			assert.LessOrEqual(t, queued, window)
		}
	})
}
