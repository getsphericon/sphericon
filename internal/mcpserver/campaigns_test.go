package mcpserver_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// figuresOf is a report as JSON, without what only the frontend's page says of itself, and without the mark a
// tool puts on text that strangers may have written.
func figuresOf(t *testing.T, report any) map[string]any {
	t.Helper()
	body, err := json.Marshal(report)
	require.NoError(t, err)
	var fields map[string]any
	require.NoError(t, json.Unmarshal(body, &fields))
	delete(fields, "page")
	delete(fields, "pageSize")
	items, ok := fields["items"].([]any)
	require.True(t, ok, "%T", fields["items"])
	for _, item := range items {
		row, ok := item.(map[string]any)
		require.True(t, ok, "%T", item)
		for name, value := range row {
			if marked, ok := value.(map[string]any); ok && marked["untrusted_data"] != nil {
				row[name] = marked["untrusted_data"]
			}
		}
	}
	return fields
}

// The frontend, /api and MCP read one report of campaigns (ADR 0427), here of Adstock over June 2026, whose figures
// internal/api/site/analytics_campaigns_test.go checks.
func TestTheReportOfCampaignsHasTheSameFiguresInTheFrontendTheAPIAndMCP(t *testing.T) {
	env := testhelper.Setup(t)
	token := env.ScopedBearerFor(t, fixtures.AdstockID, apitokens.ScopeAdSpendRead, apitokens.ScopeAnalyticsRead)
	first, last := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 6, 30, 0, 0, 0, 0, time.UTC)

	frontend, err := env.SiteActor(t, fixtures.AdstockOwnerEmail).SiteAnalyticsCampaigns(t.Context(), siteapi.SiteAnalyticsCampaignsParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AdstockID), From: siteapi.NewOptDate(first), To: siteapi.NewOptDate(last),
	})
	require.NoError(t, err)
	api, err := env.ExternalWithToken(t, token).AnalyticsCampaignsList(t.Context(), externalapi.AnalyticsCampaignsListParams{
		From: externalapi.NewOptDate(first), To: externalapi.NewOptDate(last),
	})
	require.NoError(t, err)
	tool := call(t, env.MCPClient(t, token), "analytics_campaigns_list", map[string]any{"from": "2026-06-01", "to": "2026-06-30"})
	require.False(t, tool.IsError, tool.Text)

	want, ofAPI, ofTool := figuresOf(t, frontend), figuresOf(t, api), figuresOf(t, json.RawMessage(tool.Text))
	assert.Equal(t, siteapi.MoneyAmount("317.00"), frontend.Total.Revenue, "the report has figures to compare")
	assert.Equal(t, want, ofAPI)
	assert.Equal(t, want, ofTool)
}
