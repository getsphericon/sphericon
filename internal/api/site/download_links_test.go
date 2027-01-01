package site_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/domain/contacts/contactsexport"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/sitelinks"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// follow requests a link the site handed out, as it is, in the session of token.
func follow(t *testing.T, env *testhelper.TestEnv, token, link string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, link, http.NoBody)
	req.AddCookie(testhelper.RequestCookie("JWT", token))
	return env.Serve(req)
}

// The address a download link names is a route of the site: followed as it is, in the session it is bound
// to, it downloads the file. What the site hands out as the address is contact_csv_export_test.go's and
// contact_imports_test.go's.

func TestACsvExportLinkDownloadsTheFile(t *testing.T) {
	env := testhelper.Setup(t)
	session := env.SiteToken(t, fixtures.OwnerJohnEmail, nil)
	link := preparedCSVExport(t, env, fixtures.AcmeID, contactsexport.LinkInput{
		Session: session, Columns: []contactsexport.Column{contactsexport.ColumnEmail},
	})

	file := follow(t, env, session, sitelinks.ContactCsvExportsDownload(string(link.WorkspaceID), link.Token).String())

	assert.Equal(t, http.StatusOK, file.Code, file.Body.String())
	assert.Contains(t, file.Header().Get("Content-Disposition"), ".csv")
}

func TestAContactImportReportLinkDownloadsTheReport(t *testing.T) {
	env := testhelper.Setup(t)
	session := env.SiteToken(t, fixtures.OwnerJohnEmail, nil)
	link := reportLinkOf(t, env, fixtures.AcmeID, fixtures.ContactImportAcmeDoneID, session)

	report := follow(t, env, session, sitelinks.ContactImportsReport(string(link.WorkspaceID), string(link.ImportID), link.Token).String())

	assert.Equal(t, http.StatusOK, report.Code, report.Body.String())
	assert.Contains(t, report.Header().Get("Content-Disposition"), "attachment")
}
