package clean

import (
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

type page struct {
	TotalItems int
	Revision   int64
	Items      []int
}

func TestExactFigureIsAllowed(t *testing.T) {
	p := page{}
	assert.Equal(t, 3, p.TotalItems)
	assert.EqualValues(t, int64(3), p.TotalItems)
}

func TestOtherOrderingsAreNotQuantities(t *testing.T) {
	a, b := page{}, page{}
	assert.Greater(t, a.Revision, b.Revision)
	assert.Less(t, time.Second, time.Minute)
	assert.Equal(t, time.Minute, time.Hour-time.Minute*59)
}

func TestReasonGiven(t *testing.T) {
	p := page{}
	// weak assert: the page size is a cap the handler sets, so a bound is the fact
	assert.LessOrEqual(t, p.TotalItems, 50)

	assert.GreaterOrEqual(t, p.TotalItems, 1) // weak assert: trailing reason

	// weak assert: the delta is the operation's own public result
	assert.Equal(t, 1, p.TotalItems-0)
}

type fuzzer struct{}

func (fuzzer) Fuzz(func(t *testing.T, s string)) {}

func TestFuzzTargetHasNoExpectedEntity(t *testing.T) {
	var f fuzzer
	f.Fuzz(func(t *testing.T, s string) {
		p := page{}
		assert.LessOrEqual(t, p.TotalItems, 50)
	})
}

func TestANamedError(t *testing.T) {
	err := errors.New("x")
	assert.ErrorIs(t, err, err)
	assert.ErrorContains(t, err, "x")
	assert.NoError(t, err)

	// weak assert: whatever the closed database answers is an outage
	assert.Error(t, err)
}
