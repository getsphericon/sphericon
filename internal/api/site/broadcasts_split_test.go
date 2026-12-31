package site_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A second Variant makes a Split test with the settings' defaults (ADR 0152): a test share of 20
// percent picked by the click rate after 4 hours, or after 24 hours when picked by revenue.
func TestSiteBroadcastsCreateMakesASplitTestWithDefaultSettings(t *testing.T) {
	for name, tc := range map[string]struct {
		metric   siteapi.OptNilWinnerMetric
		picked   siteapi.WinnerMetric
		duration siteapi.SplitTestHours
	}{
		"no metric": {siteapi.OptNilWinnerMetric{}, siteapi.WinnerMetricClickRate, 4},
		"revenue":   {siteapi.NewOptNilWinnerMetric(siteapi.WinnerMetricRevenuePerRecipient), siteapi.WinnerMetricRevenuePerRecipient, 24},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			owner := env.SiteActor(t, fixtures.DuetOwnerEmail)
			params := siteapi.SiteSMSBroadcastsCreateParams{WorkspaceID: eid(fixtures.DuetID)}
			form := fakeNewSplitTestForm(gofakeit.New(1))
			form.WinnerMetric = tc.metric

			created, err := owner.SiteSMSBroadcastsCreate(t.Context(), form, params)

			require.NoError(t, err)
			assert.Equal(t, siteapi.NewNilSplitTestShare(20), created.TestShare)
			assert.Equal(t, siteapi.NewNilWinnerMetric(tc.picked), created.WinnerMetric)
			assert.Equal(t, siteapi.NewNilSplitTestHours(tc.duration), created.TestDuration)
			texts := lo.Map(created.Variants, func(v siteapi.SiteSMSBroadcastVariant, _ int) string { return v.Text })
			assert.Equal(t, []string{form.Variants[0].Text.Value, form.Variants[1].Text.Value}, texts)
		})
	}
}

// A test share under 10 percent is refused, naming `testShare`.
func TestSiteBroadcastsCreateRefusesATestShareOutOfRange(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.DuetOwnerEmail)
	params := siteapi.SiteSMSBroadcastsCreateParams{WorkspaceID: eid(fixtures.DuetID)}
	form := fakeNewSplitTestForm(gofakeit.New(1))
	form.TestShare = siteapi.NewOptNilSplitTestShare(5)

	_, err := owner.SiteSMSBroadcastsCreate(t.Context(), form, params)

	refusal := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, refusal.Fields, "testShare")
}

// An SMS Split test counts clicks over tracked links only, so Schedule refuses a Variant whose link
// tracking is off.
func TestSiteBroadcastsScheduleRefusesAnSMSSplitTestWithLinkTrackingOff(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.DuetOwnerEmail)
	params := siteapi.SiteBroadcastsScheduleParams{WorkspaceID: eid(fixtures.DuetID), BroadcastID: eid(fixtures.BroadcastDuetTextsUntrackedID)}
	form := &siteapi.SiteScheduleBroadcastInput{Revision: 1, Schedule: testhelper.SiteMoment(time.Now().Add(48 * time.Hour))}

	_, err := owner.SiteBroadcastsSchedule(t.Context(), form, params)

	refusal := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, refusal.Fields, "variants[1].linkTracking")
}

// A Local-time schedule cannot send a test share and then the rest: a 409 naming the Split test.
func TestSiteBroadcastsScheduleRefusesALocalTimeForASplitTest(t *testing.T) {
	now := time.Date(2026, time.November, 10, 12, 0, 0, 0, time.UTC)
	env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return now }))
	owner := env.SiteActor(t, fixtures.DuetOwnerEmail)
	params := siteapi.SiteBroadcastsScheduleParams{WorkspaceID: eid(fixtures.DuetID), BroadcastID: eid(fixtures.BroadcastDuetDraftID)}
	form := &siteapi.SiteScheduleBroadcastInput{
		Revision: 1,
		Schedule: testhelper.SiteLocalTime(time.Date(2026, time.November, 21, 0, 0, 0, 0, time.UTC), "10:00"),
	}

	_, err := owner.SiteBroadcastsSchedule(t.Context(), form, params)

	refusal := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Contains(t, testhelper.SiteMessage(refusal), "split test")
}

// An Order is credited to the Broadcast and to the Variant of the message that was clicked: whoever
// clicked and bought was sent the second Variant, so the revenue is that one's.
func TestSiteBroadcastsGetCreditsAnOrderToTheVariantOfTheClickedMessage(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.DuetOwnerEmail)
	params := siteapi.SiteSMSBroadcastsGetParams{WorkspaceID: eid(fixtures.DuetID), BroadcastID: eid(fixtures.BroadcastDuetTextedID)}

	broadcast, err := owner.SiteSMSBroadcastsGet(t.Context(), params)

	require.NoError(t, err)
	ids := lo.Map(broadcast.Stats.Variants, func(v siteapi.BroadcastVariantFigures, _ int) int64 { return testhelper.Key(v.VariantID) })
	require.Equal(t, []int64{fixtures.BroadcastVariantDuetTextedAID, fixtures.BroadcastVariantDuetTextedBID}, ids)
	first, second := broadcast.Stats.Variants[0], broadcast.Stats.Variants[1]
	assert.Equal(t, siteapi.MoneyAmount("20.00"), broadcast.Stats.Revenue.Amount)
	assert.Equal(t, siteapi.MoneyAmount("0.00"), first.Revenue.Amount)
	assert.Equal(t, siteapi.MoneyAmount("20.00"), second.Revenue.Amount)
	assert.Equal(t, int32(1), second.Revenue.Orders)
	assert.Equal(t, int32(3), first.SentCount)
	assert.Equal(t, int32(1), second.SentCount)
	assert.Equal(t, int32(1), second.ClickedCount)
}

// A read says whether the Winner can be picked now, by the rule the pick itself follows: after the
// Broadcast was sent too, whatever its test share, until there is a Winner.
func TestSiteBroadcastsGetSaysWhetherTheWinnerCanBePicked(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.DuetOwnerEmail)
	for name, tc := range map[string]struct {
		id       int64
		pickable bool
	}{
		"draft":   {fixtures.BroadcastDuetDraftID, false},
		"sending": {fixtures.BroadcastDuetTestingID, true},
		"sent":    {fixtures.BroadcastDuetNoRestID, true},
	} {
		t.Run(name, func(t *testing.T) {
			params := siteapi.SiteEmailBroadcastsGetParams{WorkspaceID: eid(fixtures.DuetID), BroadcastID: eid(tc.id)}

			broadcast, err := owner.SiteEmailBroadcastsGet(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, tc.pickable, broadcast.WinnerPickable)
		})
	}
}

func TestSiteBroadcastsGetOffersNoSecondPickOfTheWinner(t *testing.T) {
	env := testhelper.Setup(t)
	// test writes: no fixture holds a Split test whose Winner is picked
	_, err := testhelper.Module[*broadcasts.Module](env).PickWinner(t.Context(), env.DB.Scoped(fixtures.DuetID),
		fixtures.BroadcastDuetNoRestID, fixtures.BroadcastVariantDuetNoRestBID)
	require.NoError(t, err)
	owner := env.SiteActor(t, fixtures.DuetOwnerEmail)
	params := siteapi.SiteEmailBroadcastsGetParams{WorkspaceID: eid(fixtures.DuetID), BroadcastID: eid(fixtures.BroadcastDuetNoRestID)}

	broadcast, err := owner.SiteEmailBroadcastsGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.NewNilEntityID(eid(fixtures.BroadcastVariantDuetNoRestBID)), broadcast.WinnerVariantID)
	assert.False(t, broadcast.WinnerPickable)
}

func TestSiteBroadcastsPickWinner(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.DuetOwnerEmail)
	params := siteapi.SiteBroadcastsPickWinnerParams{WorkspaceID: eid(fixtures.DuetID), BroadcastID: eid(fixtures.BroadcastDuetNoRestID)}
	form := &siteapi.PickBroadcastWinnerInput{VariantID: eid(fixtures.BroadcastVariantDuetNoRestBID)}

	picked, err := owner.SiteBroadcastsPickWinner(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.NewNilEntityID(form.VariantID), picked.WinnerVariantID)
}

// A Broadcast carries the defaults of a Split test's settings, which its editor shows.
func TestSiteBroadcastsGetCarriesTheDefaultsOfASplitTest(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.DuetOwnerEmail)
	params := siteapi.SiteEmailBroadcastsGetParams{WorkspaceID: eid(fixtures.DuetID), BroadcastID: eid(fixtures.BroadcastDuetDraftID)}

	broadcast, err := owner.SiteEmailBroadcastsGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.SiteSplitTestDefaults{
		TestShare: 20, WinnerMetric: siteapi.WinnerMetricClickRate,
		TestDuration: siteapi.SiteSplitTestDefaultDurations{OnClickRate: 4, OnRevenue: 24},
	}, broadcast.SplitTestDefaults)
}

// The review of a Split test sets each Variant's group against the size needed to see the lift on the
// Workspace's recent click rate: 25%, where 20% more needs 1,251 messages (worked out independently).
// Three Variants on a small audience are warned of. Neither blocks.
func TestSiteBroadcastsReviewAdvisesOnTheSizeOfASplitTest(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.DuetOwnerEmail)
	params := siteapi.SiteBroadcastsReviewParams{WorkspaceID: eid(fixtures.DuetID), BroadcastID: eid(fixtures.BroadcastDuetTextsTrioID)}

	review, err := owner.SiteBroadcastsReview(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.NewOptSplitTestSampleSize(siteapi.SplitTestSampleSize{PerVariant: 13, Needed: siteapi.NewOptInt32(1251), Lift: 0.2}), review.SampleSize)
	warned := lo.Filter(review.Warnings, func(w siteapi.ReviewWarning, _ int) bool { return w.Code == siteapi.ReviewWarningCodeSplitTestVariants })
	require.NotEmpty(t, warned)
	assert.Equal(t, siteapi.NewOptInt32(3), warned[0].Figures.Variants)
	assert.Equal(t, siteapi.NewOptInt32(100_000), warned[0].Figures.SmallAudience)
	assert.Empty(t, review.Refusals)
}
