package external_test

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/confirmation"
	"github.com/getsphericon/sphericon/ent/starttoken"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/kernel/phone"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/provenance"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// newTexter is a number no Contact of Chatline holds.
const newTexter = "+13125550001"

func (e whatsAppEnv) startLink(t *testing.T, contactID int64, integrationID externalapi.OptNilEntityID) (*externalapi.WhatsAppStartLinkResource, error) {
	t.Helper()
	// test writes: the link's token is what every caller redeems or reads the refusal of.
	return e.c.WhatsappStartLinksIssue(t.Context(),
		&externalapi.IssueWhatsAppStartLinkInput{IntegrationID: integrationID},
		externalapi.WhatsappStartLinksIssueParams{ContactID: entityIDString(contactID)})
}

// textFrom is a message the number sends to the first business number.
func textFrom(number, body string) string {
	return textTo(chatFirstNumber, number, body)
}

// textTo is a message the number sends to the business number.
func textTo(business, number, body string) string {
	return messagesWebhookOf(business, map[string]any{"messages": []any{map[string]any{
		"from": number[1:], "id": "wamid.start" + number, "timestamp": inMinutes(1), "type": "text", "text": map[string]any{"body": body},
	}}})
}

// confirmationsOf are the Contacts and provenances of number's Confirmations in the Workspace: 0 for
// a Confirmation of no Contact.
func (e whatsAppEnv) confirmationsOf(t *testing.T, number string) []string {
	t.Helper()
	rows, err := e.Unscoped.Confirmation.Query().
		Where(confirmation.WorkspaceID(e.workspace), confirmation.Destination(number)).All(t.Context())
	require.NoError(t, err)
	return lo.Map(rows, func(c *ent.Confirmation, _ int) string {
		return fmt.Sprintf("%s %d", c.Provenance, lo.FromPtr(c.ContactID))
	})
}

// unusedTokens are the used-up state of the token's row: one true for a token that still redeems.
func (e whatsAppEnv) unusedTokens(t *testing.T, token string) []bool {
	t.Helper()
	rows, err := e.Unscoped.StartToken.Query().
		Where(starttoken.WorkspaceID(e.workspace), starttoken.TokenHash(credentials.HashSecret(token))).All(t.Context())
	require.NoError(t, err)
	return lo.Map(rows, func(r *ent.StartToken, _ int) bool { return r.UsedAt == nil })
}

// keywordBy is a Confirmation by keyword of the Contact, 0 for none.
func keywordBy(contactID int64) []string {
	return []string{fmt.Sprintf("%s %d", provenance.Keyword, contactID)}
}

func TestExternalWhatsAppStartLinkOpensTheBusinessNumber(t *testing.T) {
	env := chatline(t)

	// test writes: the issuing is the operation under test.
	link, err := env.startLink(t, fixtures.ContactChatlineBobID, externalapi.OptNilEntityID{})

	require.NoError(t, err)
	require.Regexp(t, `^https://wa\.me/14155550100\?text=START%20[A-Za-z0-9_-]{1,64}$`, link.URL)
	parsed, err := url.Parse(link.URL)
	require.NoError(t, err)
	// The link's token is the one stored, for this Contact at this number.
	stored, err := env.Unscoped.StartToken.Query().
		Where(starttoken.TokenHash(credentials.HashSecret(strings.TrimPrefix(parsed.Query().Get("text"), "START ")))).All(t.Context())
	require.NoError(t, err)
	issued := lo.Map(stored, func(r *ent.StartToken, _ int) string {
		return fmt.Sprintf("%d %d", r.IntegrationID, lo.FromPtr(r.ContactID))
	})
	assert.Equal(t, []string{fmt.Sprintf("%d %d", fixtures.IntegrationChatlineFirstSenderID, fixtures.ContactChatlineBobID)}, issued)
}

// A START with a token confirms the number and gives it to a Contact that has none (ADR 0088); the
// token is a credential, so the message is no received message, whose text would keep it. A number
// another Contact holds stays with it, and a phone is never replaced.
func TestExternalWhatsAppStartTokenRedeemed(t *testing.T) {
	for name, tc := range map[string]struct {
		token, from string
		contactID   int64
		phone       string
		confirmed   []string
	}{
		"gives the Contact the number": {
			token: "chatline-start-bob", from: newTexter, contactID: fixtures.ContactChatlineBobID,
			phone: newTexter, confirmed: keywordBy(fixtures.ContactChatlineBobID),
		},
		"leaves a held number with its Contact": {
			token: "chatline-start-bob", from: fixtures.ContactChatlineUmaPhone, contactID: fixtures.ContactChatlineBobID,
			phone: "", confirmed: keywordBy(fixtures.ContactChatlineUmaID),
		},
		"keeps the Contact's own phone": {
			token: "chatline-start-tess", from: newTexter, contactID: fixtures.ContactChatlineTessID,
			phone: fixtures.ContactChatlineTessPhone, confirmed: keywordBy(0),
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := chatline(t)

			code := env.post(t, textFrom(tc.from, "START "+tc.token))

			phones, confirmed := env.phonesOf(t, tc.contactID), env.confirmationsOf(t, tc.from)
			unused := env.unusedTokens(t, tc.token)
			received := env.StoredEvents(t, systemevent.WhatsappReceived)
			assert.Equal(t, http.StatusOK, code)
			assert.Equal(t, []string{tc.phone}, phones)
			assert.Equal(t, tc.confirmed, confirmed)
			assert.Equal(t, []bool{false}, unused)
			assert.Empty(t, received)
		})
	}
}

// A token that does not redeem leaves a plain START: the number is confirmed, for no Contact.
func TestExternalWhatsAppStartTokenThatDoesNotRedeem(t *testing.T) {
	for name, token := range map[string]string{
		"used":                       "chatline-start-used",
		"lapsed":                     "chatline-start-lapsed",
		"no token was issued":        "nobody-was-given-this",
		"of another Workspace's bot": fixtures.StartTokenAcmeOpenToken,
	} {
		t.Run(name, func(t *testing.T) {
			env := chatline(t)

			code := env.post(t, textFrom(newTexter, "start "+token))

			confirmed := env.confirmationsOf(t, newTexter)
			bobs, tesses := env.phonesOf(t, fixtures.ContactChatlineBobID), env.phonesOf(t, fixtures.ContactChatlineTessID)
			assert.Equal(t, http.StatusOK, code)
			assert.Equal(t, keywordBy(0), confirmed)
			assert.Equal(t, []string{""}, bobs)
			assert.Equal(t, []string{fixtures.ContactChatlineTessPhone}, tesses)
		})
	}
}

func TestExternalWhatsAppStartTokenOfAnotherNumberIsAPlainStart(t *testing.T) {
	env := chatline(t)
	body := textTo(chatSecondNumber, newTexter, "START chatline-start-bob")

	res := env.PostMetaWebhook(t, env.ingest(fixtures.IntegrationChatlineSecondNumberIngestKey), testhelper.MetaAppSecret, body)

	phones, confirmed := env.phonesOf(t, fixtures.ContactChatlineBobID), env.confirmationsOf(t, newTexter)
	unused := env.unusedTokens(t, "chatline-start-bob")
	assert.Equal(t, http.StatusOK, res.Code)
	assert.Equal(t, []string{""}, phones)
	assert.Equal(t, keywordBy(0), confirmed)
	assert.Equal(t, []bool{true}, unused)
}

// A message by a user id alone has no number to give: the START waits for it (ADR 0155), and the
// token stays for a message that shows one. An erased person's number is kept as its hash, which no
// Contact takes, and the START lifts the opt-out it kept.
func TestExternalWhatsAppStartTokenByUserIDAloneStaysUnused(t *testing.T) {
	for name, userID := range map[string]string{"an unknown id": unknownUserID, "an erased number's id": erasedUserID} {
		t.Run(name, func(t *testing.T) {
			env := chatline(t)

			code := env.post(t, textByUserID("wamid.start", userID, "START chatline-start-bob", inMinutes(3)))

			phones, unused := env.phonesOf(t, fixtures.ContactChatlineBobID), env.unusedTokens(t, "chatline-start-bob")
			optedOut := env.optedOutOf(t, phone.Hash("+14155554899"))
			assert.Equal(t, http.StatusOK, code)
			assert.Equal(t, []string{""}, phones)
			assert.Equal(t, []bool{true}, unused)
			assert.Equal(t, userID != erasedUserID, optedOut)
		})
	}
}

func TestExternalWhatsAppStartLinkRefusals(t *testing.T) {
	for name, tc := range map[string]struct {
		integrationID int64
		detail        string
	}{
		"a disabled number": {
			fixtures.IntegrationChatlineDisabledNumberID, "this WhatsApp number is disabled: enable it before issuing links to it",
		},
		"the number's phone number is not known": {
			fixtures.IntegrationChatlineSecondNumberID,
			"the phone number of this WhatsApp sender is not known yet, so no link to it can be made",
		},
		"an integration of another channel": {fixtures.IntegrationChatlineEmailID, "this sender is not a WhatsApp number"},
	} {
		t.Run(name, func(t *testing.T) {
			env := chatline(t)
			tokens := env.Unscoped.StartToken.Query().Where(starttoken.WorkspaceID(env.workspace))
			before, err := tokens.Clone().IDs(t.Context())
			require.NoError(t, err)

			// test writes: the issuing is the operation under test.
			_, err = env.startLink(t, fixtures.ContactChatlineBobID, externalapi.NewOptNilEntityID(entityIDString(tc.integrationID)))

			problem := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
			assert.Equal(t, map[string][]string{"/integrationId": {tc.detail}}, testhelper.FieldDetails(problem.Errors))
			after, err := tokens.IDs(t.Context())
			require.NoError(t, err)
			assert.ElementsMatch(t, before, after)
		})
	}
}

func TestExternalWhatsAppStartLinkNeedsANumber(t *testing.T) {
	env := testhelper.Setup(t)

	// test writes: the issuing is the operation under test.
	_, err := env.ExternalScoped(t, apitokens.ScopeContactsWrite).WhatsappStartLinksIssue(t.Context(),
		&externalapi.IssueWhatsAppStartLinkInput{}, externalapi.WhatsappStartLinksIssueParams{ContactID: entityIDString(fixtures.ContactBobID)})

	problem := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, map[string][]string{"/integrationId": {"this workspace has no default WhatsApp sender: connect a number first, or name one"}},
		testhelper.FieldDetails(problem.Errors))
}
