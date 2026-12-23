package callbackinterpretation_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// The core Interpreter for `sms` reads an Inbound message (ADR 0254): a reply
// from a number a Contact has is sms.received on that Contact; any other number records nothing.

func TestAReplyFromAKnownNumberIsRecordedAsSmsReceivedOnItsContact(t *testing.T) {
	env := testhelper.Setup(t)
	sms := env.SMSSender(fixtures.IntegrationAcmeSmsID, fixtures.IntegrationAcmeSmsIngestKey)

	posted := env.PostText(t, sms.HookURL, "SM0001", fixtures.ContactTexterPhone, "Is the sale still on?")
	redelivered := env.PostText(t, sms.HookURL, "SM0001", fixtures.ContactTexterPhone, "Is the sale still on?")

	require.Equal(t, http.StatusOK, posted.Code, posted.Body.String())
	require.Equal(t, http.StatusOK, redelivered.Code, redelivered.Body.String())
	got := env.QueuedMessages(t, systemevent.SmsReceived)
	keys := lo.Map(got, func(m testhelper.QueuedMessage, _ int) string { return m.Envelope.DedupKey })
	key := fmt.Sprintf("sms:%s:SM0001", sms.ID)
	require.Equal(t, []string{key}, keys, "a redelivered message carries the same key, so the Event is stored and published once")
	env.QueuedOne(t, systemevent.SmsReceived, map[string]any{
		"contactId": fixtures.ContactTexterID, "integrationId": sms.ID, "text": "Is the sale still on?",
	})
}

// A sender the Provider names in a local format is read with the country it says the sender is in: ContactTexter's
// number, written as a US one.
func TestAReplyFromAKnownNumberInALocalFormatIsRecordedOnItsContact(t *testing.T) {
	env := testhelper.Setup(t)
	sms := env.SMSSender(fixtures.IntegrationAcmeSmsID, fixtures.IntegrationAcmeSmsIngestKey)
	callback := testhelper.InboundText("SM0004", "(415) 555-0810", "See you at 5")
	callback.Reply.GetSmsUpdates().GetUpdates()[0].Country = "US"

	posted := env.PostSMSCallback(t, sms.HookURL, callback)

	require.Equal(t, http.StatusOK, posted.Code, posted.Body.String())
	env.QueuedOne(t, systemevent.SmsReceived, map[string]any{
		"contactId": fixtures.ContactTexterID, "phone": fixtures.ContactTexterPhone, "text": "See you at 5",
	})
}

func TestATextFromAnUnknownNumberCreatesNoContactAndNoEvent(t *testing.T) {
	env := testhelper.Setup(t)
	sms := env.SMSSender(fixtures.IntegrationAcmeSmsID, fixtures.IntegrationAcmeSmsIngestKey)
	contacts := env.Unscoped.Contact.Query().IDsX(t.Context())
	before := lo.Map(env.QueuedEnvelopes(t), func(e events.Envelope, _ int) string { return e.ID })

	stranger := env.PostText(t, sms.HookURL, "SM0002", "+14155550199", "Who is this?")
	notANumber := env.PostText(t, sms.HookURL, "SM0003", "ACMESHOP", "Hello")

	require.Equal(t, http.StatusOK, stranger.Code, stranger.Body.String())
	require.Equal(t, http.StatusOK, notANumber.Code, notANumber.Body.String())
	contactsAfter := env.Unscoped.Contact.Query().IDsX(t.Context())
	assert.ElementsMatch(t, contacts, contactsAfter)
	after := lo.Map(env.QueuedEnvelopes(t), func(e events.Envelope, _ int) string { return e.ID })
	assert.Equal(t, before, after)
}
