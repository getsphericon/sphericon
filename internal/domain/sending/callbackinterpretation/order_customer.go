package callbackinterpretation

import (
	"entgo.io/ent/dialect/sql"
	"entgo.io/ent/dialect/sql/sqljson"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"google.golang.org/protobuf/proto"

	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/storeorderevent"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/ordercustomer"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

// UnsettledDeliveriesOf matches the store order deliveries of the Workspace that wait or have failed
// with address as their customer: only those keep the digest of their customer's email, which a
// delivery drops when it settles (ADR 0337).
func UnsettledDeliveriesOf(workspaceID int64, address emailaddress.Address) predicate.StoreOrderEvent {
	return func(s *sql.Selector) {
		s.Where(sqljson.ValueContains(storeorderevent.FieldCustomerEmailHashes, ordercustomer.Digest(workspaceID, address)))
	}
}

// orderCustomerDigests identifies the customers of orders held in one unsettled delivery.
func orderCustomerDigests(workspaceID int64, operations []*v1.EventSourceResult) []string {
	var customers []string
	for _, operation := range operations {
		if digest, named := ordercustomer.Of(workspaceID, operation.GetOrder().GetEmail()); named {
			customers = append(customers, digest)
		}
	}
	return customers
}

// ForgetOrderCustomer removes the matching customer from each order, preserving the other
// orders in the batch and discarding unknown fields that could name the buyer.
func ForgetOrderCustomer(workspaceID int64, digest string, body []byte) (redacted []byte, remaining []string, ok bool) {
	var delivery v1.BusinessEvents
	if err := (proto.UnmarshalOptions{DiscardUnknown: true}).Unmarshal(body, &delivery); err != nil {
		return nil, nil, false
	}
	for i, operation := range delivery.GetOperations() {
		order := operation.GetOrder()
		if customer, named := ordercustomer.Of(workspaceID, order.GetEmail()); named && customer == digest {
			order.Email = ""
			delivery.Operations[i] = &v1.EventSourceResult{Operation: &v1.EventSourceResult_Order{Order: order}}
		}
	}
	out, err := proto.MarshalOptions{Deterministic: true}.Marshal(&delivery)
	return out, orderCustomerDigests(workspaceID, delivery.GetOperations()), err == nil
}
