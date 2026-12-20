package registry_test

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/infra/messaging/registry"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// Every Provider an Integration can store has its descriptor in the default catalog, so a stored
// provider is always one the catalog can validate and build. The generic kind has none: it is
// routed by its Provider id, not by its stored Provider (ADR 0319).
func TestDefaultRegistersEveryProvider(t *testing.T) {
	cat := registry.Default()
	stored := slices.DeleteFunc(providers.Provider("").Values(), func(p string) bool { return providers.Provider(p) == providers.Generic })
	for _, p := range stored {
		_, ok := cat.Descriptor(providers.Provider(p))
		// A generic sender is built by the descriptor of its Channel (ADR 0319), checked below.
		assert.True(t, ok || providers.Provider(p) == providers.Generic, "provider %s", p)
	}
	_, generic := cat.GenericDescriptor(channels.Email)
	assert.True(t, generic, "generic email sender")
	_, ok := cat.Descriptor(providers.Provider("carrier-pigeon"))
	assert.False(t, ok)
}
