package external_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// confirmingReview is the /api review of an email draft of Confirming, whose Contacts are one of each
// case of the verified address rule.
func confirmingReview(t *testing.T, env *testhelper.TestEnv, id int64) *externalapi.BroadcastReview {
	t.Helper()
	review, err := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.ConfirmingID, apitokens.ScopeBroadcastsRead)).
		EmailBroadcastsReview(t.Context(), externalapi.EmailBroadcastsReviewParams{BroadcastID: entityIDString(id)})
	require.NoError(t, err)
	return review
}

// The review says who is left out for an unverified address alone (ADR 0428): of the seven
// unverified Contacts, the ones that left everything or Broadcasts, bounced, or lack a required consent
// are left out for that and are not in the number.
func TestExternalReviewCountsWhoIsLeftOutAsUnverified(t *testing.T) {
	env := testhelper.Setup(t)

	review := confirmingReview(t, env, fixtures.BroadcastConfirmingDraftID)

	assert.Equal(t, externalapi.NewOptInt32(2), review.Recipients)
	assert.Equal(t, externalapi.NewOptInt32(3), review.LeftOutUnverified)
}

// A person who left the Broadcast's Topic is left out for that, so they are not counted as unverified.
func TestExternalReviewOfATopicsBroadcastDoesNotCountWhoLeftTheTopicAsUnverified(t *testing.T) {
	env := testhelper.Setup(t)

	review := confirmingReview(t, env, fixtures.BroadcastConfirmingOffersDraftID)

	assert.Equal(t, externalapi.NewOptInt32(2), review.Recipients)
	assert.Equal(t, externalapi.NewOptInt32(2), review.LeftOutUnverified)
}

// A Split test counts its test share of the Recipients alone, and says the same number.
func TestExternalReviewOfASplitTestCountsWhoIsLeftOutAsUnverified(t *testing.T) {
	env := testhelper.Setup(t)

	review := confirmingReview(t, env, fixtures.BroadcastConfirmingSplitDraftID)

	assert.Equal(t, externalapi.NewOptInt32(2), review.Recipients)
	assert.LessOrEqual(t, review.TestRecipients.Value, int32(2))
	assert.Equal(t, externalapi.NewOptInt32(3), review.LeftOutUnverified)
}

// With the rule off nobody is left out for it, and the review says nothing.
func TestExternalReviewSaysNothingOfUnverifiedWithTheRuleOff(t *testing.T) {
	env := testhelper.Setup(t)
	// test writes: the rule turned off is what the review is read under
	_, err := env.SiteActor(t, fixtures.ConfirmingOwnerEmail).SiteWorkspacesSetVerifiedAddressRule(t.Context(),
		&siteapi.SiteSetVerifiedAddressRuleInput{RequireVerifiedAddress: false},
		siteapi.SiteWorkspacesSetVerifiedAddressRuleParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.ConfirmingID)})
	require.NoError(t, err)

	review := confirmingReview(t, env, fixtures.BroadcastConfirmingDraftID)

	assert.Equal(t, externalapi.NewOptInt32(5), review.Recipients)
	assert.False(t, review.LeftOutUnverified.Set)
}

// A text is no email, so its review says nothing of addresses.
func TestExternalReviewOfATextSaysNothingOfUnverified(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.ConfirmingID, apitokens.ScopeBroadcastsRead))

	review, err := c.SMSBroadcastsReview(t.Context(), externalapi.SMSBroadcastsReviewParams{BroadcastID: entityIDString(fixtures.BroadcastConfirmingTextDraftID)})

	require.NoError(t, err)
	assert.False(t, review.LeftOutUnverified.Set)
}
