package ee_test

import (
	"encoding/json"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ee/eetest"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestExternalAuditListNeedsTheAuditReadScope(t *testing.T) {
	env := eetest.Setup(t)
	ctx := t.Context()

	for _, scopes := range [][]apitokens.Scope{{}, {apitokens.ScopeContactsRead, apitokens.ScopeEventsRead, apitokens.ScopeTokensRead}} {
		c := env.ExternalScoped(t, scopes...)
		_, err := c.AuditEntriesList(ctx, externalapi.AuditEntriesListParams{})
		testhelper.ExternalRefusal(t, err, http.StatusForbidden, "scopes %v are refused", scopes)
	}

	page, err := env.ExternalScoped(t, apitokens.ScopeAuditRead).AuditEntriesList(ctx, externalapi.AuditEntriesListParams{})
	require.NoError(t, err)
	ids := lo.Map(page.Items, func(e externalapi.AuditEntryResource, _ int) int64 { return testhelper.Key(e.ID) })
	require.Contains(t, ids, int64(fixtures.AcmeAuditEntryID), "the Workspace's own fixture entry")
	assert.NotContains(t, ids, int64(fixtures.GlobexAuditEntryID), "none of Globex's")
	e := page.Items[slices.Index(ids, int64(fixtures.AcmeAuditEntryID))]
	assert.Equal(t, fixtures.AcmeAuditEntryAction, string(e.Action))
	assert.Equal(t, externalapi.AuditActorKindUser, e.Actor.Kind)
	diff, err := json.Marshal(e.Diff.Value)
	require.NoError(t, err)
	assert.JSONEq(t, `{"role":{"from":"admin","to":"member"}}`, string(diff))
}

func TestExternalAuditListIsTenantIsolated(t *testing.T) {
	env := eetest.Setup(t)
	globex := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.GlobexID, apitokens.ScopeAuditRead))
	page, err := globex.AuditEntriesList(t.Context(), externalapi.AuditEntriesListParams{})
	require.NoError(t, err)
	ids := lo.Map(page.Items, func(e externalapi.AuditEntryResource, _ int) int64 { return testhelper.Key(e.ID) })
	named := []int64{
		fixtures.GlobexAuditFormulaEntryID, fixtures.GlobexAuditIntegrationDeleteID, fixtures.GlobexAuditWebhookCreateID,
		fixtures.GlobexAuditIntegrationUpdateID, fixtures.GlobexAuditEntryID,
	}
	assert.Equal(t, named, ids, "Globex's own fixture entries, none of Acme's, oldest last")
	assert.NotContains(t, ids, int64(fixtures.AcmeAuditEntryID), "none of Acme's")
}

func TestExternalAuditListPaginatesByNumber(t *testing.T) {
	env := eetest.Setup(t)
	ctx := t.Context()
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.GlobexID, apitokens.ScopeAuditRead))

	// Globex's own fixture entries, newest first.
	want := []int64{
		fixtures.GlobexAuditFormulaEntryID, fixtures.GlobexAuditIntegrationDeleteID, fixtures.GlobexAuditWebhookCreateID,
		fixtures.GlobexAuditIntegrationUpdateID, fixtures.GlobexAuditEntryID,
	}

	// Pages of two, newest first; they are the whole list, and each carries the total.
	var seen []int64
	var sizes []int
	for page := int32(1); page <= 3; page++ {
		res, err := c.AuditEntriesList(ctx, externalapi.AuditEntriesListParams{Page: externalapi.NewOptInt32(page), PageSize: externalapi.NewOptInt32(2)})
		require.NoError(t, err)
		assert.EqualValues(t, 5, res.TotalItems)
		assert.EqualValues(t, 3, res.TotalPages)
		sizes = append(sizes, len(res.Items))
		seen = append(seen, lo.Map(res.Items, func(e externalapi.AuditEntryResource, _ int) int64 { return testhelper.Key(e.ID) })...)
	}
	assert.Equal(t, want, seen, "newest first across the pages, none twice")
	assert.Equal(t, []int{2, 2, 1}, sizes, "the last page is the short one")
}

// The total counts the entries that match the filters, not the whole log.
func TestExternalAuditTotalFollowsTheFilters(t *testing.T) {
	env := eetest.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.GlobexID, apitokens.ScopeAuditRead))
	total := func(p externalapi.AuditEntriesListParams) int32 {
		p.PageSize = externalapi.NewOptInt32(1)
		res, err := c.AuditEntriesList(t.Context(), p)
		require.NoError(t, err)
		return res.TotalItems
	}

	assert.EqualValues(t, 5, total(externalapi.AuditEntriesListParams{}))
	assert.EqualValues(t, 2, total(externalapi.AuditEntriesListParams{IP: externalapi.NewOptString("10.0.0.1")}))
	assert.EqualValues(t, 1, total(externalapi.AuditEntriesListParams{RequestID: externalapi.NewOptString("req-b")}))
	assert.EqualValues(t, 1, total(externalapi.AuditEntriesListParams{Action: externalapi.NewOptAuditAction(externalapi.AuditActionIntegrationDelete)}))
	assert.EqualValues(t, 0, total(externalapi.AuditEntriesListParams{Action: externalapi.NewOptAuditAction(externalapi.AuditActionRuleDelete)}))
}

func TestExternalAuditFiltersNarrowTheRead(t *testing.T) {
	env := eetest.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.GlobexID, apitokens.ScopeAuditRead))
	str := externalapi.NewOptString
	day := func(m time.Month) externalapi.OptTimestamp {
		return externalapi.NewOptTimestamp(externalapi.Timestamp(time.Date(2026, m, 1, 0, 0, 0, 0, time.UTC)))
	}

	cases := []struct {
		name   string
		params externalapi.AuditEntriesListParams
		want   []string
	}{
		{"actor kind", externalapi.AuditEntriesListParams{ActorKind: externalapi.NewOptAuditActorKind(externalapi.AuditActorKindSystem)}, []string{fixtures.GlobexAuditWebhookCreateAction}},
		{"actor id", externalapi.AuditEntriesListParams{ActorID: str("77")}, []string{fixtures.GlobexAuditIntegrationUpdateAction}},
		{"action", externalapi.AuditEntriesListParams{Action: externalapi.NewOptAuditAction(externalapi.AuditActionIntegrationDelete)}, []string{fixtures.GlobexAuditIntegrationDeleteAction}},
		{"target type and id", externalapi.AuditEntriesListParams{TargetType: str("integration"), TargetID: str("5")}, []string{fixtures.GlobexAuditIntegrationUpdateAction}},
		{"ip", externalapi.AuditEntriesListParams{IP: str("10.0.0.1")}, []string{fixtures.GlobexAuditIntegrationDeleteAction, fixtures.GlobexAuditIntegrationUpdateAction}},
		{"request id", externalapi.AuditEntriesListParams{RequestID: str("req-b")}, []string{fixtures.GlobexAuditWebhookCreateAction}},
		{"period", externalapi.AuditEntriesListParams{From: day(time.February), To: day(time.April)}, []string{fixtures.GlobexAuditWebhookCreateAction, fixtures.GlobexAuditIntegrationUpdateAction}},
		{"no match", externalapi.AuditEntriesListParams{Action: externalapi.NewOptAuditAction(externalapi.AuditActionRuleDelete)}, []string{}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			page, err := c.AuditEntriesList(t.Context(), tc.params)
			require.NoError(t, err)
			got := make([]string, len(page.Items))
			for i, e := range page.Items {
				got[i] = string(e.Action)
			}
			assert.Equal(t, tc.want, got)
		})
	}
}

// A Staff member's id cannot be probed through /api either: Initech's log holds an entry by a
// Staff member (InitechAuditStaffSuspend).
func TestExternalAuditStaffIdCannotBeProbed(t *testing.T) {
	env := eetest.Setup(t)
	ctx := t.Context()
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.InitechID, apitokens.ScopeAuditRead))

	count := func(p externalapi.AuditEntriesListParams) int {
		res, err := c.AuditEntriesList(ctx, p)
		require.NoError(t, err)
		return len(res.Items)
	}
	assert.Zero(t, count(externalapi.AuditEntriesListParams{ActorID: externalapi.NewOptString("op-fixture")}))
	assert.Equal(t, 1, count(externalapi.AuditEntriesListParams{
		ActorKind: externalapi.NewOptAuditActorKind(externalapi.AuditActorKindStaff), ActorID: externalapi.NewOptString("anything")}))
}

// Nor can the address and the browser a Staff member worked from: they are not shown, and the address
// matches no entry.
func TestExternalAuditStaffAddressIsNeitherShownNorMatched(t *testing.T) {
	env := eetest.Setup(t)
	ctx := t.Context()
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.InitechID, apitokens.ScopeAuditRead))

	staff, err := c.AuditEntriesList(ctx, externalapi.AuditEntriesListParams{ActorKind: externalapi.NewOptAuditActorKind(externalapi.AuditActorKindStaff)})
	require.NoError(t, err)
	matched, err := c.AuditEntriesList(ctx, externalapi.AuditEntriesListParams{IP: externalapi.NewOptString("10.9.9.9")})
	require.NoError(t, err)

	actions := lo.Map(staff.Items, func(e externalapi.AuditEntryResource, _ int) string { return string(e.Action) })
	require.Equal(t, []string{"workspace.suspend"}, actions)
	assert.True(t, staff.Items[0].IP.IsNull())
	assert.True(t, staff.Items[0].UserAgent.IsNull())
	assert.Empty(t, matched.Items)
}

func TestExternalAuditListWithoutLicenseIsPaymentRequired(t *testing.T) {
	env := eetest.Setup(t, eetest.WithoutLicense())
	_, err := env.ExternalScoped(t, apitokens.ScopeAuditRead).AuditEntriesList(t.Context(), externalapi.AuditEntriesListParams{})
	testhelper.ExternalRefusal(t, err, http.StatusPaymentRequired)
}
