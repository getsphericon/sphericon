package providers_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// A sender with no Connection is a Built-in provider's: nothing else is stored without one.
func TestBuiltInIsASenderWithNoConnection(t *testing.T) {
	account := int64(1)
	assert.True(t, providers.BuiltIn(nil))
	assert.False(t, providers.BuiltIn(&account))
}
