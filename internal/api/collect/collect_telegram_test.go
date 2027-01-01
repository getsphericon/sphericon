package collect_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/binding"
	"github.com/getsphericon/sphericon/ent/starttoken"
	"github.com/getsphericon/sphericon/ent/visitor"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// collectAcmeBot is the bot of Acme's fixture Telegram Integration, known to the fake Bot API. It reads
// nothing through the Site API, so a test that uses it sends its own request only.
func collectAcmeBot(env *testhelper.TestEnv) testhelper.TelegramBot {
	env.Telegram.AddBotToken(testhelper.AcmeTelegramBotID, testhelper.AcmeTelegramUsername, testhelper.AcmeTelegramToken)
	return testhelper.TelegramBot{
		ID: testhelper.AcmeTelegramBotID, Username: testhelper.AcmeTelegramUsername, Token: testhelper.AcmeTelegramToken,
		HookPath: paths.Hooks + fixtures.IntegrationAcmeTelegramIngestKey, Secret: testhelper.AcmeTelegramSecret,
	}
}

// The tracker's link is the Visitor's: it names the Visitor and no Contact.
func TestAVisitorStartLinkIsIssuedForTheVisitor(t *testing.T) {
	env := testhelper.Setup(t)
	collectAcmeBot(env)
	form := fakeCollectStartLinkForm(gofakeit.New(1))
	before := env.Unscoped.StartToken.Query().IDsX(t.Context())

	// test writes: the Visitor's Telegram start link is the operation under test
	link, err := env.CollectAcme(t).CollectTelegramStartLinksCreate(t.Context(), form)

	require.NoError(t, err)
	token, ours := strings.CutPrefix(link.URL, "https://t.me/"+testhelper.AcmeTelegramUsername+"?start=")
	require.True(t, ours, link.URL)
	vis := env.Unscoped.Visitor.Query().Where(visitor.WorkspaceID(fixtures.AcmeID), visitor.VisitorID(form.VisitorID)).OnlyX(t.Context())
	issued := env.Unscoped.StartToken.Query().Where(starttoken.IDNotIn(before...)).OnlyX(t.Context())
	assert.Equal(t, credentials.HashSecret(token), issued.TokenHash, "the returned link works")
	assert.Equal(t, &vis.ID, issued.VisitorID)
	assert.Nil(t, issued.ContactID)
}

// The chat that starts the bot with a Visitor's link is the Visitor's, with no Event. Emma's phone is a
// Visitor a claim made Emma's, and an Identify through the public collect key proves nothing (ADR 0171),
// so the chat started after it reaches no Contact either.
func TestAChatStartedFromAClaimedVisitorsLinkIsTheVisitors(t *testing.T) {
	env := testhelper.Setup(t)
	bot := collectAcmeBot(env)
	update := testhelper.TelegramMessage(2, 6002, "/start "+fixtures.StartTokenEmmaPhoneOpenToken)

	rec := env.PostTelegramUpdate(t, bot, update)

	require.Equal(t, http.StatusOK, rec.Code)
	owned := env.Unscoped.Binding.Query().Where(binding.Destination("6002")).OnlyX(t.Context())
	assert.Equal(t, new(int64(101)), owned.VisitorID)
	assert.Nil(t, owned.ContactID)
	bound := env.QueuedMatching(t, systemevent.TelegramBound, nil)
	assert.Empty(t, bound, "a Visitor's Binding records no Event")
}

// A claimed Identify of a Visitor leaves its chat the Visitor's: the claimed Contact is not reached. The
// fixture Visitor holds a chat and is anonymous.
func TestAClaimedIdentifyLeavesTheVisitorsChat(t *testing.T) {
	env := testhelper.Setup(t)
	form := fakeCollectIdentifyForm(gofakeit.New(1))
	form.VisitorID = fixtures.VisitorAcmeChatSameVisitorID

	err := env.CollectAcme(t).CollectIdentifyCreate(t.Context(), form)

	require.NoError(t, err)
	claimed := visitorContact(t, env, fixtures.AcmeID, fixtures.VisitorAcmeChatSameVisitorID)
	assert.NotZero(t, claimed)
	chat := env.Unscoped.Binding.Query().Where(binding.Destination("6005")).OnlyX(t.Context())
	assert.Equal(t, new(int64(fixtures.VisitorAcmeChatSameID)), chat.VisitorID)
	assert.Nil(t, chat.ContactID)
	bound := env.QueuedMatching(t, systemevent.TelegramBound, nil)
	assert.Empty(t, bound)
}

// Nobot has a Telegram bot and no default one.
func TestAVisitorStartLinkIsRefusedWithoutAnEnabledDefaultBot(t *testing.T) {
	env := testhelper.Setup(t)
	form := fakeCollectStartLinkForm(gofakeit.New(1))
	before := env.Unscoped.StartToken.Query().IDsX(t.Context())

	// test writes: the start link is the operation under test: its refusal is asserted
	_, err := env.CollectWithKey(t, fixtures.NobotCollectKey).CollectTelegramStartLinksCreate(t.Context(), form)

	testhelper.CollectRefusal(t, err, http.StatusBadRequest)
	issued := env.Unscoped.StartToken.Query().Where(starttoken.IDNotIn(before...)).IDsX(t.Context())
	assert.Empty(t, issued, "no token is issued")
}

// A message from a Visitor's chat is nobody's, whether the Visitor is anonymous or a claim made it a
// Contact's (as Emma's phone): no telegram.received is recorded.
func TestAMessageFromAVisitorsChatIsNobodys(t *testing.T) {
	for name, from := range map[string]int64{"of an anonymous Visitor": 6003, "of a claimed Visitor": 70002} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			bot := collectAcmeBot(env)
			update := testhelper.TelegramMessage(5, from, "hello")

			rec := env.PostTelegramUpdate(t, bot, update)

			require.Equal(t, http.StatusOK, rec.Code)
			received := env.QueuedMatching(t, systemevent.TelegramReceived, nil)
			assert.Empty(t, received)
		})
	}
}

// A Visitor's chat that a link issued for a Contact starts again becomes that Contact's: it is
// announced as bound to it, and nobody lost it.
func TestAVisitorsChatStartedAgainByAContactsLinkBecomesTheContacts(t *testing.T) {
	env := testhelper.Setup(t)
	bot := collectAcmeBot(env)
	update := testhelper.TelegramMessage(9, 6005, "/start "+fixtures.StartTokenAcmeOpenToken)

	rec := env.PostTelegramUpdate(t, bot, update)

	require.Equal(t, http.StatusOK, rec.Code)
	unbound := env.QueuedMatching(t, systemevent.TelegramUnbound, nil)
	assert.Empty(t, unbound)
	env.QueuedOne(t, systemevent.TelegramBound, map[string]any{"contactId": fixtures.ContactLiamID})
	chat := env.Unscoped.Binding.Query().Where(binding.Destination("6005")).OnlyX(t.Context())
	assert.Equal(t, new(int64(fixtures.ContactLiamID)), chat.ContactID)
	assert.Nil(t, chat.VisitorID)
}
