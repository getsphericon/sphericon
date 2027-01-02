package external_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connectionproviderstate"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/integrationproviderstate"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// inMinutes is a webhook's timestamp minutes from now: an observation is ordered after the consent
// the test recorded just before.
func inMinutes(minutes int) string {
	return strconv.FormatInt(time.Now().Add(time.Duration(minutes)*time.Minute).Unix(), 10)
}

// webhookJSON is a provider's webhook as Meta writes it.
func webhookJSON(v any) string { return string(lo.Must(json.Marshal(v))) }

// messagesWebhook is a `messages` webhook of the first number holding the value's members.
func messagesWebhook(members map[string]any) string {
	return messagesWebhookOf(chatFirstNumber, members)
}

// messagesWebhookOf is messagesWebhook of the business number.
func messagesWebhookOf(number string, members map[string]any) string {
	return webhookJSON(map[string]any{
		"object": "whatsapp_business_account",
		"entry": []any{map[string]any{"id": "2000000001", "changes": []any{map[string]any{"field": "messages", "value": lo.Assign(map[string]any{
			"messaging_product": "whatsapp", "metadata": map[string]any{"phone_number_id": number},
		}, members)}}}},
	})
}

// messageFrom is a webhook of the one message given.
func messageFrom(message map[string]any) string {
	return messagesWebhook(map[string]any{"messages": []any{message}})
}

// metaError is the members of a failed status that name its cause.
func metaError(code int, title string) map[string]any {
	return map[string]any{"errors": []any{map[string]any{"code": code, "title": title}}}
}

// statusWebhook is a webhook of one status of the message id, with the extra members given.
func statusWebhook(id, status string, extra map[string]any) string {
	return messagesWebhook(map[string]any{"statuses": []any{lo.Assign(map[string]any{
		"id": id, "status": status, "timestamp": inMinutes(1), "recipient_id": whatsAppRecipient[1:],
	}, extra)}})
}

func textWebhook(id, text, at string) string {
	return messageFrom(map[string]any{
		"from": whatsAppRecipient[1:], "id": id, "timestamp": at, "type": "text", "text": map[string]any{"body": text},
	})
}

func actionsOf(rows []*ent.Event) []string {
	out := make([]string, 0, len(rows))
	for _, row := range rows {
		out = append(out, row.Action)
	}
	return out
}

// fixtureRefusals is after every refusal the fixtures hold.
var fixtureRefusals = time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)

// refusalsHeld are the senders and accounts of Chatline that Meta refused since the fixtures' day.
func (e whatsAppEnv) refusalsHeld(t *testing.T) []string {
	t.Helper()
	senders, err := e.Unscoped.IntegrationProviderState.Query().
		Where(integrationproviderstate.WorkspaceID(e.workspace), integrationproviderstate.ProviderRefusedAtGT(fixtureRefusals)).All(t.Context())
	require.NoError(t, err)
	accounts, err := e.Unscoped.ConnectionProviderState.Query().
		Where(connectionproviderstate.WorkspaceID(e.workspace), connectionproviderstate.ProviderRefusedAtGT(fixtureRefusals)).All(t.Context())
	require.NoError(t, err)
	return slices.Concat(
		lo.Map(senders, func(s *ent.IntegrationProviderState, _ int) string {
			return "sender " + strconv.FormatInt(s.IntegrationID, 10)
		}),
		lo.Map(accounts, func(c *ent.ConnectionProviderState, _ int) string {
			return "account " + strconv.FormatInt(c.ConnectionID, 10)
		}))
}

// queuedOf are the names of the queued messages of those named that hold every member of match.
func queuedOf(t *testing.T, env whatsAppEnv, match map[string]any, names ...string) []string {
	t.Helper()
	return lo.FlatMap(names, func(name string, _ int) []string {
		return lo.Map(env.QueuedMatching(t, name, match), func(testhelper.QueuedMessage, int) string { return name })
	})
}

// A status stamps the message it is about and announces it.
func TestExternalWhatsAppADeliveryStatusStampsTheMessage(t *testing.T) {
	for name, tc := range map[string]struct {
		providerID, status string
		message            int64
		read               bool
		// keptDelivery is a delivery time the message had before the status and still has.
		keptDelivery bool
		announced    string
	}{
		"delivered": {
			providerID: "wamid.chat-1", status: "delivered", message: fixtures.OutboundMessageChatlineSentID,
			announced: systemevent.MessageDelivered,
		},
		"read": {
			providerID: "wamid.chat-11", status: "read", message: fixtures.OutboundMessageChatlineDeliveredUnreadID,
			read: true, keptDelivery: true, announced: systemevent.WhatsappRead,
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := chatline(t)

			code := env.post(t, statusWebhook(tc.providerID, tc.status, nil))

			message, err := env.Unscoped.OutboundMessage.Get(t.Context(), tc.message)
			require.NoError(t, err)
			announced := queuedOf(t, env, map[string]any{events.OutboundMessageIDProperty: tc.message},
				systemevent.MessageDelivered, systemevent.WhatsappRead)
			assert.Equal(t, http.StatusOK, code)
			require.NotNil(t, message.DeliveredAt)
			fixtureDelivery := time.Date(2026, 3, 1, 10, 0, 0, 0, time.UTC)
			assert.Equal(t, tc.keptDelivery, message.DeliveredAt.Equal(fixtureDelivery))
			assert.Equal(t, tc.read, message.ReadAt != nil)
			assert.Equal(t, []string{tc.announced}, announced)
		})
	}
}

// A failed status makes the message undelivered with Meta's code, and a refusal of marketing opts
// the number out.
func TestExternalWhatsAppAFailedStatusIsUndeliveredWithMetasCode(t *testing.T) {
	env := chatline(t)

	code := env.post(t, statusWebhook("wamid.chat-1", "failed", metaError(131050, "stopped")))

	message, err := env.Unscoped.OutboundMessage.Get(t.Context(), fixtures.OutboundMessageChatlineSentID)
	require.NoError(t, err)
	codes := lo.Map(env.QueuedMatching(t, systemevent.MessageUndelivered, nil), func(m testhelper.QueuedMessage, _ int) string {
		return fmt.Sprint(m.Data["errorCode"])
	})
	vias := lo.Map(env.QueuedMatching(t, systemevent.WhatsappUnsubscribed, nil), func(m testhelper.QueuedMessage, _ int) string {
		return fmt.Sprint(m.Data["via"])
	})
	assert.Equal(t, http.StatusOK, code)
	assert.NotNil(t, message.UndeliveredAt)
	assert.Equal(t, []string{"131050"}, codes)
	assert.Equal(t, []string{events.UnsubscribedByRefusedSend}, vias)
}

// request sequence: a status Meta delivers again is announced once, and what keeps the second quiet
// is the job the first queued, which no row holds.
func TestExternalWhatsAppAStatusDeliveredAgainIsAnnouncedOnce(t *testing.T) {
	for name, tc := range map[string]struct {
		status    string
		extra     map[string]any
		announced []string
	}{
		"a delivered status": {status: "delivered", announced: []string{systemevent.MessageDelivered}},
		"a failed status": {status: "failed", extra: metaError(131050, "stopped"), announced: []string{
			systemevent.MessageUndelivered, systemevent.WhatsappUnsubscribed,
		}},
	} {
		t.Run(name, func(t *testing.T) {
			env := chatline(t)
			body := statusWebhook("wamid.chat-1", tc.status, tc.extra)

			codes := []int{env.post(t, body), env.post(t, body)}

			announced := queuedOf(t, env, nil, systemevent.MessageDelivered, systemevent.MessageUndelivered, systemevent.WhatsappUnsubscribed)
			assert.Equal(t, []int{http.StatusOK, http.StatusOK}, codes)
			assert.ElementsMatch(t, tc.announced, announced)
		})
	}
}

// A refusal Meta reports after it took the message holds what the same refusal of a send holds, and
// the Owners are told of it as of one a send meets (ADR 0327).
func TestExternalWhatsAppAFailedStatusHoldsWhatItConcerns(t *testing.T) {
	for name, tc := range map[string]struct {
		code    int
		held    []string
		subject string
	}{
		"a locked number": {131031, []string{"sender 4841001"}, "Action required: the sender First sender stopped sending in Chatline"},
		"a refused token": {190, []string{"account 4841000"}, "Action required: Meta app stopped sending in Chatline"},
	} {
		t.Run(name, func(t *testing.T) {
			env := chatline(t)

			code := env.post(t, statusWebhook("wamid.chat-1", "failed", metaError(tc.code, "refused")))
			env.PerformEnqueuedJobs(t)

			held := env.refusalsHeld(t)
			told := stoppedSendingMail(env)
			assert.Equal(t, http.StatusOK, code)
			assert.Equal(t, tc.held, held)
			assert.Equal(t, []string{tc.subject}, told)
		})
	}
}

// stoppedSendingMail are the subjects of the mail that says a sender or an account stopped sending.
func stoppedSendingMail(env whatsAppEnv) []string {
	return lo.FilterMap(env.SystemMail.Messages(), func(m messaging.EmailMessage, _ int) (string, bool) {
		return m.Subject, strings.Contains(m.Subject, "stopped sending")
	})
}

// A status of a message that is undelivered already holds nothing and tells nobody.
func TestExternalWhatsAppAFailedStatusDeliveredAgainTellsNobody(t *testing.T) {
	env := chatline(t)

	code := env.post(t, statusWebhook("wamid.chat-3", "failed", metaError(131031, "locked")))
	env.PerformEnqueuedJobs(t)

	held, told := env.refusalsHeld(t), stoppedSendingMail(env)
	assert.Equal(t, http.StatusOK, code)
	assert.Empty(t, held)
	assert.Empty(t, told)
}

func TestExternalWhatsAppRefusesABadSignature(t *testing.T) {
	env := chatline(t)

	res := env.PostMetaWebhook(t, env.ingest(fixtures.IntegrationChatlineFirstSenderIngestKey), "another-secret",
		statusWebhook("wamid.chat-1", "delivered", nil))

	message, err := env.Unscoped.OutboundMessage.Get(t.Context(), fixtures.OutboundMessageChatlineSentID)
	require.NoError(t, err)
	announced := queuedOf(t, env, nil, systemevent.MessageDelivered)
	assert.Equal(t, http.StatusForbidden, res.Code)
	assert.Nil(t, message.DeliveredAt)
	assert.Empty(t, announced)
}

func TestExternalWhatsAppAStopOptsTheNumberOut(t *testing.T) {
	button := messageFrom(map[string]any{
		"from": whatsAppRecipient[1:], "id": "wamid.button", "timestamp": inMinutes(1), "type": "button",
		"button": map[string]any{"payload": "Stop promotions", "text": "Stop promotions"},
	})
	for name, stop := range map[string]struct{ body, via string }{
		"the STOP keyword":   {textWebhook("wamid.stop", "Stop", inMinutes(1)), events.UnsubscribedByKeyword},
		"the opt-out button": {button, events.UnsubscribedByButton},
	} {
		t.Run(name, func(t *testing.T) {
			env := chatline(t)

			code := env.post(t, stop.body)

			optedOut := env.StoredEvents(t, systemevent.WhatsappUnsubscribed)
			assert.Equal(t, http.StatusOK, code)
			require.NotEmpty(t, optedOut)
			assert.Equal(t, stop.via, optedOut[0].Properties[events.ViaProperty])
		})
	}
}

func TestExternalWhatsAppAStartBringsTheNumberBack(t *testing.T) {
	env := chatline(t)
	start := messageFrom(map[string]any{
		"from": fixtures.ContactChatlineStoppedPhone[1:], "id": "wamid.start", "timestamp": inMinutes(1), "type": "text",
		"text": map[string]any{"body": "UNSTOP"},
	})

	code := env.post(t, start)

	returned := actionsOf(env.StoredEvents(t, systemevent.WhatsappConfirmed, systemevent.WhatsappResubscribed))
	assert.Equal(t, http.StatusOK, code)
	assert.ElementsMatch(t, []string{systemevent.WhatsappConfirmed, systemevent.WhatsappResubscribed}, returned)
}

// A reply is recorded for the number a Contact holds, and a stranger's creates no Contact.
func TestExternalWhatsAppRecordsAReplyOfAKnownNumberOnly(t *testing.T) {
	stranger := messageFrom(map[string]any{
		"from": "13125550000", "id": "wamid.stranger", "timestamp": inMinutes(1), "type": "text", "text": map[string]any{"body": "Who is this?"},
	})
	for name, tc := range map[string]struct {
		body    string
		replies []string
	}{
		"a Contact's number": {textWebhook("wamid.reply", "Yes please", inMinutes(1)), []string{"4841001 Yes please"}},
		"a stranger's":       {stranger, []string{}},
	} {
		t.Run(name, func(t *testing.T) {
			env := chatline(t)
			contacts := env.Unscoped.Contact.Query().Where(contact.WorkspaceID(env.workspace))
			before, err := contacts.Clone().IDs(t.Context())
			require.NoError(t, err)

			code := env.post(t, tc.body)

			after, err := contacts.IDs(t.Context())
			require.NoError(t, err)
			replies := lo.Map(env.StoredEvents(t, systemevent.WhatsappReceived), func(e *ent.Event, _ int) string {
				return fmt.Sprintf("%d %s", lo.FromPtr(e.ContactID), e.Properties["text"])
			})
			assert.Equal(t, http.StatusOK, code)
			assert.ElementsMatch(t, before, after)
			assert.Equal(t, tc.replies, replies)
		})
	}
}

// An unreadable part is lost: Meta would only send the same body again.
func TestExternalWhatsAppAppliesTheReadablePartOfAWebhook(t *testing.T) {
	env := chatline(t)
	body := messagesWebhook(map[string]any{
		"statuses": []any{map[string]any{"id": "wamid.other", "status": "delivered", "timestamp": "soon"}},
		"messages": []any{map[string]any{
			"from": whatsAppRecipient[1:], "id": "wamid.readable", "timestamp": inMinutes(1), "type": "text", "text": map[string]any{"body": "Hi"},
		}},
	})
	logged := captureLog(t)

	code := env.post(t, body)

	received := env.StoredEvents(t, systemevent.WhatsappReceived)
	assert.Equal(t, http.StatusOK, code)
	require.NotEmpty(t, received)
	assert.Contains(t, logged.String(), "could not be read and is lost")
}

// syncBuffer is what a test's log is written to.
type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

// captureLog collects what the default logger writes during the test.
func captureLog(t *testing.T) *syncBuffer {
	t.Helper()
	out := &syncBuffer{}
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(out, nil)))
	t.Cleanup(func() { slog.SetDefault(previous) })
	return out
}

// Meta redelivers a failed status for days, and it carries no time the app reads.
func TestExternalWhatsAppALateStoppedStatusLeavesANewerStart(t *testing.T) {
	env := chatline(t)

	code := env.post(t, statusWebhook("wamid.chat-8", "failed", metaError(131050, "stopped")))

	stopped := env.StoredEvents(t, systemevent.WhatsappUnsubscribed)
	standing := standingOptOuts(t, env.TestEnv, fixtures.ChatlineID, fixtures.ContactChatlineRestartedPhone)
	assert.Equal(t, http.StatusOK, code)
	assert.Empty(t, stopped)
	assert.Empty(t, standing)
}
