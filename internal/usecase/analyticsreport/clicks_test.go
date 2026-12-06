package analyticsreport_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/channels"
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
	links, err := newReport(env, env.FixturesNow).ClicksByLink(t.Context(), env.DB.Scoped(fixtures.AcmeID), w)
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
		{Kind: analyticsreport.OwnerBroadcast, ID: fixtures.BroadcastSentID, Name: "Python crash course is here", Channel: channels.Email, Clicks: 2},
		{Kind: analyticsreport.OwnerAutomation, ID: fixtures.AutomationWinBackID, Name: "Win-back lapsed learners", Clicks: 1},
	}, links[0].Owners)
	assert.Equal(t, 1, links[1].Clicks)
}

// Clicks are history (ADR 0099): an archived Broadcast or Automation keeps its clicks and its name.
func TestClicksByLinkNameAnArchivedBroadcastAndAutomation(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	acme := env.DB.Scoped(fixtures.AcmeID)
	require.NoError(t, acme.Broadcast().Archive(ctx, fixtures.BroadcastSentID, env.FixturesNow()))
	require.NoError(t, acme.Automation().Archive(ctx, fixtures.AutomationWinBackID, env.FixturesNow()))

	links, err := newReport(env, env.FixturesNow).ClicksByLink(ctx, acme, analyticsreport.Window30Days)
	require.NoError(t, err)

	require.NotEmpty(t, links)
	assert.Equal(t, pricing, links[0].URL)
	assert.Equal(t, []analyticsreport.OwnerClicks{
		{Kind: analyticsreport.OwnerBroadcast, ID: fixtures.BroadcastSentID, Name: "Python crash course is here", Channel: channels.Email, Clicks: 2},
		{Kind: analyticsreport.OwnerAutomation, ID: fixtures.AutomationWinBackID, Name: "Win-back lapsed learners", Clicks: 1},
	}, links[0].Owners)
}

func TestClicksByLinkCountsOnlyTheWindow(t *testing.T) {
	links := clicksByLink(t, analyticsreport.Window7Days)

	urls := linkURLs(links)
	require.Equal(t, []string{pricing}, urls)
}

func TestClicksByLinkIsEmptyForAWorkspaceWithoutClicks(t *testing.T) {
	env := testhelper.Setup(t)
	links, err := newReport(env, env.FixturesNow).ClicksByLink(t.Context(), env.DB.Scoped(fixtures.GlobexID), analyticsreport.Window90Days)
	require.NoError(t, err)
	assert.Empty(t, links)
}
