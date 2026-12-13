package workspaceoversight_test

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ee/domain/insights/abusedetector"
	"github.com/getsphericon/sphericon/ent/event"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	staffeeapi "github.com/getsphericon/sphericon/gen/staffee"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/systemevent"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// requireMetadataOnly fails when a Workspace response carries anything but metadata
// (never Contacts, content, Events or the Workspace's secret keys).
func requireMetadataOnly(t *testing.T, w map[string]any) {
	t.Helper()
	// The keys a staff Workspace response may carry, and the ones every response carries: the
	// metadata this test pins, independently of the contract that could grow.
	allowed := strings.Fields("id name createdAt suspension deliverability holds exempt warned abuse discardedAt erasedAt sendCap")
	for k := range w {
		assert.Contains(t, allowed, k)
	}
	for k := range strings.FieldsSeq("id name createdAt") {
		assert.Contains(t, w, k)
	}
}

// staffSession logs the enrolled fixture Staff member in and returns a client bearing
// the session, and the cookie for raw requests.
func (h *harness) staffSession(t *testing.T) (*staffeeapi.Client, *http.Cookie) {
	t.Helper()
	cookie := h.session(t, fixtures.StaffEnrolledEmail, fixtures.StaffEnrolledPassword, fixtures.StaffEnrolledTotpSecret)
	return h.env.StaffEnterpriseWithToken(t, cookie.Value), cookie
}

func (h *harness) listWorkspaces(t *testing.T, c *staffeeapi.Client, params staffeeapi.StaffWorkspacesListParams) *staffeeapi.StaffWorkspacesListOK {
	t.Helper()
	page, err := c.StaffWorkspacesList(t.Context(), params)
	require.NoError(t, err)
	return page
}

func (h *harness) getWorkspace(t *testing.T, c *staffeeapi.Client, id int64) (*staffeeapi.StaffWorkspaceDetailResource, error) {
	t.Helper()
	return c.StaffWorkspacesGet(t.Context(), staffeeapi.StaffWorkspacesGetParams{WorkspaceId: testhelper.EID[staffeeapi.EntityId](id)})
}

func names(items []staffeeapi.StaffWorkspaceResource) []string {
	out := make([]string, 0, len(items))
	for i := range items {
		out = append(out, items[i].Name)
	}
	return out
}

// listEvery reads every page of the Workspace list, whatever the number of Workspaces.
func (h *harness) listEvery(t *testing.T, c *staffeeapi.Client) []staffeeapi.StaffWorkspaceResource {
	t.Helper()
	var all []staffeeapi.StaffWorkspaceResource
	for p := int32(1); ; p++ {
		page := h.listWorkspaces(t, c, staffeeapi.StaffWorkspacesListParams{Page: staffeeapi.NewOptInt32(p), PageSize: staffeeapi.NewOptInt32(100)})
		all = append(all, page.Items...)
		if p >= page.TotalPages {
			return all
		}
	}
}

func TestTheWorkspaceListShowsEveryWorkspaceNewestFirst(t *testing.T) {
	h := newHarness(t)
	c, _ := h.staffSession(t)

	items := h.listEvery(t, c)

	anchors := []string{"Brightpath", "Cyberdyne", "Aviato", "Pied Piper", "Wayne", "Kramerica", "Vandelay", "Soylent", "Hooli", "Umbrella", "Initech", "Globex", "Acme"}
	listed := lo.Filter(names(items), func(name string, _ int) bool { return slices.Contains(anchors, name) })
	assert.Equal(t, anchors, listed, "the anchor Workspaces, newest first")
	listedIDs := lo.Map(items, func(w staffeeapi.StaffWorkspaceResource, _ int) int64 { return testhelper.Key(w.ID) })
	assert.Subset(t, listedIDs, []int64{fixtures.AcmeID, fixtures.GlobexID, fixtures.InitechID, fixtures.KramericaID}, "the pages hold these Workspaces")
	assert.NotContains(t, listedIDs, int64(fixtures.BluthID), "a deleted Workspace is not listed")
}

func TestTheWorkspaceListIsPaginated(t *testing.T) {
	h := newHarness(t)
	c, _ := h.staffSession(t)

	everyone := h.listEvery(t, c)
	bigPage := h.listWorkspaces(t, c, staffeeapi.StaffWorkspacesListParams{PageSize: staffeeapi.NewOptInt32(100)})
	second := h.listWorkspaces(t, c, staffeeapi.StaffWorkspacesListParams{
		Page: staffeeapi.NewOptInt32(2), PageSize: staffeeapi.NewOptInt32(2),
	})

	assert.Equal(t, names(everyone[2:4]), names(second.Items), "the second page is the third and fourth Workspace")
	assert.Equal(t, bigPage.TotalItems, second.TotalItems)
	assert.Equal(t, (bigPage.TotalItems+1)/2, second.TotalPages)
	assert.EqualValues(t, 2, second.PageSize)
}

func TestTheWorkspaceListSearchesByIdOrName(t *testing.T) {
	h := newHarness(t)
	c, _ := h.staffSession(t)

	search := func(q string) *staffeeapi.StaffWorkspacesListOK {
		return h.listWorkspaces(t, c, staffeeapi.StaffWorkspacesListParams{Search: staffeeapi.NewOptString(q)})
	}
	partial := search("OOL")
	byID := search(testhelper.ID(fixtures.WayneID))
	none := search("nothing-like-this")
	wildcard := search("%")

	assert.Equal(t, []string{"Hooli"}, names(partial.Items), "the name matches case-insensitively")
	assert.Equal(t, []string{"Wayne"}, names(byID.Items))
	assert.EqualValues(t, 1, partial.TotalItems)
	assert.Empty(t, none.Items)
	assert.EqualValues(t, 0, none.TotalItems)
	assert.Empty(t, wildcard.Items, "a wildcard character is matched literally")
}

func TestASuspendedWorkspaceShowsItsActorReasonAndTime(t *testing.T) {
	h := newHarness(t)
	c, _ := h.staffSession(t)

	page := h.listWorkspaces(t, c, staffeeapi.StaffWorkspacesListParams{Search: staffeeapi.NewOptString("hooli")})

	hooli, ok := lo.Find(page.Items, func(w staffeeapi.StaffWorkspaceResource) bool {
		return w.ID == testhelper.EID[staffeeapi.EntityId](fixtures.HooliID)
	})
	require.True(t, ok)
	assert.Equal(t, fixtures.HooliName, hooli.Name)
	require.False(t, hooli.Suspension.Null)
	s := hooli.Suspension.Value
	// The fixture time is a wall-clock value; allow for the zone it is read in.
	assert.WithinDuration(t, time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC), time.Time(s.At), 24*time.Hour)
	assert.Equal(t, staffeeapi.StaffSuspensionActorKindStaff, s.Actor.Kind)
	assert.Equal(t, "op-fixture", s.Actor.ID.Value, "a StaffMember sees the real StaffMember id")
	assert.Equal(t, "abuse report", s.Reason.Value)
}

func TestTheDetailShowsMetadataAndTheSuspensionState(t *testing.T) {
	h := newHarness(t)
	c, _ := h.staffSession(t)

	acme, err := h.getWorkspace(t, c, fixtures.AcmeID)
	require.NoError(t, err)
	assert.Equal(t, testhelper.EID[staffeeapi.EntityId](fixtures.AcmeID), acme.ID)
	assert.Equal(t, fixtures.AcmeName, acme.Name)
	assert.True(t, acme.Suspension.Null, "an active Workspace has no suspension")

	hooli, err := h.getWorkspace(t, c, fixtures.HooliID)
	require.NoError(t, err)
	require.False(t, hooli.Suspension.Null)
	assert.Equal(t, staffeeapi.StaffSuspensionActorKindStaff, hooli.Suspension.Value.Actor.Kind)
	assert.Equal(t, "op-fixture", hooli.Suspension.Value.Actor.ID.Value)
	assert.Equal(t, "abuse report", hooli.Suspension.Value.Reason.Value)
}

func TestAnUnknownWorkspaceIsNotFound(t *testing.T) {
	h := newHarness(t)
	c, _ := h.staffSession(t)

	_, err := h.getWorkspace(t, c, 999999)
	testhelper.StaffeeRefusal(t, err, http.StatusNotFound)
}

// An id that is not 8 base62 characters is refused by the contract as a 400 problem, before a handler runs.
func TestAMalformedWorkspaceIDIsABadRequest(t *testing.T) {
	h := newHarness(t)
	_, cookie := h.staffSession(t)

	for _, bad := range []string{"abc", "has%20space", "waytoolongid"} {
		rec := get(t, h.env.Server, "/staff/workspaces/"+bad, cookie)
		assert.Equal(t, http.StatusBadRequest, rec.Code, bad)
		assert.Contains(t, rec.Header().Get("Content-Type"), "application/problem+json", bad)
	}
}

func TestWorkspaceResponsesCarryMetadataOnly(t *testing.T) {
	h := newHarness(t)
	_, cookie := h.staffSession(t)

	rec := get(t, h.env.Server, "/staff/workspaces/"+testhelper.ID(fixtures.AcmeID), cookie)
	require.Equal(t, http.StatusOK, rec.Code)
	var detail map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &detail))
	requireMetadataOnly(t, detail)

	rec = get(t, h.env.Server, "/staff/workspaces", cookie)
	require.Equal(t, http.StatusOK, rec.Code)
	var list struct {
		Items []map[string]any `json:"items"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &list))
	require.NotEmpty(t, list.Items)
	for _, item := range list.Items {
		requireMetadataOnly(t, item)
	}
	assert.NotContains(t, rec.Body.String(), fixtures.AcmeCollectKey)
	assert.NotContains(t, rec.Body.String(), fixtures.IntegrationAcmeGenericAIngestKey)
}

func TestTheWorkspaceEndpointsRequireAnStaffSession(t *testing.T) {
	h := newHarness(t)
	userToken := h.env.SiteToken(t, fixtures.OwnerJohnEmail, nil)

	for _, path := range []string{"/staff/workspaces", "/staff/workspaces/" + testhelper.ID(fixtures.AcmeID)} {
		anonymous := get(t, h.env.Server, path)
		assert.Equal(t, http.StatusUnauthorized, anonymous.Code, path)
		asUser := get(t, h.env.Server, path, testhelper.RequestCookie("JWT", userToken))
		assert.Equal(t, http.StatusUnauthorized, asUser.Code, path)
	}
}

func TestTheWorkspaceEndpointsAnswer404WithoutTheLicense(t *testing.T) {
	h := newHarness(t, testhelper.WithoutLicense())

	for _, path := range []string{"/staff/workspaces", "/staff/workspaces/" + testhelper.ID(fixtures.AcmeID)} {
		rec := get(t, h.env.Server, path)
		assert.Equal(t, http.StatusNotFound, rec.Code, path)
	}
}

// Fixtures (events.yml): mail.soylent.test sent 8, 1 hard bounce, 1 soft bounce and 1
// complaint in the last 24 hours, plus a send 48 hours ago outside the window;
// idle.soylent.test has no traffic.
func soylentDeliverability(t *testing.T, h *harness) staffeeapi.StaffDeliverability {
	t.Helper()
	c, _ := h.staffSession(t)
	return soylentDeliverabilityAs(t, h, c)
}

func soylentDeliverabilityAs(t *testing.T, h *harness, c *staffeeapi.Client) staffeeapi.StaffDeliverability {
	t.Helper()
	soylent, err := h.getWorkspace(t, c, fixtures.SoylentID)
	require.NoError(t, err)
	return soylent.Deliverability
}

func domainRates(t *testing.T, d staffeeapi.StaffDeliverability, domain string) staffeeapi.StaffDomainRates {
	t.Helper()
	for _, r := range d.Domains {
		if r.Domain == domain {
			return r
		}
	}
	require.Failf(t, "domain not listed", "%s", domain)
	return staffeeapi.StaffDomainRates{}
}

func TestBelowTheVolumeFloorTheRatesAreUndefinedButTheCountsShow(t *testing.T) {
	d := soylentDeliverability(t, newHarness(t))

	assert.EqualValues(t, 24, d.WindowHours)
	assert.EqualValues(t, 1000, d.VolumeFloor)
	assert.EqualValues(t, 1000, d.ComplaintFloor)
	assert.EqualValues(t, 8, d.SendVolume, "the send 48 hours ago is outside the window")
	domains := lo.Map(d.Domains, func(r staffeeapi.StaffDomainRates, _ int) string { return r.Domain })
	require.ElementsMatch(t, []string{fixtures.SendingDomainSoylentDomain, fixtures.SendingDomainSoylentIdleDomain}, domains)

	mail := domainRates(t, d, fixtures.SendingDomainSoylentDomain)
	assert.EqualValues(t, 1, mail.ComplaintRate.Numerator)
	assert.EqualValues(t, 6, mail.ComplaintRate.Denominator, "complaints are over the counted deliveries")
	assert.True(t, mail.ComplaintRate.Rate.Null, "6 counted deliveries are below the complaint floor")
	assert.EqualValues(t, 6, mail.ComplaintCoverage.Numerator)
	assert.EqualValues(t, 6, mail.ComplaintCoverage.Denominator)
	assert.EqualValues(t, 1, mail.BounceRate.Numerator, "a soft bounce is not counted")
	assert.EqualValues(t, 8, mail.BounceRate.Denominator)
	assert.True(t, mail.BounceRate.Rate.Null)

	idle := domainRates(t, d, fixtures.SendingDomainSoylentIdleDomain)
	assert.EqualValues(t, 0, idle.BounceRate.Denominator)
	assert.True(t, idle.BounceRate.Rate.Null)
	assert.True(t, idle.ComplaintRate.Rate.Null)
}

// The send volume is the number of email.sent Events of the Workspace in the window, read
// straight from the Events, not derived from the rates it sits beside.
func TestTheSendVolumeIsTheCountOfSentEventsInTheWindow(t *testing.T) {
	h := newHarness(t)
	c, _ := h.staffSession(t)
	ctx := t.Context()
	s := h.env.DB.Scoped(fixtures.SoylentID)
	sent := s.Event().Query().Where(event.Action(systemevent.EmailSent))
	windowStart := time.Now().Add(-abusedetector.Window)
	older, err := sent.Clone().Where(event.OccurredAtLT(windowStart)).Select(event.FieldEmail).Strings(ctx)
	require.NoError(t, err)
	require.Equal(t, []string{"soylent411@example.com"}, older, "the fixtures hold a send older than the window")
	inWindow, err := sent.Clone().Where(event.OccurredAtGTE(windowStart)).Select(event.FieldEmail).Strings(ctx)
	require.NoError(t, err)
	require.ElementsMatch(t, []string{
		"soylent400@example.com", "soylent401@example.com", "soylent402@example.com", "soylent403@example.com",
		"soylent404@example.com", "soylent405@example.com", "soylent406@example.com", "soylent407@example.com",
	}, inWindow)

	d := soylentDeliverabilityAs(t, h, c)
	assert.EqualValues(t, 8, d.SendVolume, "a send past the window does not count")
}

func TestAtOrAboveTheVolumeFloorTheRatesAreDefined(t *testing.T) {
	d := soylentDeliverability(t, newHarness(t, testhelper.WithStaffVolumeFloor(8), testhelper.WithComplaintRateFloor(6)))

	assert.EqualValues(t, 8, d.VolumeFloor)
	assert.EqualValues(t, 6, d.ComplaintFloor)
	mail := domainRates(t, d, fixtures.SendingDomainSoylentDomain)
	require.False(t, mail.ComplaintRate.Rate.Null)
	assert.InDelta(t, 1.0/6.0, mail.ComplaintRate.Rate.Value, 1e-9)
	require.False(t, mail.BounceRate.Rate.Null)
	assert.InDelta(t, 1.0/8.0, mail.BounceRate.Rate.Value, 1e-9)

	idle := domainRates(t, d, fixtures.SendingDomainSoylentIdleDomain)
	assert.True(t, idle.BounceRate.Rate.Null, "no traffic is below any floor")
}

// Each rate has its own floor (ADR 0185): Soylent's 6 counted deliveries reach a complaint floor of
// 6 while its 8 sends are under a volume floor of 9, so its Complaint rate is defined and its
// Bounce rate is not.
func TestTheComplaintRateIsJudgedAgainstItsOwnFloor(t *testing.T) {
	d := soylentDeliverability(t, newHarness(t, testhelper.WithStaffVolumeFloor(9), testhelper.WithComplaintRateFloor(6)))

	mail := domainRates(t, d, fixtures.SendingDomainSoylentDomain)
	require.False(t, mail.ComplaintRate.Rate.Null)
	assert.InDelta(t, 1.0/6.0, mail.ComplaintRate.Rate.Value, 1e-9)
	assert.True(t, mail.BounceRate.Rate.Null)
}

// The Staff console shows the Complaint rate and its share as /api and /site do: launch.acme.com's
// last 24 hours (fixtures/events.yml), its only traffic, read the same on all three, /site over
// the email report's default week.
func TestTheStaffConsoleShowsTheComplaintRateAndShareOfAPIAndSite(t *testing.T) {
	h := newHarness(t, testhelper.WithComplaintRateFloor(1))
	c, _ := h.staffSession(t)
	acme, err := h.getWorkspace(t, c, fixtures.AcmeID)
	require.NoError(t, err)
	api, err := h.env.ExternalScoped(t, apitokens.ScopeSendingDomainsRead).SendingDomainRatesList(t.Context(),
		externalapi.SendingDomainRatesListParams{WindowDays: externalapi.NewOptInt32(1)})
	require.NoError(t, err)
	site, err := h.env.SiteActor(t, fixtures.OwnerJohnEmail).SiteAnalyticsDeliverability(t.Context(),
		siteapi.SiteAnalyticsDeliverabilityParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	require.NoError(t, err)

	staff := domainRates(t, acme.Deliverability, fixtures.SendingDomainLaunchDomain)
	apiLaunch, _ := lo.Find(api.Items, func(r externalapi.SendingDomainRatesResource) bool {
		return r.Domain == fixtures.SendingDomainLaunchDomain
	})
	siteLaunch, _ := lo.Find(site.Domains, func(r siteapi.SiteSendingDomainRates) bool { return r.Domain == fixtures.SendingDomainLaunchDomain })

	want := complaintFigures{Complaints: 1, Counted: 5, Rate: 0.2, Delivered: 6, Share: 5.0 / 6.0}
	assert.Equal(t, want, complaintFigures{
		Complaints: staff.ComplaintRate.Numerator, Counted: staff.ComplaintRate.Denominator, Rate: staff.ComplaintRate.Rate.Value,
		Delivered: staff.ComplaintCoverage.Denominator, Share: staff.ComplaintCoverage.Rate.Value,
	}, "Staff")
	assert.Equal(t, want, complaintFigures{
		Complaints: apiLaunch.ComplaintRate.Numerator, Counted: apiLaunch.ComplaintRate.Denominator, Rate: apiLaunch.ComplaintRate.Rate.Value,
		Delivered: apiLaunch.ComplaintCoverage.Denominator, Share: apiLaunch.ComplaintCoverage.Rate.Value,
	}, "/api")
	assert.Equal(t, want, complaintFigures{
		Complaints: siteLaunch.ComplaintRate.Numerator, Counted: siteLaunch.ComplaintRate.Denominator, Rate: siteLaunch.ComplaintRate.Rate.Value,
		Delivered: siteLaunch.ComplaintCoverage.Denominator, Share: siteLaunch.ComplaintCoverage.Rate.Value,
	}, "/site")
}

// complaintFigures are a Complaint rate and its share as every surface shows them.
type complaintFigures struct {
	Complaints, Counted, Delivered int32
	Rate, Share                    float64
}

func TestAWorkspaceWithoutSendingDomainsHasNoRatesAndNoVolume(t *testing.T) {
	h := newHarness(t)
	c, _ := h.staffSession(t)

	hooli, err := h.getWorkspace(t, c, fixtures.HooliID)
	require.NoError(t, err)
	assert.Empty(t, hooli.Deliverability.Domains)
	assert.EqualValues(t, 0, hooli.Deliverability.SendVolume)
}

func (h *harness) acmeHolds(t *testing.T, c *staffeeapi.Client) []staffeeapi.StaffHold {
	t.Helper()
	return h.holdsOf(t, c, fixtures.AcmeID)
}

// holdsOf is the holds the console's detail of the Workspace lists.
func (h *harness) holdsOf(t *testing.T, c *staffeeapi.Client, id int64) []staffeeapi.StaffHold {
	t.Helper()
	detail, err := h.getWorkspace(t, c, id)
	require.NoError(t, err)
	return detail.Holds
}

func TestTheWorkspaceDetailListsItsActiveHolds(t *testing.T) {
	h := newHarnessInHoldWindow(t)
	c, _ := h.staffSession(t)

	holds := h.acmeHolds(t, c)

	keys := lo.Map(holds, func(hold staffeeapi.StaffHold, _ int) string { return hold.Key })
	require.ElementsMatch(t, []string{fixtures.HoldAcmeLapsedKey, fixtures.HoldAcmeSecondLapsedKey, fixtures.HoldAcmeThirdLapsedKey}, keys, "Acme's three holds are active")
	hold, _ := lo.Find(holds, func(hold staffeeapi.StaffHold) bool { return hold.Key == fixtures.HoldAcmeLapsedKey })
	assert.Equal(t, "review", hold.ReasonCode)
	assert.Equal(t, "Sending is paused for now.", hold.Message)
	assert.Equal(t, fixtures.ServiceCredentialPrimaryName, hold.SetBy)
	assert.WithinDuration(t, h.env.FixturesNow().AddDate(0, 0, -1), time.Time(hold.ExpiresAt), time.Second)
	stored := h.env.Unscoped.Hold.GetX(t.Context(), fixtures.HoldAcmeLapsedID)
	assert.WithinDuration(t, stored.CreatedAt, time.Time(hold.CreatedAt), time.Second)
}

func TestAnExpiredHoldIsNotListedAndAnUnaffectedWorkspaceShowsNone(t *testing.T) {
	h := newHarnessInHoldWindow(t)
	c, _ := h.staffSession(t)
	globexInWindow, err := h.getWorkspace(t, c, fixtures.GlobexID)
	require.NoError(t, err)
	require.Equal(t, []string{fixtures.HoldGlobexLapsedKey}, lo.Map(globexInWindow.Holds, func(hold staffeeapi.StaffHold, _ int) string { return hold.Key }), "Globex lists its own hold, never Acme's")
	h.clock.Advance(2 * time.Hour)

	active := h.acmeHolds(t, c)
	globex, err := h.getWorkspace(t, c, fixtures.GlobexID)
	require.NoError(t, err)

	assert.Empty(t, active, "Acme's three holds have expired")
	assert.Empty(t, globex.Holds, "Globex's hold has expired too")
}

func TestTheWorkspaceListHidesADeletedWorkspaceUnlessFilteredToDeleted(t *testing.T) {
	h := newHarness(t)
	c, _ := h.staffSession(t)
	discardedAt := h.env.DB.Workspace.GetX(t.Context(), fixtures.BluthID).DiscardedAt
	require.NotNil(t, discardedAt)

	searched := h.listWorkspaces(t, c, staffeeapi.StaffWorkspacesListParams{Search: staffeeapi.NewOptString(testhelper.ID(fixtures.BluthID))})
	deleted := h.listWorkspaces(t, c, staffeeapi.StaffWorkspacesListParams{Review: []staffeeapi.StaffWorkspaceReview{staffeeapi.StaffWorkspaceReviewDeleted}})

	assert.NotContains(t, names(searched.Items), fixtures.BluthName, "the default list hides Bluth even when searched for")
	bluth, found := lo.Find(deleted.Items, func(w staffeeapi.StaffWorkspaceResource) bool { return w.Name == fixtures.BluthName })
	require.True(t, found, "the deleted filter lists Bluth")
	got, ok := bluth.DiscardedAt.Get()
	require.True(t, ok)
	assert.WithinDuration(t, *discardedAt, time.Time(got), time.Second)
}
