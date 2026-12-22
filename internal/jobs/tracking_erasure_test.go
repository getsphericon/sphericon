package jobs_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/riverqueue/river/rivertype"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// An Erasure leaves nothing that names the erased person's Destinations (ADR 0021): no click Event
// keeps the number or the Telegram user its message went to. A refusal's queued reach-back is left
// to its worker, which does nothing the Erasure has not done.

// eraseInLacuna erases the Lacuna Contact through /api, as the customer does.
func eraseInLacuna(t *testing.T, env *testhelper.TestEnv, contactID int64) {
	t.Helper()
	eraseIn(t, env, fixtures.LacunaID, contactID)
}

// eraseIn erases the Contact of the Workspace through /api, as the customer does.
func eraseIn(t *testing.T, env *testhelper.TestEnv, workspaceID, contactID int64) {
	t.Helper()
	eraser := env.ExternalWithToken(t, env.ScopedBearerFor(t, workspaceID, apitokens.ScopeContactsErase))
	// test writes: the Erasure of the Contact through /api is the operation under test in every caller: no click, queued job or Event may name its number or user afterwards
	require.NoError(t, eraser.ContactsDelete(t.Context(), externalapi.ContactsDeleteParams{ContactID: testhelper.EID[externalapi.EntityID](contactID)}))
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

// waitingReachBacksNaming is the reach-backs of the refusals of destination that still wait to run.
func waitingReachBacksNaming(t *testing.T, env *testhelper.TestEnv, destination string) []int64 {
	t.Helper()
	var ids []int64
	for _, row := range env.JobRowsOf(t, jobs.TrackingWithdrawalArgs{}.Kind()) {
		var args map[string]any
		require.NoError(t, json.Unmarshal(row.EncodedArgs, &args))
		if args["destination"] == destination && row.State == rivertype.JobStateAvailable {
			ids = append(ids, row.ID)
		}
	}
	return ids
}

// loggedDestinationsIn reads the clicks of one Channel as the Workspace Owner.
func loggedDestinationsIn(t *testing.T, env *testhelper.TestEnv, workspaceID int64, ownerEmail string, channel siteapi.ChannelStateChannel) []string {
	t.Helper()
	lena := env.SiteActor(t, ownerEmail)
	res, err := lena.SiteEventsList(t.Context(), siteapi.SiteEventsListParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](workspaceID), Action: siteapi.NewOptString(systemevent.MessageClicked),
		IncludeMachine: siteapi.NewOptBool(true), PageSize: siteapi.NewOptInt32(100),
	})
	require.NoError(t, err)
	clicks := lo.Filter(res.Items, func(e siteapi.SiteEventResource, _ int) bool {
		return e.Channel.Set && e.Channel.Value == channel
	})
	return lo.Map(clicks, func(e siteapi.SiteEventResource, _ int) string {
		raw, named := e.Properties.Or(nil)["destination"]
		if !named {
			return ""
		}
		var destination string
		require.NoError(t, json.Unmarshal(raw, &destination))
		return destination
	})
}

// clickPhones is the phone of each SMS click: a column no surface shows, read
// from the table as an Erasure test reads what it erased.
func clickPhones(t *testing.T, env *testhelper.TestEnv, workspaceID int64) []*string {
	t.Helper()
	clicks, err := env.DB.Scoped(workspaceID).Event().Query().Where(event.Action(systemevent.MessageClicked), events.OnChannel(channels.SMS)).All(t.Context())
	require.NoError(t, err)
	return lo.Map(clicks, func(e *ent.Event, _ int) *string { return e.Phone })
}

// A click of an SMS names the number the text went to; once its Contact is erased the click stays,
// a count with no number in its properties or its phone.
func TestAnErasureLeavesNoSMSClickThatNamesTheNumber(t *testing.T) {
	env := testhelper.Setup(t)
	number := fixtures.ContactLumenBeaPhone
	logged := loggedDestinationsIn(t, env, fixtures.LumenID, fixtures.LumenOwnerLuxEmail, siteapi.ChannelStateChannelSMS)
	require.Equal(t, []string{number}, logged, "the click names the number")
	phones := clickPhones(t, env, fixtures.LumenID)
	require.Equal(t, []*string{&number}, phones, "the click's phone is the number")

	eraseIn(t, env, fixtures.LumenID, fixtures.ContactLumenBeaID)

	logged = loggedDestinationsIn(t, env, fixtures.LumenID, fixtures.LumenOwnerLuxEmail, siteapi.ChannelStateChannelSMS)
	assert.Equal(t, []string{""}, logged, "the click keeps no number")
	phones = clickPhones(t, env, fixtures.LumenID)
	assert.Equal(t, []*string{nil}, phones, "nor a phone")
}

// A click of a Telegram message names the user the message went to; once its Contact is erased the
// click stays, a count with no user id.
func TestAnErasureLeavesNoTelegramClickThatNamesTheUser(t *testing.T) {
	env := testhelper.Setup(t)
	logged := loggedDestinationsIn(t, env, fixtures.LumenID, fixtures.LumenOwnerLuxEmail, siteapi.ChannelStateChannelTelegram)
	require.ElementsMatch(t, []string{tiaChat, benChat, fayChat}, logged, "each click names the user its message went to")

	eraseIn(t, env, fixtures.LumenID, fixtures.ContactLumenTiaID)

	logged = loggedDestinationsIn(t, env, fixtures.LumenID, fixtures.LumenOwnerLuxEmail, siteapi.ChannelStateChannelTelegram)
	assert.ElementsMatch(t, []string{"", benChat, fayChat}, logged, "Tia's click keeps no user id, the others' clicks keep theirs")
}

// A refusal of a number queues its reach-back, which names the number; an Erasure of its Contact
// before the job runs does the job's work itself and leaves the job to its worker (ADR 0021),
// which runs and ends it.
func TestTheReachBackOfANumberRunsAfterItsContactIsErased(t *testing.T) {
	env := testhelper.Setup(t)
	number := fixtures.ContactLacunaBeaPhone
	lacunaTracking(t, env, externalapi.EngagementTrackingChannelSMS, number, externalapi.EngagementTrackingStateDenied)
	naming := queuedNaming(t, env, number)
	require.Contains(t, naming, "reach-back", "the reach-back waits, naming the number")

	eraseInLacuna(t, env, fixtures.ContactLacunaBeaID)

	env.PerformEnqueuedJobs(t, jobs.TrackingWithdrawalArgs{})
	waiting := waitingReachBacksNaming(t, env, number)
	assert.Empty(t, waiting, "the reach-back ran, and no job names the number any more")
}

// The same of a refusal of an address, given in another case than the Contact's: the reach-back
// names the address as it is stored.
func TestTheReachBackOfAnAddressRunsAfterItsContactIsErased(t *testing.T) {
	env := testhelper.Setup(t)
	trackingIn(t, env, fixtures.InitechID, externalapi.EngagementTrackingChannelEmail, "RAE@initech.example", externalapi.EngagementTrackingStateDenied)
	naming := queuedNaming(t, env, "rae@initech.example")
	require.Contains(t, naming, "reach-back", "the reach-back waits, naming the address")

	eraseIn(t, env, fixtures.InitechID, fixtures.ContactInitechRaeID)

	env.PerformEnqueuedJobs(t, jobs.TrackingWithdrawalArgs{})
	waiting := waitingReachBacksNaming(t, env, "rae@initech.example")
	assert.Empty(t, waiting, "the reach-back ran, and no job names the address any more")
}

// The same of a refusal of one of a Contact's Telegram chats: the reach-back names the user id.
func TestTheReachBackOfATelegramUserRunsAfterItsContactIsErased(t *testing.T) {
	env := testhelper.Setup(t)
	lacunaTracking(t, env, externalapi.EngagementTrackingChannelTelegram, tiaOtherChat, externalapi.EngagementTrackingStateDenied)
	naming := queuedNaming(t, env, tiaOtherChat)
	require.Contains(t, naming, "reach-back", "the reach-back waits, naming the user")

	eraseInLacuna(t, env, fixtures.ContactLacunaTwoChatsID)

	env.PerformEnqueuedJobs(t, jobs.TrackingWithdrawalArgs{})
	waiting := waitingReachBacksNaming(t, env, tiaOtherChat)
	assert.Empty(t, waiting, "the reach-back ran, and no job names the user any more")
}

// Consent a number gave before any Contact had it names the number alone; once a Contact that took
// the number is erased, no Event of that consent names the number.
func TestAnErasureLeavesNoEventOfTheConsentItsNumberGaveBeforeItWasAContact(t *testing.T) {
	env := testhelper.Setup(t)
	const number = "+16175557790"
	lacunaTracking(t, env, externalapi.EngagementTrackingChannelSMS, number, externalapi.EngagementTrackingStateGranted)
	naming := queuedNaming(t, env, number)
	require.Contains(t, naming, systemevent.SmsEngagementTrackingGranted, "the consent's Event names the number")
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.LacunaID, apitokens.ScopeContactsWrite))
	// test writes: the Contact is created after the number's consent was given, which is the order the test checks: erasing a Contact that took a number already consenting must leave no Event of that consent naming it
	created, err := c.ContactsCreate(t.Context(), &externalapi.CreateContactInput{Phone: externalapi.NewOptNilString(number)}, externalapi.ContactsCreateParams{})
	require.NoError(t, err)

	eraseInLacuna(t, env, testhelper.Key(created.Response.ID))

	named := env.Unscoped.Event.Query().Where(event.Phone(number)).IDsX(t.Context())
	assert.Empty(t, named, "no Event names the number")
}
