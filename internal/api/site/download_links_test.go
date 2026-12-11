package site_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// follow requests a link the site handed out, as it is, in the session of token.
func follow(t *testing.T, env *testhelper.TestEnv, token, link string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, link, http.NoBody)
	req.AddCookie(testhelper.RequestCookie("JWT", token))
	return env.Serve(req)
}

// The link of a CSV export is a route of the site: followed as it is, it downloads the file.
func TestACsvExportLinkDownloadsTheFile(t *testing.T) {
	env := testhelper.Setup(t)
	token := env.SiteToken(t, fixtures.OwnerJohnEmail, nil)
	owner := env.SiteWithToken(t, token)
	link, err := owner.SiteContactCsvExportsCreate(t.Context(), &siteapi.SiteContactCsvExportInput{
		Columns: []siteapi.ContactCsvColumn{siteapi.ContactCsvColumnEmail},
	}, siteapi.SiteContactCsvExportsCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	require.NoError(t, err)

	res := follow(t, env, token, link.URL)

	assert.Equal(t, http.StatusOK, res.Code, res.Body.String())
	assert.Contains(t, res.Header().Get("Content-Disposition"), ".csv")
}

// The link of an import's report is a route of the site: followed as it is, it downloads the
// refused rows.
func TestAContactImportReportLinkDownloadsTheReport(t *testing.T) {
	env := testhelper.Setup(t)
	token := env.SiteToken(t, fixtures.OwnerJohnEmail, nil)
	session := env.SiteWithToken(t, token)
	imp := uploaded(t, session, "email\nann@example.com\nnot an address\n")
	runImport(t, env, session, imp, mappingInput(t, imp))
	link, err := session.SiteContactImportsReportLink(t.Context(), siteapi.SiteContactImportsReportLinkParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ImportId: imp.ID})
	require.NoError(t, err)

	res := follow(t, env, token, link.URL)

	assert.Equal(t, http.StatusOK, res.Code, res.Body.String())
	assert.Contains(t, res.Header().Get("Content-Disposition"), "attachment")
}
