package site_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/engagementtrackingconsent"
	"github.com/getsphericon/sphericon/ent/scoped"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// Engagement tracking consent on a Contact's card (ADR 0120): what a member reads of each of the
// Contact's Destinations, and the grant or the refusal the member records for the person. Initech's
// Refuser refused tracking of both the address and the phone.

// trackingConsents are the Engagement tracking consents a consent read lists, in its order.
func trackingConsents(read *siteapi.ContactConsent) []siteapi.EngagementTrackingConsent {
	return lo.FlatMap(read.Channels, func(channel siteapi.ChannelConsent, _ int) []siteapi.EngagementTrackingConsent {
		return channel.EngagementTracking
	})
}

// An address nothing was recorded of follows the Workspace's default, which tracks.
func TestTheCardReadsTheDefaultOfAnAddressWithNoTrackingConsent(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	params := siteapi.SiteContactConsentsGetParams{WorkspaceID: eid(fixtures.AcmeID), ContactID: eid(fixtures.ContactAliceID)}

	read, err := mary.SiteContactConsentsGet(t.Context(), params)

	require.NoError(t, err)
	consents := trackingConsents(read)
	assert.Equal(t, []siteapi.EngagementTrackingConsent{{
		Channel: siteapi.EngagementTrackingChannelEmail, Destination: fixtures.ContactAliceEmail, State: siteapi.EngagementTrackingReadingDefault,
		Provenance: siteapi.NilEngagementTrackingProvenance{Null: true}, Effective: siteapi.EngagementTrackingDecisionTrack, UpdatedAt: siteapi.NilTimestamp{Null: true},
	}}, consents)
}

// The card lists the Contact's phone and the Telegram user of its chat beside its email address.
func TestTheCardListsThePhoneAndEachChat(t *testing.T) {
	for name, tc := range map[string]struct {
		contactID int64
		want      map[siteapi.EngagementTrackingChannel]string
	}{
		"a Contact with a phone": {fixtures.ContactTexterID, map[siteapi.EngagementTrackingChannel]string{
			siteapi.EngagementTrackingChannelEmail: fixtures.ContactTexterEmail, siteapi.EngagementTrackingChannelSMS: fixtures.ContactTexterPhone,
			siteapi.EngagementTrackingChannelWhatsapp: fixtures.ContactTexterPhone,
		}},
		"a Contact with a chat": {fixtures.ContactLiamID, map[siteapi.EngagementTrackingChannel]string{
			siteapi.EngagementTrackingChannelEmail: fixtures.ContactLiamEmail, siteapi.EngagementTrackingChannelTelegram: fixtures.BindingLiamDestination,
		}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			mary := env.SiteActor(t, fixtures.MemberMaryEmail)
			params := siteapi.SiteContactConsentsGetParams{WorkspaceID: eid(fixtures.AcmeID), ContactID: eid(tc.contactID)}

			read, err := mary.SiteContactConsentsGet(t.Context(), params)

			require.NoError(t, err)
			destinations := lo.SliceToMap(trackingConsents(read), func(c siteapi.EngagementTrackingConsent) (siteapi.EngagementTrackingChannel, string) {
				return c.Channel, c.Destination
			})
			assert.Equal(t, tc.want, destinations)
		})
	}
}

// A member records the refusal the person made by phone: the address reads denied, recorded by a
// member, and the Event is recorded.
func TestAMemberRecordsARefusalOfTrackingOnTheContactCard(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	params := siteapi.SiteEngagementTrackingRefusalsCreateParams{WorkspaceID: eid(fixtures.AcmeID), ContactID: eid(fixtures.ContactAliceID)}
	form := &siteapi.SiteRecordEngagementTrackingInput{Channel: siteapi.EngagementTrackingChannelEmail, Destination: fixtures.ContactAliceEmail}

	recorded, err := mary.SiteEngagementTrackingRefusalsCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.EngagementTrackingOutcomeApplied, recorded.Outcome)
	assert.Equal(t, siteapi.EngagementTrackingReadingDenied, recorded.Consent.State)
	assert.Equal(t, siteapi.EngagementTrackingProvenanceManual, recorded.Consent.Provenance.Value)
	assert.Equal(t, siteapi.EngagementTrackingDecisionDontTrack, recorded.Consent.Effective)
	stored := trackingConsentsOf(t, env, fixtures.AcmeID, fixtures.ContactAliceEmail)
	assert.Equal(t, []string{"email denied"}, stored)
	env.QueuedOne(t, systemevent.EmailEngagementTrackingDenied, map[string]any{
		"destination": fixtures.ContactAliceEmail, "contactId": fixtures.ContactAliceID, "provenance": "manual",
	})
}

// The refusal of a chat is recorded apart from the rest.
func TestAMemberRecordsARefusalOfTrackingOfAChat(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	params := siteapi.SiteEngagementTrackingRefusalsCreateParams{WorkspaceID: eid(fixtures.AcmeID), ContactID: eid(fixtures.ContactLiamID)}
	form := &siteapi.SiteRecordEngagementTrackingInput{Channel: siteapi.EngagementTrackingChannelTelegram, Destination: fixtures.BindingLiamDestination}

	recorded, err := mary.SiteEngagementTrackingRefusalsCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.EngagementTrackingReadingDenied, recorded.Consent.State)
	assert.Equal(t, siteapi.EngagementTrackingProvenanceManual, recorded.Consent.Provenance.Value)
	stored := trackingConsentsOf(t, env, fixtures.AcmeID, fixtures.ContactLiamEmail)
	assert.Empty(t, stored, "the address of the same Contact is not touched")
	chat := trackingConsentsOf(t, env, fixtures.AcmeID, fixtures.BindingLiamDestination)
	assert.Equal(t, []string{"telegram denied"}, chat)
	env.QueuedOne(t, systemevent.TelegramEngagementTrackingDenied, map[string]any{
		"destination": fixtures.BindingLiamDestination, "contactId": fixtures.ContactLiamID, "provenance": "manual",
	})
}

// trackingConsentsOf are the Channel and state of each consent stored of the Destination in the Workspace.
func trackingConsentsOf(t *testing.T, env *testhelper.TestEnv, workspaceID int64, destination string) []string {
	t.Helper()
	stored, err := scoped.New(env.DB, workspaceID).EngagementTrackingConsent().Query().
		Where(engagementtrackingconsent.Destination(destination)).All(t.Context())
	require.NoError(t, err)
	return lo.Map(stored, func(c *ent.EngagementTrackingConsent, _ int) string { return string(c.Channel) + " " + string(c.State) })
}

// A member's grant applies where nothing stands.
func TestAMemberRecordsAGrantOfTracking(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	params := siteapi.SiteEngagementTrackingGrantsCreateParams{WorkspaceID: eid(fixtures.AcmeID), ContactID: eid(fixtures.ContactBobID)}
	form := &siteapi.SiteRecordEngagementTrackingInput{Channel: siteapi.EngagementTrackingChannelEmail, Destination: fixtures.ContactBobEmail}

	granted, err := mary.SiteEngagementTrackingGrantsCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.EngagementTrackingReadingGranted, granted.Consent.State)
	assert.Equal(t, siteapi.EngagementTrackingProvenanceManual, granted.Consent.Provenance.Value)
	assert.Equal(t, siteapi.EngagementTrackingDecisionTrack, granted.Consent.Effective)
	stored := trackingConsentsOf(t, env, fixtures.AcmeID, fixtures.ContactBobEmail)
	assert.Equal(t, []string{"email granted"}, stored)
}

// Over a standing refusal a grant is a conflict on every channel, since only the person can lift a
// refusal (ADR 0121), and the refusal stays.
func TestAMembersGrantOfTrackingIsAConflictOverARefusal(t *testing.T) {
	for name, tc := range map[string]struct {
		channel     siteapi.EngagementTrackingChannel
		destination string
	}{
		"of the address": {siteapi.EngagementTrackingChannelEmail, fixtures.ContactRefuserEmail},
		"of the phone":   {siteapi.EngagementTrackingChannelSMS, fixtures.ContactRefuserPhone},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			maxwell := env.SiteActor(t, fixtures.InitechMemberMaxEmail)
			params := siteapi.SiteEngagementTrackingGrantsCreateParams{WorkspaceID: eid(fixtures.InitechID), ContactID: eid(fixtures.ContactRefuserID)}
			form := &siteapi.SiteRecordEngagementTrackingInput{Channel: tc.channel, Destination: tc.destination}

			_, err := maxwell.SiteEngagementTrackingGrantsCreate(t.Context(), form, params)

			refusal := testhelper.SiteRefusal(t, err, http.StatusConflict)
			assert.Contains(t, testhelper.SiteMessage(refusal), "only the person can lift a refusal")
			stored := trackingConsentsOf(t, env, fixtures.InitechID, tc.destination)
			assert.Equal(t, []string{string(tc.channel) + " denied"}, stored)
		})
	}
}

// The card records the consent of the Contact's own Destinations only.
func TestTrackingConsentOfAnotherContactsDestinationIsRefused(t *testing.T) {
	for name, tc := range map[string]struct {
		channel     siteapi.EngagementTrackingChannel
		destination string
	}{
		"an address": {siteapi.EngagementTrackingChannelEmail, fixtures.ContactBobEmail},
		"a phone":    {siteapi.EngagementTrackingChannelSMS, fixtures.ContactTexterPhone},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			mary := env.SiteActor(t, fixtures.MemberMaryEmail)
			params := siteapi.SiteEngagementTrackingRefusalsCreateParams{WorkspaceID: eid(fixtures.AcmeID), ContactID: eid(fixtures.ContactLiamID)}
			form := &siteapi.SiteRecordEngagementTrackingInput{Channel: tc.channel, Destination: tc.destination}

			_, err := mary.SiteEngagementTrackingRefusalsCreate(t.Context(), form, params)

			testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			stored := trackingConsentsOf(t, env, fixtures.AcmeID, tc.destination)
			assert.Empty(t, stored)
		})
	}
}

// A Contact of another Workspace is not found, to read or to record.
func TestTheCardHidesTheTrackingConsentOfAnotherWorkspacesContact(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteContactConsentsGetParams{WorkspaceID: eid(fixtures.AcmeID), ContactID: eid(fixtures.TyrellMatrixConfirmedID)}

	_, err := john.SiteContactConsentsGet(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

func TestTrackingConsentIsNotRecordedOfAnotherWorkspacesContact(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteEngagementTrackingRefusalsCreateParams{WorkspaceID: eid(fixtures.AcmeID), ContactID: eid(fixtures.TyrellMatrixConfirmedID)}
	form := &siteapi.SiteRecordEngagementTrackingInput{Channel: siteapi.EngagementTrackingChannelEmail, Destination: fixtures.ContactAliceEmail}

	_, err := john.SiteEngagementTrackingRefusalsCreate(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	stored := trackingConsentsOf(t, env, fixtures.AcmeID, fixtures.ContactAliceEmail)
	assert.Empty(t, stored)
}
