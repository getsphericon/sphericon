package businesseventdeliveries

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/ent"
)

const (
	notificationKey      = "reference:"
	orderNotificationKey = "reference:paid:"
)

func isNotification(key string) bool { return strings.HasPrefix(key, notificationKey) }

// ResolvesOrders reports whether the Notification reference kept under key may resolve to orders: its Connection is
// bound to a stable account.
func ResolvesOrders(key string) bool { return strings.HasPrefix(key, orderNotificationKey) }

// DeliveryKind is a safe label for an inbox delivery. The key itself remains private.
func DeliveryKind(event *ent.BusinessEventDelivery) string {
	if strings.HasPrefix(event.DeliveryKey, "paid:") {
		return "order.paid"
	}
	if isNotification(event.DeliveryKey) {
		return "notification_reference"
	}
	return "business_event"
}

// Key identifies a delivery of a Connection for its receiving address, by the service's id of it and, for an order,
// by its facts. A delivery of a Notification reference holds one and is identified by the reference's id, so that a
// reference repeated in another batch is the same delivery. DeliveryKind reads what Key writes.
func Key(receivingKey string, delivery *v1.BusinessEvents, body []byte, hasOrder, allowOrder bool) string {
	id := delivery.GetDeliveryId()
	references := delivery.GetNotificationReferences()
	if len(references) != 0 {
		id = references[0].GetDeliveryId()
	}
	digest := sha256.New()
	_, _ = digest.Write([]byte(receivingKey))
	_, _ = digest.Write([]byte{0})
	_, _ = digest.Write([]byte(id))
	if hasOrder {
		// An order delivery ID may be unsigned. Changed facts still reach financial conflict detection.
		_, _ = digest.Write([]byte{0})
		_, _ = digest.Write(body)
	}
	key := hex.EncodeToString(digest.Sum(nil))
	switch {
	case hasOrder:
		key = "paid:" + key
	case len(references) != 0 && allowOrder:
		key = orderNotificationKey + key
	case len(references) != 0:
		key = notificationKey + key
	}
	return key
}
