package callbackinterpretation

import (
	"google.golang.org/protobuf/proto"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/storeorderevent"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/ordercustomer"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

// UnsettledDeliveriesOf matches the store order deliveries of the Workspace that wait or have failed
// with address as their customer: only those keep the digest of their customer's email, which a
// delivery drops when it settles (ADR 0337).
func UnsettledDeliveriesOf(workspaceID int64, address emailaddress.Address) predicate.StoreOrderEvent {
	return storeorderevent.CustomerEmailHash(ordercustomer.Digest(workspaceID, address))
}

// ForgetCustomer is the normalized order body with every field that names its customer cleared: the email,
// and any field this build does not know, which may name them too. Its lines, amounts and order id
// stay. false means the body does not read, so nothing of it can be kept field by field.
func ForgetCustomer(body []byte) ([]byte, bool) {
	var order v1.Order
	if err := (proto.UnmarshalOptions{DiscardUnknown: true}).Unmarshal(body, &order); err != nil {
		return nil, false
	}
	order.Email = ""
	out, err := proto.MarshalOptions{Deterministic: true}.Marshal(&order)
	return out, err == nil
}
