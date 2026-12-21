package callbackinterpretation_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/encoding/protowire"
	"google.golang.org/protobuf/proto"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/internal/domain/sending/callbackinterpretation"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/ordercustomer"
)

// Forgetting the customer clears the email and any field the build does not know, and keeps the
// order's id, amounts and lines.
func TestForgettingTheCustomerKeepsTheOrderWithoutThem(t *testing.T) {
	line := &v1.OrderLine{ProductId: "p-1", Name: "Stapler", Sku: "STP-1", Quantity: 2, UnitPrice: "4.50"}
	order := &v1.Order{
		ExternalId: "order-1", OccurredAt: "2026-12-01T10:00:00Z", Currency: "USD", Total: "9.00",
		Lines: []*v1.OrderLine{line}, Email: "buyer@example.com",
	}
	other := &v1.Order{ExternalId: "other", Email: "another@example.com"}
	delivery := &v1.BusinessEvents{Operations: []*v1.EventSourceResult{
		{Operation: &v1.EventSourceResult_Order{Order: order}},
		{Operation: &v1.EventSourceResult_Order{Order: other}},
	}}
	body, err := proto.Marshal(delivery)
	require.NoError(t, err)
	// A field a later contract may add, say the customer's name.
	body = protowire.AppendString(protowire.AppendTag(body, 99, protowire.BytesType), "Buyer Name")

	digest, named := ordercustomer.Of(1, order.GetEmail())
	require.True(t, named)
	forgotten, remaining, ok := callbackinterpretation.ForgetOrderCustomer(1, digest, body)

	require.True(t, ok)
	var batch v1.BusinessEvents
	require.NoError(t, proto.Unmarshal(forgotten, &batch))
	ids := make([]string, 0, len(batch.GetOperations()))
	for _, operation := range batch.GetOperations() {
		ids = append(ids, operation.GetOrder().GetExternalId())
	}
	require.Equal(t, []string{"order-1", "other"}, ids)
	kept := batch.GetOperations()[0].GetOrder()
	require.NotNil(t, kept)
	assert.True(t, proto.Equal(other, batch.GetOperations()[1].GetOrder()))
	otherDigest, _ := ordercustomer.Of(1, other.GetEmail())
	assert.Equal(t, []string{otherDigest}, remaining)
	want := &v1.Order{
		ExternalId: "order-1", OccurredAt: "2026-12-01T10:00:00Z", Currency: "USD", Total: "9.00",
		Lines: []*v1.OrderLine{{ProductId: "p-1", Name: "Stapler", Sku: "STP-1", Quantity: 2, UnitPrice: "4.50"}},
	}
	same := proto.Equal(want, kept)
	assert.True(t, same, "kept %v", kept)
	assert.Empty(t, batch.ProtoReflect().GetUnknown())
}

// A body that does not read cannot be kept field by field.
func TestABodyThatDoesNotReadCannotBeForgottenFieldByField(t *testing.T) {
	_, _, ok := callbackinterpretation.ForgetOrderCustomer(1, "customer", []byte{0xff})

	assert.False(t, ok)
}
