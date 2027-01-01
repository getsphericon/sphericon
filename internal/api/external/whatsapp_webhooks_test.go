package external_test

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	externalapi "github.com/getsphericon/sphericon/gen/external"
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
	return webhookJSON(map[string]any{
		"object": "whatsapp_business_account",
		"entry": []any{map[string]any{"id": "2000000001", "changes": []any{map[string]any{"field": "messages", "value": lo.Assign(map[string]any{
			"messaging_product": "whatsapp", "metadata": map[string]any{"phone_number_id": firstWhatsAppNumber},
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

func (e whatsAppEnv) deliver(t *testing.T, body string) int {
	t.Helper()
	hook := e.integration(t, e.first).HookURL
	return e.PostMetaWebhook(t, hook, testhelper.MetaAppSecret, body).Code
}

func actionsOf(rows []*ent.Event) []string {
	out := make([]string, 0, len(rows))
	for _, row := range rows {
		out = append(out, row.Action)
	}
	return out
}

func TestExternalWhatsAppStatusesStampTheMessage(t *testing.T) {
	env := confirmedWhatsApp(t)
	sent := env.send(t, "one", env.first, plainTemplate())

	reports := []string{statusWebhook("wamid.fixture-1", "delivered", nil), statusWebhook("wamid.fixture-1", "read", nil)}
	codes := []int{env.deliver(t, reports[0]), env.deliver(t, reports[1])}
	message, err := env.Unscoped.OutboundMessage.Get(t.Context(), sent.MessageID)
	require.NoError(t, err)
	repeated := []int{env.deliver(t, reports[0]), env.deliver(t, reports[1])}
	ofMessage := map[string]any{events.OutboundMessageIDProperty: sent.MessageID}
	delivered := env.QueuedOne(t, systemevent.MessageDelivered, ofMessage)
	read := env.QueuedOne(t, systemevent.WhatsappRead, ofMessage)

	assert.Equal(t, []int{http.StatusOK, http.StatusOK}, codes)
	assert.Equal(t, codes, repeated)
	assert.NotNil(t, message.DeliveredAt)
	assert.NotNil(t, message.ReadAt)
	assert.NotEmpty(t, delivered)
	assert.NotEmpty(t, read)
}

func TestExternalWhatsAppAFailedStatusIsUndeliveredWithMetasCode(t *testing.T) {
	env := confirmedWhatsApp(t)
	sent := env.send(t, "one", env.first, plainTemplate())

	failed := statusWebhook("wamid.fixture-1", "failed", metaError(131050, "stopped"))

	code := env.deliver(t, failed)
	repeated := env.deliver(t, failed)

	message, err := env.Unscoped.OutboundMessage.Get(t.Context(), sent.MessageID)
	require.NoError(t, err)
	undelivered := env.QueuedOne(t, systemevent.MessageUndelivered, map[string]any{"errorCode": "131050"})
	stopped := env.QueuedOne(t, systemevent.WhatsappUnsubscribed, map[string]any{"via": events.UnsubscribedByRefusedSend})
	assert.Equal(t, []int{http.StatusOK, http.StatusOK}, []int{code, repeated})
	assert.NotNil(t, message.UndeliveredAt)
	assert.NotEmpty(t, undelivered)
	assert.NotEmpty(t, stopped)
}

// A refusal Meta reports after it took the message holds what the same refusal of a send holds.
func TestExternalWhatsAppAFailedStatusHoldsWhatItConcerns(t *testing.T) {
	env := confirmedWhatsApp(t)
	env.send(t, "locked", env.first, plainTemplate())
	env.send(t, "token", env.first, plainTemplate())

	lockedCode := env.deliver(t, statusWebhook("wamid.fixture-1", "failed", metaError(131031, "locked")))
	lockedFirst, lockedSecond := env.integration(t, env.first), env.integration(t, env.second)
	tokenCode := env.deliver(t, statusWebhook("wamid.fixture-2", "failed", metaError(190, "expired")))
	second := env.integration(t, env.second)

	assert.Equal(t, []int{http.StatusOK, http.StatusOK}, []int{lockedCode, tokenCode})
	refused := externalapi.NewNilHoldReason(externalapi.HoldReasonProviderRefused)
	assert.Equal(t, refused, lockedFirst.SenderHold)
	assert.True(t, lockedFirst.ConnectionHold.IsNull())
	assert.True(t, lockedSecond.SenderHold.IsNull())
	assert.True(t, lockedSecond.ConnectionHold.IsNull())
	assert.Equal(t, refused, second.ConnectionHold)
}

// The Owners are told of a refusal a status reports as of one a send meets (ADR 0327): of the
// Integration, then of the Connection, and nothing more for a status Meta delivers again.
func TestExternalWhatsAppAFailedStatusTellsTheOwnersOnce(t *testing.T) {
	env := confirmedWhatsApp(t)
	env.send(t, "locked", env.first, plainTemplate())
	env.send(t, "token", env.first, plainTemplate())
	first := env.integration(t, env.first).Name
	locked := statusWebhook("wamid.fixture-1", "failed", metaError(131031, "locked"))
	token := statusWebhook("wamid.fixture-2", "failed", metaError(190, "expired"))
	connection, err := env.DB.Scoped(fixtures.AcmeID).Connection().Get(t.Context(), testhelper.Key(env.connection))
	require.NoError(t, err)

	lockedCode := env.deliver(t, locked)
	env.PerformEnqueuedJobs(t)
	tokenCode := env.deliver(t, token)
	env.PerformEnqueuedJobs(t)
	again := []int{env.deliver(t, locked), env.deliver(t, token)}
	env.PerformEnqueuedJobs(t)

	assert.Equal(t, []int{http.StatusOK, http.StatusOK}, []int{lockedCode, tokenCode})
	assert.Equal(t, []int{http.StatusOK, http.StatusOK}, again)
	told := lo.FilterMap(env.SystemMail.Messages(), func(m messaging.EmailMessage, _ int) (string, bool) {
		return m.Subject, strings.Contains(m.Subject, "stopped sending")
	})
	assert.Equal(t, []string{
		"Action required: the sender " + first + " stopped sending in Acme",
		"Action required: " + connection.Name + " stopped sending in Acme",
	}, told)
}

func TestExternalWhatsAppRefusesABadSignature(t *testing.T) {
	env := confirmedWhatsApp(t)
	sent := env.send(t, "one", env.first, plainTemplate())
	hook := env.integration(t, env.first).HookURL

	res := env.PostMetaWebhook(t, hook, "another-secret", statusWebhook("wamid.fixture-1", "delivered", nil))

	message, err := env.Unscoped.OutboundMessage.Get(t.Context(), sent.MessageID)
	require.NoError(t, err)
	assert.Equal(t, http.StatusForbidden, res.Code)
	assert.Nil(t, message.DeliveredAt)
}

func TestExternalWhatsAppStopAndStartChangeTheConsent(t *testing.T) {
	button := messageFrom(map[string]any{
		"from": whatsAppRecipient[1:], "id": "wamid.button", "timestamp": inMinutes(1), "type": "button",
		"button": map[string]any{"payload": "Stop promotions", "text": "Stop promotions"},
	})
	for name, stop := range map[string]struct{ body, via string }{
		"the STOP keyword":   {textWebhook("wamid.stop", "Stop", inMinutes(1)), events.UnsubscribedByKeyword},
		"the opt-out button": {button, events.UnsubscribedByButton},
	} {
		t.Run(name, func(t *testing.T) {
			env := confirmedWhatsApp(t)

			stopCode := env.deliver(t, stop.body)
			optedOut := env.StoredEvents(t, systemevent.WhatsappUnsubscribed)
			startCode := env.deliver(t, textWebhook("wamid.start", "UNSTOP", inMinutes(2)))
			returned := actionsOf(env.StoredEvents(t, systemevent.WhatsappConfirmed, systemevent.WhatsappResubscribed))

			assert.Equal(t, []int{http.StatusOK, http.StatusOK}, []int{stopCode, startCode})
			require.NotEmpty(t, optedOut)
			assert.Equal(t, stop.via, optedOut[0].Properties[events.ViaProperty])
			assert.Contains(t, returned, systemevent.WhatsappConfirmed)
			assert.Contains(t, returned, systemevent.WhatsappResubscribed)
		})
	}
}

func TestExternalWhatsAppRecordsAReplyOfAKnownNumberOnly(t *testing.T) {
	env := confirmedWhatsApp(t)
	stranger := messageFrom(map[string]any{
		"from": "13125550000", "id": "wamid.stranger", "timestamp": inMinutes(1), "type": "text", "text": map[string]any{"body": "Who is this?"},
	})
	before, err := env.Unscoped.Contact.Query().IDs(t.Context())
	require.NoError(t, err)

	codes := []int{env.deliver(t, stranger), env.deliver(t, textWebhook("wamid.reply", "Yes please", inMinutes(1)))}

	after, err := env.Unscoped.Contact.Query().IDs(t.Context())
	require.NoError(t, err)
	received := env.StoredEvents(t, systemevent.WhatsappReceived)
	assert.Equal(t, []int{http.StatusOK, http.StatusOK}, codes)
	assert.ElementsMatch(t, before, after)
	require.NotEmpty(t, received)
	assert.Equal(t, []any{"Yes please"}, []any{received[0].Properties["text"]})
	assert.Equal(t, int64(fixtures.ContactTexterID), *received[0].ContactID)
}

// An unreadable part is lost: Meta would only send the same body again.
func TestExternalWhatsAppAppliesTheReadablePartOfAWebhook(t *testing.T) {
	env := confirmedWhatsApp(t)
	body := messagesWebhook(map[string]any{
		"statuses": []any{map[string]any{"id": "wamid.other", "status": "delivered", "timestamp": "soon"}},
		"messages": []any{map[string]any{
			"from": whatsAppRecipient[1:], "id": "wamid.readable", "timestamp": inMinutes(1), "type": "text", "text": map[string]any{"body": "Hi"},
		}},
	})
	logged := captureLog(t)

	code := env.deliver(t, body)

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
	env := confirmedWhatsApp(t)
	env.send(t, "one", env.first, plainTemplate())

	startCode := env.deliver(t, textWebhook("wamid.start", "START", inMinutes(1)))
	lateCode := env.deliver(t, statusWebhook("wamid.fixture-1", "failed", metaError(131050, "stopped")))

	stopped := env.StoredEvents(t, systemevent.WhatsappUnsubscribed)
	assert.Equal(t, []int{http.StatusOK, http.StatusOK}, []int{startCode, lateCode})
	assert.Empty(t, stopped)
}
