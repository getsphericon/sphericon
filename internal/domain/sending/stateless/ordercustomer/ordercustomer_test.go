package ordercustomer_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/encoding/protowire"
	"google.golang.org/protobuf/proto"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/ordercustomer"
)

// The digest is of the address in its Email case and its Workspace: another case of the address
// digests the same, the same address in another Workspace apart.
func TestTheCustomerOfAnOrderDigestsByItsAddressInItsWorkspace(t *testing.T) {
	inOne, okOne := ordercustomer.Of(1, &v1.Order{Email: "buyer@example.com"})
	padded, okPadded := ordercustomer.Of(1, &v1.Order{Email: " Buyer@EXAMPLE.com "})
	inTwo, okTwo := ordercustomer.Of(2, &v1.Order{Email: "buyer@example.com"})

	assert.True(t, okOne)
	assert.True(t, okPadded)
	assert.True(t, okTwo)
	assert.Equal(t, "957459442970dad84b764cbb2a1f210468a5883894847f83bc39da445747b0f8", inOne)
	assert.Equal(t, "957459442970dad84b764cbb2a1f210468a5883894847f83bc39da445747b0f8", padded)
	assert.Equal(t, "4a31d9db131e88c78c605639ec299fd330018f46b16c023acdf06cf36ad007ab", inTwo)
}

// An order whose email is no address, or that has none, names no customer anyone could look up.
func TestAnOrderWithoutAnAddressHasNoCustomerDigest(t *testing.T) {
	_, named := ordercustomer.Of(1, &v1.Order{Email: "not an address"})
	_, none := ordercustomer.Of(1, &v1.Order{})

	assert.False(t, named)
	assert.False(t, none)
}

// Forgetting the customer clears the email and any field the build does not know, and keeps the
// order's id, amounts and lines.
func TestForgettingTheCustomerKeepsTheOrderWithoutThem(t *testing.T) {
	line := &v1.OrderLine{ProductId: "p-1", Name: "Stapler", Sku: "STP-1", Quantity: 2, UnitPrice: "4.50"}
	body, err := proto.Marshal(&v1.Order{
		ExternalId: "order-1", OccurredAt: "2026-12-01T10:00:00Z", Currency: "USD", Total: "9.00",
		Lines: []*v1.OrderLine{line}, Email: "buyer@example.com",
	})
	require.NoError(t, err)
	// A field a later contract may add, say the customer's name.
	body = protowire.AppendString(protowire.AppendTag(body, 99, protowire.BytesType), "Buyer Name")

	forgotten, ok := ordercustomer.Forget(body)

	require.True(t, ok)
	var kept v1.Order
	require.NoError(t, proto.Unmarshal(forgotten, &kept))
	want := &v1.Order{
		ExternalId: "order-1", OccurredAt: "2026-12-01T10:00:00Z", Currency: "USD", Total: "9.00",
		Lines: []*v1.OrderLine{{ProductId: "p-1", Name: "Stapler", Sku: "STP-1", Quantity: 2, UnitPrice: "4.50"}},
	}
	same := proto.Equal(want, &kept)
	assert.True(t, same, "kept %v", &kept)
	assert.Empty(t, kept.ProtoReflect().GetUnknown())
}

// A body that does not read cannot be kept field by field.
func TestABodyThatDoesNotReadCannotBeForgottenFieldByField(t *testing.T) {
	_, ok := ordercustomer.Forget([]byte{0xff})

	assert.False(t, ok)
}
