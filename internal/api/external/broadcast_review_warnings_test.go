package external_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/riverqueue/river/rivertype"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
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

// An email's Content checks are in the review.
func TestTheReviewWarnsOfAnEmailsContent(t *testing.T) {
	env := testhelper.Setup(t)

	email := reviewOfAcme(t, env, fixtures.BroadcastDraftID)

	content := warned(email, externalapi.ReviewWarningCodeContent)
	require.NotEmpty(t, content, "the draft's message has a finding of the lint")
	assert.True(t, content[0].Finding.Set)
	assert.Equal(t, content[0].Finding.Value.Message, content[0].Message)
}

// An SMS Broadcast has no Content checks of email.
func TestTheReviewOfAnSMSHasNoContentWarning(t *testing.T) {
	env := testhelper.Setup(t)

	sms := reviewOfAcmeSMS(t, env, fixtures.BroadcastSmsDraftID)

	assert.Empty(t, warned(sms, externalapi.ReviewWarningCodeContent))
}

// Surge's Send cap of 1,333 lets Broadcasts send 1,200 in a day, less the Daily headroom of its tenth:
// a Broadcast of that many is not warned.
func TestTheReviewDoesNotWarnWhenTheSendCapHoldsTheBroadcast(t *testing.T) {
	env := testhelper.Setup(t)

	r := reviewOfSurge(t, env, fixtures.BroadcastSurgeHistory1200ID)

	assert.Empty(t, warned(r, externalapi.ReviewWarningCodeSendCap), "a day's worth goes out within the day")
}

// A Broadcast of one more is warned of, with the figures and when it would finish; the warning blocks
// nothing.
func TestTheReviewWarnsWhenTheSendCapSpreadsTheBroadcast(t *testing.T) {
	env := testhelper.Setup(t)

	r := reviewOfSurge(t, env, fixtures.BroadcastSurgeHistory1201ID)

	w := warned(r, externalapi.ReviewWarningCodeSendCap)
	require.NotEmpty(t, w)
	assert.Equal(t, int32(1200), w[0].Figures.PerDay.Value)
	assert.Equal(t, int32(1201), w[0].Figures.Recipients.Value)
	assert.True(t, w[0].Figures.FinishesAt.Set)
	assert.Empty(t, r.Refusals, "a warning is no refusal")
}

// The volume warning needs both limits: more than 1,000 Recipients and more than twice the Sending
// domain's busiest day of the last 90; it is not given at either, and warns the Broadcast of a
// domain with no history from 1,001. The Surge fixtures hold the audiences of that size, and
// mail.surge.test a busiest day of 600: twice is 1,200.
func TestTheReviewDoesNotWarnOfAJumpInVolume(t *testing.T) {
	for name, tc := range map[string]struct {
		broadcast  int64
		recipients int32
	}{
		"at twice the busiest day": {fixtures.BroadcastSurgeHistory1200ID, 1200},
		"at 1,000 with no history": {fixtures.BroadcastSurgeFresh1000ID, 1000},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)

			r := reviewOfSurge(t, env, tc.broadcast)

			assert.Equal(t, tc.recipients, r.Recipients.Value)
			assert.Empty(t, warned(r, externalapi.ReviewWarningCodeVolumeJump))
		})
	}
}

func TestTheReviewWarnsOfAJumpInVolume(t *testing.T) {
	env := testhelper.Setup(t)

	r := reviewOfSurge(t, env, fixtures.BroadcastSurgeHistory1201ID)

	w := warned(r, externalapi.ReviewWarningCodeVolumeJump)
	require.NotEmpty(t, w)
	assert.Equal(t, "mail.surge.test", w[0].Figures.SendingDomain.Value)
	assert.Equal(t, int32(600), w[0].Figures.BusiestDay.Value)
	assert.Equal(t, int32(1201), w[0].Figures.Recipients.Value)
}

func TestTheReviewWarnsADomainWithNoHistoryFrom1001(t *testing.T) {
	env := testhelper.Setup(t)

	r := reviewOfSurge(t, env, fixtures.BroadcastSurgeFresh1001ID)

	w := warned(r, externalapi.ReviewWarningCodeVolumeJump)
	require.NotEmpty(t, w)
	assert.Equal(t, int32(0), w[0].Figures.BusiestDay.Value)
}

// A Broadcast with a warning is scheduled all the same: the warning blocks nothing.
func TestABroadcastWithAVolumeWarningCanBeScheduled(t *testing.T) {
	env := testhelper.Setup(t)
	id := int64(fixtures.BroadcastSurgeFresh1001ID)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.SurgeID, apitokens.ScopeBroadcastsSend, apitokens.ScopeBroadcastsRead))
	form := &externalapi.ScheduleBroadcastInput{Schedule: testhelper.ExternalMoment(time.Now().Add(time.Hour))}
	params := externalapi.EmailBroadcastsScheduleParams{IfMatch: testhelper.ETag(1), BroadcastID: entityIDString(id)}

	// test writes: the schedule is the operation under test: a warning does not refuse it
	_, err := c.EmailBroadcastsSchedule(t.Context(), form, params)

	require.NoError(t, err)
	stored := env.Unscoped.Broadcast.GetX(t.Context(), id)
	assert.Equal(t, sendstate.Scheduled, stored.SendState)
	assert.NotNil(t, stored.ScheduledAt)
	queued := env.JobRowsOf(t, broadcasts.SendArgs{}.Kind())
	sent := lo.Map(queued, func(job *rivertype.JobRow, _ int) int64 {
		var args broadcasts.SendArgs
		require.NoError(t, json.Unmarshal(job.EncodedArgs, &args))
		return args.BroadcastID
	})
	assert.Equal(t, []int64{id}, sent)
}
