package external_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/identity/suspension"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
)

// reviewOfAcme reads the review of the Acme email Broadcast id over /api and returns it.
func reviewOfAcme(t *testing.T, env *testhelper.TestEnv, id int64) *externalapi.BroadcastReview {
	t.Helper()
	r, err := env.ExternalScoped(t, apitokens.ScopeBroadcastsRead).EmailBroadcastsReview(t.Context(), externalapi.EmailBroadcastsReviewParams{BroadcastID: entityIDString(id)})
	require.NoError(t, err)
	return r
}

// reviewOfAcmeSMS reads the review of the Acme SMS Broadcast id over /api and returns it.
func reviewOfAcmeSMS(t *testing.T, env *testhelper.TestEnv, id int64) *externalapi.BroadcastReview {
	t.Helper()
	r, err := env.ExternalScoped(t, apitokens.ScopeBroadcastsRead).SMSBroadcastsReview(t.Context(), externalapi.SMSBroadcastsReviewParams{BroadcastID: entityIDString(id)})
	require.NoError(t, err)
	return r
}

func warned(r *externalapi.BroadcastReview, code externalapi.ReviewWarningCode) []externalapi.ReviewWarning {
	return lo.Filter(r.Warnings, func(w externalapi.ReviewWarning, _ int) bool { return w.Code == code })
}

// reviewOfSurge reads the review of the Surge Broadcast id over /api and returns it.
func reviewOfSurge(t *testing.T, env *testhelper.TestEnv, id int64) *externalapi.BroadcastReview {
	t.Helper()
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.SurgeID, apitokens.ScopeBroadcastsRead))
	r, err := c.EmailBroadcastsReview(t.Context(), externalapi.EmailBroadcastsReviewParams{BroadcastID: entityIDString(id)})
	require.NoError(t, err)
	return r
}

// An email's Content checks are in the review, and an SMS Broadcast has none of them.
func TestTheReviewWarnsOfAnEmailsContentAndNotOfAnSMS(t *testing.T) {
	env := testhelper.Setup(t)

	email := reviewOfAcme(t, env, fixtures.BroadcastDraftID)
	sms := reviewOfAcmeSMS(t, env, fixtures.BroadcastSmsDraftID)

	content := warned(email, externalapi.ReviewWarningCodeContent)
	require.NotEmpty(t, content, "the draft's message has a finding of the lint")
	assert.True(t, content[0].Finding.Set)
	assert.Equal(t, content[0].Finding.Value.Message, content[0].Message)
	assert.Empty(t, warned(sms, externalapi.ReviewWarningCodeContent))
}

// A Broadcast of more than the Send cap lets Broadcasts send in a day is warned of, with the figures and when it
// would finish, and one within it is not; the warning blocks nothing.
func TestTheReviewWarnsWhenTheSendCapSpreadsTheBroadcast(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	recipients := int(reviewOfAcme(t, env, fixtures.BroadcastDraftID).Recipients.Value)
	setCap := func(perDay int) {
		// test writes: the Workspace's Send cap is the limit under test
		_, err := testhelper.Module[*suspension.Suspender](env).SetSendCap(ctx, fixtures.AcmeID, suspension.SetSendCapInput{By: suspension.StaffMember(4242), SendCap: &perDay})
		require.NoError(t, err)
	}

	// Of a cap of n and a ninth of n, less the Daily headroom of its tenth, Broadcasts may send n.
	letting := func(n int) int { return n + n/9 }

	setCap(letting(recipients))
	within := reviewOfAcme(t, env, fixtures.BroadcastDraftID)
	assert.Empty(t, warned(within, externalapi.ReviewWarningCodeSendCap), "a day's worth goes out within the day")

	setCap(letting(recipients - 1))
	r := reviewOfAcme(t, env, fixtures.BroadcastDraftID)
	w := warned(r, externalapi.ReviewWarningCodeSendCap)
	require.NotEmpty(t, w)
	assert.Equal(t, recipients-1, int(w[0].Figures.PerDay.Value))
	assert.Equal(t, recipients, int(w[0].Figures.Recipients.Value))
	assert.True(t, w[0].Figures.FinishesAt.Set)
	assert.Empty(t, r.Refusals, "a warning is no refusal")
}

// The volume warning needs both limits: more than 1,000 Recipients and more than twice the Sending
// domain's busiest day of the last 90; it is not given at either, and warns the Broadcast of a
// domain with no history from 1,001. The Surge fixtures hold the audiences of that size, and
// mail.surge.test a busiest day of 600: twice is 1,200.
func TestTheReviewWarnsOfAJumpInVolume(t *testing.T) {
	env := testhelper.Setup(t)

	r := reviewOfSurge(t, env, fixtures.BroadcastSurgeHistory1200ID)
	assert.Equal(t, int32(1200), r.Recipients.Value)
	assert.Empty(t, warned(r, externalapi.ReviewWarningCodeVolumeJump), "at twice the busiest day")

	r = reviewOfSurge(t, env, fixtures.BroadcastSurgeHistory1201ID)
	w := warned(r, externalapi.ReviewWarningCodeVolumeJump)
	require.NotEmpty(t, w)
	assert.Equal(t, "mail.surge.test", w[0].Figures.SendingDomain.Value)
	assert.Equal(t, int32(600), w[0].Figures.BusiestDay.Value)
	assert.Equal(t, int32(1201), w[0].Figures.Recipients.Value)
}

// At 1,000 Recipients a domain with no history is not warned, at 1,001 it is.
func TestTheReviewWarnsADomainWithNoHistoryFrom1001(t *testing.T) {
	env := testhelper.Setup(t)

	r := reviewOfSurge(t, env, fixtures.BroadcastSurgeFresh1000ID)
	assert.Equal(t, int32(1000), r.Recipients.Value)
	assert.Empty(t, warned(r, externalapi.ReviewWarningCodeVolumeJump))
	r = reviewOfSurge(t, env, fixtures.BroadcastSurgeFresh1001ID)
	w := warned(r, externalapi.ReviewWarningCodeVolumeJump)
	require.NotEmpty(t, w)
	assert.Equal(t, int32(0), w[0].Figures.BusiestDay.Value)
}

// A Broadcast with a warning is scheduled and sent all the same: the warning blocks nothing.
func TestABroadcastWithAVolumeWarningCanBeScheduledAndSent(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	id := int64(fixtures.BroadcastSurgeFresh1001ID)
	r := reviewOfSurge(t, env, id)
	require.NotEmpty(t, warned(r, externalapi.ReviewWarningCodeVolumeJump), "the review warns of the jump")
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.SurgeID, apitokens.ScopeBroadcastsSend, apitokens.ScopeBroadcastsRead))

	// test writes: the schedule is the operation under test: a warning does not refuse it
	_, err := c.EmailBroadcastsSchedule(ctx, &externalapi.ScheduleBroadcastInput{Schedule: testhelper.ExternalMoment(time.Now().Add(time.Hour))},
		externalapi.EmailBroadcastsScheduleParams{IfMatch: testhelper.ETag(int64(r.Revision)), BroadcastID: entityIDString(id)})
	require.NoError(t, err)
	s := env.DB.Scoped(fixtures.SurgeID)
	// test writes: the send is the operation under test: a warning does not refuse it
	sent, err := testhelper.Module[*broadcasts.Module](env).Send(ctx, s, id, testhelper.BroadcastRevisionIn(ctx, t, s, id))

	require.NoError(t, err)
	assert.Equal(t, sendstate.Sending, sent.SendState)
}
