package external_test

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/confirmation"
	"github.com/getsphericon/sphericon/ent/starttoken"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/contacts/bindings"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/kernel/phone"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/provenance"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

const (
	newTexter    = "+13125550001"
	secondTexter = "+13125550002"
)

// linkedWhatsApp is connectWhatsApp whose first number's phone number the Provider reports; the
// second number's it does not.
func linkedWhatsApp(t *testing.T, opts ...testhelper.Option) whatsAppEnv {
	t.Helper()
	return connectWhatsApp(t, append(opts, reportedNumber())...)
}

// reportedNumber has the Provider report the first business number's phone number.
func reportedNumber() testhelper.Option {
	return testhelper.WithMetaDisplayNumbers(map[string]string{firstWhatsAppNumber: "+1 (415) 555-0100"})
}

func (e whatsAppEnv) startLink(t *testing.T, contactID int64, integrationID externalapi.OptNilEntityID) (*externalapi.WhatsAppStartLinkResource, error) {
	t.Helper()
	// test writes: the link's token is what every caller redeems or reads the refusal of.
	return e.ExternalScoped(t, apitokens.ScopeContactsWrite).WhatsAppStartLinksIssue(t.Context(),
		&externalapi.IssueWhatsAppStartLinkInput{IntegrationID: integrationID},
		externalapi.WhatsAppStartLinksIssueParams{ContactID: entityIDString(contactID)})
}

// startText is the text the link to the first number prefills, `START <token>`.
func (e whatsAppEnv) startText(t *testing.T, contactID int64) string {
	t.Helper()
	// test writes: the token of the link is what each caller sends back.
	link, err := e.startLink(t, contactID, externalapi.OptNilEntityID{})
	require.NoError(t, err)
	parsed, err := url.Parse(link.URL)
	require.NoError(t, err)
	return parsed.Query().Get("text")
}

// textFrom is a message the number sends to the first business number.
func textFrom(number, body string) string {
	return messagesWebhook(fmt.Sprintf(`"messages":[{"from":%q,"id":%q,"timestamp":%q,"type":"text","text":{"body":%q}}]`,
		number[1:], "wamid.start"+number, inMinutes(1), body))
}

// confirmationOf is the one Confirmation of number.
func (e whatsAppEnv) confirmationOf(t *testing.T, number string) *ent.Confirmation {
	t.Helper()
	row, err := e.Unscoped.Confirmation.Query().Where(confirmation.Destination(number)).Only(t.Context())
	require.NoError(t, err)
	return row
}

func (e whatsAppEnv) phoneOf(t *testing.T, contactID int64) *string {
	t.Helper()
	row, err := e.Unscoped.Contact.Get(t.Context(), contactID)
	require.NoError(t, err)
	return row.Phone
}

func (e whatsAppEnv) unused(t *testing.T, token string) bool {
	t.Helper()
	found, err := e.Unscoped.StartToken.Query().
		Where(starttoken.TokenHash(credentials.HashSecret(token)), starttoken.UsedAtIsNil()).Exist(t.Context())
	require.NoError(t, err)
	return found
}

func TestExternalWhatsAppStartLinkOpensTheBusinessNumber(t *testing.T) {
	env := linkedWhatsApp(t)

	// test writes: the issuing is the operation under test.
	link, err := env.startLink(t, fixtures.ContactBobID, externalapi.OptNilEntityID{})

	require.NoError(t, err)
	assert.Regexp(t, `^https://wa\.me/14155550100\?text=START%20[A-Za-z0-9_-]{1,64}$`, link.URL)
}

func TestExternalWhatsAppStartTokenConfirmsTheNumberAndGivesItToTheContact(t *testing.T) {
	env := linkedWhatsApp(t)
	text := env.startText(t, fixtures.ContactBobID)

	code := env.deliver(t, textFrom(newTexter, text))
	phoneNumber, confirmed := env.phoneOf(t, fixtures.ContactBobID), env.confirmationOf(t, newTexter)
	// The token is a credential: the START is no received message, whose text would keep it.
	received := env.StoredEvents(t, systemevent.WhatsappReceived)

	require.Equal(t, http.StatusOK, code)
	require.NotNil(t, phoneNumber)
	assert.Equal(t, newTexter, *phoneNumber)
	assert.Equal(t, provenance.Keyword, confirmed.Provenance)
	require.NotNil(t, confirmed.ContactID)
	assert.Equal(t, int64(fixtures.ContactBobID), *confirmed.ContactID)
	assert.Empty(t, received)
}

func TestExternalWhatsAppStartTokenUsedTwiceIsAPlainStart(t *testing.T) {
	env := linkedWhatsApp(t)
	text := env.startText(t, fixtures.ContactBobID)

	codes := []int{env.deliver(t, textFrom(newTexter, text)), env.deliver(t, textFrom(secondTexter, text))}
	phoneNumber, confirmed := env.phoneOf(t, fixtures.ContactBobID), env.confirmationOf(t, secondTexter)

	require.Equal(t, []int{http.StatusOK, http.StatusOK}, codes)
	require.NotNil(t, phoneNumber)
	assert.Equal(t, newTexter, *phoneNumber)
	assert.Equal(t, provenance.Keyword, confirmed.Provenance)
	assert.Nil(t, confirmed.ContactID)
}

func TestExternalWhatsAppStartTokenLapsedIsAPlainStart(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := linkedWhatsApp(t, testhelper.WithClock(clock.Now))
	text := env.startText(t, fixtures.ContactBobID)
	clock.Advance(bindings.TokenTTL + time.Hour)

	code := env.deliver(t, textFrom(newTexter, text))
	phoneNumber, confirmed := env.phoneOf(t, fixtures.ContactBobID), env.confirmationOf(t, newTexter)

	require.Equal(t, http.StatusOK, code)
	assert.Nil(t, phoneNumber)
	assert.Equal(t, provenance.Keyword, confirmed.Provenance)
}

func TestExternalWhatsAppStartTokenUnknownHereIsAPlainStart(t *testing.T) {
	for name, token := range map[string]string{
		"no token was issued":       "nobody-was-given-this",
		"a token of a Telegram bot": fixtures.StartTokenAcmeOpenToken,
	} {
		t.Run(name, func(t *testing.T) {
			env := linkedWhatsApp(t)

			code := env.deliver(t, textFrom(newTexter, "start "+token))
			confirmed := env.confirmationOf(t, newTexter)

			require.Equal(t, http.StatusOK, code)
			assert.Equal(t, provenance.Keyword, confirmed.Provenance)
			assert.Nil(t, confirmed.ContactID)
		})
	}
}

func TestExternalWhatsAppStartTokenOfAnotherNumberIsAPlainStart(t *testing.T) {
	env := linkedWhatsApp(t)
	text := env.startText(t, fixtures.ContactBobID)
	body := strings.Replace(textFrom(newTexter, text), firstWhatsAppNumber, secondWhatsAppNumber, 1)

	res := env.PostMetaWebhook(t, env.integration(t, env.second).HookURL, testhelper.MetaAppSecret, body)
	phoneNumber, confirmed := env.phoneOf(t, fixtures.ContactBobID), env.confirmationOf(t, newTexter)
	unused := env.unused(t, strings.TrimPrefix(text, "START "))

	require.Equal(t, http.StatusOK, res.Code)
	assert.Nil(t, phoneNumber)
	assert.Equal(t, provenance.Keyword, confirmed.Provenance)
	assert.True(t, unused)
}

func TestExternalWhatsAppStartTokenLeavesAHeldNumberWithItsContact(t *testing.T) {
	env := linkedWhatsApp(t)
	text := env.startText(t, fixtures.ContactBobID)

	code := env.deliver(t, textFrom(whatsAppRecipient, text))
	bobs, holders := env.phoneOf(t, fixtures.ContactBobID), env.phoneOf(t, fixtures.ContactTexterID)
	confirmed := env.confirmationOf(t, whatsAppRecipient)

	require.Equal(t, http.StatusOK, code)
	assert.Nil(t, bobs)
	require.NotNil(t, holders)
	assert.Equal(t, whatsAppRecipient, *holders)
	assert.Equal(t, provenance.Keyword, confirmed.Provenance)
	require.NotNil(t, confirmed.ContactID)
	assert.Equal(t, int64(fixtures.ContactTexterID), *confirmed.ContactID)
}

// ADR 0088 gives the number to a Contact that has none: a phone is never replaced.
func TestExternalWhatsAppStartTokenKeepsTheContactsOwnPhone(t *testing.T) {
	env := linkedWhatsApp(t)
	text := env.startText(t, fixtures.ContactTexterID)

	code := env.deliver(t, textFrom(newTexter, text))
	phoneNumber, confirmed := env.phoneOf(t, fixtures.ContactTexterID), env.confirmationOf(t, newTexter)

	require.Equal(t, http.StatusOK, code)
	require.NotNil(t, phoneNumber)
	assert.Equal(t, whatsAppRecipient, *phoneNumber)
	assert.Equal(t, provenance.Keyword, confirmed.Provenance)
}

// A message by a user id alone has no number to give: the START waits for it (ADR 0155), and the
// token stays for a message that shows one.
func TestExternalWhatsAppStartTokenOfAnUnknownUserIDStaysUnused(t *testing.T) {
	env := linkedWhatsApp(t)
	text := env.startText(t, fixtures.ContactBobID)

	code := env.deliver(t, textByUserID("wamid.start", whatsAppUserID, text, inMinutes(1)))
	phoneNumber, unused := env.phoneOf(t, fixtures.ContactBobID), env.unused(t, strings.TrimPrefix(text, "START "))

	require.Equal(t, http.StatusOK, code)
	assert.Nil(t, phoneNumber)
	assert.True(t, unused)
}

// An erased person's number is kept as its hash, which no Contact takes.
func TestExternalWhatsAppStartTokenOfAnErasedNumberStaysUnused(t *testing.T) {
	env := keyedWhatsApp(t, reportedNumber())
	optOut := env.deliver(t, textByUserID("wamid.stop", whatsAppUserID, "STOP", inMinutes(2)))
	require.Equal(t, http.StatusOK, optOut)
	env.erase(t, fixtures.ContactTexterID)
	text := env.startText(t, fixtures.ContactBobID)

	code := env.deliver(t, textByUserID("wamid.start", whatsAppUserID, text, inMinutes(3)))
	phoneNumber, unused := env.phoneOf(t, fixtures.ContactBobID), env.unused(t, strings.TrimPrefix(text, "START "))
	optedOut := env.optedOutOf(t, phone.Hash(whatsAppRecipient))

	require.Equal(t, http.StatusOK, code)
	assert.Nil(t, phoneNumber)
	assert.False(t, optedOut)
	assert.True(t, unused)
}

func TestExternalWhatsAppStartLinkOfADisabledNumberIsRefused(t *testing.T) {
	env := linkedWhatsApp(t)
	current, err := env.c.IntegrationsGet(t.Context(), externalapi.IntegrationsGetParams{IntegrationID: env.first})
	require.NoError(t, err)
	// test writes: the disabled number is what the refusal is about.
	_, err = env.c.IntegrationsUpdate(t.Context(), &externalapi.UpdateIntegrationInput{Enabled: externalapi.NewOptBool(false)},
		externalapi.IntegrationsUpdateParams{IntegrationID: env.first, IfMatch: current.ETag})
	require.NoError(t, err)

	// test writes: the issuing is the operation under test.
	_, err = env.startLink(t, fixtures.ContactBobID, externalapi.NewOptNilEntityID(env.first))

	problem := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, map[string][]string{"/integrationId": {"this WhatsApp number is disabled: enable it before issuing links to it"}},
		testhelper.FieldDetails(problem.Errors))
}

func TestExternalWhatsAppStartLinkRefusals(t *testing.T) {
	env := linkedWhatsApp(t)
	for name, tc := range map[string]struct{ integrationID, detail string }{
		"the number's phone number is not known": {
			string(env.second), "the phone number of this WhatsApp integration is not known yet, so no link to it can be made",
		},
		"an integration of another channel": {
			string(entityIDString(fixtures.IntegrationAcmeSesID)), "this integration is not a WhatsApp number",
		},
	} {
		t.Run(name, func(t *testing.T) {
			// test writes: the issuing is the operation under test.
			_, err := env.startLink(t, fixtures.ContactBobID, externalapi.NewOptNilEntityID(externalapi.EntityID(tc.integrationID)))

			problem := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
			assert.Equal(t, map[string][]string{"/integrationId": {tc.detail}}, testhelper.FieldDetails(problem.Errors))
		})
	}
}

func TestExternalWhatsAppStartLinkNeedsANumber(t *testing.T) {
	env := testhelper.Setup(t)

	// test writes: the issuing is the operation under test.
	_, err := env.ExternalScoped(t, apitokens.ScopeContactsWrite).WhatsAppStartLinksIssue(t.Context(),
		&externalapi.IssueWhatsAppStartLinkInput{}, externalapi.WhatsAppStartLinksIssueParams{ContactID: entityIDString(fixtures.ContactBobID)})

	problem := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, map[string][]string{"/integrationId": {"this workspace has no default WhatsApp integration: connect a number first, or name one"}},
		testhelper.FieldDetails(problem.Errors))
}
