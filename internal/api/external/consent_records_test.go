package external_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
)

// The four consent records an integrator writes are read back by the id the create answered, and a
// record of another Workspace is a 404 (ADR 0222).
func TestExternalConsentRecordsAreReadBackByTheIDTheirCreateAnswered(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsRead, apitokens.ScopeContactsWrite, apitokens.ScopeSuppressionsWrite)
	foreign := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.GlobexID, apitokens.ScopeContactsRead))
	ctx := t.Context()

	suppressed, err := c.SuppressionsCreate(ctx, &externalapi.CreateSuppressionInput{Destination: "read-back@example.com"}, externalapi.SuppressionsCreateParams{})
	require.NoError(t, err)
	unsubscribed, err := c.UnsubscribesCreate(ctx, &externalapi.CreateUnsubscribeInput{Destination: "read-back@example.com", SendingSource: testhelper.SendingSourceIn(sendingsource.Broadcasts())}, externalapi.UnsubscribesCreateParams{})
	require.NoError(t, err)
	confirmed, err := c.ConfirmationsCreate(ctx, smsConsent("+1 415 555 0901"), externalapi.ConfirmationsCreateParams{})
	require.NoError(t, err)
	tracked, err := c.EngagementTrackingCreate(ctx, trackingOf("read-back@example.com", externalapi.EngagementTrackingStateDenied, trackingAt), externalapi.EngagementTrackingCreateParams{})
	require.NoError(t, err)

	t.Run("Suppression", func(t *testing.T) {
		got, err := c.SuppressionsGet(ctx, externalapi.SuppressionsGetParams{SuppressionId: suppressed.Response.ID})
		require.NoError(t, err)
		assert.Equal(t, &suppressed.Response, got)
		_, err = foreign.SuppressionsGet(ctx, externalapi.SuppressionsGetParams{SuppressionId: suppressed.Response.ID})
		testhelper.ExternalRefusal(t, err, http.StatusNotFound)
	})
	t.Run("Unsubscribe", func(t *testing.T) {
		got, err := c.UnsubscribesGet(ctx, externalapi.UnsubscribesGetParams{UnsubscribeId: unsubscribed.Response.ID})
		require.NoError(t, err)
		assert.Equal(t, &unsubscribed.Response, got)
		_, err = foreign.UnsubscribesGet(ctx, externalapi.UnsubscribesGetParams{UnsubscribeId: unsubscribed.Response.ID})
		testhelper.ExternalRefusal(t, err, http.StatusNotFound)
	})
	t.Run("Confirmation", func(t *testing.T) {
		got, err := c.ConfirmationsGet(ctx, externalapi.ConfirmationsGetParams{ConfirmationId: confirmed.Response.ID})
		require.NoError(t, err)
		assert.Equal(t, &confirmed.Response, got)
		_, err = foreign.ConfirmationsGet(ctx, externalapi.ConfirmationsGetParams{ConfirmationId: confirmed.Response.ID})
		testhelper.ExternalRefusal(t, err, http.StatusNotFound)
	})
	t.Run("Engagement tracking consent", func(t *testing.T) {
		got, err := c.EngagementTrackingGet(ctx, externalapi.EngagementTrackingGetParams{EngagementTrackingConsentId: tracked.Response.ID})
		require.NoError(t, err)
		assert.Equal(t, tracked.Response.ID, got.ID)
		assert.Equal(t, externalapi.EngagementTrackingStateDenied, got.State)
		assert.Equal(t, externalapi.EngagementTrackingProvenanceImported, got.Provenance)
		assert.Equal(t, "read-back@example.com", got.Destination)
		_, err = foreign.EngagementTrackingGet(ctx, externalapi.EngagementTrackingGetParams{EngagementTrackingConsentId: tracked.Response.ID})
		testhelper.ExternalRefusal(t, err, http.StatusNotFound)
	})
}

// Each of the four lists pages by cursor with no row skipped or repeated, and refuses a cursor no
// page handed out.
func TestExternalConsentRecordListsPageByCursor(t *testing.T) {
	env := testhelper.Setup(t)
	c := sxCursor(t, env, apitokens.ScopeContactsRead)
	ctx := t.Context()

	t.Run("Suppressions", func(t *testing.T) {
		assertPagedByCursor(t, func(cursor externalapi.OptString, limit int32) (*externalapi.SuppressionList, error) {
			return c.SuppressionsList(ctx, externalapi.SuppressionsListParams{Cursor: cursor, Limit: externalapi.NewOptInt32(limit)})
		}, func(it externalapi.SuppressionResource) externalapi.EntityId { return it.ID },
			fixtures.SxCursorSuppressionCID, fixtures.SxCursorSuppressionBID, fixtures.SxCursorSuppressionAID)
	})
	t.Run("Unsubscribes", func(t *testing.T) {
		assertPagedByCursor(t, func(cursor externalapi.OptString, limit int32) (*externalapi.UnsubscribeList, error) {
			return c.UnsubscribesList(ctx, externalapi.UnsubscribesListParams{Cursor: cursor, Limit: externalapi.NewOptInt32(limit)})
		}, func(it externalapi.UnsubscribeResource) externalapi.EntityId { return it.ID },
			fixtures.SxCursorUnsubscribeCID, fixtures.SxCursorUnsubscribeBID, fixtures.SxCursorUnsubscribeAID)
	})
	t.Run("Confirmations", func(t *testing.T) {
		assertPagedByCursor(t, func(cursor externalapi.OptString, limit int32) (*externalapi.ConfirmationList, error) {
			return c.ConfirmationsList(ctx, externalapi.ConfirmationsListParams{Cursor: cursor, Limit: externalapi.NewOptInt32(limit)})
		}, func(it externalapi.ConfirmationResource) externalapi.EntityId { return it.ID },
			fixtures.SxCursorConfirmationCID, fixtures.SxCursorConfirmationBID, fixtures.SxCursorConfirmationAID)
	})
	t.Run("Engagement tracking consents", func(t *testing.T) {
		assertPagedByCursor(t, func(cursor externalapi.OptString, limit int32) (*externalapi.EngagementTrackingConsentList, error) {
			return c.EngagementTrackingList(ctx, externalapi.EngagementTrackingListParams{Cursor: cursor, Limit: externalapi.NewOptInt32(limit)})
		}, func(it externalapi.EngagementTrackingConsentResource) externalapi.EntityId { return it.ID },
			fixtures.SxCursorTrackingCID, fixtures.SxCursorTrackingBID, fixtures.SxCursorTrackingAID)
	})
	t.Run("a cursor no page handed out", func(t *testing.T) {
		_, err := c.SuppressionsList(ctx, externalapi.SuppressionsListParams{Cursor: externalapi.NewOptString("not a cursor!")})
		testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	})
}

// The lookup answers the state of an address a Contact holds and of one no Contact holds, and a
// suppressed address reads as suppressed, as the send path acts on it.
func TestExternalDestinationLookupAnswersTheStateOfAnAddressWithAndWithoutAContact(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsRead, apitokens.ScopeContactsWrite, apitokens.ScopeSuppressionsWrite)
	ctx := t.Context()
	lookup := func(channel externalapi.ConsentChannel, destination string) *externalapi.DestinationState {
		t.Helper()
		state, err := c.DestinationLookupsCreate(ctx, &externalapi.LookupDestinationInput{Channel: externalapi.NewOptConsentChannel(channel), Destination: destination})
		require.NoError(t, err)
		return state
	}

	t.Run("an address with a Contact", func(t *testing.T) {
		before := lookup(externalapi.ConsentChannelEmail, "ALICE@example.com")
		assert.Equal(t, fixtures.ContactAliceEmail, before.Destination, "the address as it is stored")
		assert.True(t, before.Suppression.Null)
		assert.Empty(t, before.Unsubscribes)
		assert.Equal(t, externalapi.EngagementTrackingReadingDefault, before.EngagementTracking.State)

		_, err := c.SuppressionsCreate(ctx, &externalapi.CreateSuppressionInput{Destination: fixtures.ContactAliceEmail}, externalapi.SuppressionsCreateParams{})
		require.NoError(t, err)
		_, err = c.UnsubscribesCreate(ctx, &externalapi.CreateUnsubscribeInput{Destination: fixtures.ContactAliceEmail, SendingSource: testhelper.SendingSourceIn(sendingsource.Broadcasts())}, externalapi.UnsubscribesCreateParams{})
		require.NoError(t, err)
		_, err = c.EngagementTrackingCreate(ctx, trackingOf(fixtures.ContactAliceEmail, externalapi.EngagementTrackingStateDenied, trackingAt), externalapi.EngagementTrackingCreateParams{})
		require.NoError(t, err)

		after := lookup(externalapi.ConsentChannelEmail, fixtures.ContactAliceEmail)
		assert.False(t, after.Suppression.Null)
		assert.Equal(t, externalapi.SuppressionReasonManual, after.Suppression.Value.Reason)
		assert.Equal(t, []externalapi.SendingSourceKind{externalapi.SendingSourceKindBroadcasts},
			lo.Map(after.Unsubscribes, func(u externalapi.UnsubscribeResource, _ int) externalapi.SendingSourceKind {
				return u.SendingSource.Kind
			}))
		assert.Equal(t, externalapi.EngagementTrackingReadingDenied, after.EngagementTracking.State)
		d, err := eligibility.New().Check(ctx, env.DB.Scoped(fixtures.AcmeID), eligibility.CheckInput{
			Channel: "email", Destination: fixtures.ContactAliceEmail, Mode: eligibility.Marketing(sendingsource.Broadcasts()),
		})
		require.NoError(t, err)
		assert.Equal(t, skipreason.Suppressed, d.Reason, "the send path acts on the state the lookup answers")
	})

	t.Run("an address no Contact holds", func(t *testing.T) {
		stranger := lookup(externalapi.ConsentChannelEmail, fixtures.SuppressionGhostBounceDestination)
		assert.False(t, stranger.Suppression.Null)
		assert.Equal(t, externalapi.SuppressionReasonBounce, stranger.Suppression.Value.Reason)

		unknown := lookup(externalapi.ConsentChannelEmail, "nobody@example.com")
		assert.True(t, unknown.Suppression.Null)
		assert.True(t, unknown.Confirmation.Null)
		assert.Empty(t, unknown.Unsubscribes)
	})

	t.Run("a number on sms", func(t *testing.T) {
		confirmed, err := c.ConfirmationsCreate(ctx, smsConsent("+1 415 555 0921"), externalapi.ConfirmationsCreateParams{})
		require.NoError(t, err)

		state := lookup(externalapi.ConsentChannelSMS, "+1 415 555 0921")
		assert.Equal(t, "+14155550921", state.Destination)
		assert.Equal(t, confirmed.Response.ID, state.Confirmation.Value.ID)
	})

	t.Run("an address that is none", func(t *testing.T) {
		_, err := c.DestinationLookupsCreate(ctx, &externalapi.LookupDestinationInput{Destination: "not an address"})
		testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	})
}
