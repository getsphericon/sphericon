package orders_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The revenue of each message of a set (ADR 0191), zeros included, which a significance test reads
// as it reads an earning message. Lacuna's SMS offer goes to Ada, Bea, Cyd and Dot; Bea follows her
// Short tracked link and orders 20.00, refunded 5.00; Ada follows hers and orders in EUR.
func TestEveryMessageHasItsRevenueAndOneThatEarnedNothingHasZero(t *testing.T) {
	env := testhelper.Setup(t)
	env.LacunaTwilio(t)
	// test writes: the Broadcast send is the step that gives each message the revenue the test reads
	err := env.SendBroadcastThrough(t, testhelper.Module[*outboundmessages.Module](env), fixtures.BroadcastLacunaSmsOfferID)
	require.NoError(t, err)
	env.FollowTextLink(t, fixtures.ContactLacunaBeaPhone)
	// test writes: the order is the event under test: the revenue of the message is read from it
	env.ShopOrder(t, fixtures.LacunaID, fixtures.ContactLacunaBeaPhone, "Order Completed",
		map[string]string{"order_id": `"B-1"`, "total": "20.00", "currency": `"USD"`})
	// test writes: the refund is the event under test: the revenue of the message is read net of it
	env.ShopOrder(t, fixtures.LacunaID, fixtures.ContactLacunaBeaPhone, "Order Refunded",
		map[string]string{"order_id": `"B-1"`, "total": "5.00", "currency": `"USD"`})
	env.FollowTextLink(t, fixtures.ContactLacunaAdaPhone)
	// test writes: the order in another currency is the event under test: the revenue of the message is read converted
	env.ShopOrder(t, fixtures.LacunaID, fixtures.ContactLacunaAdaPhone, "Order Completed",
		map[string]string{"order_id": `"A-1"`, "total": "30.00", "currency": `"EUR"`})
	s := env.DB.Scoped(fixtures.LacunaID)
	texts := s.OutboundMessage().Query().Where(outboundmessage.BroadcastID(fixtures.BroadcastLacunaSmsOfferID)).
		Order(outboundmessage.ByID()).AllX(t.Context())
	texted := lo.Map(texts, func(m *ent.OutboundMessage, _ int) string { return m.Destination })
	require.ElementsMatch(t, []string{fixtures.ContactLacunaAdaPhone, fixtures.ContactLacunaBeaPhone,
		fixtures.ContactLacunaCydPhone, fixtures.ContactLacunaDotPhone}, texted)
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
