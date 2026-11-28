package site_test

import (
	"encoding/csv"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func auditExport(t *testing.T, c *siteapi.Client, workspaceID siteapi.WorkspaceId) *siteapi.SiteAuditExportOKHeaders {
	t.Helper()
	res, err := c.SiteAuditExport(t.Context(), siteapi.SiteAuditExportParams{WorkspaceId: workspaceID})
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

func TestAuditExportIsTheWholeLogAsCSV(t *testing.T) {
	env := testhelper.Setup(t)
	promoteMary(t, env)

	rows := auditCSV(t, auditExport(t, env.SiteActor(t, fixtures.OwnerJohnEmail), fixtures.AcmePublicID))
	require.Len(t, rows, 3, "header, the new entry, the fixture entry")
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
	env := testhelper.Setup(t)
	logged, err := env.DB.Scoped(fixtures.HooliID).AuditEntry().Query().Count(t.Context())
	require.NoError(t, err)
	require.Greater(t, logged, 500, "the fixture log is longer than one export page")

	rows := auditCSV(t, auditExport(t, env.SiteActor(t, fixtures.OwnerSallyEmail), fixtures.HooliPublicID))
	assert.Len(t, rows, 1+logged, "the header and every entry of the Workspace, none of another tenant's")
}

func TestAuditExportNeutralisesSpreadsheetFormulas(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	rows := auditCSV(t, mustExport(ctx, t, env.SiteActor(t, fixtures.OwnerJaneEmail), siteapi.SiteAuditExportParams{
		WorkspaceId: fixtures.GlobexPublicID, Action: siteapi.NewOptAuditAction(siteapi.AuditActionTagCreate)}))
	require.Len(t, rows, 2)
	for _, cell := range rows[1] {
		assert.False(t, strings.ContainsAny(cell[:min(1, len(cell))], "=+-@\t\r"), "cell %q starts a formula", cell)
	}
	assert.Contains(t, rows[1], "'=HYPERLINK(\"http://evil\")")
	assert.Contains(t, rows[1], "'+cmd")
}

func TestAuditExportIsOwnerAndAdminOnlyAndLicensed(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	_, err := mary.SiteAuditExport(t.Context(), siteapi.SiteAuditExportParams{WorkspaceId: fixtures.AcmePublicID})
	testhelper.SiteRefusal(t, err, http.StatusForbidden, "a member is refused")

	oscar := env.SiteActor(t, fixtures.OutsiderOscarEmail)
	_, err = oscar.SiteAuditExport(t.Context(), siteapi.SiteAuditExportParams{WorkspaceId: fixtures.AcmePublicID})
	testhelper.SiteRefusal(t, err, http.StatusNotFound, "a stranger finds no workspace")

	promoteMary(t, env)
	_, err = mary.SiteAuditExport(t.Context(), siteapi.SiteAuditExportParams{WorkspaceId: fixtures.AcmePublicID})
	assert.NoError(t, err, "an admin exports")
}

func TestAuditExportWithoutLicenseIsPaymentRequired(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithoutLicense())
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	_, err := owner.SiteAuditExport(t.Context(), siteapi.SiteAuditExportParams{WorkspaceId: fixtures.AcmePublicID})
	testhelper.SiteRefusal(t, err, http.StatusPaymentRequired)
}

// The export is itself an audit_log.export entry that names the filter it ran with
// (story 19); the entry is recorded for the caller, in the Workspace's own log.
func TestAuditExportIsItselfAudited(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()

	auditCSV(t, mustExport(ctx, t, owner, siteapi.SiteAuditExportParams{WorkspaceId: fixtures.AcmePublicID, Action: siteapi.NewOptAuditAction(siteapi.AuditActionMembershipUpdate)}))

	got := entriesNamed(t, env, fixtures.OwnerJohnEmail, fixtures.AcmePublicID, events.ActionAuditLogExport)
	require.Len(t, got, 1)
	assert.Equal(t, siteapi.AuditActorKindUser, got[0].Actor.Kind)
	assert.Equal(t, "John", got[0].Actor.Name.Value)
	assert.Equal(t, "audit_log", got[0].Target.Type)
	diff, err := json.Marshal(got[0].Diff.Value)
	require.NoError(t, err)
	assert.JSONEq(t, `{"filter":{"action":"membership.update"}}`, string(diff))
}
