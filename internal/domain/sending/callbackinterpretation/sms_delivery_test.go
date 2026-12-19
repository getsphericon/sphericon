package callbackinterpretation_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	entsuppression "github.com/getsphericon/sphericon/ent/suppression"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/messaging/twilio/twiliotest"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/deliverystate"
	"github.com/getsphericon/sphericon/internal/vocabulary/suppressionfact"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// Twilio's delivery reports reach the message they name (ADR 0079): a delivered report stamps it and
// records sms.delivered, an undelivered or failed one stamps it with Twilio's error code and records
// sms.undelivered. A message moves only forward: its first final report stays, and a report of
// another message, or of a status on the way, changes nothing.

// sentText is the text to ContactTexter Twilio accepted through Acme's account (OutboundTexterSms),
// as Twilio received it, and its Outbound message.
func sentText(t *testing.T, env *testhelper.TestEnv) (testhelper.TwilioAccount, twiliotest.Message, *ent.OutboundMessage) {
	t.Helper()
	account := env.AcmeTwilio(t)
	msg := env.Unscoped.OutboundMessage.GetX(t.Context(), fixtures.OutboundTexterSmsID)
	text := twiliotest.Message{
		Account: account.Account.SID, SID: lo.FromPtr(msg.ProviderMessageID), To: msg.Destination,
		From: testhelper.TwilioNumber, StatusCallback: account.Integration.HookUrl,
	}
	return account, text, msg
}

// report posts a status callback of the message and requires the hook to take it.
func report(t *testing.T, env *testhelper.TestEnv, account testhelper.TwilioAccount, msg twiliotest.Message, status, code string) {
	t.Helper()
	res := env.ReportTwilioStatus(t, account, msg, status, code)
	require.Equal(t, http.StatusOK, res.Code, res.Body.String())
}

func TestADeliveredReportStampsTheTextAndRecordsSmsDelivered(t *testing.T) {
	env := testhelper.Setup(t)
	account, text, msg := sentText(t, env)

	report(t, env, account, text, "delivered", "")
	report(t, env, account, text, "delivered", "")

	got := env.Unscoped.OutboundMessage.GetX(t.Context(), msg.ID)
	assert.NotNil(t, got.DeliveredAt)
	assert.Nil(t, got.UndeliveredAt)
	// A redelivered report records nothing more.
	env.QueuedOne(t, systemevent.MessageDelivered, map[string]any{
		"contactId": fixtures.ContactTexterID, "outboundMessageId": msg.ID, "integrationId": account.Integration.ID,
		"destination": fixtures.ContactTexterPhone,
	})
	undelivered := env.QueuedMatching(t, systemevent.MessageUndelivered, nil)
	assert.Empty(t, undelivered)
}

func TestAnUndeliveredOrFailedReportStampsTheTextWithTheErrorCodeAndRecordsSmsUndelivered(t *testing.T) {
	for _, status := range []string{"undelivered", "failed"} {
		t.Run(status, func(t *testing.T) {
			env := testhelper.Setup(t)
			account, text, msg := sentText(t, env)

			report(t, env, account, text, status, "30003")

			got := env.Unscoped.OutboundMessage.GetX(t.Context(), msg.ID)
			assert.NotNil(t, got.UndeliveredAt)
			assert.Equal(t, "30003", lo.FromPtr(got.UndeliveredCode))
			assert.Nil(t, got.DeliveredAt)
			assert.Equal(t, deliverystate.Sent, got.DeliveryState, "Twilio accepted it: it stays Sent")
			env.QueuedOne(t, systemevent.MessageUndelivered, map[string]any{
				"contactId": fixtures.ContactTexterID, "outboundMessageId": msg.ID, "errorCode": "30003",
			})
			delivered := env.QueuedMatching(t, systemevent.MessageDelivered, nil)
			assert.Empty(t, delivered)
			suppressions := env.Unscoped.Suppression.Query().Where(entsuppression.WorkspaceID(fixtures.AcmeID), entsuppression.ChannelEQ(channels.SMS), entsuppression.Destination(fixtures.ContactTexterPhone)).IDsX(t.Context())
			assert.Empty(t, suppressions, "an unreachable handset is no dead number")
		})
	}
}

// Reports arrive out of order: a status on the way after the final one, or the other final one
// after it, preserves the first final state and records distinct final observations.
func TestAReportNeverMovesATextBackwards(t *testing.T) {
	delivered := finalState{Delivered: true}
	undelivered := finalState{Undelivered: true, Code: "30008"}
	cases := map[string]struct {
		first, firstCode, then, thenCode string
		want                             finalState
		actions                          []string
	}{
		"sent after delivered":        {first: "delivered", then: "sent", want: delivered, actions: []string{systemevent.MessageDelivered}},
		"undelivered after delivered": {first: "delivered", then: "undelivered", thenCode: "30003", want: delivered, actions: []string{systemevent.MessageDelivered, systemevent.MessageUndelivered}},
		"delivered after undelivered": {first: "undelivered", firstCode: "30008", then: "delivered", want: undelivered, actions: []string{systemevent.MessageUndelivered, systemevent.MessageDelivered}},
		"sending after undelivered":   {first: "undelivered", firstCode: "30008", then: "sending", want: undelivered, actions: []string{systemevent.MessageUndelivered}},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			account, text, msg := sentText(t, env)
			report(t, env, account, text, c.first, c.firstCode)

			report(t, env, account, text, c.then, c.thenCode)

			got := env.Unscoped.OutboundMessage.GetX(t.Context(), msg.ID)
			state := finalState{Delivered: got.DeliveredAt != nil, Undelivered: got.UndeliveredAt != nil, Code: lo.FromPtr(got.UndeliveredCode)}
			assert.Equal(t, c.want, state)
			reports := env.QueuedEnvelopes(t, systemevent.MessageDelivered, systemevent.MessageUndelivered)
			names := lo.Map(reports, func(e events.Envelope, _ int) string { return e.Name })
			assert.Equal(t, c.actions, names)
		})
	}
}

// finalState is where a text's delivery reports left it: delivered, or undelivered with a code.
type finalState struct {
	Delivered, Undelivered bool
	Code                   string
}

func TestAReportOfAnUnknownTextChangesNothing(t *testing.T) {
	env := testhelper.Setup(t)
	account, text, msg := sentText(t, env)
	stranger := text
	stranger.SID = "SM00000000000000000000000000000000"

	report(t, env, account, stranger, "delivered", "")
	report(t, env, account, stranger, "undelivered", "30005")

	got := env.Unscoped.OutboundMessage.GetX(t.Context(), msg.ID)
	assert.Nil(t, got.DeliveredAt)
	assert.Nil(t, got.UndeliveredAt)
	reports := env.QueuedEnvelopes(t, systemevent.MessageDelivered, systemevent.MessageUndelivered)
	assert.Empty(t, reports)
	suppressions := env.Unscoped.Suppression.Query().Where(entsuppression.WorkspaceID(fixtures.AcmeID), entsuppression.ChannelEQ(channels.SMS), entsuppression.Destination(fixtures.ContactTexterPhone)).IDsX(t.Context())
	assert.Empty(t, suppressions)
}

// An undelivered report saying the number reaches no handset (Twilio's 30005, 30006) suppresses the
// number like a hard bounce, as the same answer at send time does.
func TestAnUndeliveredReportOfADeadNumberSuppressesIt(t *testing.T) {
	for _, code := range []string{"30005", "30006"} {
		t.Run(code, func(t *testing.T) {
			env := testhelper.Setup(t)
			account, text, _ := sentText(t, env)

			report(t, env, account, text, "undelivered", code)

			suppressed := env.Unscoped.Suppression.Query().Where(entsuppression.WorkspaceID(fixtures.AcmeID), entsuppression.ChannelEQ(channels.SMS), entsuppression.Destination(fixtures.ContactTexterPhone)).OnlyX(t.Context())
			assert.Equal(t, fixtures.ContactTexterPhone, suppressed.Destination)
			assert.Equal(t, suppressionfact.Bounce, suppressed.Reason)
			assert.Equal(t, int64(fixtures.ContactTexterID), lo.FromPtr(suppressed.ContactID))
			env.QueuedOne(t, systemevent.MessageUndelivered, map[string]any{"errorCode": code})
		})
	}
}

// Twilio's error code is read into the refusal the report records, as it is at send time: a number
// that reaches no handset is a dead number, a text the carrier filtered is refused for its content,
// and any other code is no refusal the app knows.
func TestAnUndeliveredReportRecordsTheRefusalItsErrorCodeMeans(t *testing.T) {
	for code, reason := range map[string]string{"30005": "dead_number", "30007": "content", "30003": "unknown"} {
		t.Run(code, func(t *testing.T) {
			env := testhelper.Setup(t)
			account, text, msg := sentText(t, env)

			report(t, env, account, text, "undelivered", code)

			env.QueuedOne(t, systemevent.MessageUndelivered, map[string]any{
				"outboundMessageId": msg.ID, "errorCode": code, "reason": reason,
			})
		})
	}
}
