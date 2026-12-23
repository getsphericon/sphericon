package volumejump_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/volumejump"
)

func TestAJumpIsOverTheFloorAndOverTwiceTheBusiestDay(t *testing.T) {
	assert.False(t, volumejump.Jumped(1000, 0), "the floor itself is no jump")
	assert.True(t, volumejump.Jumped(1001, 0), "a domain with no history")
	assert.False(t, volumejump.Jumped(1200, 600), "twice the busiest day is no jump")
	assert.True(t, volumejump.Jumped(1201, 600))
}
