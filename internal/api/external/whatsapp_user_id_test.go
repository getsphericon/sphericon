package external_test

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/confirmation"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/unsubscribe"
	"github.com/getsphericon/sphericon/ent/whatsappuserkey"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/webhookendpoints"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/phone"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

const (
	whatsAppUserID    = "US.13491208655302741918"
	whatsAppNewUserID = "US.10230984751029384756"
	whatsAppNewNumber = "+12195555358"
)

// deliveredToUser is the delivered status of the first send, which names the person's user id.
func deliveredToUser(userID string) string {
	return statusWebhook("wamid.fixture-1", "delivered", fmt.Sprintf(`,"recipient_user_id":%q`, userID))
}

// textByUserID is a message that comes without the sender's number (ADR 0155).
func textByUserID(id, userID, text, at string) string {
	return messagesWebhook(fmt.Sprintf(`"messages":[{"from_user_id":%q,"id":%q,"timestamp":%q,"type":"text","text":{"body":%q}}]`,
		userID, id, at, text))
}

// textWithBoth is a message that carries the sender's number and user id.
func textWithBoth(id, number, userID, text, at string) string {
	return messagesWebhook(fmt.Sprintf(`"messages":[{"from":%q,"from_user_id":%q,"id":%q,"timestamp":%q,"type":"text","text":{"body":%q}}]`,
		number[1:], userID, id, at, text))
}

func preferenceByUserID(userID, choice, at string) string {
	return fmt.Sprintf(`{"field":"user_preferences","value":{"messaging_product":"whatsapp","metadata":{"phone_number_id":%q},`+
		`"user_preferences":[{"user_id":%q,"category":"marketing_messages","value":%q,"timestamp":%q}]}}`,
		firstWhatsAppNumber, userID, choice, at)
}

func numberChangedWebhook(id string) string {
	return messagesWebhook(fmt.Sprintf(`"messages":[{"from":%q,"id":%q,"timestamp":%q,"type":"system","system":{`+
		`"type":"user_changed_number","wa_id":%q,"user_id":%q,"previous_user_id":%q}}]`,
		whatsAppRecipient[1:], id, inMinutes(1), whatsAppNewNumber[1:], whatsAppNewUserID, whatsAppUserID))
}

func userIDChangedWebhook(id string) string {
	return messagesWebhook(fmt.Sprintf(`"messages":[{"id":%q,"timestamp":%q,"type":"system","system":{`+
		`"type":"user_changed_user_id","user_id":%q,"previous_user_id":%q}}]`,
		id, inMinutes(1), whatsAppNewUserID, whatsAppUserID))
}

// keyedWhatsApp is confirmedWhatsApp whose recipient's user id is learned from a delivered status.
func keyedWhatsApp(t *testing.T, opts ...testhelper.Option) whatsAppEnv {
	t.Helper()
	env := confirmedWhatsApp(t, opts...)
	env.send(t, "one", env.first, plainTemplate())
	code := env.deliver(t, deliveredToUser(whatsAppUserID))
	require.Equal(t, http.StatusOK, code)
	return env
}

// contactsOf are the Contacts the Events are about, one for each.
func contactsOf(rows []*ent.Event) []int64 {
	return lo.Map(rows, func(row *ent.Event, _ int) int64 { return lo.FromPtr(row.ContactID) })
}

// optedOutOf says whether an opt-out on WhatsApp stands for the Destination.
func (e whatsAppEnv) optedOutOf(t *testing.T, destination string) bool {
	t.Helper()
	found, err := e.Unscoped.Unsubscribe.Query().
		Where(unsubscribe.ChannelEQ(channels.WhatsApp), unsubscribe.Destination(destination)).Exist(t.Context())
	require.NoError(t, err)
	return found
}

func (e whatsAppEnv) erase(t *testing.T, contactID int64) {
	t.Helper()
	c := e.ExternalScoped(t, apitokens.ScopeContactsErase)
	// test writes: the Erasure is the operation under test.
	err := c.ContactsDelete(t.Context(), externalapi.ContactsDeleteParams{ContactID: entityIDString(contactID)})
	require.NoError(t, err)
}

// keyOf is the Destination userID is keyed to, and whether the id has a row.
func (e whatsAppEnv) keyOf(t *testing.T, userID string) (string, bool) {
	t.Helper()
	rows, err := e.Unscoped.WhatsAppUserKey.Query().Where(whatsappuserkey.WhatsappUserID(userID)).All(t.Context())
	require.NoError(t, err)
	if len(rows) == 0 {
		return "", false
	}
	return lo.FromPtr(rows[0].Destination), true
}

func TestExternalWhatsAppAStopByUserIDAloneOptsOutTheKeyedNumber(t *testing.T) {
	env := keyedWhatsApp(t)

	code := env.deliver(t, textByUserID("wamid.stop", whatsAppUserID, "STOP", inMinutes(2)))
	optedOut := env.optedOutOf(t, whatsAppRecipient)

	assert.Equal(t, http.StatusOK, code)
	assert.True(t, optedOut)
}

func TestExternalWhatsAppAStopWaitsUnderAnUnknownUserID(t *testing.T) {
	for name, tc := range map[string]struct {
		// next is what the person sends from the number after the STOP.
		next     string
		optedOut bool
	}{
		"it applies when the id is keyed":         {"Thanks", true},
		"a later START stands over it (ADR 0154)": {"START", false},
	} {
		t.Run(name, func(t *testing.T) {
			env := confirmedWhatsApp(t)
			env.send(t, "one", env.first, plainTemplate())

			stopCode := env.deliver(t, textByUserID("wamid.stop", whatsAppUserID, "STOP", inMinutes(1)))
			nextCode := env.deliver(t, textWebhook("wamid.next", tc.next, inMinutes(2)))
			waiting := env.optedOutOf(t, whatsAppRecipient)
			statusCode := env.deliver(t, deliveredToUser(whatsAppUserID))
			optedOut := env.optedOutOf(t, whatsAppRecipient)

			assert.Equal(t, []int{http.StatusOK, http.StatusOK, http.StatusOK}, []int{stopCode, nextCode, statusCode})
			assert.False(t, waiting)
			assert.Equal(t, tc.optedOut, optedOut)
		})
	}
}

func TestExternalWhatsAppPreferencesByUserIDAloneChangeTheConsent(t *testing.T) {
	env := keyedWhatsApp(t)

	stopCode := env.deliverToApp(t, preferenceByUserID(whatsAppUserID, "stop", inMinutes(2)))
	stopped := env.optedOutOf(t, whatsAppRecipient)
	resumeCode := env.deliverToApp(t, preferenceByUserID(whatsAppUserID, "resume", inMinutes(3)))
	stillStopped := env.optedOutOf(t, whatsAppRecipient)

	assert.Equal(t, []int{http.StatusOK, http.StatusOK}, []int{stopCode, resumeCode})
	assert.True(t, stopped)
	assert.False(t, stillStopped)
}

func TestExternalWhatsAppAMessageOfAnUnknownUserIDBindsToNobody(t *testing.T) {
	env := confirmedWhatsApp(t)

	code := env.deliver(t, textByUserID("wamid.hello", whatsAppUserID, "Hello", inMinutes(1)))
	received := env.StoredEvents(t, systemevent.WhatsappReceived)

	assert.Equal(t, http.StatusOK, code)
	assert.Empty(t, received)
}

func TestExternalWhatsAppAChangedNumberMovesTheKeyAndKeepsConsent(t *testing.T) {
	var bodies []string
	rcv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		bodies = append(bodies, string(body))
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(rcv.Close)
	env := keyedWhatsApp(t, testhelper.WithWebhookReceiver(rcv.URL))
	// test writes: an endpoint that selects the announcement.
	_, err := env.ExternalScoped(t, apitokens.ScopeWebhooksWrite).WebhooksCreate(t.Context(), &externalapi.CreateWebhookInput{
		URL: "https://example.com/hooks/numbers", EventTypes: []externalapi.WebhookEventSelectionInput{
			testhelper.ExternalSystemWebhook(systemevent.WhatsappNumberChanged),
		},
	}, externalapi.WebhooksCreateParams{})
	require.NoError(t, err)

	code := env.deliver(t, numberChangedWebhook("wamid.changed"))
	env.TryPerformEnqueuedJobs(t, jobs.WebhookEventArgs{}, webhookendpoints.DeliverArgs{})

	assert.Equal(t, http.StatusOK, code)
	_, previous := env.keyOf(t, whatsAppUserID)
	assert.False(t, previous)
	keyed, _ := env.keyOf(t, whatsAppNewUserID)
	assert.Equal(t, whatsAppNewNumber, keyed)
	changed := env.StoredEvents(t, systemevent.WhatsappNumberChanged)
	require.NotEmpty(t, changed)
	assert.Equal(t, []int64{fixtures.ContactTexterID}, contactsOf(changed))
	assert.Equal(t, whatsAppRecipient, changed[0].Properties["oldPhone"])
	assert.Equal(t, whatsAppNewNumber, changed[0].Properties["newPhone"])
	unchanged, err := env.Unscoped.Contact.Query().
		Where(contact.ID(fixtures.ContactTexterID), contact.Phone(whatsAppRecipient)).Exist(t.Context())
	require.NoError(t, err)
	assert.True(t, unchanged)
	confirmed, err := env.Unscoped.Confirmation.Query().Where(confirmation.Destination(whatsAppNewNumber)).Exist(t.Context())
	require.NoError(t, err)
	assert.False(t, confirmed)
	optedOut := env.optedOutOf(t, whatsAppRecipient)
	assert.False(t, optedOut)
	delivered := strings.Join(bodies, "\n")
	assert.Contains(t, delivered, systemevent.WhatsappNumberChanged)
	assert.Contains(t, delivered, whatsAppNewNumber)

	// A STOP under the new id is the new number's.
	stop := env.deliver(t, textByUserID("wamid.stop", whatsAppNewUserID, "STOP", inMinutes(2)))
	newStopped, oldStopped := env.optedOutOf(t, whatsAppNewNumber), env.optedOutOf(t, whatsAppRecipient)

	assert.Equal(t, http.StatusOK, stop)
	assert.True(t, newStopped)
	assert.False(t, oldStopped)
}

func TestExternalWhatsAppAChangedUserIDAloneEndsTheKey(t *testing.T) {
	env := keyedWhatsApp(t)

	changedCode := env.deliver(t, userIDChangedWebhook("wamid.changed"))
	stopCode := env.deliver(t, textByUserID("wamid.stop", whatsAppNewUserID, "STOP", inMinutes(2)))
	_, previous := env.keyOf(t, whatsAppUserID)
	keyed, _ := env.keyOf(t, whatsAppNewUserID)
	waiting := env.optedOutOf(t, whatsAppRecipient)

	assert.Equal(t, []int{http.StatusOK, http.StatusOK}, []int{changedCode, stopCode})
	assert.False(t, previous)
	assert.Empty(t, keyed)
	assert.False(t, waiting)
	changed := env.StoredEvents(t, systemevent.WhatsappNumberChanged)
	require.NotEmpty(t, changed)
	assert.Equal(t, []int64{fixtures.ContactTexterID}, contactsOf(changed))
	assert.Equal(t, whatsAppRecipient, changed[0].Properties["oldPhone"])
	assert.NotContains(t, changed[0].Properties, "newPhone")
	unchanged, err := env.Unscoped.Contact.Query().
		Where(contact.ID(fixtures.ContactTexterID), contact.Phone(whatsAppRecipient)).Exist(t.Context())
	require.NoError(t, err)
	assert.True(t, unchanged)

	bothCode := env.deliver(t, textWithBoth("wamid.both", whatsAppNewNumber, whatsAppNewUserID, "Hello", inMinutes(3)))

	assert.Equal(t, http.StatusOK, bothCode)
	now, _ := env.keyOf(t, whatsAppNewUserID)
	newStopped, oldStopped := env.optedOutOf(t, whatsAppNewNumber), env.optedOutOf(t, whatsAppRecipient)
	assert.Equal(t, whatsAppNewNumber, now)
	assert.True(t, newStopped)
	assert.False(t, oldStopped)
}

func TestExternalWhatsAppErasureDeletesTheKeyWithoutAnOptOut(t *testing.T) {
	env := keyedWhatsApp(t)

	env.erase(t, fixtures.ContactTexterID)

	_, kept := env.keyOf(t, whatsAppUserID)
	assert.False(t, kept)
}

func TestExternalWhatsAppErasureKeepsTheKeyOfAnOptOutByItsHash(t *testing.T) {
	env := keyedWhatsApp(t)
	optOut := env.deliver(t, textByUserID("wamid.stop", whatsAppUserID, "STOP", inMinutes(2)))
	require.Equal(t, http.StatusOK, optOut)

	env.erase(t, fixtures.ContactTexterID)

	hashed := phone.Hash(whatsAppRecipient)
	keyed, _ := env.keyOf(t, whatsAppUserID)
	assert.Equal(t, hashed, keyed)

	// The id still names the number: a start and then a stop under it change what the hash keeps.
	start := env.deliver(t, textByUserID("wamid.start", whatsAppUserID, "START", inMinutes(3)))
	lifted := !env.optedOutOf(t, hashed)
	stop := env.deliver(t, textByUserID("wamid.again", whatsAppUserID, "STOP", inMinutes(4)))
	optedOut := env.optedOutOf(t, hashed)

	assert.Equal(t, []int{http.StatusOK, http.StatusOK}, []int{start, stop})
	assert.True(t, lifted)
	assert.True(t, optedOut)
}

func TestExternalWhatsAppMessagesWithoutANumberNeedAttention(t *testing.T) {
	env := keyedWhatsApp(t)
	c := env.ExternalScoped(t, apitokens.ScopeAttentionRead)
	numberless := func() bool {
		report, err := c.AttentionGet(t.Context())
		require.NoError(t, err)
		return lo.ContainsBy(report.Items, func(i externalapi.AttentionItem) bool {
			return i.Kind == externalapi.AttentionKindIntegrationNumberlessMessages
		})
	}

	before := numberless()
	code := env.deliver(t, textByUserID("wamid.reply", whatsAppUserID, "Yes please", inMinutes(2)))

	assert.Equal(t, http.StatusOK, code)
	assert.False(t, before)
	assert.True(t, numberless())
}

func TestExternalWhatsAppContactExportHoldsTheUserID(t *testing.T) {
	env := keyedWhatsApp(t)

	res, err := env.ExternalScoped(t, apitokens.ScopeContactsExport).ContactDataExportsCreate(t.Context(),
		externalapi.ContactDataExportsCreateParams{ContactID: entityIDString(fixtures.ContactTexterID)})
	require.NoError(t, err)
	doc, _, _ := readExport(t, res)

	ids := lo.Map(doc.WhatsappUserIds, func(k externalapi.ContactExportWhatsappUserID, _ int) string { return k.WhatsappUserID })
	assert.Equal(t, []string{whatsAppUserID}, ids)
}

// The number a Contact moved to is not the Contact's phone, and its key goes with the Contact.
func TestExternalWhatsAppErasureTakesTheKeyOfTheNumberTheContactMovedTo(t *testing.T) {
	env := keyedWhatsApp(t)
	code := env.deliver(t, numberChangedWebhook("wamid.changed"))
	require.Equal(t, http.StatusOK, code)

	env.erase(t, fixtures.ContactTexterID)

	_, kept := env.keyOf(t, whatsAppNewUserID)
	assert.False(t, kept)
}

func TestExternalWhatsAppErasureHashesTheNewNumberThatOptedOut(t *testing.T) {
	env := keyedWhatsApp(t)
	changed := env.deliver(t, numberChangedWebhook("wamid.changed"))
	stopped := env.deliver(t, textByUserID("wamid.stop", whatsAppNewUserID, "STOP", inMinutes(2)))
	require.Equal(t, []int{http.StatusOK, http.StatusOK}, []int{changed, stopped})

	env.erase(t, fixtures.ContactTexterID)

	keyed, _ := env.keyOf(t, whatsAppNewUserID)
	assert.Equal(t, phone.Hash(whatsAppNewNumber), keyed)
}

// A key whose number never came is kept only for the opt-out that waits under it.
func TestExternalWhatsAppErasureKeepsAWaitingOptOutOfAChangedUserID(t *testing.T) {
	for name, tc := range map[string]struct {
		text string
		kept bool
	}{"an opt-out waits": {"STOP", true}, "nothing waits": {"Hello", false}} {
		t.Run(name, func(t *testing.T) {
			env := keyedWhatsApp(t)
			changed := env.deliver(t, userIDChangedWebhook("wamid.changed"))
			sent := env.deliver(t, textByUserID("wamid.text", whatsAppNewUserID, tc.text, inMinutes(2)))
			require.Equal(t, []int{http.StatusOK, http.StatusOK}, []int{changed, sent})

			env.erase(t, fixtures.ContactTexterID)

			_, kept := env.keyOf(t, whatsAppNewUserID)
			assert.Equal(t, tc.kept, kept)
		})
	}
}

func TestExternalWhatsAppPrivacyLookupCountsTheContactsUserIDs(t *testing.T) {
	env := keyedWhatsApp(t)
	code := env.deliver(t, numberChangedWebhook("wamid.changed"))
	require.Equal(t, http.StatusOK, code)

	// test writes: the lookup is the operation under test; it stores nothing.
	held, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SitePrivacyLookupsCreate(t.Context(),
		&siteapi.SitePrivacyLookupInput{Address: whatsAppRecipient},
		siteapi.SitePrivacyLookupsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})

	require.NoError(t, err)
	assert.Equal(t, int32(1), held.WhatsappUserIds)
}
