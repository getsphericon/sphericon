package workspaceoversight_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	staffeeapi "github.com/getsphericon/sphericon/ee/gen/staffee"
	"github.com/getsphericon/sphericon/internal/fixtures"
)

// The reasons of the Staff list (ADR 0273) are read from what the fixtures record, relative to the
// moment they load: Acme's cancelled Broadcast was held for its bounces 49 hours before it and
// Vandelay's, continued, 1226 hours before; its mail was rejected by Gmail 1225 hours before, 24
// times of 30 sent; Lakeside and Orbit sent in the hour 3360 hours before (fixtures/events.yml).

// atHoursBefore moves the harness's clock to hours before the moment the fixtures load, and returns
// a Staff session signed then.
func (h *harness) atHoursBefore(t *testing.T, hours int) *staffeeapi.Client {
	t.Helper()
	h.clock.Set(h.env.FixturesNow().Add(-time.Duration(hours) * time.Hour))
	c, _ := h.staffSession(t)
	return c
}

func (h *harness) listedFor(t *testing.T, c *staffeeapi.Client, reviews ...staffeeapi.StaffWorkspaceReview) []staffeeapi.StaffWorkspaceResource {
	t.Helper()
	return h.listWorkspaces(t, c, staffeeapi.StaffWorkspacesListParams{Review: reviews}).Items
}

func reasonsOfWorkspace(items []staffeeapi.StaffWorkspaceResource, name string) []staffeeapi.StaffWorkspaceReason {
	w, _ := lo.Find(items, func(w staffeeapi.StaffWorkspaceResource) bool { return w.Name == name })
	return w.Reasons
}

func kindsOf(reasons []staffeeapi.StaffWorkspaceReason) []staffeeapi.StaffWorkspaceReasonKind {
	return lo.Map(reasons, func(r staffeeapi.StaffWorkspaceReason, _ int) staffeeapi.StaffWorkspaceReasonKind { return r.Kind })
}

func TestAWorkspaceWithABroadcastHeldForItsBouncesIsListedWithWhenEvenAfterItWasCancelled(t *testing.T) {
	h := newHarness(t)
	c := h.atHoursBefore(t, 0)

	listed := h.listedFor(t, c, staffeeapi.StaffWorkspaceReviewBounceHeld)

	assert.Equal(t, []string{fixtures.AcmeName}, names(listed), "the Broadcast was cancelled since, and the Workspace is still listed")
	reasons := reasonsOfWorkspace(listed, fixtures.AcmeName)
	assert.Equal(t, []staffeeapi.StaffWorkspaceReasonKind{staffeeapi.StaffWorkspaceReasonKindBounceHeld}, kindsOf(reasons))
	assert.WithinDuration(t, h.env.FixturesNow().Add(-49*time.Hour), time.Time(reasons[0].At), time.Minute)
}

func TestAWorkspaceWhoseMailAMailboxProviderRejectsIsListedWithWhenTheLastWasRejected(t *testing.T) {
	h := newHarness(t)
	c := h.atHoursBefore(t, 51*24)

	listed := h.listedFor(t, c, staffeeapi.StaffWorkspaceReviewSenderRejections)

	assert.Equal(t, []string{fixtures.VandelayName}, names(listed), "Gmail rejected 24 of 30; Yahoo's 2 of 10 are under the limit")
	reasons := reasonsOfWorkspace(listed, fixtures.VandelayName)
	rejection, found := lo.Find(reasons, func(r staffeeapi.StaffWorkspaceReason) bool {
		return r.Kind == staffeeapi.StaffWorkspaceReasonKindSenderRejections
	})
	require.True(t, found)
	assert.WithinDuration(t, h.env.FixturesNow().Add(-1225*time.Hour), time.Time(rejection.At), time.Minute)
}

// Lakeside sent 1,100 in an hour and nothing before. Orbit's mail.orbit.test sent as many with 600
// on a day before, which is not more than twice it, and its news.orbit.test sent exactly 1,000.
func TestAJumpInVolumeNeedsBothLimitsAndADomainWithNoHistoryMeetsTheSecond(t *testing.T) {
	h := newHarness(t)
	c := h.atHoursBefore(t, 3360-1)

	listed := h.listedFor(t, c, staffeeapi.StaffWorkspaceReviewVolumeJump)

	assert.Equal(t, []string{fixtures.LakesideName}, names(listed))
	reasons := reasonsOfWorkspace(listed, fixtures.LakesideName)
	assert.Equal(t, []staffeeapi.StaffWorkspaceReasonKind{staffeeapi.StaffWorkspaceReasonKindVolumeJump}, kindsOf(reasons))
	assert.WithinDuration(t, h.env.FixturesNow().Add(-3360*time.Hour), time.Time(reasons[0].At), time.Minute)
}

func TestAWorkspaceWithTwoReasonsIsListedOnceWithBoth(t *testing.T) {
	h := newHarness(t)
	c := h.atHoursBefore(t, 51*24)

	listed := h.listedFor(t, c, staffeeapi.StaffWorkspaceReviewBounceHeld, staffeeapi.StaffWorkspaceReviewSenderRejections)

	assert.Equal(t, 1, lo.Count(names(listed), fixtures.VandelayName), "listed once")
	assert.ElementsMatch(t,
		[]staffeeapi.StaffWorkspaceReasonKind{staffeeapi.StaffWorkspaceReasonKindBounceHeld, staffeeapi.StaffWorkspaceReasonKindSenderRejections},
		kindsOf(reasonsOfWorkspace(listed, fixtures.VandelayName)))
}

func TestAWorkspaceLeavesTheListSevenDaysAfterItsLastReason(t *testing.T) {
	h := newHarness(t)
	rejected := 1225 // hours before the fixtures: Vandelay's last Sender rejection

	insideTheWeek := names(h.listedFor(t, h.atHoursBefore(t, rejected-6*24-23), staffeeapi.StaffWorkspaceReviewSenderRejections))
	afterTheWeek := names(h.listedFor(t, h.atHoursBefore(t, rejected-7*24-1), staffeeapi.StaffWorkspaceReviewSenderRejections))

	assert.Equal(t, []string{fixtures.VandelayName}, insideTheWeek)
	assert.Empty(t, afterTheWeek)
}

// Nineteen of a Gmail's rejections of news.vandelay.test mail were 200 days ago, the twentieth two
// days later: the limits were met over the week before the twentieth, so the reason occurred then and
// holds for 7 days, though the nineteen are older than a week from the fifth day on.
func TestAReasonOfRejectionsHoldsForSevenDaysAfterTheLimitsWereLastMet(t *testing.T) {
	h := newHarness(t)
	last := 4752 // hours before the fixtures: the rejection that completed the twenty

	afterTheFirstNineteenAged := h.listedFor(t, h.atHoursBefore(t, last-5*24-2), staffeeapi.StaffWorkspaceReviewSenderRejections)
	afterTheWeek := h.listedFor(t, h.atHoursBefore(t, last-7*24-1), staffeeapi.StaffWorkspaceReviewSenderRejections)

	assert.Equal(t, []string{fixtures.VandelayName}, names(afterTheFirstNineteenAged))
	assert.WithinDuration(t, h.env.FixturesNow().Add(-time.Duration(last)*time.Hour),
		time.Time(reasonsOfWorkspace(afterTheFirstNineteenAged, fixtures.VandelayName)[0].At), time.Minute)
	assert.Empty(t, afterTheWeek)
}

func TestAnExemptWorkspaceIsNotListedForAReason(t *testing.T) {
	h := newHarness(t)
	c := h.atHoursBefore(t, 0)
	before := h.listedFor(t, c, staffeeapi.StaffWorkspaceReviewBounceHeld)
	require.Equal(t, []string{fixtures.AcmeName}, names(before))

	h.setExempt(t, c, fixtures.AcmeID, true)
	listed := h.listedFor(t, c, staffeeapi.StaffWorkspaceReviewBounceHeld)
	shown := reasonsOfWorkspace(h.listEvery(t, c), fixtures.AcmeName)

	assert.Empty(t, listed)
	assert.Empty(t, shown, "and its reasons are not shown")
}

func TestASuspendedWorkspaceIsNotListedForAReason(t *testing.T) {
	h := newHarness(t)
	c := h.atHoursBefore(t, 0)

	h.suspend(t, c, fixtures.AcmeID, "verified abuse")
	listed := h.listedFor(t, c, staffeeapi.StaffWorkspaceReviewBounceHeld)

	assert.Empty(t, listed)
}

func TestTheReasonFiltersCombineWithThePresentOnesAndWithTheSearch(t *testing.T) {
	h := newHarness(t)
	c := h.atHoursBefore(t, 0)

	both := names(h.listedFor(t, c, staffeeapi.StaffWorkspaceReviewBounceHeld, staffeeapi.StaffWorkspaceReviewSystemFrozen))
	searched := h.listWorkspaces(t, c, staffeeapi.StaffWorkspacesListParams{
		Review: []staffeeapi.StaffWorkspaceReview{staffeeapi.StaffWorkspaceReviewBounceHeld, staffeeapi.StaffWorkspaceReviewSystemFrozen},
		Search: staffeeapi.NewOptString("acme"),
	})
	elsewhere := h.listWorkspaces(t, c, staffeeapi.StaffWorkspacesListParams{
		Review: []staffeeapi.StaffWorkspaceReview{staffeeapi.StaffWorkspaceReviewBounceHeld},
		Search: staffeeapi.NewOptString("globex"),
	})

	assert.Subset(t, both, []string{fixtures.AcmeName, fixtures.NakatomiName}, "a reason or a frozen Workspace")
	assert.Equal(t, []string{fixtures.AcmeName}, names(searched.Items))
	assert.Empty(t, elsewhere.Items)
}

func TestListingAWorkspaceForAReasonChangesNothingForIt(t *testing.T) {
	h := newHarness(t)
	c := h.atHoursBefore(t, 0)
	before := h.env.DB.Workspace.GetX(t.Context(), fixtures.AcmeID)

	h.listedFor(t, c, staffeeapi.StaffWorkspaceReviewBounceHeld)
	h.workspaceDetail(t, c, fixtures.AcmeID)

	after := h.env.DB.Workspace.GetX(t.Context(), fixtures.AcmeID)
	assert.Equal(t, before.Revision, after.Revision)
	assert.True(t, before.UpdatedAt.Equal(after.UpdatedAt))
	assert.Nil(t, after.SuspendedAt)
	assert.Empty(t, h.env.SystemMail.Messages(), "no one is told")
}

func TestTheDetailNamesTheReasonsOfTheWorkspace(t *testing.T) {
	h := newHarness(t)
	c := h.atHoursBefore(t, 51*24)

	detail := h.workspaceDetail(t, c, fixtures.VandelayID)

	assert.ElementsMatch(t,
		[]staffeeapi.StaffWorkspaceReasonKind{staffeeapi.StaffWorkspaceReasonKindBounceHeld, staffeeapi.StaffWorkspaceReasonKindSenderRejections},
		kindsOf(detail.Reasons))
}
