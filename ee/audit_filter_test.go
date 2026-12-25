package ee_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ee/eetest"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func actions(items []siteapi.AuditEntryResource) []string {
	out := make([]string, len(items))
	for i := range items {
		out[i] = string(items[i].Action)
	}
	return out
}

func mustExport(ctx context.Context, t *testing.T, c *siteapi.Client, p siteapi.SiteAuditExportParams) *siteapi.SiteAuditExportOKHeaders {
	t.Helper()
	res, err := c.SiteAuditExport(ctx, p)
	require.NoError(t, err)
	return res
}

// The filter tests run on Filing's fixture log: its base entry (user 2, membership.update,
// January) plus the four fixture entries that differ in every filterable column.
func TestAuditFiltersNarrowListAndExportAlike(t *testing.T) {
	env := eetest.Setup(t)
	owner := env.SiteActor(t, fixtures.FilingOwnerFranEmail)
	ctx := t.Context()
	day := func(m time.Month) siteapi.OptTimestamp {
		return siteapi.NewOptTimestamp(siteapi.Timestamp(time.Date(2026, m, 1, 0, 0, 0, 0, time.UTC)))
	}
	str := siteapi.NewOptString
	system := siteapi.NewOptAuditActorKind(siteapi.AuditActorKindSystem)

	cases := []struct {
		name   string
		list   siteapi.SiteAuditListParams
		export siteapi.SiteAuditExportParams
		want   []string
	}{
		{"actor kind",
			siteapi.SiteAuditListParams{ActorKind: system},
			siteapi.SiteAuditExportParams{ActorKind: system},
			[]string{"webhook_endpoint.create"}},
		{"actor id",
			siteapi.SiteAuditListParams{ActorID: str("77")},
			siteapi.SiteAuditExportParams{ActorID: str("77")},
			[]string{"integration.update"}},
		{"action",
			siteapi.SiteAuditListParams{Action: siteapi.NewOptAuditAction(siteapi.AuditActionIntegrationDelete)},
			siteapi.SiteAuditExportParams{Action: siteapi.NewOptAuditAction(siteapi.AuditActionIntegrationDelete)},
			[]string{"integration.delete"}},
		{"target type",
			siteapi.SiteAuditListParams{TargetType: str("integration")},
			siteapi.SiteAuditExportParams{TargetType: str("integration")},
			[]string{"integration.delete", "integration.update"}},
		{"target type and id",
			siteapi.SiteAuditListParams{TargetType: str("integration"), TargetID: str("5")},
			siteapi.SiteAuditExportParams{TargetType: str("integration"), TargetID: str("5")},
			[]string{"integration.update"}},
		{"ip",
			siteapi.SiteAuditListParams{IP: str("10.0.0.1")},
			siteapi.SiteAuditExportParams{IP: str("10.0.0.1")},
			[]string{"integration.delete", "integration.update"}},
		{"request id",
			siteapi.SiteAuditListParams{RequestID: str("req-b")},
			siteapi.SiteAuditExportParams{RequestID: str("req-b")},
			[]string{"webhook_endpoint.create"}},
		{"period",
			siteapi.SiteAuditListParams{From: day(time.February), To: day(time.April)},
			siteapi.SiteAuditExportParams{From: day(time.February), To: day(time.April)},
			[]string{"webhook_endpoint.create", "integration.update"}},
		{"filters combine",
			siteapi.SiteAuditListParams{TargetType: str("integration"), From: day(time.March)},
			siteapi.SiteAuditExportParams{TargetType: str("integration"), From: day(time.March)},
			[]string{"integration.delete"}},
		{"no match",
			siteapi.SiteAuditListParams{Action: siteapi.NewOptAuditAction(siteapi.AuditActionRuleDelete)},
			siteapi.SiteAuditExportParams{Action: siteapi.NewOptAuditAction(siteapi.AuditActionRuleDelete)},
			[]string{}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tc.list.WorkspaceID, tc.export.WorkspaceID = testhelper.EID[siteapi.EntityID](fixtures.FilingID), testhelper.EID[siteapi.EntityID](fixtures.FilingID)
			res, err := owner.SiteAuditList(ctx, tc.list)
			require.NoError(t, err)
			page := res
			assert.Equal(t, tc.want, actions(page.Items))

			rows := auditCSV(t, mustExport(ctx, t, owner, tc.export))
			ids := exportedIDs(t, rows)
			assert.Equal(t, auditEntryIDs(page.Items), ids, "the export matches the filter")
		})
	}
}

// The total counts the entries that match the filter, and a page is cut after it.
func TestAuditFilteredPaginatesByNumber(t *testing.T) {
	env := eetest.Setup(t)
	owner := env.SiteActor(t, fixtures.FilingOwnerFranEmail)
	ctx := t.Context()
	params := siteapi.SiteAuditListParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.FilingID), TargetType: siteapi.NewOptString("integration"), PageSize: siteapi.NewOptInt32(1),
	}
	p1, err := owner.SiteAuditList(ctx, params)
	require.NoError(t, err)
	require.Equal(t, []int64{fixtures.FilingAuditIntegrationDeleteID}, auditEntryIDs(p1.Items))
	assert.EqualValues(t, 2, p1.TotalItems, "the total counts the entries of the filter")
	assert.EqualValues(t, 2, p1.TotalPages)

	params.Page = siteapi.NewOptInt32(2)
	p2, err := owner.SiteAuditList(ctx, params)
	require.NoError(t, err)
	assert.Equal(t, []int64{fixtures.FilingAuditIntegrationUpdateID}, auditEntryIDs(p2.Items))
	assert.EqualValues(t, 2, p2.TotalItems)
}
