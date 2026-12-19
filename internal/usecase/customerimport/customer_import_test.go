package customerimport

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
)

// connections validates the selected keys against its own list of a customer's fields; the use case
// reads those fields, so the two lists must name the same keys.
func TestCustomerFieldsAreTheKeysConnectionsAccepts(t *testing.T) {
	keys := make([]string, 0, len(customerFields))
	for _, field := range customerFields {
		keys = append(keys, field.key)
	}
	assert.Equal(t, connections.CustomerImportFields, keys)
}
