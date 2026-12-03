package ratio_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/kernel/ratio"
)

func TestOf(t *testing.T) {
	assert.InDelta(t, 0.25, ratio.Of(1, 4), 1e-9)
	assert.Zero(t, ratio.Of(3, 0), "a zero denominator is 0, not Inf")
}
