package callbackinterpretation_test

import (
	"net/http"
	"testing"

	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	entsuppression "github.com/getsphericon/sphericon/ent/suppression"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/deliverystate"
	"github.com/getsphericon/sphericon/internal/vocabulary/suppressionfact"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// Delivery reports reach the message they name (ADR 0079): a delivered report stamps it and
// records sms.delivered, an undelivered one stamps it with the Provider's error code and records
// sms.undelivered. A message moves only forward: its first final report stays, and a report of
// another message, or of a status on the way, changes nothing.

// sentText is the text to ContactTexter the Provider accepted through Acme's account (OutboundTexterSms),
// as the Provider received it, and its Outbound message.
func sentText(t *testing.T, env *testhelper.TestEnv) (testhelper.Text, *ent.OutboundMessage) {
	t.Helper()
	account := env.SMSSender(fixtures.IntegrationAcmeSmsID, fixtures.IntegrationAcmeSmsIngestKey)
	msg := env.Unscoped.OutboundMessage.GetX(t.Context(), fixtures.OutboundTexterSmsID)
	text := testhelper.Text{ID: lo.FromPtr(msg.ProviderMessageID), To: msg.Destination, HookURL: account.HookURL}
	return text, msg
}

// report posts a status callback of the message and requires the hook to take it.
func report(t *testing.T, env *testhelper.TestEnv, msg testhelper.Text, reported testhelper.TextReport) {
	t.Helper()
	res := env.ReportText(t, msg, reported)
	require.Equal(t, http.StatusOK, res.Code, res.Body.String())
}

func TestADeliveredReportStampsTheTextAndRecordsSmsDelivered(t *testing.T) {
	env := testhelper.Setup(t)
	text, msg := sentText(t, env)

	report(t, env, text, testhelper.TextDelivered)
	report(t, env, text, testhelper.TextDelivered)

	got := env.Unscoped.OutboundMessage.GetX(t.Context(), msg.ID)
	assert.NotNil(t, got.DeliveredAt)
	assert.Nil(t, got.UndeliveredAt)
	// A redelivered report records nothing more.
	env.QueuedOne(t, systemevent.MessageDelivered, map[string]any{
		"contactId": fixtures.ContactTexterID, "outboundMessageId": msg.ID, "integrationId": fixtures.IntegrationAcmeSmsID,
		"destination": fixtures.ContactTexterPhone,
	})
	undelivered := env.QueuedMatching(t, systemevent.MessageUndelivered, nil)
	assert.Empty(t, undelivered)
}

func TestAnUndeliveredReportStampsTheTextWithTheErrorCodeAndRecordsSmsUndelivered(t *testing.T) {
	env := testhelper.Setup(t)
	text, msg := sentText(t, env)

	report(t, env, text, testhelper.TextUndelivered(integrationv1.FailureKind_FAILURE_KIND_AMBIGUOUS, "30003"))

	got := env.Unscoped.OutboundMessage.GetX(t.Context(), msg.ID)
	assert.NotNil(t, got.UndeliveredAt)
	assert.Equal(t, "30003", lo.FromPtr(got.UndeliveredCode))
	assert.Nil(t, got.DeliveredAt)
	assert.Equal(t, deliverystate.Sent, got.DeliveryState, "the Provider accepted it: it stays Sent")
	env.QueuedOne(t, systemevent.MessageUndelivered, map[string]any{
		"contactId": fixtures.ContactTexterID, "outboundMessageId": msg.ID, "errorCode": "30003",
	})
	delivered := env.QueuedMatching(t, systemevent.MessageDelivered, nil)
	assert.Empty(t, delivered)
	suppressions := env.Unscoped.Suppression.Query().Where(entsuppression.WorkspaceID(fixtures.AcmeID), entsuppression.ChannelEQ(channels.SMS), entsuppression.Destination(fixtures.ContactTexterPhone)).IDsX(t.Context())
	assert.Empty(t, suppressions, "an unreachable handset is no dead number")
}

// Reports arrive out of order: a status on the way after the final one, or the other final one
// after it, preserves the first final state and records distinct final observations.
func TestAReportNeverMovesATextBackwards(t *testing.T) {
	delivered := finalState{Delivered: true}
	undelivered := finalState{Undelivered: true, Code: "30008"}
	var onTheWay testhelper.TextReport
	undeliverable := testhelper.TextUndelivered(integrationv1.FailureKind_FAILURE_KIND_AMBIGUOUS, "30008")
	cases := map[string]struct {
		first, then testhelper.TextReport
		want        finalState
		actions     []string
	}{
		"on the way after delivered":   {first: testhelper.TextDelivered, then: onTheWay, want: delivered, actions: []string{systemevent.MessageDelivered}},
		"undelivered after delivered":  {first: testhelper.TextDelivered, then: undeliverable, want: delivered, actions: []string{systemevent.MessageDelivered, systemevent.MessageUndelivered}},
		"delivered after undelivered":  {first: undeliverable, then: testhelper.TextDelivered, want: undelivered, actions: []string{systemevent.MessageUndelivered, systemevent.MessageDelivered}},
		"on the way after undelivered": {first: undeliverable, then: onTheWay, want: undelivered, actions: []string{systemevent.MessageUndelivered}},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			text, msg := sentText(t, env)
			report(t, env, text, c.first)

			report(t, env, text, c.then)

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
	text, msg := sentText(t, env)
	stranger := text
	stranger.ID = "SM00000000000000000000000000000000"

	report(t, env, stranger, testhelper.TextDelivered)
	report(t, env, stranger, testhelper.TextUndelivered(integrationv1.FailureKind_FAILURE_KIND_DEAD_NUMBER, "30005"))

	got := env.Unscoped.OutboundMessage.GetX(t.Context(), msg.ID)
	assert.Nil(t, got.DeliveredAt)
	assert.Nil(t, got.UndeliveredAt)
	reports := env.QueuedEnvelopes(t, systemevent.MessageDelivered, systemevent.MessageUndelivered)
	assert.Empty(t, reports)
	suppressions := env.Unscoped.Suppression.Query().Where(entsuppression.WorkspaceID(fixtures.AcmeID), entsuppression.ChannelEQ(channels.SMS), entsuppression.Destination(fixtures.ContactTexterPhone)).IDsX(t.Context())
	assert.Empty(t, suppressions)
}

// An undelivered report saying the number reaches no handset suppresses the
// number like a hard bounce, as the same answer at send time does.
func TestAnUndeliveredReportOfADeadNumberSuppressesIt(t *testing.T) {
	env := testhelper.Setup(t)
	text, _ := sentText(t, env)

	report(t, env, text, testhelper.TextUndelivered(integrationv1.FailureKind_FAILURE_KIND_DEAD_NUMBER, "30005"))

	suppressed := env.Unscoped.Suppression.Query().Where(entsuppression.WorkspaceID(fixtures.AcmeID), entsuppression.ChannelEQ(channels.SMS), entsuppression.Destination(fixtures.ContactTexterPhone)).OnlyX(t.Context())
	assert.Equal(t, fixtures.ContactTexterPhone, suppressed.Destination)
	assert.Equal(t, suppressionfact.Bounce, suppressed.Reason)
	assert.Equal(t, int64(fixtures.ContactTexterID), lo.FromPtr(suppressed.ContactID))
	env.QueuedOne(t, systemevent.MessageUndelivered, map[string]any{"errorCode": "30005"})
}

// The kind of failure the adapter reads is the refusal the report records, as it is at send time: a
// number that reaches no handset is a dead number, a text the carrier filtered is refused for its
// content, and any other is no refusal the app knows.
func TestAnUndeliveredReportRecordsTheRefusalItsFailureMeans(t *testing.T) {
	for reason, kind := range map[string]integrationv1.FailureKind{
		"dead_number": integrationv1.FailureKind_FAILURE_KIND_DEAD_NUMBER,
		"content":     integrationv1.FailureKind_FAILURE_KIND_CONTENT,
		"unknown":     integrationv1.FailureKind_FAILURE_KIND_AMBIGUOUS,
	} {
		t.Run(reason, func(t *testing.T) {
			env := testhelper.Setup(t)
			text, msg := sentText(t, env)

			report(t, env, text, testhelper.TextUndelivered(kind, "30003"))

			env.QueuedOne(t, systemevent.MessageUndelivered, map[string]any{
				"outboundMessageId": msg.ID, "errorCode": "30003", "reason": reason,
			})
		})
	}
}
