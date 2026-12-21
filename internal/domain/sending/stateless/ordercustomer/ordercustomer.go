// Package ordercustomer is the rule of what in a store's order names its customer (ADR 0337): the
// digest by which an unsettled delivery is found from its customer's email, and the order left once
// the customer is gone from it.
package ordercustomer

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"

	"google.golang.org/protobuf/proto"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

// Digest is the digest a delivery keeps of its customer's email while it waits or has failed: the hex
// SHA-256 of the Workspace and the address in its Email case, so the same address digests apart in
// two Workspaces.
func Digest(workspaceID int64, address emailaddress.Address) string {
	sum := sha256.Sum256(fmt.Appendf(nil, "%d:%s", workspaceID, address))
	return hex.EncodeToString(sum[:])
}

// Of is the Digest of the customer of order in the Workspace, and false when the order's email is
// no address: a customer it names nobody could look up by.
func Of(workspaceID int64, order *v1.Order) (string, bool) {
	address, err := emailaddress.Parse(order.GetEmail())
	if err != nil {
		return "", false
	}
	return Digest(workspaceID, address), true
}

// Forget is the normalized order body with every field that names its customer cleared: the email,
// and any field this build does not know, which may name them too. Its lines, amounts and order id
// stay. false means the body does not read, so nothing of it can be kept field by field.
func Forget(body []byte) ([]byte, bool) {
	var order v1.Order
	if err := (proto.UnmarshalOptions{DiscardUnknown: true}).Unmarshal(body, &order); err != nil {
		return nil, false
	}
	order.Email = ""
	out, err := proto.MarshalOptions{Deterministic: true}.Marshal(&order)
	return out, err == nil
}
