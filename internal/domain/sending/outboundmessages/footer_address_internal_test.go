package outboundmessages

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/kernel/postaladdress"
	"github.com/getsphericon/sphericon/libs/liquid"
)

// A variable of an address tag shows its fallback where there is no address (ADR 0391), and the
// address as its markup where there is one.
func TestAnAddressVariableShowsItsFallbackOnlyWithoutAnAddress(t *testing.T) {
	const source = `{{ postal_address | default: "here" }}|{{ postal_address_line | default: "here" }}`
	render := func(address *postaladdress.Address) string {
		bindings := map[string]any{}
		bindAddress(bindings, address)
		out, err := liquid.RenderHTML(source, bindings)
		require.NoError(t, err)
		return out
	}

	assert.Equal(t, "here|here", render(nil))
	written := render(&postaladdress.Address{Country: "US", Line1: "100 Market Street", Locality: "Springfield"})
	assert.Contains(t, written, "<span")
	assert.Contains(t, written, "|100 Market Street")
}
