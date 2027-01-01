package external_test

import (
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/binding"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// issue issues a start link for the Contact on the bot (the default bot when it is nil) and
// returns the token in it and the resource.
func issue(t *testing.T, c *externalapi.Client, contactID int64, integrationID *int64) (string, *externalapi.TelegramStartLinkResource) {
	t.Helper()
	in := &externalapi.IssueTelegramStartLinkInput{}
	if integrationID != nil {
		in.IntegrationID = externalapi.NewOptNilEntityID(entityIDString(*integrationID))
	}
	// test writes: issuing the Telegram start link through /api is the operation under test: every caller asserts the link, its use, its lapse or the chat it binds
	link, err := c.TelegramStartLinksIssue(t.Context(), in, externalapi.TelegramStartLinksIssueParams{ContactID: entityIDString(contactID)})
	require.NoError(t, err)
	u, err := url.Parse(link.URL)
	require.NoError(t, err)
	return u.Query().Get("start"), link
}

// onBot names the bot a link is issued for.
func onBot(bot testhelper.TelegramBot) *int64 {
	id := testhelper.Key(bot.Integration.ID)
	return &id
}

func bindingsOf(t *testing.T, env *testhelper.TestEnv, destination string) []string {
	t.Helper()
	rows := env.Unscoped.Binding.Query().Where(binding.Destination(destination)).AllX(t.Context())
	out := make([]string, 0, len(rows))
	for _, b := range rows {
		out = append(out, fmt.Sprintf("contact:%d", *b.ContactID))
	}
	return out
}

// telegramContactIDs are the Contacts the queued Telegram events name, in the order they were published.
func telegramContactIDs(queued []testhelper.QueuedMessage) []string {
	return lo.Map(queued, func(m testhelper.QueuedMessage, _ int) string { return fmt.Sprint(m.Data["contactId"]) })
}

func TestAStartLinkBindsTheChatToItsContact(t *testing.T) {
	env := testhelper.Setup(t)
	bot := env.AcmeTelegram(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)

	token, link := issue(t, c, fixtures.ContactBobID, onBot(bot))
	posted := env.PostTelegramUpdate(t, bot, testhelper.TelegramMessage(900, 555, "/start "+token))
	redelivered := env.PostTelegramUpdate(t, bot, testhelper.TelegramMessage(900, 555, "/start "+token))

	assert.Equal(t, "https://t.me/"+testhelper.AcmeTelegramUsername+"?start="+token, link.URL)
	assert.Regexp(t, `^[A-Za-z0-9_-]{1,64}$`, token)
	assert.Equal(t, http.StatusOK, posted.Code)
	assert.Equal(t, http.StatusOK, redelivered.Code)
	bindings := bindingsOf(t, env, "555")
	assert.Equal(t, []string{fmt.Sprintf("contact:%d", fixtures.ContactBobID)}, bindings)
	bound := env.QueuedMatching(t, systemevent.TelegramBound, map[string]any{"integrationId": bot.Integration.ID})
	boundContacts := telegramContactIDs(bound)
	assert.Equal(t, []string{strconv.Itoa(fixtures.ContactBobID)}, boundContacts, "a redelivered update records nothing more")
}

func TestAStartLinkUsesTheDefaultBotWhenNoneIsNamed(t *testing.T) {
	env := testhelper.Setup(t)
	bot := env.AcmeTelegram(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite, apitokens.ScopeIntegrationsWrite)
	_, err := c.IntegrationsUpdate(t.Context(), &externalapi.UpdateIntegrationInput{IsDefault: externalapi.NewOptBool(true)},
		externalapi.IntegrationsUpdateParams{IntegrationID: externalapi.EntityID(bot.Integration.ID), IfMatch: testhelper.ETag(env.IntegrationRevision(t.Context(), t, testhelper.Key(externalapi.EntityID(bot.Integration.ID))))})
	require.NoError(t, err)

	_, link := issue(t, c, fixtures.ContactBobID, nil)

	assert.Contains(t, link.URL, "https://t.me/"+testhelper.AcmeTelegramUsername+"?start=")
}

func TestAStartLinkLapsesAfterThirtyDays(t *testing.T) {
	now := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
	env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return now }))
	bot := env.AcmeTelegram(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)
	token, link := issue(t, c, fixtures.ContactBobID, onBot(bot))
	assert.WithinDuration(t, now.Add(30*24*time.Hour), time.Time(link.ExpiresAt), time.Second)

	now = now.Add(30*24*time.Hour + time.Minute)
	env.PostTelegramUpdate(t, bot, testhelper.TelegramMessage(901, 556, "/start "+token))

	bindings := bindingsOf(t, env, "556")
	assert.Empty(t, bindings)
	bound := env.QueuedMatching(t, systemevent.TelegramBound, nil)
	assert.Empty(t, bound)
}

func TestAStartLinkWorksOnce(t *testing.T) {
	env := testhelper.Setup(t)
	bot := env.AcmeTelegram(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)
	token, _ := issue(t, c, fixtures.ContactBobID, onBot(bot))

	env.PostTelegramUpdate(t, bot, testhelper.TelegramMessage(902, 557, "/start "+token))
	env.PostTelegramUpdate(t, bot, testhelper.TelegramMessage(903, 558, "/start "+token))

	bindings := bindingsOf(t, env, "558")
	assert.Empty(t, bindings, "the second chat to use the token binds nothing")
	bound := env.QueuedMatching(t, systemevent.TelegramBound, nil)
	boundContacts := telegramContactIDs(bound)
	assert.Equal(t, []string{strconv.Itoa(fixtures.ContactBobID)}, boundContacts)
}

func TestAnotherBotsStartLinkBindsNothing(t *testing.T) {
	env := testhelper.Setup(t)
	first := env.AcmeTelegram(t)
	second := env.AcmeSecondTelegram(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)
	firstID := testhelper.Key(first.Integration.ID)
	token, _ := issue(t, c, fixtures.ContactBobID, &firstID)

	env.PostTelegramUpdate(t, second, testhelper.TelegramMessage(904, 559, "/start "+token))

	bindings := bindingsOf(t, env, "559")
	assert.Empty(t, bindings)
	bound := env.QueuedMatching(t, systemevent.TelegramBound, nil)
	assert.Empty(t, bound)
}

func TestABareStartBindsNothing(t *testing.T) {
	env := testhelper.Setup(t)
	bot := env.AcmeTelegram(t)

	env.PostTelegramUpdate(t, bot, testhelper.TelegramMessage(905, 560, "/start"))
	env.PostTelegramUpdate(t, bot, testhelper.TelegramMessage(906, 560, "/start not-a-token"))

	bindings := bindingsOf(t, env, "560")
	assert.Empty(t, bindings)
	bound := env.QueuedMatching(t, systemevent.TelegramBound, nil)
	assert.Empty(t, bound)
}

func TestAStartInAGroupBindsNothing(t *testing.T) {
	env := testhelper.Setup(t)
	bot := env.AcmeTelegram(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)
	token, _ := issue(t, c, fixtures.ContactBobID, onBot(bot))
	inGroup := testhelper.Document(t, map[string]any{"update_id": 907, "message": map[string]any{
		"message_id": 1, "date": 1767225600, "chat": map[string]any{"id": -1001, "type": "supergroup"},
		"from": map[string]any{"id": 561, "is_bot": false}, "text": "/start " + token,
	}})

	posted := env.PostTelegramUpdate(t, bot, inGroup)

	assert.Equal(t, http.StatusOK, posted.Code)
	bindings := bindingsOf(t, env, "561")
	assert.Empty(t, bindings)
	bound := env.QueuedMatching(t, systemevent.TelegramBound, nil)
	assert.Empty(t, bound)
}

func TestAChatThatStartsWithAnotherContactsTokenMovesToThatContact(t *testing.T) {
	env := testhelper.Setup(t)
	bot := env.AcmeTelegram(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)
	bobs, _ := issue(t, c, fixtures.ContactBobID, onBot(bot))
	carols, _ := issue(t, c, fixtures.ContactCarolID, onBot(bot))

	env.PostTelegramUpdate(t, bot, testhelper.TelegramMessage(908, 562, "/start "+bobs))
	env.PostTelegramUpdate(t, bot, testhelper.TelegramMessage(909, 562, "/start "+carols))

	bindings := bindingsOf(t, env, "562")
	assert.Equal(t, []string{fmt.Sprintf("contact:%d", fixtures.ContactCarolID)}, bindings)
	unbound := env.QueuedMatching(t, systemevent.TelegramUnbound, nil)
	unboundContacts := telegramContactIDs(unbound)
	assert.Equal(t, []string{strconv.Itoa(fixtures.ContactBobID)}, unboundContacts, "the old Contact is told")
	assert.Equal(t, "moved", unbound[0].Data["via"], "the chat moved to another Contact")
	bound := env.QueuedMatching(t, systemevent.TelegramBound, nil)
	boundContacts := telegramContactIDs(bound)
	assert.Equal(t, []string{strconv.Itoa(fixtures.ContactBobID), strconv.Itoa(fixtures.ContactCarolID)}, boundContacts)
}

// The command is read in any case, as `/stop` and a bare `/start` are; the token keeps its own.
func TestAStartLinkBindsWhateverTheCaseOfTheCommand(t *testing.T) {
	env := testhelper.Setup(t)
	bot := env.AcmeTelegram(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)
	token, _ := issue(t, c, fixtures.ContactBobID, onBot(bot))

	env.PostTelegramUpdate(t, bot, testhelper.TelegramMessage(910, 563, "/START "+token))

	bindings := bindingsOf(t, env, "563")
	assert.Equal(t, []string{fmt.Sprintf("contact:%d", fixtures.ContactBobID)}, bindings)
}

// Nobot has a Telegram bot and no default one.
func TestStartLinkRefusals(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.NobotID, apitokens.ScopeContactsWrite))
	issueOn := func(contactID int64, integrationID *int64) error {
		in := &externalapi.IssueTelegramStartLinkInput{}
		if integrationID != nil {
			in.IntegrationID = externalapi.NewOptNilEntityID(entityIDString(*integrationID))
		}
		_, err := c.TelegramStartLinksIssue(t.Context(), in, externalapi.TelegramStartLinksIssueParams{ContactID: entityIDString(contactID)})
		return err
	}
	email := int64(fixtures.IntegrationNobotDefaultID)

	noBot := issueOn(fixtures.ContactNobotID, nil)
	notABot := issueOn(fixtures.ContactNobotID, &email)
	noContact := issueOn(999999, nil)

	testhelper.ExternalRefusal(t, noBot, http.StatusBadRequest, "no default Telegram sender")
	testhelper.ExternalRefusal(t, notABot, http.StatusBadRequest, "an email sender is no bot")
	testhelper.ExternalRefusal(t, noContact, http.StatusNotFound)
}
