package orders_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The revenue of each message of a set (ADR 0191), zeros included, which a significance test reads
// as it reads an earning message. Lacuna's SMS offer goes to Ada, Bea, Cyd and Dot; Bea follows her
// Short tracked link and orders 20.00, refunded 5.00; Ada follows hers and orders in EUR.
func TestEveryMessageHasItsRevenueAndOneThatEarnedNothingHasZero(t *testing.T) {
	env := testhelper.Setup(t)
	env.LacunaTwilio(t)
	require.NoError(t, env.SendBroadcastThrough(t, env.OutboundModule(), fixtures.BroadcastLacunaSmsOfferID))
	env.FollowTextLink(t, fixtures.ContactLacunaBeaPhone)
	env.ShopOrder(t, fixtures.LacunaID, fixtures.ContactLacunaBeaPhone, "Order Completed",
		map[string]string{"order_id": `"B-1"`, "total": "20.00", "currency": `"USD"`})
	env.ShopOrder(t, fixtures.LacunaID, fixtures.ContactLacunaBeaPhone, "Order Refunded",
		map[string]string{"order_id": `"B-1"`, "total": "5.00", "currency": `"USD"`})
	env.FollowTextLink(t, fixtures.ContactLacunaAdaPhone)
	env.ShopOrder(t, fixtures.LacunaID, fixtures.ContactLacunaAdaPhone, "Order Completed",
		map[string]string{"order_id": `"A-1"`, "total": "30.00", "currency": `"EUR"`})
	s := env.DB.Scoped(fixtures.LacunaID)
	texts := s.OutboundMessage().Query().Where(outboundmessage.BroadcastID(fixtures.BroadcastLacunaSmsOfferID)).
		Order(outboundmessage.ByID()).AllX(t.Context())
	require.Len(t, texts, 4)
	ids := make([]int64, 0, len(texts))
	want := make([]orders.MessageAmount, 0, len(texts))
	for _, m := range texts {
		ids = append(ids, m.ID)
		want = append(want, orders.MessageAmount{MessageID: m.ID, Amount: earnedBy(m.Destination)})
	}

	got, err := testhelper.Module[*orders.Revenues](env).ByMessage(t.Context(), s, ids)

	require.NoError(t, err)
	assert.Equal(t, want, got)
}

// earnedBy is what each texter's message earned in the Reporting currency: Bea's 15.00, no other.
func earnedBy(phone string) int64 {
	return map[string]int64{fixtures.ContactLacunaBeaPhone: 1500}[phone]
}
