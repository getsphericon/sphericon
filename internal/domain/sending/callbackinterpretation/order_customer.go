package callbackinterpretation

import (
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
