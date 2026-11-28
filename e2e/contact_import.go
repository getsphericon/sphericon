//go:build e2e

package e2e

import (
	"io"
	"path"
	"strings"

	"github.com/samber/lo"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
)

// ImportCSV imports a CSV file of Contacts through the app as the Workspace's owner does (ADR
// 0138): it uploads the file, saves the mapping the app proposes from its header with tag given to
// every row, runs the import and waits until its job is done. It returns the import as it ended.
func (w *Workspace) ImportCSV(file, tag string) *siteapi.SiteContactImport {
	w.t.Helper()
	return w.importCSV(file, func(m *siteapi.ContactImportMappingInput) { m.Tag = siteapi.NewNilName(siteapi.Name(tag)) })
}

// ImportCSVAsNewSignUps is ImportCSV with "treat them as new sign-ups" ticked: the import's
// Events start what a sign-up starts.
func (w *Workspace) ImportCSVAsNewSignUps(file, tag string) *siteapi.SiteContactImport {
	w.t.Helper()
	return w.importCSV(file, func(m *siteapi.ContactImportMappingInput) {
		m.Tag = siteapi.NewNilName(siteapi.Name(tag))
		m.AsNewSignUps = true
	})
}

// ImportCSVAsProposed imports a CSV file as ImportCSV does, saving the mapping the app proposes
// from its header, the Tag for every row included, with nothing changed but what a proposal leaves
// to the Member: the wording and the brand of a consent column's evidence.
func (w *Workspace) ImportCSVAsProposed(file string) *siteapi.SiteContactImport {
	w.t.Helper()
	return w.importCSV(file, func(in *siteapi.ContactImportMappingInput) {
		for i := range in.Columns {
			consent, ok := in.Columns[i].OneOf.GetContactImportConsentColumnInput()
			if !ok {
				continue
			}
			consent.Evidence.Wording = siteapi.NewNilString("Send me news")
			consent.Evidence.Brand = siteapi.NewNilString("Acme")
			in.Columns[i].OneOf.SetContactImportConsentColumnInput(consent)
		}
	})
}

// ExportCSV downloads the CSV export of every Contact of the Workspace with every column, as its
// owner does (ADR 0138): it asks for the one-time link and follows it. It returns the file.
func (w *Workspace) ExportCSV() string {
	w.t.Helper()
	ctx := w.t.Context()
	link, err := w.site.SiteContactCsvExportsCreate(ctx, &siteapi.SiteContactCsvExportInput{Columns: siteapi.ContactCsvColumn("").AllValues()},
		siteapi.SiteContactCsvExportsCreateParams{WorkspaceId: w.workspaceID})
	require.NoError(w.t, err, "ask for the export's link")
	res, err := w.site.SiteContactCsvExportsDownload(ctx, siteapi.SiteContactCsvExportsDownloadParams{WorkspaceId: w.workspaceID, Token: path.Base(link.URL)})
	require.NoError(w.t, err, "follow the export's link")
	file, err := io.ReadAll(res.Response.Data)
	require.NoError(w.t, err, "read the export")
	return string(file)
}

// importCSV uploads file, saves the mapping the app proposes as mapped changes it, runs the import
// and waits until its job is done.
func (w *Workspace) importCSV(file string, mapped func(*siteapi.ContactImportMappingInput)) *siteapi.SiteContactImport {
	w.t.Helper()
	ctx := w.t.Context()
	uploaded, err := w.site.SiteContactImportsUpload(ctx, siteapi.SiteContactImportsUploadReq{Data: strings.NewReader(file)},
		siteapi.SiteContactImportsUploadParams{WorkspaceId: w.workspaceID})
	require.NoError(w.t, err, "upload the file")

	raw, err := uploaded.Mapping.MarshalJSON()
	require.NoError(w.t, err)
	var mapping siteapi.ContactImportMappingInput
	require.NoError(w.t, mapping.UnmarshalJSON(raw), "the proposal as a request saves it")
	mapped(&mapping)
	_, err = w.site.SiteContactImportsSaveMapping(ctx, &mapping, siteapi.SiteContactImportsSaveMappingParams{WorkspaceId: w.workspaceID, ImportId: uploaded.ID})
	require.NoError(w.t, err, "save the mapping")
	_, err = w.site.SiteContactImportsRun(ctx, siteapi.SiteContactImportsRunParams{WorkspaceId: w.workspaceID, ImportId: uploaded.ID})
	require.NoError(w.t, err, "run the import")

	var done *siteapi.SiteContactImport
	eventually(w.t, func() (bool, error) {
		imp, err := w.site.SiteContactImportsGet(ctx, siteapi.SiteContactImportsGetParams{WorkspaceId: w.workspaceID, ImportId: uploaded.ID})
		done = imp
		return err == nil && imp.State == siteapi.ContactImportStateDone, err
	}, "the import of %s never ended done", w)
	return done
}

// RequireImported asserts the Contact with this email exists, came from an import (its source) and
// carries the Tags.
func (w *Workspace) RequireImported(email string, tags ...string) {
	w.t.Helper()
	doc, found, err := w.contactExport(email)
	require.NoError(w.t, err, "export of %s", email)
	require.True(w.t, found, "export of %s", email)
	require.Equal(w.t, externalapi.ContactExportSourceImport, doc.Contact.Source, "%s came from the import", email)
	names := lo.Map(doc.Tags, func(t externalapi.ContactExportTag, _ int) string { return t.Name })
	require.Subset(w.t, names, tags, "%s carries the import's Tags", email)
}
