package external_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
)

// fixtureStamp is the time of the Optline consent records, and inUTC a read time in the same zone.
var fixtureStamp = externalapi.Timestamp(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))

func inUTC(at externalapi.Timestamp) externalapi.Timestamp {
	return externalapi.Timestamp(time.Time(at).UTC())
}

// A Suppression is read back by its id (ADR 0222).
func TestExternalSuppressionsGet(t *testing.T) {
	env := testhelper.Setup(t)
	c := optline(t, env, apitokens.ScopeContactsRead)

	got, err := c.SuppressionsGet(t.Context(), externalapi.SuppressionsGetParams{SuppressionID: entityIDString(fixtures.SuppressionOptlineBothID)})

	require.NoError(t, err)
	got.CreatedAt = inUTC(got.CreatedAt)
	assert.Equal(t, &externalapi.SuppressionResource{
		ID:          entityIDString(fixtures.SuppressionOptlineBothID),
		Channel:     externalapi.SuppressionChannelEmail,
		Destination: fixtures.ContactOptlineBothLeftEmail,
		Reason:      externalapi.SuppressionReasonManual,
		CreatedAt:   fixtureStamp,
	}, got)
}

// An Unsubscribe is read back by its id.
func TestExternalUnsubscribesGet(t *testing.T) {
	env := testhelper.Setup(t)
	c := optline(t, env, apitokens.ScopeContactsRead)

	got, err := c.UnsubscribesGet(t.Context(), externalapi.UnsubscribesGetParams{UnsubscribeID: entityIDString(fixtures.UnsubscribeOptlineServerID)})

	require.NoError(t, err)
	got.CreatedAt = inUTC(got.CreatedAt)
	assert.Equal(t, &externalapi.UnsubscribeResource{
		ID:            entityIDString(fixtures.UnsubscribeOptlineServerID),
		Channel:       externalapi.ConsentChannelEmail,
		Destination:   fixtures.ContactOptlineServerLeftEmail,
		SendingSource: externalapi.SendingSource{Kind: externalapi.SendingSourceKindBroadcasts},
		CreatedAt:     fixtureStamp,
	}, got)
}

// A Confirmation is read back by its id.
func TestExternalConfirmationsGet(t *testing.T) {
	env := testhelper.Setup(t)
	c := optline(t, env, apitokens.ScopeContactsRead)

	got, err := c.ConfirmationsGet(t.Context(), externalapi.ConfirmationsGetParams{ConfirmationID: entityIDString(fixtures.ConfirmationOptlineSmsID)})

	require.NoError(t, err)
	got.CreatedAt = inUTC(got.CreatedAt)
	assert.Equal(t, &externalapi.ConfirmationResource{
		ID:          entityIDString(fixtures.ConfirmationOptlineSmsID),
		Channel:     externalapi.ConsentChannelSMS,
		Destination: "+14155554021",
		Provenance:  externalapi.ConfirmationProvenanceImported,
		Wording:     externalapi.NewNilString("Yes, send me offers from Optline."),
		Source:      externalapi.NewNilString("checkout form"),
		Brand:       externalapi.NewNilString("Optline"),
		CreatedAt:   fixtureStamp,
	}, got)
}

// An Engagement tracking consent is read back by its id.
func TestExternalEngagementTrackingGet(t *testing.T) {
	env := testhelper.Setup(t)
	c := optline(t, env, apitokens.ScopeContactsRead)

	got, err := c.EngagementTrackingGet(t.Context(), externalapi.EngagementTrackingGetParams{EngagementTrackingConsentID: entityIDString(fixtures.TrackingOptlineBothID)})

	require.NoError(t, err)
	got.CreatedAt, got.UpdatedAt = inUTC(got.CreatedAt), inUTC(got.UpdatedAt)
	assert.Equal(t, &externalapi.EngagementTrackingConsentResource{
		ID:          entityIDString(fixtures.TrackingOptlineBothID),
		Channel:     externalapi.EngagementTrackingChannelEmail,
		Destination: fixtures.ContactOptlineBothLeftEmail,
		State:       externalapi.EngagementTrackingStateDenied,
		Provenance:  externalapi.EngagementTrackingProvenanceImported,
		CreatedAt:   fixtureStamp,
		UpdatedAt:   fixtureStamp,
	}, got)
}

// A consent record of another Workspace is a 404.
func TestExternalConsentRecordOfAnotherWorkspaceIsNotFound(t *testing.T) {
	for name, read := range map[string]func(c *externalapi.Client) error{
		"Suppression": func(c *externalapi.Client) error {
			_, err := c.SuppressionsGet(t.Context(), externalapi.SuppressionsGetParams{SuppressionID: entityIDString(fixtures.SuppressionOptlineBothID)})
			return err
		},
		"Unsubscribe": func(c *externalapi.Client) error {
			_, err := c.UnsubscribesGet(t.Context(), externalapi.UnsubscribesGetParams{UnsubscribeID: entityIDString(fixtures.UnsubscribeOptlineServerID)})
			return err
		},
		"Confirmation": func(c *externalapi.Client) error {
			_, err := c.ConfirmationsGet(t.Context(), externalapi.ConfirmationsGetParams{ConfirmationID: entityIDString(fixtures.ConfirmationOptlineSmsID)})
			return err
		},
		"Engagement tracking consent": func(c *externalapi.Client) error {
			_, err := c.EngagementTrackingGet(t.Context(), externalapi.EngagementTrackingGetParams{EngagementTrackingConsentID: entityIDString(fixtures.TrackingOptlineBothID)})
			return err
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			foreign := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.GlobexID, apitokens.ScopeContactsRead))

			err := read(foreign)

			testhelper.ExternalRefusal(t, err, http.StatusNotFound)
		})
	}
}

// The lookup answers an address as it is stored, with what stands against it and nothing when
// nothing does.
func TestExternalDestinationLookupOfAnAddressWithAContact(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsRead)

	state, err := c.DestinationLookupsCreate(t.Context(), &externalapi.LookupDestinationInput{Destination: "ALICE@example.com"})

	require.NoError(t, err)
	assert.Equal(t, fixtures.ContactAliceEmail, state.Destination)
	assert.True(t, state.Suppression.Null)
	assert.Empty(t, state.Unsubscribes)
	assert.Equal(t, externalapi.EngagementTrackingReadingDefault, state.EngagementTracking.State)
}

// A suppressed address reads as suppressed, with its opt-outs and its tracking refusal, as the send
// path acts on it.
func TestExternalDestinationLookupOfASuppressedAddress(t *testing.T) {
	env := testhelper.Setup(t)
	c := optline(t, env, apitokens.ScopeContactsRead)

	state, err := c.DestinationLookupsCreate(t.Context(), &externalapi.LookupDestinationInput{Destination: fixtures.ContactOptlineBothLeftEmail})

	require.NoError(t, err)
	assert.Equal(t, externalapi.SuppressionReasonManual, state.Suppression.Value.Reason)
	kinds := lo.Map(state.Unsubscribes, func(u externalapi.UnsubscribeResource, _ int) externalapi.SendingSourceKind {
		return u.SendingSource.Kind
	})
	assert.ElementsMatch(t, []externalapi.SendingSourceKind{externalapi.SendingSourceKindBroadcasts, externalapi.SendingSourceKindEverything}, kinds)
	assert.Equal(t, externalapi.EngagementTrackingReadingDenied, state.EngagementTracking.State)
	decision := eligibleIn(t, env, fixtures.OptlineID, channels.Email, fixtures.ContactOptlineBothLeftEmail, eligibility.Marketing(sendingsource.Broadcasts()))
	assert.Equal(t, skipreason.Suppressed, decision.Reason)
}

// An address no Contact holds has a state too.
func TestExternalDestinationLookupOfASuppressedStranger(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsRead)

	state, err := c.DestinationLookupsCreate(t.Context(), &externalapi.LookupDestinationInput{Destination: fixtures.SuppressionGhostBounceDestination})

	require.NoError(t, err)
	assert.Equal(t, externalapi.SuppressionReasonBounce, state.Suppression.Value.Reason)
}

func TestExternalDestinationLookupOfAnUnknownAddress(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsRead)

	state, err := c.DestinationLookupsCreate(t.Context(), &externalapi.LookupDestinationInput{Destination: "nobody@example.com"})

	require.NoError(t, err)
	assert.True(t, state.Suppression.Null)
	assert.True(t, state.Confirmation.Null)
	assert.Empty(t, state.Unsubscribes)
}

// A number is answered in E.164 with its Confirmation.
func TestExternalDestinationLookupOfANumber(t *testing.T) {
	env := testhelper.Setup(t)
	c := optline(t, env, apitokens.ScopeContactsRead)

	state, err := c.DestinationLookupsCreate(t.Context(), &externalapi.LookupDestinationInput{
		Channel: externalapi.NewOptConsentChannel(externalapi.ConsentChannelSMS), Destination: "+1 415 555 4021",
	})

	require.NoError(t, err)
	assert.Equal(t, "+14155554021", state.Destination)
	assert.Equal(t, entityIDString(fixtures.ConfirmationOptlineSmsID), state.Confirmation.Value.ID)
}

func TestExternalDestinationLookupRefusesWhatIsNoAddress(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsRead)

	_, err := c.DestinationLookupsCreate(t.Context(), &externalapi.LookupDestinationInput{Destination: "not an address"})

	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
}
