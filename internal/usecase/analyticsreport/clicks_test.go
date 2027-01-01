package analyticsreport_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/reportday"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/analyticsreport"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

const (
	pricing = fixtures.EventEventideClickPricingURL
	docs    = "https://eventide.test/docs"
)

func clicksByLink(t *testing.T, p reportday.Period) []analyticsreport.LinkClicks {
	t.Helper()
	env := testhelper.Setup(t)
	links, err := newReport(env, env.FixturesNow).ClicksByLink(t.Context(), scoped.New(env.DB, fixtures.EventideID), p)
	require.NoError(t, err)
	return links
}

// linkURLs is the URL of each link of the report, in its order.
func linkURLs(links []analyticsreport.LinkClicks) []string {
	return lo.Map(links, func(link analyticsreport.LinkClicks, _ int) string { return link.URL })
}

// eventideOwners are the Broadcast and the Automation that carried pricing in Eventide's fixtures.
var eventideOwners = []analyticsreport.OwnerClicks{
	{Kind: analyticsreport.OwnerBroadcast, ID: fixtures.BroadcastEventideID, Name: fixtures.BroadcastEventideName, Channel: channels.Email, Clicks: 2},
	{Kind: analyticsreport.OwnerAutomation, ID: fixtures.AutomationEventideWinBackID, Name: fixtures.AutomationEventideWinBackName, Clicks: 1},
}

// Fixtures (events.yml, Eventide): the Broadcast carries pricing twice (two days ago) and docs once
// (twenty days ago), the Automation carries pricing once, and one machine click on pricing.
func TestClicksByLinkSplitsEachLinkByTheBroadcastOrAutomationThatCarriedIt(t *testing.T) {
	links := clicksByLink(t, reportday.Last(30))

	urls := linkURLs(links)
	require.Equal(t, []string{pricing, docs}, urls)
	assert.Equal(t, 3, links[0].Clicks, "the machine click is left out")
	assert.Equal(t, eventideOwners, links[0].Owners)
	assert.Equal(t, 1, links[1].Clicks)
}

// Clicks are history (ADR 0099): an archived Broadcast or Automation keeps its clicks and its name.
// InEventideArchived is Eventide with its Broadcast and its Automation archived.
func TestClicksByLinkNameAnArchivedBroadcastAndAutomation(t *testing.T) {
	env := testhelper.Setup(t)

	links, err := newReport(env, env.FixturesNow).ClicksByLink(t.Context(), scoped.New(env.DB, fixtures.InEventideArchivedID), reportday.Last(30))
	require.NoError(t, err)

	require.Equal(t, []string{pricing, docs}, linkURLs(links))
	assert.Equal(t, []analyticsreport.OwnerClicks{
		{Kind: analyticsreport.OwnerBroadcast, ID: fixtures.BroadcastInEventideArchivedID, Name: fixtures.BroadcastEventideName, Channel: channels.Email, Clicks: 2},
		{Kind: analyticsreport.OwnerAutomation, ID: fixtures.AutomationInEventideArchivedWinBackID, Name: fixtures.AutomationEventideWinBackName, Clicks: 1},
	}, links[0].Owners)
}

func TestClicksByLinkCountsOnlyTheWindow(t *testing.T) {
	links := clicksByLink(t, reportday.Last(7))

	urls := linkURLs(links)
	require.Equal(t, []string{pricing}, urls)
}

func TestClicksByLinkIsEmptyForAWorkspaceWithoutClicks(t *testing.T) {
	env := testhelper.Setup(t)
	links, err := newReport(env, env.FixturesNow).ClicksByLink(t.Context(), scoped.New(env.DB, fixtures.MailroomID), reportday.Last(90))
	require.NoError(t, err)
	assert.Empty(t, links)
}
