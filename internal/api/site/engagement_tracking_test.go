package site_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

func trackingParams(contactID int64) siteapi.SiteContactConsentsGetParams {
	return siteapi.SiteContactConsentsGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), ContactID: testhelper.EID[siteapi.EntityID](contactID)}
}

// pageTracking is the Engagement tracking consent of each Destination of a Contact, in the order the
// Contact's page lists them.
type pageTracking struct {
	Destinations []siteapi.EngagementTrackingConsent
}

// readTracking reads the Engagement tracking consent of a Contact's Destinations from its consent
// read, as the Contact's page does.
func readTracking(ctx context.Context, c *siteapi.Client, params siteapi.SiteContactConsentsGetParams) (*pageTracking, error) {
	read, err := c.SiteContactConsentsGet(ctx, params)
	if err != nil {
		return nil, err
	}
	return &pageTracking{Destinations: lo.FlatMap(read.Channels, func(ch siteapi.ChannelConsent, _ int) []siteapi.EngagementTrackingConsent {
		return ch.EngagementTracking
	})}, nil
}

// recordTracking is a member's observation of one Destination of a Contact of the Acme Workspace,
// recorded through the grant or the refusal its state names.
func recordTracking(ctx context.Context, c *siteapi.Client, state siteapi.EngagementTrackingState, in *siteapi.SiteRecordEngagementTrackingInput, contactID int64) (*siteapi.EngagementTrackingObservationResult, error) {
	// test writes: the observation is the operation the callers of this file check
	return testhelper.RecordSiteTracking(ctx, c, state, in, testhelper.EID[siteapi.EntityID](fixtures.AcmeID), testhelper.EID[siteapi.EntityID](contactID))
}

// trackingOfEmail is a member's observation of an email address's Engagement tracking consent.
func trackingOfEmail(address string) *siteapi.SiteRecordEngagementTrackingInput {
	return &siteapi.SiteRecordEngagementTrackingInput{
		Channel: siteapi.EngagementTrackingChannelEmail, Destination: address,
	}
}

// A member reads on the Contact card that its email address follows the default, then records the
// refusal the person made by phone: the address reads denied, recorded by a member, and the
// Event is recorded (ADR 0120).
func TestAMemberRecordsARefusalOfTrackingOnTheContactCard(t *testing.T) {
	env := testhelper.Setup(t)
	member := env.SiteActor(t, fixtures.MemberMaryEmail)
	ctx := t.Context()

	before, err := readTracking(ctx, member, trackingParams(fixtures.ContactAliceID))
	require.NoError(t, err)
	recorded, err := recordTracking(ctx, member, siteapi.EngagementTrackingStateDenied, trackingOfEmail(fixtures.ContactAliceEmail), fixtures.ContactAliceID)
	require.NoError(t, err)
	after, err := readTracking(ctx, member, trackingParams(fixtures.ContactAliceID))
	require.NoError(t, err)

	beforeDestinations := consentDestinations(before.Destinations)
	require.Equal(t, []string{fixtures.ContactAliceEmail}, beforeDestinations)
	assert.Equal(t, siteapi.EngagementTrackingReadingDefault, before.Destinations[0].State)
	assert.Equal(t, siteapi.EngagementTrackingDecisionTrack, before.Destinations[0].Effective, "the default tracks")
	assert.Equal(t, siteapi.EngagementTrackingOutcomeApplied, recorded.Outcome)
	afterDestinations := consentDestinations(after.Destinations)
	require.Equal(t, []string{fixtures.ContactAliceEmail}, afterDestinations)
	assert.Equal(t, siteapi.EngagementTrackingReadingDenied, after.Destinations[0].State)
	assert.Equal(t, siteapi.EngagementTrackingProvenanceManual, after.Destinations[0].Provenance.Value)
	assert.Equal(t, siteapi.EngagementTrackingDecisionDontTrack, after.Destinations[0].Effective)
	env.QueuedOne(t, systemevent.EmailEngagementTrackingDenied, map[string]any{
		"destination": fixtures.ContactAliceEmail, "contactId": fixtures.ContactAliceID, "provenance": "manual",
	})
}

// A member's grant applies where nothing stands; over a standing refusal it is a conflict, since
// only the person can lift a refusal (ADR 0121), and the refusal stays.
func TestAMembersGrantAppliesWhereNothingStandsAndIsAConflictOverARefusal(t *testing.T) {
	env := testhelper.Setup(t)
	member := env.SiteActor(t, fixtures.MemberMaryEmail)
	ctx := t.Context()

	granted, err := recordTracking(ctx, member, siteapi.EngagementTrackingStateGranted, trackingOfEmail(fixtures.ContactBobEmail), fixtures.ContactBobID)
	require.NoError(t, err)
	_, err = recordTracking(ctx, member, siteapi.EngagementTrackingStateDenied, trackingOfEmail(fixtures.ContactAliceEmail), fixtures.ContactAliceID)
	require.NoError(t, err)
	_, regrant := recordTracking(ctx, member, siteapi.EngagementTrackingStateGranted, trackingOfEmail(fixtures.ContactAliceEmail), fixtures.ContactAliceID)
	read, err := readTracking(ctx, member, trackingParams(fixtures.ContactAliceID))
	require.NoError(t, err)

	assert.Equal(t, siteapi.EngagementTrackingReadingGranted, granted.Consent.State)
	assert.Equal(t, siteapi.EngagementTrackingProvenanceManual, granted.Consent.Provenance.Value)
	assert.Equal(t, siteapi.EngagementTrackingDecisionTrack, granted.Consent.Effective)
	refused := testhelper.SiteRefusal(t, regrant, http.StatusConflict)
	assert.Contains(t, testhelper.SiteMessage(refused), "only the person can lift a refusal")
	readDestinations := consentDestinations(read.Destinations)
	require.Equal(t, []string{fixtures.ContactAliceEmail}, readDestinations)
	assert.Equal(t, siteapi.EngagementTrackingReadingDenied, read.Destinations[0].State)
}

// The card records the consent of the Contact's own Destinations only, and a Contact of another
// Workspace is not found.
func TestTrackingConsentOnTheCardIsTheContactsOwnAndNotFoundInAnotherWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()

	_, notHers := recordTracking(ctx, owner, siteapi.EngagementTrackingStateDenied, trackingOfEmail(fixtures.ContactBobEmail), fixtures.ContactAliceID)
	_, foreignRead := readTracking(ctx, owner, trackingParams(fixtures.TyrellMatrixConfirmedID))
	_, foreignWrite := recordTracking(ctx, owner, siteapi.EngagementTrackingStateDenied, trackingOfEmail(fixtures.ContactAliceEmail), fixtures.TyrellMatrixConfirmedID)
	bob, err := readTracking(ctx, owner, trackingParams(fixtures.ContactBobID))
	require.NoError(t, err)

	testhelper.SiteRefusal(t, notHers, http.StatusBadRequest)
	testhelper.SiteRefusal(t, foreignRead, http.StatusNotFound)
	testhelper.SiteRefusal(t, foreignWrite, http.StatusNotFound)
	bobDestinations := consentDestinations(bob.Destinations)
	require.Equal(t, []string{fixtures.ContactBobEmail}, bobDestinations)
	assert.Equal(t, siteapi.EngagementTrackingReadingDefault, bob.Destinations[0].State, "Bob's address was not touched")
}

// consentDestinations is the Destination of each consent the card lists, in its order.
func consentDestinations(consents []siteapi.EngagementTrackingConsent) []string {
	return lo.Map(consents, func(c siteapi.EngagementTrackingConsent, _ int) string { return c.Destination })
}

// destinationsOnCard is the Channel and Destination of each consent the card lists for a Contact.
func destinationsOnCard(t *testing.T, member *siteapi.Client, contactID int64) map[siteapi.EngagementTrackingChannel]string {
	t.Helper()
	read, err := readTracking(t.Context(), member, trackingParams(contactID))
	require.NoError(t, err)
	out := map[siteapi.EngagementTrackingChannel]string{}
	for i := range read.Destinations {
		out[read.Destinations[i].Channel] = read.Destinations[i].Destination
	}
	return out
}

// The card lists the Contact's phone and the Telegram user of its chat beside its email address,
// and a member records a refusal of the chat apart from the rest; a grant over it is a conflict.
func TestTheCardListsThePhoneAndEachChatAndRecordsTheirConsent(t *testing.T) {
	env := testhelper.Setup(t)
	member := env.SiteActor(t, fixtures.MemberMaryEmail)
	ctx := t.Context()
	onChat := func() *siteapi.SiteRecordEngagementTrackingInput {
		return &siteapi.SiteRecordEngagementTrackingInput{Channel: siteapi.EngagementTrackingChannelTelegram, Destination: fixtures.BindingLiamDestination}
	}

	texter := destinationsOnCard(t, member, fixtures.ContactTexterID)
	liam := destinationsOnCard(t, member, fixtures.ContactLiamID)
	refused, err := recordTracking(ctx, member, siteapi.EngagementTrackingStateDenied, onChat(), fixtures.ContactLiamID)
	require.NoError(t, err)
	_, regrant := recordTracking(ctx, member, siteapi.EngagementTrackingStateGranted, onChat(), fixtures.ContactLiamID)
	_, notHis := recordTracking(ctx, member, siteapi.EngagementTrackingStateDenied, &siteapi.SiteRecordEngagementTrackingInput{
		Channel: siteapi.EngagementTrackingChannelSMS, Destination: fixtures.ContactTexterPhone,
	}, fixtures.ContactLiamID)

	assert.Equal(t, map[siteapi.EngagementTrackingChannel]string{
		siteapi.EngagementTrackingChannelEmail: fixtures.ContactTexterEmail, siteapi.EngagementTrackingChannelSMS: fixtures.ContactTexterPhone,
		siteapi.EngagementTrackingChannelWhatsapp: fixtures.ContactTexterPhone,
	}, texter)
	assert.Equal(t, map[siteapi.EngagementTrackingChannel]string{
		siteapi.EngagementTrackingChannelEmail: fixtures.ContactLiamEmail, siteapi.EngagementTrackingChannelTelegram: fixtures.BindingLiamDestination,
	}, liam)
	assert.Equal(t, siteapi.EngagementTrackingReadingDenied, refused.Consent.State)
	assert.Equal(t, siteapi.EngagementTrackingProvenanceManual, refused.Consent.Provenance.Value)
	testhelper.SiteRefusal(t, regrant, http.StatusConflict)
	testhelper.SiteRefusal(t, notHis, http.StatusBadRequest)
	env.QueuedOne(t, systemevent.TelegramEngagementTrackingDenied, map[string]any{
		"destination": fixtures.BindingLiamDestination, "contactId": fixtures.ContactLiamID, "provenance": "manual",
	})
}
