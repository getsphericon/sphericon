package registry_test

import (
	"testing"

	providerexec "github.com/getsphericon/integrations"
	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/infra/messaging/registry"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// The app catalog builds a generic sender of each Channel (ADR 0319) and names no Provider it
// does not hold a descriptor for.
func TestRegistryRegistersTheGenericSenders(t *testing.T) {
	cat := registry.New(providerexec.NewRegistry())
	for _, channel := range channels.All() {
		_, ok := cat.GenericDescriptor(channel)
		assert.True(t, ok, "generic sender of %s", channel)
	}
	_, generic := cat.GenericDescriptor(channels.Email)
	assert.True(t, generic, "generic email sender")
	_, ok := cat.Descriptor(providers.ID("carrier-pigeon"))
	assert.False(t, ok)
}
