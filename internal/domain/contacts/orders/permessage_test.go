package orders_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/money"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The revenue of each message of a set (ADR 0191), zeros included, which a significance test reads
// as it reads an earning message. Pennant's refunded SMS offer went to Ada, Bea, Cyd and Dot; Bea
// followed her Short tracked link and ordered 20.00, refunded 5.00; Ada followed hers and ordered in EUR.
func TestEveryMessageHasItsRevenueAndOneThatEarnedNothingHasZero(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.PennantID)
	texts := s.OutboundMessage().Query().Where(outboundmessage.BroadcastID(fixtures.BroadcastPennantRefundedID)).
		Order(outboundmessage.ByID()).AllX(t.Context())
	texted := lo.Map(texts, func(m *ent.OutboundMessage, _ int) string { return m.Destination })
	require.ElementsMatch(t, []string{fixtures.ContactPennantAdaPhone, fixtures.ContactPennantBeaPhone,
		fixtures.ContactPennantCydPhone, fixtures.ContactPennantDotPhone}, texted)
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
func earnedBy(phone string) money.Amount {
	return lo.ValueOr(map[string]money.Amount{fixtures.ContactPennantBeaPhone: testhelper.USD("15.00")}, phone, testhelper.USD("0"))
}
