package site_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A second Variant makes a Split test with the settings' defaults (ADR 0152): a test share of 20
// percent picked by the click rate after 4 hours, or after 24 hours when picked by revenue.
func TestSiteASecondVariantMakesASplitTestWithDefaultSettings(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.DuetOwnerEmail)
	params := siteapi.SiteSMSBroadcastsCreateParams{WorkspaceID: idStr(fixtures.DuetID)}
	variants := append(testhelper.SiteSMSVariants("A"), testhelper.SiteSMSVariants("B")...)

	// test writes: the two drafts whose settings are read back
	clicks, err := c.SiteSMSBroadcastsCreate(t.Context(), &siteapi.SiteCreateSMSBroadcastInput{Name: "Clicks", Variants: variants}, params)
	require.NoError(t, err)
	// test writes: the draft picked by revenue
	revenue, err := c.SiteSMSBroadcastsCreate(t.Context(), &siteapi.SiteCreateSMSBroadcastInput{Name: "Revenue", Variants: variants,
		WinnerMetric: siteapi.NewOptNilWinnerMetric(siteapi.WinnerMetricRevenuePerRecipient)}, params)
	require.NoError(t, err)

	assert.Equal(t, siteapi.NewNilSplitTestShare(20), clicks.TestShare)
	assert.Equal(t, siteapi.NewNilWinnerMetric(siteapi.WinnerMetricClickRate), clicks.WinnerMetric)
	assert.Equal(t, siteapi.NewNilSplitTestHours(4), clicks.TestDuration)
	assert.Equal(t, siteapi.NewNilSplitTestHours(24), revenue.TestDuration)
	assert.Equal(t, []string{"A", "B"}, lo.Map(clicks.Variants, func(v siteapi.SiteSMSBroadcastVariant, _ int) string { return v.Text }))
}

// A test share under 10 percent is refused, naming `testShare`.
func TestSiteATestShareOutOfRangeIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActorVia(t, fixtures.DuetOwnerEmail, siteapi.WithRequestEditor(testhelper.EditBody(func(body map[string]any) {
		body["testShare"] = 5
	})))

	// test writes: refused
	_, err := c.SiteSMSBroadcastsCreate(t.Context(), &siteapi.SiteCreateSMSBroadcastInput{Name: "Too small",
		Variants: append(testhelper.SiteSMSVariants("A"), testhelper.SiteSMSVariants("B")...)},
		siteapi.SiteSMSBroadcastsCreateParams{WorkspaceID: idStr(fixtures.DuetID)})

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, map[string]string(refused.Fields), "testShare")
}

// An SMS Split test counts clicks over tracked links only, so Schedule refuses a Variant whose link
// tracking is off.
func TestSiteScheduleRefusesAnSMSSplitTestWithLinkTrackingOff(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.SiteActor(t, fixtures.DuetOwnerEmail)

	// test writes: refused
	_, err := c.SiteBroadcastsSchedule(ctx, &siteapi.SiteScheduleBroadcastInput{
		Revision: siteapi.Revision(env.BroadcastRevision(ctx, t, fixtures.BroadcastDuetTextsUntrackedID)),
		Schedule: testhelper.SiteMoment(time.Now().Add(48 * time.Hour)),
	}, siteapi.SiteBroadcastsScheduleParams{WorkspaceID: idStr(fixtures.DuetID), BroadcastID: idStr(fixtures.BroadcastDuetTextsUntrackedID)})

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, map[string]string(refused.Fields), "variants[1].linkTracking")
}

// A Local-time schedule cannot send a test share and then the rest: a 409 naming the Split test.
func TestSiteScheduleRefusesALocalTimeForASplitTest(t *testing.T) {
	now := time.Date(2026, time.November, 10, 12, 0, 0, 0, time.UTC)
	env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return now }))
	ctx := t.Context()
	c := env.SiteActor(t, fixtures.DuetOwnerEmail)

	// test writes: refused
	_, err := c.SiteBroadcastsSchedule(ctx, &siteapi.SiteScheduleBroadcastInput{
		Revision: siteapi.Revision(env.BroadcastRevision(ctx, t, fixtures.BroadcastDuetDraftID)),
		Schedule: testhelper.SiteLocalTime(time.Date(2026, time.November, 21, 0, 0, 0, 0, time.UTC), "10:00"),
	}, siteapi.SiteBroadcastsScheduleParams{WorkspaceID: idStr(fixtures.DuetID), BroadcastID: idStr(fixtures.BroadcastDuetDraftID)})

	refused := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Contains(t, testhelper.SiteMessage(refused), "split test")
}

// An Order is credited to the Broadcast and to the Variant of the message that was clicked: whoever
// clicked and bought was sent the second Variant, so the revenue is that one's.
func TestSiteAnOrderIsCreditedToTheVariantOfTheClickedMessage(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.DuetOwnerEmail)

	read, err := c.SiteSMSBroadcastsGet(t.Context(), siteapi.SiteSMSBroadcastsGetParams{WorkspaceID: idStr(fixtures.DuetID), BroadcastID: idStr(fixtures.BroadcastDuetTextedID)})

	require.NoError(t, err)
	ids := lo.Map(read.Stats.Variants, func(v siteapi.BroadcastVariantFigures, _ int) int64 { return testhelper.Key(v.VariantID) })
	require.Equal(t, []int64{fixtures.BroadcastVariantDuetTextedAID, fixtures.BroadcastVariantDuetTextedBID}, ids)
	a, b := read.Stats.Variants[0], read.Stats.Variants[1]
	assert.EqualValues(t, "20.00", read.Stats.Revenue.Amount, "the Broadcast's own")
	assert.EqualValues(t, "0.00", a.Revenue.Amount)
	assert.EqualValues(t, "20.00", b.Revenue.Amount)
	assert.EqualValues(t, 1, b.Revenue.Orders)
	assert.EqualValues(t, 3, a.SentCount)
	assert.EqualValues(t, 1, b.SentCount)
	assert.EqualValues(t, 1, b.ClickedCount)
}

// A read says whether the Winner can be picked now, by the rule the pick itself follows: after the
// Broadcast was sent too, whatever its test share, until there is a Winner.
func TestSiteAReadSaysWhetherTheWinnerCanBePicked(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.SiteActor(t, fixtures.DuetOwnerEmail)
	pickable := func(id int64) bool {
		b, err := c.SiteEmailBroadcastsGet(ctx, siteapi.SiteEmailBroadcastsGetParams{WorkspaceID: idStr(fixtures.DuetID), BroadcastID: idStr(id)})
		require.NoError(t, err)
		return b.WinnerPickable
	}
	draft, sending, noRest := pickable(fixtures.BroadcastDuetDraftID), pickable(fixtures.BroadcastDuetTestingID), pickable(fixtures.BroadcastDuetNoRestID)

	// test writes: the pick under test
	picked, err := c.SiteBroadcastsPickWinner(ctx, &siteapi.PickBroadcastWinnerInput{VariantID: idStr(fixtures.BroadcastVariantDuetNoRestBID)},
		siteapi.SiteBroadcastsPickWinnerParams{WorkspaceID: idStr(fixtures.DuetID), BroadcastID: idStr(fixtures.BroadcastDuetNoRestID)})

	require.NoError(t, err)
	assert.False(t, draft)
	assert.True(t, sending)
	assert.True(t, noRest)
	assert.Equal(t, siteapi.NewNilEntityID(idStr(fixtures.BroadcastVariantDuetNoRestBID)), picked.WinnerVariantID)
	assert.False(t, pickable(fixtures.BroadcastDuetNoRestID))
}

// A Broadcast carries the defaults of a Split test's settings, which its editor shows.
func TestSiteABroadcastCarriesTheDefaultsOfASplitTest(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.DuetOwnerEmail)

	read, err := c.SiteEmailBroadcastsGet(t.Context(), siteapi.SiteEmailBroadcastsGetParams{WorkspaceID: idStr(fixtures.DuetID), BroadcastID: idStr(fixtures.BroadcastDuetDraftID)})

	require.NoError(t, err)
	assert.Equal(t, siteapi.SiteSplitTestDefaults{
		TestShare: 20, WinnerMetric: siteapi.WinnerMetricClickRate,
		TestDuration: siteapi.SiteSplitTestDefaultDurations{OnClickRate: 4, OnRevenue: 24},
	}, read.SplitTestDefaults)
}

// The review of a Split test sets each Variant's group against the size needed to see the lift on the
// Workspace's recent click rate: 25%, where 20% more needs 1,251 messages (worked out independently).
// Three Variants on a small audience are warned of. Neither blocks.
func TestSiteTheReviewOfASplitTestAdvisesOnItsSize(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.DuetOwnerEmail)

	review, err := c.SiteBroadcastsReview(t.Context(), siteapi.SiteBroadcastsReviewParams{WorkspaceID: idStr(fixtures.DuetID), BroadcastID: idStr(fixtures.BroadcastDuetTextsTrioID)})

	require.NoError(t, err)
	assert.Equal(t, siteapi.NewOptSplitTestSampleSize(siteapi.SplitTestSampleSize{PerVariant: 13, Needed: siteapi.NewOptInt32(1251), Lift: 0.2}), review.SampleSize)
	warned := lo.Filter(review.Warnings, func(w siteapi.ReviewWarning, _ int) bool { return w.Code == siteapi.ReviewWarningCodeSplitTestVariants })
	require.NotEmpty(t, warned)
	assert.Equal(t, siteapi.NewOptInt32(3), warned[0].Figures.Variants)
	assert.Equal(t, siteapi.NewOptInt32(100_000), warned[0].Figures.SmallAudience)
	assert.Empty(t, review.Refusals)
}
