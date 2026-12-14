package site_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
)

// optOutOf is the body of an opt-out a member records on the Channel from src.
func optOutOf(ch siteapi.ChannelStateChannel, src sendingsource.Source) *siteapi.ContactOptOutInput {
	in := siteapi.SendingSourceInput{Kind: siteapi.SendingSourceKind(src.Kind())}
	if id, ok := src.AutomationID(); ok {
		in.AutomationId = siteapi.NewOptEntityId(testhelper.EID[siteapi.EntityId](id))
	}
	return &siteapi.ContactOptOutInput{Channel: ch, SendingSource: in}
}

// optOutParams names a Contact of the Workspace for an opt-out.
func optOutParams(workspaceID, contactID int64) siteapi.SiteContactOptOutsCreateParams {
	return siteapi.SiteContactOptOutsCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](workspaceID), ContactId: testhelper.EID[siteapi.EntityId](contactID)}
}

// acmeChannelOf is one Channel's entry in an Acme Contact's consent read.
func acmeChannelOf(t *testing.T, c *siteapi.Client, contactID int64, ch siteapi.ChannelStateChannel) siteapi.ChannelConsent {
	t.Helper()
	return siteChannelOf(t, c, siteapi.SiteContactConsentsGetParams{WorkspaceId: acme(), ContactId: testhelper.EID[siteapi.EntityId](contactID)}, ch)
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

// manualOptOut is the opt-out row the consent read lists for one recorded by hand from src.
func manualOptOut(src sendingsource.Source) func(siteapi.StandingOptOut) bool {
	return func(o siteapi.StandingOptOut) bool {
		return o.SendingSource.Kind == siteapi.SendingSourceKind(src.Kind()) &&
			o.Via == siteapi.NewNilOptOutVia(siteapi.OptOutViaManual) && o.Message.Null
	}
}

// A member records an opt-out of Alice's address that reached them by phone, of each scope email
// takes: the row reads as recorded by hand, with no message, and the next send of that source is
// Skipped, while one of another source goes unless everything was left.
func TestAMemberRecordsAnEmailOptOutOfEachScopeFromTheContactsPage(t *testing.T) {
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
			member := env.SiteActor(t, fixtures.MemberMaryEmail)

			err := member.SiteContactOptOutsCreate(t.Context(), optOutOf(siteapi.ChannelStateChannelEmail, tc.left), optOutParams(fixtures.AcmeID, fixtures.ContactAliceID))
			require.NoError(t, err)
			email := acmeChannelOf(t, member, fixtures.ContactAliceID, siteapi.ChannelStateChannelEmail)
			left := nextSend(t, env, channels.Email, fixtures.ContactAliceEmail, tc.left)
			other := nextSend(t, env, channels.Email, fixtures.ContactAliceEmail, tc.other)

			assert.True(t, lo.ContainsBy(email.OptOuts, manualOptOut(tc.left)), "the row is recorded by hand: %+v", email.OptOuts)
			assert.False(t, left.Eligible)
			assert.Equal(t, tc.skipped, left.Reason)
			assert.Equal(t, tc.otherSends, other.Eligible, "another source")
		})
	}
}

// An opt-out of an Automation recorded by hand ends the Contact's Enrollment in it, as the
// person's own link does.
func TestAnOptOutOfAnAutomationFromTheContactsPageEndsTheEnrollment(t *testing.T) {
	env := testhelper.Setup(t)
	member := env.SiteActor(t, fixtures.MemberMaryEmail)
	ctx := t.Context()
	enrollment := siteapi.SiteEnrollmentsGetParams{
		WorkspaceId: acme(), AutomationId: testhelper.EID[siteapi.EntityId](fixtures.AutomationWelcomeSeriesID),
		EnrollmentId: testhelper.EID[siteapi.EntityId](fixtures.AutomationRunWelcomeWaitingLaterID),
	}
	before, err := member.SiteEnrollmentsGet(ctx, enrollment)
	require.NoError(t, err)

	err = member.SiteContactOptOutsCreate(ctx, optOutOf(siteapi.ChannelStateChannelEmail, sendingsource.Automation(fixtures.AutomationWelcomeSeriesID)),
		optOutParams(fixtures.AcmeID, fixtures.ContactTelegramErasableID))
	require.NoError(t, err)
	after, err := member.SiteEnrollmentsGet(ctx, enrollment)
	require.NoError(t, err)

	assert.Equal(t, siteapi.EnrollmentProgressStateActive, before.ProgressState)
	assert.Equal(t, siteapi.EnrollmentProgressStateExited, after.ProgressState)
}

// The page offers only the Workspace's unarchived Automations that send email, and the operation
// holds to the same: an archived one, one without an email step and another Workspace's are
// refused, as a narrower source on SMS and Telegram is and a Channel the Contact has no current
// Destination on (its section shows history alone), and nothing is recorded.
func TestAnOptOutFromTheContactsPageRefusesASourceTheChannelOrWorkspaceDoesNotOffer(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()

	for name, tc := range map[string]struct {
		ch        siteapi.ChannelStateChannel
		contactID int64
		src       sendingsource.Source
	}{
		"an automation without email":   {siteapi.ChannelStateChannelEmail, fixtures.ContactAliceID, sendingsource.Automation(fixtures.AutomationTagOnEngagementID)},
		"another workspace's":           {siteapi.ChannelStateChannelEmail, fixtures.ContactAliceID, sendingsource.Automation(fixtures.AutomationGlobexID)},
		"broadcasts on sms":             {siteapi.ChannelStateChannelSMS, fixtures.ContactTexterID, sendingsource.Broadcasts()},
		"an automation on sms":          {siteapi.ChannelStateChannelSMS, fixtures.ContactTexterID, sendingsource.Automation(fixtures.AutomationWelcomeSeriesID)},
		"broadcasts on telegram":        {siteapi.ChannelStateChannelTelegram, fixtures.ContactLiamID, sendingsource.Broadcasts()},
		"an automation on telegram":     {siteapi.ChannelStateChannelTelegram, fixtures.ContactLiamID, sendingsource.Automation(fixtures.AutomationWelcomeSeriesID)},
		"no address of the contact":     {siteapi.ChannelStateChannelEmail, fixtures.ContactTexterConfirmedID, sendingsource.Everything()},
		"no number of the contact":      {siteapi.ChannelStateChannelSMS, fixtures.ContactAliceID, sendingsource.Everything()},
		"no chat of the contact":        {siteapi.ChannelStateChannelTelegram, fixtures.ContactAliceID, sendingsource.Everything()},
		"an automation of no workspace": {siteapi.ChannelStateChannelEmail, fixtures.ContactAliceID, sendingsource.Automation(999999)},
	} {
		err := owner.SiteContactOptOutsCreate(ctx, optOutOf(tc.ch, tc.src), optOutParams(fixtures.AcmeID, tc.contactID))
		testhelper.SiteRefusal(t, err, http.StatusBadRequest, name)
	}
	foreign := owner.SiteContactOptOutsCreate(ctx, optOutOf(siteapi.ChannelStateChannelEmail, sendingsource.Broadcasts()), optOutParams(fixtures.AcmeID, fixtures.TyrellMatrixConfirmedID))
	email := acmeChannelOf(t, owner, fixtures.ContactAliceID, siteapi.ChannelStateChannelEmail)
	sms := acmeChannelOf(t, owner, fixtures.ContactTexterID, siteapi.ChannelStateChannelSMS)
	telegram := acmeChannelOf(t, owner, fixtures.ContactLiamID, siteapi.ChannelStateChannelTelegram)

	testhelper.SiteRefusal(t, foreign, http.StatusNotFound)
	assert.Empty(t, email.OptOuts)
	assert.Empty(t, sms.OptOuts)
	assert.Empty(t, telegram.OptOuts)
}

// An archived Automation that sends email is not a source the page offers: the opt-out naming it is
// refused and nothing is recorded (Meridian's archived Automation, its Contact and its Owner).
func TestAnOptOutFromTheContactsPageRefusesAnArchivedAutomation(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.MeridianOwnerMonaEmail)

	err := owner.SiteContactOptOutsCreate(t.Context(), optOutOf(siteapi.ChannelStateChannelEmail, sendingsource.Automation(fixtures.AutomationMeridianArchivedID)),
		optOutParams(fixtures.MeridianID, fixtures.ContactMeridianEnrolledID))
	email := siteChannelOf(t, owner, siteapi.SiteContactConsentsGetParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.MeridianID), ContactId: testhelper.EID[siteapi.EntityId](fixtures.ContactMeridianEnrolledID)}, siteapi.ChannelStateChannelEmail)

	testhelper.SiteRefusal(t, err, http.StatusBadRequest, "an archived automation")
	assert.Empty(t, email.OptOuts)
}

// SMS and Telegram take an opt-out of everything: the Contact's phone, and the Telegram user of its
// chat, get no more marketing, and the row reads as recorded by hand.
func TestAMemberRecordsAnSMSAndATelegramOptOutFromTheContactsPage(t *testing.T) {
	env := testhelper.Setup(t)
	member := env.SiteActor(t, fixtures.MemberMaryEmail)
	ctx := t.Context()

	err := member.SiteContactOptOutsCreate(ctx, optOutOf(siteapi.ChannelStateChannelSMS, sendingsource.Everything()), optOutParams(fixtures.AcmeID, fixtures.ContactTexterID))
	require.NoError(t, err)
	err = member.SiteContactOptOutsCreate(ctx, optOutOf(siteapi.ChannelStateChannelTelegram, sendingsource.Everything()), optOutParams(fixtures.AcmeID, fixtures.ContactLiamID))
	require.NoError(t, err)
	sms := acmeChannelOf(t, member, fixtures.ContactTexterID, siteapi.ChannelStateChannelSMS)
	telegram := acmeChannelOf(t, member, fixtures.ContactLiamID, siteapi.ChannelStateChannelTelegram)
	texted := nextSend(t, env, channels.SMS, fixtures.ContactTexterPhone, sendingsource.Broadcasts())
	messaged := nextSend(t, env, channels.Telegram, telegram.Destination.Value, sendingsource.Broadcasts())

	assert.Equal(t, siteapi.ChannelStateOptedOut, sms.State)
	assert.True(t, lo.ContainsBy(sms.OptOuts, manualOptOut(sendingsource.Everything())), "%+v", sms.OptOuts)
	assert.False(t, texted.Eligible)
	assert.Equal(t, siteapi.ChannelStateOptedOut, telegram.State)
	assert.True(t, lo.ContainsBy(telegram.OptOuts, manualOptOut(sendingsource.Everything())), "%+v", telegram.OptOuts)
	assert.False(t, messaged.Eligible)
}

// The SMS opt-out operation the page used before is gone: the one operation records every Channel's.
func TestTheSMSOptOutOperationIsGone(t *testing.T) {
	env := testhelper.Setup(t)
	token := env.SiteToken(t, fixtures.OwnerJohnEmail, nil)
	path := fmt.Sprintf("/site/workspaces/%d/contacts/%d/sms-opt-outs", fixtures.AcmeID, fixtures.ContactTexterID)

	rec := sendWithSession(t, env, http.MethodPost, path, token, "")

	assert.Equal(t, http.StatusNotFound, rec.Code)
}
