package external_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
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
	assert.Equal(t, externalapi.NewOptInt32(1), review.TestRecipients)
	assert.Equal(t, externalapi.NewOptInt32(3), review.LeftOutUnverified)
}

// With the rule off nobody is left out for it, and the review says nothing: Reach, none of whose
// addresses is verified, still has its Recipients.
func TestExternalReviewSaysNothingOfUnverifiedWithTheRuleOff(t *testing.T) {
	env := testhelper.Setup(t)

	review, err := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.ReachID, audienceScopes...)).
		EmailBroadcastsReview(t.Context(), externalapi.EmailBroadcastsReviewParams{BroadcastID: entityIDString(fixtures.BroadcastReachProDraftID)})

	require.NoError(t, err)
	assert.Positive(t, review.Recipients.Value)
	assert.False(t, review.LeftOutUnverified.Set)
}

// The Control group is left out before the address is looked at (ADR 0163): of ConfirmingControlled's
// two Members and two Outsiders, one verified and one not of each, the Outsiders alone are counted.
func TestExternalReviewCountsNobodyOfTheControlGroup(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.ConfirmingControlledID, apitokens.ScopeBroadcastsRead))

	review, err := c.EmailBroadcastsReview(t.Context(), externalapi.EmailBroadcastsReviewParams{BroadcastID: entityIDString(fixtures.BroadcastConfirmingControlledDraftID)})

	require.NoError(t, err)
	assert.Equal(t, externalapi.NewOptInt32(1), review.Recipients)
	assert.Equal(t, externalapi.NewOptInt32(1), review.LeftOutUnverified)
}

// A Broadcast a Test inbox takes counts an address verified by a captured click as verified (ADR
// 0058).
func TestExternalReviewOfATestInboxBroadcastCountsACapturedVerification(t *testing.T) {
	env := testhelper.Setup(t)

	review := confirmingReview(t, env, fixtures.BroadcastConfirmingInboxDraftID)

	assert.Equal(t, externalapi.NewOptInt32(3), review.Recipients)
	assert.Equal(t, externalapi.NewOptInt32(2), review.LeftOutUnverified)
}

// The number is of the Segment's people: of the four a data source made, the one unverified address
// with its consent given.
func TestExternalReviewCountsUnverifiedWithinTheSegment(t *testing.T) {
	env := testhelper.Setup(t)

	review := confirmingReview(t, env, fixtures.BroadcastConfirmingServiceDraftID)

	assert.Equal(t, externalapi.NewOptInt32(1), review.Recipients)
	assert.Equal(t, externalapi.NewOptInt32(1), review.LeftOutUnverified)
}

// A text is no email, so its review says nothing of addresses.
func TestExternalReviewOfATextSaysNothingOfUnverified(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.ConfirmingID, apitokens.ScopeBroadcastsRead))

	review, err := c.SMSBroadcastsReview(t.Context(), externalapi.SMSBroadcastsReviewParams{BroadcastID: entityIDString(fixtures.BroadcastConfirmingTextDraftID)})

	require.NoError(t, err)
	assert.False(t, review.LeftOutUnverified.Set)
}
