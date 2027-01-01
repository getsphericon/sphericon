package site_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/applink"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

const (
	refused  = http.StatusForbidden
	ok       = http.StatusOK
	created  = http.StatusCreated
	noRecord = http.StatusNotFound
	rejected = http.StatusBadRequest
	// unlicensed is the answer of the Audit log, which the core alone does not keep.
	unlicensed = http.StatusPaymentRequired
)

// guarded is one operation of /ui that declares a Permission, sent as each Role of Acme.
// Each request is one that passes the gate without changing anything worth keeping (a missing
// row, a mismatched name), so the answer of a Role that holds the Permission is the operation's
// own and the answer of one that does not is the refusal.
type guarded struct {
	permission           siteapi.Permission
	method, path, body   string
	owner, admin, member int
}

// acmePath is the /ui path of a Workspace operation of Acme.
func acmePath(segments ...string) string {
	return applink.At(paths.Site, append([]string{"workspaces", testhelper.ID(fixtures.AcmeID)}, segments...)...).String()
}

// permissionMatrix holds one operation per Permission, so every cell of the access table of
// ADR 0061 is a request.
func permissionMatrix(t *testing.T) []guarded {
	t.Helper()
	mergeChoice := testhelper.JSONOf(t, &siteapi.SiteContactMergeChoice{OtherID: eid(fixtures.ContactAliceID)})
	return []guarded{
		{siteapi.PermissionMembersManage, http.MethodDelete, acmePath("invitations", testhelper.ID(999999)), "", noRecord, noRecord, refused},
		{siteapi.PermissionAuditRead, http.MethodGet, acmePath("audit-entries"), "", unlicensed, unlicensed, refused},
		{siteapi.PermissionAuditConfigure, http.MethodGet, acmePath("audit-entries", "retention"), "", unlicensed, unlicensed, refused},
		{siteapi.PermissionTokensManage, http.MethodDelete, acmePath("tokens", testhelper.ID(999999)), "", noRecord, noRecord, refused},
		{siteapi.PermissionIntegrationsManage, http.MethodDelete, acmePath("integrations", testhelper.ID(999999)), "", noRecord, noRecord, refused},
		{siteapi.PermissionWebhooksManage, http.MethodGet, acmePath("webhooks"), "", ok, ok, refused},
		{siteapi.PermissionSendingDomainsManage, http.MethodPost, acmePath("sending-domains", testhelper.ID(999999), "verify"), "", noRecord, noRecord, refused},
		{siteapi.PermissionContactsErase, http.MethodPost, acmePath("privacy-lookups"), `{"address":"nobody@example.com"}`, ok, ok, refused},
		{siteapi.PermissionContactsMerge, http.MethodPost, acmePath("contacts", testhelper.ID(fixtures.ContactBobID), "merge-previews"), mergeChoice, ok, ok, refused},
		{siteapi.PermissionContactsExport, http.MethodPost, acmePath("contacts", testhelper.ID(999999), "data-exports"), "", noRecord, noRecord, refused},
		{siteapi.PermissionContactsImport, http.MethodGet, acmePath("contact-imports", testhelper.ID(999999)), "", noRecord, noRecord, refused},
		{siteapi.PermissionCustomFieldsManage, http.MethodPut, acmePath("custom-fields", testhelper.ID(999999)), `{"revision":1,"name":"x"}`, noRecord, noRecord, refused},
		{siteapi.PermissionSuppressionsManage, http.MethodDelete, acmePath("suppressions", testhelper.ID(999999)), "", noRecord, noRecord, refused},
		{siteapi.PermissionSecondFactorManage, http.MethodPost, acmePath("memberships", testhelper.ID(999999), "reset-second-factor"), "", noRecord, noRecord, refused},
		{siteapi.PermissionWorkspaceUpdate, http.MethodPut, acmePath(), `{"revision":1,"name":"   "}`, rejected, rejected, refused},
		{siteapi.PermissionWorkspaceTimezone, http.MethodPut, acmePath(), `{"revision":1,"name":"Acme","timezone":"Mars/Olympus_Mons"}`, rejected, rejected, refused},
		{siteapi.PermissionRevenueConfigure, http.MethodPut, acmePath("revenue-settings"), `{"revision":1,"reportingCurrency":"XXQ"}`, rejected, rejected, refused},
		{siteapi.PermissionAdSpendManage, http.MethodDelete, acmePath("ad-spend-entries", testhelper.ID(999999)), "", noRecord, noRecord, refused},
		{siteapi.PermissionResultsManage, http.MethodDelete, acmePath("workspace-results", testhelper.ID(999999)), "", noRecord, noRecord, refused},
		{siteapi.PermissionBrandKitManage, http.MethodPost, acmePath("brand-kit", "starter-templates"), "", created, created, refused},
		{siteapi.PermissionJoinDomainsManage, http.MethodGet, acmePath("join-domains"), "", ok, ok, refused},
		{siteapi.PermissionTrackingDomainsManage, http.MethodPost, acmePath("tracking-domains"), `{"host":"acme.com"}`, rejected, rejected, refused},
		{siteapi.PermissionOnsiteFormsPublish, http.MethodPost, acmePath("onsite-forms", testhelper.ID(999999), "publish"), `{"revision":1}`, noRecord, noRecord, refused},
		{siteapi.PermissionEventSourcesManage, http.MethodDelete, acmePath("event-source-inputs", testhelper.ID(999999), "keys"), "", noRecord, noRecord, refused},
		{siteapi.PermissionAdAudiencesManage, http.MethodPost, acmePath("segments", testhelper.ID(fixtures.SegmentActiveID), "ad-audiences", testhelper.ID(999999), "sync"), "", noRecord, noRecord, refused},
		{siteapi.PermissionWorkspaceDelete, http.MethodDelete, acmePath(), "", ok, refused, refused},
		// owners:manage is asked by the operation for an owner's Membership (John, Acme's owner, stays
		// one); a member is refused earlier, by the members:manage the operation declares.
		{siteapi.PermissionOwnersManage, http.MethodPut, acmePath("memberships", testhelper.ID(fixtures.AcmeOwnerMembershipID)), `{"role":"owner"}`, ok, refused, refused},
		// release:read is asked of the caller's Memberships in every Workspace; Acme's admin and member
		// own no Workspace anywhere (ADR 0032).
		{siteapi.PermissionReleaseRead, http.MethodGet, "/ui/instance/release", "", ok, refused, refused},
	}
}

// shownOnly is the Permissions no operation asks for: the client alone reads them, from the
// Workspace resource, to decide what it offers (holds:resolve: the link of a Hold's action).
// Their cells are the Workspace's permissions (TestTheWorkspaceCarriesThePermissionsOfTheCallersRole).
var shownOnly = []siteapi.Permission{siteapi.PermissionHoldsResolve}

func TestTheMatrixHasAnOperationForEveryPermission(t *testing.T) {
	matrix := permissionMatrix(t)

	asked := lo.Map(matrix, func(g guarded, _ int) siteapi.Permission { return g.permission })

	assert.ElementsMatch(t, siteapi.Permission("").AllValues(), append(asked, shownOnly...))
}

// Every cell of the Permission matrix of ADR 0061, through a real request: a Role that holds the
// Permission reaches the operation, one that does not is answered 403.
func TestEveryRoleGetsWhatThePermissionMatrixGrants(t *testing.T) {
	for _, g := range permissionMatrix(t) {
		cells := []struct {
			email string
			want  int
		}{
			{fixtures.OwnerJohnEmail, g.owner},
			{fixtures.AdminAliceEmail, g.admin},
			{fixtures.MemberMaryEmail, g.member},
		}
		for _, c := range cells {
			t.Run(string(g.permission)+"/"+c.email, func(t *testing.T) {
				// The Account link is configured, so its operation answers its own.
				env := accountLinkEnv(t)
				got := send(t, env, c.email, g.method, g.path, g.body)
				assert.Equal(t, c.want, got)
			})
		}
	}
}

// An operation that declares no Permission is open to every member, and to no one else.
func TestAnOperationWithoutAPermissionIsOpenToEveryMember(t *testing.T) {
	env := testhelper.Setup(t)
	path := acmePath("tags")

	johnGot := send(t, env, fixtures.OwnerJohnEmail, http.MethodGet, path, "")
	assert.Equal(t, ok, johnGot)
	aliceGot := send(t, env, fixtures.AdminAliceEmail, http.MethodGet, path, "")
	assert.Equal(t, ok, aliceGot)
	maryGot := send(t, env, fixtures.MemberMaryEmail, http.MethodGet, path, "")
	assert.Equal(t, ok, maryGot)
	oscarGot := send(t, env, fixtures.OutsiderOscarEmail, http.MethodGet, path, "")
	assert.Equal(t, noRecord, oscarGot)
}

// A Workspace that does not exist, or of which the caller is not a member, answers 404 before
// any Permission is checked, so its existence does not leak.
func TestAnUnknownOrForeignWorkspaceIsNotFoundBeforeAPermissionIsChecked(t *testing.T) {
	env := testhelper.Setup(t)

	outsiderGot := send(t, env, fixtures.OutsiderOscarEmail, http.MethodGet, acmePath("audit-entries"), "")
	assert.Equal(t, noRecord, outsiderGot)
	unknownGot := send(t, env, fixtures.MemberMaryEmail, http.MethodGet, "/ui/workspaces/999999/audit-entries", "")
	assert.Equal(t, noRecord, unknownGot)
}

// send makes the request as the fixture user with the given login email and reads the answer.
func send(t *testing.T, env *testhelper.TestEnv, email, method, path, body string) int {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(testhelper.RequestCookie("JWT", env.SiteToken(t, email, nil)))
	rec := env.Serve(req)
	return rec.Code
}
