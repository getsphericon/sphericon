package skipreason_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
)

func TestParseReadsAReasonAndRefusesAnyOtherValue(t *testing.T) {
	for _, v := range skipreason.Reason("").Values() {
		got, ok := skipreason.Parse(v)
		assert.True(t, ok, v)
		assert.Equal(t, v, string(got))
	}
	_, ok := skipreason.Parse("!workspace")
	assert.False(t, ok)
}
