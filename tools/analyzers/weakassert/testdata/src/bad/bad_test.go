package bad

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type page struct {
	TotalItems int
	SentCount  int32
	Items      []int
}

type query struct{}

func (query) Total() int { return 0 }

func TestBounds(t *testing.T) {
	p := page{}
	assert.GreaterOrEqual(t, p.TotalItems, 3)           // want `rule 11: a test asserts a bound \(GreaterOrEqual\) on a count or a total`
	require.Greater(t, p.SentCount, int32(1))           // want `rule 11: a test asserts a bound \(Greater\)`
	assert.Less(t, 2, p.TotalItems)                     // want `rule 11: a test asserts a bound \(Less\)`
	assert.LessOrEqual(t, int64(p.SentCount), int64(5)) // want `rule 11: a test asserts a bound \(LessOrEqual\)`
	assert.GreaterOrEqualf(t, query{}.Total(), 1, "x")  // want `rule 11: a test asserts a bound \(GreaterOrEqualf\)`
}

func TestDeltas(t *testing.T) {
	before, after := page{}, page{}
	assert.Equal(t, 1, after.TotalItems-before.TotalItems)     // want `rule 11: a test asserts Equal on a difference of quantities`
	assert.EqualValues(t, after.SentCount-before.SentCount, 1) // want `rule 11: a test asserts EqualValues on a difference`
	was := before.TotalItems
	now := after.TotalItems
	assert.Equal(t, 1, now-was)                              // want `rule 11: a test asserts Equal on a difference`
	assert.Greater(t, after.TotalItems-before.TotalItems, 0) // want `rule 11: a test asserts Greater on a difference`
}

func TestWrongReason(t *testing.T) {
	p := page{}
	// weak assert:
	assert.GreaterOrEqual(t, p.TotalItems, 3) // want `rule 11`
}

func TestAnyError(t *testing.T) {
	err := errors.New("x")
	assert.Error(t, err)               // want `rule 11: a test asserts Error, which any failure passes`
	require.Error(t, err, "is denied") // want `rule 11: a test asserts Error, which any failure passes`
	assert.Errorf(t, err, "%d", 1)     // want `rule 11: a test asserts Errorf, which any failure passes`
	// weak assert:
	assert.Error(t, err) // want `rule 11`
}
