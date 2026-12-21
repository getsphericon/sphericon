package ordercustomer_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/ordercustomer"
)

// The digest is of the address in its Email case and its Workspace: another case of the address
// digests the same, the same address in another Workspace apart.
func TestTheCustomerOfAnOrderDigestsByItsAddressInItsWorkspace(t *testing.T) {
	inOne, okOne := ordercustomer.Of(1, "buyer@example.com")
	padded, okPadded := ordercustomer.Of(1, " Buyer@EXAMPLE.com ")
	inTwo, okTwo := ordercustomer.Of(2, "buyer@example.com")

	assert.True(t, okOne)
	assert.True(t, okPadded)
	assert.True(t, okTwo)
	assert.Equal(t, "957459442970dad84b764cbb2a1f210468a5883894847f83bc39da445747b0f8", inOne)
	assert.Equal(t, "957459442970dad84b764cbb2a1f210468a5883894847f83bc39da445747b0f8", padded)
	assert.Equal(t, "4a31d9db131e88c78c605639ec299fd330018f46b16c023acdf06cf36ad007ab", inTwo)
}

// An email that is no address, or none, names no customer anyone could look up.
func TestAnOrderWithoutAnAddressHasNoCustomerDigest(t *testing.T) {
	_, named := ordercustomer.Of(1, "not an address")
	_, none := ordercustomer.Of(1, "")

	assert.False(t, named)
	assert.False(t, none)
}
