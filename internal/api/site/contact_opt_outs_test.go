package site_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/unsubscribe"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/runstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/unsubscribevia"
)

// optOutOf is the body of an opt-out a member records on the Channel from src.
func optOutOf(ch siteapi.ChannelStateChannel, src sendingsource.Source) *siteapi.ContactOptOutInput {
	in := siteapi.SendingSourceInput{Kind: siteapi.SendingSourceKind(src.Kind())}
	if id, ok := src.AutomationID(); ok {
		in.AutomationID = siteapi.NewOptEntityID(testhelper.EID[siteapi.EntityID](id))
	}
	return &siteapi.ContactOptOutInput{Channel: ch, SendingSource: in}
}

// optOutParams names a Contact of the Workspace for an opt-out.
func optOutParams(workspaceID, contactID int64) siteapi.SiteContactOptOutsCreateParams {
	return siteapi.SiteContactOptOutsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](workspaceID), ContactID: testhelper.EID[siteapi.EntityID](contactID)}
}

// acmeChannelOf is one Channel's entry in an Acme Contact's consent read.
func acmeChannelOf(t *testing.T, c *siteapi.Client, contactID int64, ch siteapi.ChannelStateChannel) siteapi.ChannelConsent {
	t.Helper()
	return siteChannelOf(t, c, siteapi.SiteContactConsentsGetParams{WorkspaceID: acme(), ContactID: testhelper.EID[siteapi.EntityID](contactID)}, ch)
}

// nextSend is the Send eligibility of the next marketing send of src to the Destination on the
// Channel: the decision a Broadcast or an Automation step takes before it sends.
func nextSend(t *testing.T, env *testhelper.TestEnv, ch channels.Channel, destination string, src sendingsource.Source) eligibility.Decision {
	t.Helper()
	d, err := eligibility.New().Check(t.Context(), env.DB.Scoped(fixtures.AcmeID), eligibility.CheckInput{
		Channel: ch, Destination: destination, Mode: eligibility.Marketing(src),
	})
	require.NoError(t, err)
	return d
}

// optOutsByHand are the Sending sources of the opt-outs recorded by hand of the Destination on the Channel.
func optOutsByHand(t *testing.T, env *testhelper.TestEnv, ch channels.Channel, destination string) []sendingsource.Kind {
	t.Helper()
	rows, err := env.DB.Scoped(fixtures.AcmeID).Unsubscribe().Query().
		Where(unsubscribe.ChannelEQ(ch), unsubscribe.Destination(destination), unsubscribe.ViaEQ(unsubscribevia.Manual)).All(t.Context())
	require.NoError(t, err)
	return lo.Map(rows, func(row *ent.Unsubscribe, _ int) sendingsource.Kind { return row.SendingSource })
}

// A member records an opt-out of Alice's address that reached them by phone, of each scope email
// takes: it is recorded as made by hand, and the next send of that source is Skipped, while one of
// another source goes unless everything was left.
func TestSiteContactOptOutsCreateRecordsAnEmailOptOutOfEachScope(t *testing.T) {
	welcome := sendingsource.Automation(fixtures.AutomationWelcomeSeriesID)
	for name, tc := range map[string]struct {
		left, other sendingsource.Source
		skipped     skipreason.Reason
		otherSends  bool
	}{
		"of Broadcasts":     {sendingsource.Broadcasts(), welcome, skipreason.UnsubscribedSource, true},
		"of everything":     {sendingsource.Everything(), welcome, skipreason.UnsubscribedEverything, false},
		"of one Automation": {welcome, sendingsource.Broadcasts(), skipreason.UnsubscribedSource, true},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			mary := env.SiteActor(t, fixtures.MemberMaryEmail)
			params := optOutParams(fixtures.AcmeID, fixtures.ContactAliceID)
			form := optOutOf(siteapi.ChannelStateChannelEmail, tc.left)

			err := mary.SiteContactOptOutsCreate(t.Context(), form, params)

			require.NoError(t, err)
			recorded := optOutsByHand(t, env, channels.Email, fixtures.ContactAliceEmail)
			left := nextSend(t, env, channels.Email, fixtures.ContactAliceEmail, tc.left)
			other := nextSend(t, env, channels.Email, fixtures.ContactAliceEmail, tc.other)
			assert.Equal(t, []sendingsource.Kind{tc.left.Kind()}, recorded)
			assert.Equal(t, eligibility.Decision{Reason: tc.skipped}, left)
			assert.Equal(t, tc.otherSends, other.Eligible, "another source")
		})
	}
}

// Manual email opt-outs leave the Contact's Enrollment active by default.
func TestSiteContactOptOutsCreateKeepsTheEnrollmentActive(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	params := optOutParams(fixtures.AcmeID, fixtures.ContactTelegramErasableID)
	form := optOutOf(siteapi.ChannelStateChannelEmail, sendingsource.Automation(fixtures.AutomationWelcomeSeriesID))

	err := mary.SiteContactOptOutsCreate(t.Context(), form, params)

	require.NoError(t, err)
	enrollment := env.Unscoped.AutomationRun.GetX(t.Context(), fixtures.AutomationRunWelcomeWaitingLaterID)
	assert.Equal(t, runstate.ProgressStateActive, enrollment.ProgressState)
}

// The page offers only the Workspace's unarchived Automations that send email, and the operation
// holds to the same: one without an email step and another Workspace's are refused, as a narrower
// source on SMS and Telegram is and a Channel the Contact has no current Destination on (its section
// shows history alone), and nothing is recorded.
func TestSiteContactOptOutsCreateRefusesASourceTheChannelOrWorkspaceDoesNotOffer(t *testing.T) {
	const email, sms, telegram = siteapi.ChannelStateChannelEmail, siteapi.ChannelStateChannelSMS, siteapi.ChannelStateChannelTelegram
	welcome := sendingsource.Automation(fixtures.AutomationWelcomeSeriesID)
	for name, tc := range map[string]struct {
		ch        siteapi.ChannelStateChannel
		contactID int64
		src       sendingsource.Source
	}{
		"an automation without email": {email, fixtures.ContactAliceID, sendingsource.Automation(fixtures.AutomationTagOnEngagementID)},
		"another workspace's":         {email, fixtures.ContactAliceID, sendingsource.Automation(fixtures.AutomationGlobexID)},
		"broadcasts on sms":           {sms, fixtures.ContactTexterID, sendingsource.Broadcasts()},
		"an automation on sms":        {sms, fixtures.ContactTexterID, welcome},
		"broadcasts on telegram":      {telegram, fixtures.ContactLiamID, sendingsource.Broadcasts()},
		"an automation on telegram":   {telegram, fixtures.ContactLiamID, welcome},
		"no address of the contact":   {email, fixtures.ContactTexterConfirmedID, sendingsource.Everything()},
		"no number of the contact":    {sms, fixtures.ContactAliceID, sendingsource.Everything()},
		"no chat of the contact":      {telegram, fixtures.ContactAliceID, sendingsource.Everything()},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			before := env.Unscoped.Unsubscribe.Query().IDsX(t.Context())

			err := john.SiteContactOptOutsCreate(t.Context(), optOutOf(tc.ch, tc.src), optOutParams(fixtures.AcmeID, tc.contactID))

			testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			after := env.Unscoped.Unsubscribe.Query().IDsX(t.Context())
			assert.ElementsMatch(t, before, after)
		})
	}
}

func TestSiteContactOptOutsCreateFindsNoContactOfAnotherWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := optOutParams(fixtures.AcmeID, fixtures.TyrellMatrixConfirmedID)
	form := optOutOf(siteapi.ChannelStateChannelEmail, sendingsource.Broadcasts())

	err := john.SiteContactOptOutsCreate(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

// An archived Automation that sends email is not a source the page offers: the opt-out naming it is
// refused and nothing is recorded (Meridian's archived Automation, its Contact and its Owner).
func TestSiteContactOptOutsCreateRefusesAnArchivedAutomation(t *testing.T) {
	env := testhelper.Setup(t)
	mona := env.SiteActor(t, fixtures.MeridianOwnerMonaEmail)
	params := optOutParams(fixtures.MeridianID, fixtures.ContactMeridianEnrolledID)
	form := optOutOf(siteapi.ChannelStateChannelEmail, sendingsource.Automation(fixtures.AutomationMeridianArchivedID))

	err := mona.SiteContactOptOutsCreate(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	recorded := env.Unscoped.Unsubscribe.Query().Where(unsubscribe.AutomationID(fixtures.AutomationMeridianArchivedID)).IDsX(t.Context())
	assert.Empty(t, recorded)
}

// SMS and Telegram take an opt-out of everything: the Contact's phone, and the Telegram user of its
// chat, get no more marketing, and it is recorded as made by hand.
func TestSiteContactOptOutsCreateRecordsAnOptOutOfEverythingOnSMSAndTelegram(t *testing.T) {
	for name, tc := range map[string]struct {
		ch          siteapi.ChannelStateChannel
		contactID   int64
		channel     channels.Channel
		destination string
	}{
		"sms":      {siteapi.ChannelStateChannelSMS, fixtures.ContactTexterID, channels.SMS, fixtures.ContactTexterPhone},
		"telegram": {siteapi.ChannelStateChannelTelegram, fixtures.ContactLiamID, channels.Telegram, fixtures.BindingLiamDestination},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			mary := env.SiteActor(t, fixtures.MemberMaryEmail)

			err := mary.SiteContactOptOutsCreate(t.Context(), optOutOf(tc.ch, sendingsource.Everything()), optOutParams(fixtures.AcmeID, tc.contactID))

			require.NoError(t, err)
			recorded := optOutsByHand(t, env, tc.channel, tc.destination)
			next := nextSend(t, env, tc.channel, tc.destination, sendingsource.Broadcasts())
			assert.Equal(t, []sendingsource.Kind{sendingsource.KindEverything}, recorded)
			assert.Equal(t, skipreason.UnsubscribedEverything, next.Reason)
		})
	}
}
