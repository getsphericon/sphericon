package jobs_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/systemevent"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// An Erasure leaves nothing that names the erased person's Destinations (ADR 0021): no click Event
// keeps the number or the Telegram user its message went to, and no queued job, a refusal's
// reach-back or an event's, holds one.

// eraseInLacuna erases the Lacuna Contact through /api, as the customer does.
func eraseInLacuna(t *testing.T, env *testhelper.TestEnv, contactID int64) {
	t.Helper()
	eraser := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.LacunaID, apitokens.ScopeContactsErase))
	// test writes: the Erasure of the Contact is the operation under test: the test asserts what it removes and what stays
	require.NoError(t, eraser.ContactsDelete(t.Context(), externalapi.ContactsDeleteParams{ID: testhelper.EID[externalapi.EntityId](contactID)}))
}

// queuedNaming is the queued jobs whose args name destination: the event jobs whose event names it
// (by their event's name) and the refusals' reach-backs of it.
func queuedNaming(t *testing.T, env *testhelper.TestEnv, destination string) []string {
	t.Helper()
	quoted := `"` + destination + `"`
	named := lo.FilterMap(env.QueuedEnvelopes(t), func(e events.Envelope, _ int) (string, bool) {
		return e.Name, strings.Contains(string(e.Data), quoted)
	})
	reachBacks := lo.FilterMap(env.JobsOf(t, jobs.TrackingWithdrawalArgs{}.Kind()), func(args map[string]any, _ int) (string, bool) {
		return "reach-back", args["destination"] == destination
	})
	return append(named, reachBacks...)
}

// loggedDestinations is the Destinations Lacuna's Event log shows on its Events of action, as its
// Owner reads them ("" for an Event that names none).
func loggedDestinations(t *testing.T, env *testhelper.TestEnv, action string) []string {
	t.Helper()
	lena := env.SiteActor(t, fixtures.LacunaOwnerLenaEmail)
	res, err := lena.SiteEventsList(t.Context(), siteapi.SiteEventsListParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.LacunaID), Action: siteapi.NewOptString(action),
		IncludeMachine: siteapi.NewOptBool(true), PageSize: siteapi.NewOptInt32(100),
	})
	require.NoError(t, err)
	return lo.Map(res.Items, func(e siteapi.SiteEventResource, _ int) string {
		raw, named := e.Properties.Or(nil)["destination"]
		if !named {
			return ""
		}
		var destination string
		require.NoError(t, json.Unmarshal(raw, &destination))
		return destination
	})
}

// clickPhones is the phone of each of Lacuna's sms.clicked Events: a column no surface shows, read
// from the table as an Erasure test reads what it erased.
func clickPhones(t *testing.T, env *testhelper.TestEnv) []*string {
	t.Helper()
	clicks, err := env.DB.Scoped(fixtures.LacunaID).Event().Query().Where(event.Action(systemevent.SmsClicked)).All(t.Context())
	require.NoError(t, err)
	return lo.Map(clicks, func(e *ent.Event, _ int) *string { return e.Phone })
}

// A click of an SMS names the number the text went to; once its Contact is erased the click stays,
// a count with no number in its properties or its phone.
func TestAnErasureLeavesNoSMSClickThatNamesTheNumber(t *testing.T) {
	env := testhelper.Setup(t)
	env.LacunaTwilio(t)
	// test writes: the send of the Broadcast through the delivery job is the step the scenario walks through: the test then asserts what the click, refusal or erasure does to the messages this send leaves
	sendErr := env.SendBroadcastThrough(t, testhelper.Module[*outboundmessages.Module](env), fixtures.BroadcastLacunaSmsLinksID)
	require.NoError(t, sendErr)
	paths := smsShortPaths(t, env)
	tracked := lacunaTrackedLinks(t, env, fixtures.BroadcastLacunaSmsLinksID, outboundmessage.Destination(fixtures.ContactLacunaBeaPhone))
	requireTrackedAs(t, tracked, paths, []string{smsOffer, smsCart})
	follow(t, env, paths[1], browserUA)
	number := fixtures.ContactLacunaBeaPhone
	logged := loggedDestinations(t, env, systemevent.SmsClicked)
	require.Equal(t, []string{number}, logged, "the click names the number")
	phones := clickPhones(t, env)
	require.Equal(t, []*string{&number}, phones, "the click's phone is the number")

	eraseInLacuna(t, env, fixtures.ContactLacunaBeaID)

	logged = loggedDestinations(t, env, systemevent.SmsClicked)
	assert.Equal(t, []string{""}, logged, "the click keeps no number")
	phones = clickPhones(t, env)
	assert.Equal(t, []*string{nil}, phones, "nor a phone")
}

// A click of a Telegram message names the user the message went to; once its Contact is erased the
// click stays, a count with no user id.
func TestAnErasureLeavesNoTelegramClickThatNamesTheUser(t *testing.T) {
	env := testhelper.Setup(t)
	env.LacunaTelegram(t)
	// test writes: the send of the Broadcast through the delivery job is the step the scenario walks through: the test then asserts what the click, refusal or erasure does to the messages this send leaves
	sendErr := env.SendBroadcastThrough(t, testhelper.Module[*outboundmessages.Module](env), fixtures.BroadcastLacunaTelegramClicksID)
	require.NoError(t, sendErr)
	tias, tiaButtons := shortPaths(t, env, tiaOtherChat)
	// The message to Tia's two chats is one, stored under the chat it reached first.
	tiaTracked := lacunaTrackedLinks(t, env, fixtures.BroadcastLacunaTelegramClicksID, outboundmessage.ContactID(fixtures.ContactLacunaTwoChatsID))
	requireTrackedAs(t, tiaTracked, append(tias, tiaButtons...), []string{textLink, buttonLink})
	follow(t, env, tias[0], browserUA)
	logged := loggedDestinations(t, env, systemevent.TelegramClicked)
	require.Equal(t, []string{tiaChat}, logged, "the click names the user the message went to")

	eraseInLacuna(t, env, fixtures.ContactLacunaTwoChatsID)

	logged = loggedDestinations(t, env, systemevent.TelegramClicked)
	assert.Equal(t, []string{""}, logged, "the click keeps no user id")
}

// A refusal of a number queues its reach-back, which names the number; an Erasure of its Contact
// before the job runs does the job's work itself and leaves no queued job naming the number.
func TestAnErasureBeforeTheReachBackLeavesNoQueuedJobNamingTheNumber(t *testing.T) {
	env := testhelper.Setup(t)
	number := fixtures.ContactLacunaBeaPhone
	lacunaTracking(t, env, externalapi.EngagementTrackingChannelSMS, number, externalapi.EngagementTrackingStateDenied)
	naming := queuedNaming(t, env, number)
	require.Contains(t, naming, "reach-back", "the reach-back waits, naming the number")

	eraseInLacuna(t, env, fixtures.ContactLacunaBeaID)

	naming = queuedNaming(t, env, number)
	assert.Empty(t, naming, "no queued job names the number")
}

// The same of a refusal of an address, given in another case than the Contact's: the reach-back
// names the address as it is stored.
func TestAnErasureBeforeTheReachBackLeavesNoQueuedJobNamingTheAddress(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.LacunaID, apitokens.ScopeContactsWrite))
	// test writes: creating the Contact through the API is the step the scenario walks through: the test asserts what the reimport or the incoming text does with it
	created, err := c.ContactsCreate(t.Context(), &externalapi.CreateContactInput{Email: externalapi.NewOptNilEmailAddress("Rae@Lacuna.example")}, externalapi.ContactsCreateParams{})
	require.NoError(t, err)
	lacunaTracking(t, env, externalapi.EngagementTrackingChannelEmail, "RAE@lacuna.example", externalapi.EngagementTrackingStateDenied)
	naming := queuedNaming(t, env, "rae@lacuna.example")
	require.Contains(t, naming, "reach-back", "the reach-back waits, naming the address")

	eraseInLacuna(t, env, testhelper.Key(created.Response.ID))

	naming = queuedNaming(t, env, "rae@lacuna.example")
	assert.Empty(t, naming, "no queued job names the address")
}

// The same of a refusal of one of a Contact's Telegram chats: the reach-back names the user id.
func TestAnErasureBeforeTheReachBackLeavesNoQueuedJobNamingTheTelegramUser(t *testing.T) {
	env := testhelper.Setup(t)
	lacunaTracking(t, env, externalapi.EngagementTrackingChannelTelegram, tiaOtherChat, externalapi.EngagementTrackingStateDenied)
	naming := queuedNaming(t, env, tiaOtherChat)
	require.Contains(t, naming, "reach-back", "the reach-back waits, naming the user")

	eraseInLacuna(t, env, fixtures.ContactLacunaTwoChatsID)

	naming = queuedNaming(t, env, tiaOtherChat)
	assert.Empty(t, naming, "no queued job names the user")
}

// Consent a number gave before any Contact had it names the number alone; once a Contact that took
// the number is erased, no queued job of that consent's Event names the number.
func TestAnErasureLeavesNoQueuedJobOfTheConsentItsNumberGaveBeforeItWasAContact(t *testing.T) {
	env := testhelper.Setup(t)
	const number = "+16175557790"
	lacunaTracking(t, env, externalapi.EngagementTrackingChannelSMS, number, externalapi.EngagementTrackingStateGranted)
	naming := queuedNaming(t, env, number)
	require.Contains(t, naming, systemevent.SmsEngagementTrackingGranted, "the consent's Event names the number")
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.LacunaID, apitokens.ScopeContactsWrite))
	// test writes: creating the Contact through the API is the step the scenario walks through: the test asserts what the reimport or the incoming text does with it
	created, err := c.ContactsCreate(t.Context(), &externalapi.CreateContactInput{Phone: externalapi.NewOptNilString(number)}, externalapi.ContactsCreateParams{})
	require.NoError(t, err)

	eraseInLacuna(t, env, testhelper.Key(created.Response.ID))

	naming = queuedNaming(t, env, number)
	assert.Empty(t, naming, "no queued job names the number")
}
