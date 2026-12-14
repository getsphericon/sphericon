package collect_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/binding"
	entcontact "github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/starttoken"
	"github.com/getsphericon/sphericon/ent/visitor"
	collectapi "github.com/getsphericon/sphericon/gen/collect"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

func startLink(t *testing.T, env *testhelper.TestEnv, visitorID string) *collectapi.CollectTelegramStartLink {
	t.Helper()
	// test writes: the Visitor's Telegram start link is the operation under test of the callers: they start the chat from it and assert the Binding it makes to the Visitor and what a later Identify does with that chat
	link, err := env.CollectAcme(t).CollectTelegramStartLinksCreate(t.Context(), &collectapi.CollectTelegramStartLinkInput{VisitorId: visitorID})
	require.NoError(t, err)
	return link
}

// contactChats is the Telegram chats the Contact with the email is reached through, as its card
// lists them.
func contactChats(t *testing.T, env *testhelper.TestEnv, email string) []siteapi.SiteBindingResource {
	t.Helper()
	contact := env.Unscoped.Contact.Query().Where(entcontact.WorkspaceID(fixtures.AcmeID), entcontact.Email(emailaddress.Address(email))).OnlyX(t.Context())
	chats, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteTelegramListBindings(t.Context(), siteapi.SiteTelegramListBindingsParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ContactId: testhelper.EID[siteapi.EntityId](contact.ID),
	})
	require.NoError(t, err)
	return chats
}

// The tracker's link binds the chat that starts the bot to the Visitor, with no Event. An Identify
// through the public collect key proves nothing (ADR 0171), so the chat stays the Visitor's and
// reaches no Contact.
func TestAVisitorStartLinkBindsTheChatToTheVisitorAndAClaimedIdentifyLeavesItThere(t *testing.T) {
	env := testhelper.Setup(t)
	bot := env.AcmeTelegram(t)

	link := startLink(t, env, "dev-tg")
	env.StartTelegram(t, bot, 1, 6001, link.URL)
	// test writes: the claimed Identify is the step under test: the chat stays the Visitor's after it
	env.IdentifyVisitor(t, "dev-tg", "tracker.person@example.com")

	assert.Contains(t, link.URL, "https://t.me/"+testhelper.AcmeTelegramUsername+"?start=")
	vis := env.Unscoped.Visitor.Query().Where(visitor.WorkspaceID(fixtures.AcmeID), visitor.VisitorID("dev-tg")).OnlyX(t.Context())
	owned := env.Unscoped.Binding.Query().Where(binding.Destination("6001")).OnlyX(t.Context())
	require.NotNil(t, owned.VisitorID)
	assert.Equal(t, vis.ID, *owned.VisitorID, "the chat is the Visitor's")
	assert.Nil(t, owned.ContactID)
	bound := env.QueuedMatching(t, systemevent.TelegramBound, nil)
	assert.Empty(t, bound, "a Visitor's Binding records no Event")
	chats := contactChats(t, env, "tracker.person@example.com")
	assert.Empty(t, chats, "the claimed Contact is not reached")
}

// The order does not matter: a chat started after the claimed Identify is the Visitor's as well.
func TestAChatStartedAfterAClaimedIdentifyIsTheVisitors(t *testing.T) {
	env := testhelper.Setup(t)
	bot := env.AcmeTelegram(t)

	// test writes: the claimed Identify is the step under test: the chat stays the Visitor's after it
	env.IdentifyVisitor(t, "dev-after", "after.person@example.com")
	env.StartTelegram(t, bot, 2, 6002, startLink(t, env, "dev-after").URL)

	owned := env.Unscoped.Binding.Query().Where(binding.Destination("6002")).OnlyX(t.Context())
	assert.Nil(t, owned.ContactID)
	chats := contactChats(t, env, "after.person@example.com")
	assert.Empty(t, chats)
	bound := env.QueuedMatching(t, systemevent.TelegramBound, nil)
	assert.Empty(t, bound)
}

// Nobot has a Telegram bot and no default one.
func TestAVisitorStartLinkIsRefusedWithoutAnEnabledDefaultBot(t *testing.T) {
	env := testhelper.Setup(t)

	before := env.Unscoped.StartToken.Query().IDsX(t.Context())

	_, err := env.CollectWithKey(t, fixtures.NobotCollectKey).CollectTelegramStartLinksCreate(t.Context(), &collectapi.CollectTelegramStartLinkInput{VisitorId: "dev-nobot"})

	testhelper.CollectRefusal(t, err, http.StatusBadRequest)
	issued := env.Unscoped.StartToken.Query().Where(starttoken.IDNotIn(before...)).IDsX(t.Context())
	assert.Empty(t, issued, "no token is issued")
}

// A message from a Visitor's chat is nobody's, before a claimed Identify and after it: no
// telegram.received is recorded.
func TestAMessageFromAVisitorsChatIsNobodysEvenAfterAClaimedIdentify(t *testing.T) {
	env := testhelper.Setup(t)
	bot := env.AcmeTelegram(t)
	env.StartTelegram(t, bot, 3, 6003, startLink(t, env, "dev-received").URL)

	env.PostTelegramUpdate(t, bot, testhelper.TelegramMessage(4, 6003, "before"))
	// test writes: the claimed Identify is the step under test: the chat stays the Visitor's after it
	env.IdentifyVisitor(t, "dev-received", "received.person@example.com")
	env.PostTelegramUpdate(t, bot, testhelper.TelegramMessage(5, 6003, "after"))

	received := env.QueuedMatching(t, systemevent.TelegramReceived, nil)
	assert.Empty(t, received)
}

// A Visitor's chat that a link issued for a Contact starts again becomes that Contact's: it is
// announced as bound to it, and nobody lost it.
func TestAVisitorsChatStartedAgainByAContactsLinkBecomesTheContacts(t *testing.T) {
	env := testhelper.Setup(t)
	bot := env.AcmeTelegram(t)
	env.StartTelegram(t, bot, 8, 6005, startLink(t, env, "dev-same").URL)
	contact := env.Unscoped.Contact.GetX(t.Context(), fixtures.ContactAliceID)

	// test writes: the Contact link starting the chat again is the operation under test
	env.BindTelegram(t, bot, contact.ID, 6005, 9)

	unbound := env.QueuedMatching(t, systemevent.TelegramUnbound, nil)
	assert.Empty(t, unbound)
	env.QueuedOne(t, systemevent.TelegramBound, map[string]any{"contactId": contact.ID})
	chat := env.Unscoped.Binding.Query().Where(binding.Destination("6005")).OnlyX(t.Context())
	assert.Equal(t, contact.ID, lo.FromPtr(chat.ContactID))
	chats := contactChats(t, env, fixtures.ContactAliceEmail)
	chatIDs := lo.Map(chats, func(c siteapi.SiteBindingResource, _ int) int64 { return testhelper.Key(c.ID) })
	assert.Equal(t, []int64{chat.ID}, chatIDs)
}
