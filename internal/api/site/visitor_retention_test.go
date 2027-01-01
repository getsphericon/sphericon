package site_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/visitorretention"
)

// Acme has set no period, and Drifter keeps a Visitor nobody identified a month (ADR 0215).
func TestAMemberReadsHowLongUnidentifiedVisitorsAreKept(t *testing.T) {
	for name, tc := range map[string]struct {
		member    string
		workspace int64
		want      siteapi.VisitorRetention
	}{
		"13 months until set": {fixtures.MemberMaryEmail, fixtures.AcmeID, siteapi.VisitorRetention13m},
		"as set":              {fixtures.DrifterOwnerEmail, fixtures.DrifterID, siteapi.VisitorRetention1m},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			member := env.SiteActor(t, tc.member)
			params := siteapi.SiteWorkspacesGetVisitorRetentionParams{WorkspaceID: eid(tc.workspace)}

			got, err := member.SiteWorkspacesGetVisitorRetention(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, tc.want, got.VisitorRetention)
		})
	}
}

func TestAnOwnerSetsHowLongUnidentifiedVisitorsAreKept(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteWorkspacesSetVisitorRetentionParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := &siteapi.SiteSetVisitorRetentionInput{VisitorRetention: siteapi.VisitorRetention6m}

	set, err := john.SiteWorkspacesSetVisitorRetention(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.VisitorRetention6m, set.VisitorRetention)
	stored := env.Unscoped.Workspace.GetX(t.Context(), fixtures.AcmeID)
	assert.Equal(t, new(visitorretention.SixMonths), stored.VisitorRetention)
	recorded := env.AuditEntries(t, fixtures.AcmeID, auditaction.WorkspaceUpdate)
	require.Equal(t, []string{fixtures.OwnerJohnName}, lo.Map(recorded, func(e *events.AuditEntry, _ int) string { return e.Actor.Name }))
	diff, err := json.Marshal(recorded[0].Diff)
	require.NoError(t, err)
	assert.JSONEq(t, `{"visitor_retention":{"from":null,"to":"6m"}}`, string(diff))
}

func TestAMemberCannotSetHowLongUnidentifiedVisitorsAreKept(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	params := siteapi.SiteWorkspacesSetVisitorRetentionParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := &siteapi.SiteSetVisitorRetentionInput{VisitorRetention: siteapi.VisitorRetention1m}

	_, err := mary.SiteWorkspacesSetVisitorRetention(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	stored := env.Unscoped.Workspace.GetX(t.Context(), fixtures.AcmeID)
	assert.Nil(t, stored.VisitorRetention)
}

// Passerby's Visitors with no Contact were last seen 500, 450 and 40 days ago; its Contact's, 500 days ago, counts in
// no period, and neither do those of another Workspace.
func TestThePreviewCountsTheVisitorsPastAPeriod(t *testing.T) {
	for period, want := range map[siteapi.VisitorRetention]int32{siteapi.VisitorRetention1m: 3, siteapi.VisitorRetention3m: 2, siteapi.VisitorRetention25m: 0} {
		t.Run(string(period), func(t *testing.T) {
			env := testhelper.Setup(t)
			owner := env.SiteActor(t, fixtures.PasserbyOwnerEmail)
			params := siteapi.SiteWorkspacesPreviewVisitorRetentionParams{WorkspaceID: eid(fixtures.PasserbyID), VisitorRetention: period}

			got, err := owner.SiteWorkspacesPreviewVisitorRetention(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, want, got.Visitors)
			left := scoped.New(env.DB, fixtures.PasserbyID).Visitor().Query().IDsX(t.Context())
			assert.ElementsMatch(t, []int64{
				fixtures.VisitorPasserbyLongAgoID, fixtures.VisitorPasserbyGuestID,
				fixtures.VisitorPasserbyRegularID, fixtures.VisitorPasserbyReaderID,
			}, left, "a preview deletes nothing")
		})
	}
}

func TestTheEventsReportSaysUpToWhenVisitorsWereDeleted(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.DrifterOwnerEmail)
	params := siteapi.SiteAnalyticsEventsParams{
		WorkspaceID: eid(fixtures.DrifterID), From: siteapi.NewOptDate(env.FixturesNow().AddDate(0, 0, -120)),
	}

	report, err := owner.SiteAnalyticsEvents(t.Context(), params)

	require.NoError(t, err)
	assert.False(t, report.VisitorsDeletedUpTo.Null)
	counts := lo.SliceToMap(report.Actions, func(a siteapi.SiteAnalyticsEventAction) (string, int32) { return a.Action, a.Count })
	assert.Equal(t, map[string]int32{"page_view": 3}, counts)
}
