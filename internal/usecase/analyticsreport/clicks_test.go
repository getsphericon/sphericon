package analyticsreport_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/sending/linkclick"
	"github.com/getsphericon/sphericon/internal/domain/sending/mailboxproviders"
	"github.com/getsphericon/sphericon/internal/domain/sending/reputation"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/analyticsreport"
)

const (
	pricing = "https://codebasics.dev/pricing"
	docs    = "https://codebasics.dev/docs"
)

func clicksByLink(t *testing.T, w analyticsreport.Window) []analyticsreport.LinkClicks {
	t.Helper()
	env := testhelper.Setup(t)
	links, err := analyticsreport.New(linkclick.New(), testhelper.Module[*reputation.Module](env), testhelper.Module[*mailboxproviders.Split](env), time.Now, 0).ClicksByLink(t.Context(), env.DB.Scoped(fixtures.AcmeID), w)
	require.NoError(t, err)
	return links
}

// linkURLs is the URL of each link of the report, in its order.
func linkURLs(links []analyticsreport.LinkClicks) []string {
	return lo.Map(links, func(link analyticsreport.LinkClicks, _ int) string { return link.URL })
}

// Fixtures (events.yml): Broadcast 200 carries pricing twice (two days ago) and docs once
// (twenty days ago), Automation 102 carries pricing once, and one machine click on pricing.
func TestClicksByLinkSplitsEachLinkByTheBroadcastOrAutomationThatCarriedIt(t *testing.T) {
	links := clicksByLink(t, analyticsreport.Window30Days)

	urls := linkURLs(links)
	require.Equal(t, []string{pricing, docs}, urls)
	assert.Equal(t, 3, links[0].Clicks, "the machine click is left out")
	assert.Equal(t, []analyticsreport.OwnerClicks{
		{Kind: analyticsreport.OwnerBroadcast, ID: fixtures.BroadcastSentID, Name: "Python crash course is here", Clicks: 2},
		{Kind: analyticsreport.OwnerAutomation, ID: fixtures.AutomationWinBackID, Name: "Win-back lapsed learners", Clicks: 1},
	}, links[0].Owners)
	assert.Equal(t, 1, links[1].Clicks)
}

// Clicks are history (ADR 0099): an archived Broadcast or Automation keeps its clicks and its name.
func TestClicksByLinkNameAnArchivedBroadcastAndAutomation(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	acme := env.DB.Scoped(fixtures.AcmeID)
	require.NoError(t, acme.Broadcast().Archive(ctx, fixtures.BroadcastSentID, time.Now()))
	require.NoError(t, acme.Automation().Archive(ctx, fixtures.AutomationWinBackID, time.Now()))

	links, err := analyticsreport.New(linkclick.New(), testhelper.Module[*reputation.Module](env), testhelper.Module[*mailboxproviders.Split](env), time.Now, 0).ClicksByLink(ctx, acme, analyticsreport.Window30Days)
	require.NoError(t, err)

	require.NotEmpty(t, links)
	assert.Equal(t, pricing, links[0].URL)
	assert.Equal(t, []analyticsreport.OwnerClicks{
		{Kind: analyticsreport.OwnerBroadcast, ID: fixtures.BroadcastSentID, Name: "Python crash course is here", Clicks: 2},
		{Kind: analyticsreport.OwnerAutomation, ID: fixtures.AutomationWinBackID, Name: "Win-back lapsed learners", Clicks: 1},
	}, links[0].Owners)
}

func TestClicksByLinkCountsOnlyTheWindow(t *testing.T) {
	links := clicksByLink(t, analyticsreport.Window7Days)

	urls := linkURLs(links)
	require.Equal(t, []string{pricing}, urls)
}

func TestClicksByLinkEqualTheBroadcastAndAutomationReportsSummed(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.AcmeID)

	links, err := analyticsreport.New(linkclick.New(), testhelper.Module[*reputation.Module](env), testhelper.Module[*mailboxproviders.Split](env), time.Now, 0).ClicksByLink(ctx, s, analyticsreport.Window90Days)
	require.NoError(t, err)
	got := map[string]int{}
	for _, l := range links {
		got[l.URL] = l.Clicks
	}

	want := map[string]int{}
	perBroadcast, err := testhelper.Module[*broadcasts.Module](env).LinkClicksOf(ctx, s, fixtures.BroadcastSentID)
	require.NoError(t, err)
	for _, l := range perBroadcast {
		want[l.URL] += l.Clicks
	}
	perAutomation, err := testhelper.Module[*automations.Module](env).ReportOf(ctx, s, fixtures.AutomationWinBackID, automations.ReportPeriod30Days)
	require.NoError(t, err)
	for _, l := range perAutomation.Links {
		want[l.URL] += l.Clicks
	}
	assert.Equal(t, want, got)
}

func TestClicksByLinkIsEmptyForAWorkspaceWithoutClicks(t *testing.T) {
	env := testhelper.Setup(t)
	links, err := analyticsreport.New(linkclick.New(), testhelper.Module[*reputation.Module](env), testhelper.Module[*mailboxproviders.Split](env), time.Now, 0).ClicksByLink(t.Context(), env.DB.Scoped(fixtures.GlobexID), analyticsreport.Window90Days)
	require.NoError(t, err)
	assert.Empty(t, links)
}
