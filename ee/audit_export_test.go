package ee_test

import (
	"encoding/csv"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ee/eetest"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/auditentry"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func auditExport(t *testing.T, c *siteapi.Client, workspaceID siteapi.EntityID) *siteapi.SiteAuditExportOKHeaders {
	t.Helper()
	res, err := c.SiteAuditExport(t.Context(), siteapi.SiteAuditExportParams{WorkspaceID: workspaceID})
	require.NoError(t, err)
	return res
}

func auditCSV(t *testing.T, res *siteapi.SiteAuditExportOKHeaders) [][]string {
	t.Helper()
	ok := res
	assert.Contains(t, ok.ContentDisposition, "attachment")
	assert.Contains(t, ok.ContentDisposition, ".csv")
	body, err := io.ReadAll(ok.Response.Data)
	require.NoError(t, err)
	file, found := strings.CutPrefix(string(body), "\xEF\xBB\xBF")
	require.True(t, found, "the file begins with a UTF-8 BOM")
	require.NotContains(t, file, "\xEF\xBB\xBF", "one BOM, however many pages")
	rows, err := csv.NewReader(strings.NewReader(file)).ReadAll()
	require.NoError(t, err)
	return rows
}

// exportedIDs are the ids of an export's entries, the rows below its header, in their order.
func exportedIDs(t *testing.T, rows [][]string) []int64 {
	t.Helper()
	return lo.Map(lo.Drop(rows, 1), func(row []string, _ int) int64 {
		id, err := strconv.ParseInt(row[0], 10, 64)
		require.NoError(t, err)
		return id
	})
}

func TestAuditExportIsTheWholeLogAsCSV(t *testing.T) {
	env := eetest.Setup(t)
	promoteMary(t, env)

	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	listed := auditPage(t, owner, testhelper.EID[siteapi.EntityID](fixtures.AcmeID))
	listedIDs := auditEntryIDs(listed.Items)
	require.Equal(t, []string{string(siteapi.AuditActionMembershipUpdate), fixtures.AcmeAuditEntryAction}, actions(listed.Items),
		"the new entry and the fixture entry")
	rows := auditCSV(t, auditExport(t, owner, testhelper.EID[siteapi.EntityID](fixtures.AcmeID)))
	ids := exportedIDs(t, rows)
	require.Equal(t, listedIDs, ids, "header, the new entry, the fixture entry")
	header := rows[0]
	assert.Equal(t, []string{
		"id", "occurred_at", "actor_kind", "actor_id", "actor_name",
		"credential_kind", "credential_token_id", "credential_token_name", "credential_client_name", "credential_client_host",
		"action", "target_type", "target_id", "target_name", "diff", "request_id", "ip", "user_agent",
	}, header)

	col := func(row []string, name string) string {
		for i, h := range header {
			if h == name {
				return row[i]
			}
		}
		t.Fatalf("no column %q", name)
		return ""
	}
	assert.Equal(t, "membership.update", col(rows[1], "action"), "newest first")
	assert.Equal(t, "John", col(rows[1], "actor_name"))
	assert.Equal(t, "session", col(rows[1], "credential_kind"), "John acted in his session")
	assert.Empty(t, col(rows[2], "credential_kind"), "the fixture entry stores no credential")
	assert.JSONEq(t, `{"role":{"from":"member","to":"admin"}}`, col(rows[1], "diff"))
	assert.JSONEq(t, `{"role":{"from":"admin","to":"member"}}`, col(rows[2], "diff"))
}

func TestAuditExportSpansPagesAndNeverLeaksAnotherTenant(t *testing.T) {
	env := eetest.Setup(t)
	// The export lists the newest entry first, as the log does.
	logged, err := env.DB.Scoped(fixtures.HooliID).AuditEntry().Query().Order(ent.Desc(auditentry.FieldID)).IDs(t.Context())
	require.NoError(t, err)
	secondPage, err := lo.Nth(logged, 500)
	require.NoError(t, err, "the fixture log is longer than one export page")

	rows := auditCSV(t, auditExport(t, env.SiteActor(t, fixtures.OwnerSallyEmail), testhelper.EID[siteapi.EntityID](fixtures.HooliID)))
	ids := exportedIDs(t, rows)
	assert.Contains(t, ids, secondPage, "the first entry of the second page is exported")
	assert.Equal(t, logged, ids, "the header and every entry of the Workspace, none of another tenant's")
}

func TestAuditExportNeutralisesSpreadsheetFormulas(t *testing.T) {
	env := eetest.Setup(t)
	ctx := t.Context()

	rows := auditCSV(t, mustExport(ctx, t, env.SiteActor(t, fixtures.OwnerJaneEmail), siteapi.SiteAuditExportParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.GlobexID), Action: siteapi.NewOptAuditAction(siteapi.AuditActionTagCreate)}))
	ids := exportedIDs(t, rows)
	require.Equal(t, []int64{fixtures.GlobexAuditFormulaEntryID}, ids)
	for _, cell := range rows[1] {
		assert.False(t, strings.ContainsAny(cell[:min(1, len(cell))], "=+-@\t\r"), "cell %q starts a formula", cell)
	}
	assert.Contains(t, rows[1], "'=HYPERLINK(\"http://evil\")")
	assert.Contains(t, rows[1], "'+cmd")
}

func TestAuditExportIsOwnerAndAdminOnlyAndLicensed(t *testing.T) {
	env := eetest.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	_, err := mary.SiteAuditExport(t.Context(), siteapi.SiteAuditExportParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	testhelper.SiteRefusal(t, err, http.StatusForbidden, "a member is refused")

	oscar := env.SiteActor(t, fixtures.OutsiderOscarEmail)
	_, err = oscar.SiteAuditExport(t.Context(), siteapi.SiteAuditExportParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	testhelper.SiteRefusal(t, err, http.StatusNotFound, "a stranger finds no workspace")

	promoteMary(t, env)
	_, err = mary.SiteAuditExport(t.Context(), siteapi.SiteAuditExportParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	assert.NoError(t, err, "an admin exports")
}

func TestAuditExportWithoutLicenseIsPaymentRequired(t *testing.T) {
	env := eetest.Setup(t, eetest.WithoutLicense())
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	_, err := owner.SiteAuditExport(t.Context(), siteapi.SiteAuditExportParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	testhelper.SiteRefusal(t, err, http.StatusPaymentRequired)
}

// The export is itself an audit_log.export entry that names the filter it ran with
// (story 19); the entry is recorded for the caller, in the Workspace's own log.
func TestAuditExportIsItselfAudited(t *testing.T) {
	env := eetest.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()

	auditCSV(t, mustExport(ctx, t, owner, siteapi.SiteAuditExportParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), Action: siteapi.NewOptAuditAction(siteapi.AuditActionMembershipUpdate)}))

	got := entriesNamed(t, env, fixtures.OwnerJohnEmail, testhelper.EID[siteapi.EntityID](fixtures.AcmeID), events.ActionAuditLogExport)
	actors := lo.Map(got, func(e siteapi.AuditEntryResource, _ int) string { return e.Actor.ID.Value })
	require.Equal(t, []string{testhelper.ID(fixtures.OwnerJohnID)}, actors, "one entry, recorded for the caller")
	assert.Equal(t, siteapi.AuditActorKindUser, got[0].Actor.Kind)
	assert.Equal(t, "John", got[0].Actor.Name.Value)
	assert.Equal(t, "audit_log", got[0].Target.Type)
	diff, err := json.Marshal(got[0].Diff.Value)
	require.NoError(t, err)
	assert.JSONEq(t, `{"filter":{"action":"membership.update"}}`, string(diff))
}
