package outboundmessages_test

import (
	"testing"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/messaging/twilio/twiliotest"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// outboundIDs is the Outbound message each captured email was sent for, in the order they were
// sent; a Test send, which records no Outbound message, reads as 0.
func outboundIDs(msgs []messaging.EmailMessage) []int64 {
	return lo.Map(msgs, func(m messaging.EmailMessage, _ int) int64 {
		if m.Origin == nil {
			return 0
		}
		return m.Origin.OutboundMessageID
	})
}

// recipients is the To address of each captured email, in the order they were sent.
func recipients(msgs []messaging.EmailMessage) []string {
	return lo.Map(msgs, func(m messaging.EmailMessage, _ int) string { return m.To })
}

// sentFor is the captured emails sent for the Outbound message id, in the order they were sent.
func sentFor(msgs []messaging.EmailMessage, id int64) []messaging.EmailMessage {
	return lo.Filter(msgs, func(m messaging.EmailMessage, _ int) bool {
		return m.Origin != nil && m.Origin.OutboundMessageID == id
	})
}

// textSIDs is the SID Twilio gave each text it was asked for, in the order they were sent.
func textSIDs(msgs []twiliotest.Message) []string {
	return lo.Map(msgs, func(m twiliotest.Message, _ int) string { return m.SID })
}

// providerIDsOf is the provider's id of each of the Outbound messages ids, in the order given.
func providerIDsOf(t *testing.T, env *testhelper.TestEnv, ids ...int64) []string {
	t.Helper()
	rows := env.DB.OutboundMessage.Query().Where(outboundmessage.IDIn(ids...)).AllX(t.Context())
	byID := lo.KeyBy(rows, func(row *ent.OutboundMessage) int64 { return row.ID })
	return lo.Map(ids, func(id int64, _ int) string { return lo.FromPtr(byID[id].ProviderMessageID) })
}
