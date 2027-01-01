package site_test

import (
	"net/http"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/customfield"
	"github.com/getsphericon/sphericon/ent/scoped"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/csvimport"
	"github.com/getsphericon/sphericon/internal/vocabulary/customfieldtype"
)

// newFieldColumn is a column mapped to a new Custom field of key, label and type t, its dates
// written in format (none when null).
func newFieldColumn(key, label string, t siteapi.CustomFieldType, format siteapi.NilContactImportDateFormat) siteapi.ContactImportColumnInput {
	return siteapi.ContactImportColumnInput{OneOf: siteapi.NewContactImportNewCustomFieldColumnInputContactImportColumnInputSum(siteapi.ContactImportNewCustomFieldColumnInput{
		Kind: siteapi.ContactImportNewCustomFieldColumnInputKindNewCustomField, Key: key, Label: siteapi.Name(label), Type: t, DateFormat: format,
	})}
}

// A column mapped to a new datetime field read day first: the run creates the field with its label
// and type, stores the dates it reads, and drops and reports the one it cannot read.
func TestSiteContactImportsRunCreatesANewCustomFieldOfTheChosenType(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	imp := readyImport(t, env, fixtures.AcmeOwnerMembershipID, "email,joined\nann@example.com,05/03/2024\nzed@example.com,2024-13-45\n", mappedColumns(
		csvimport.Column{Kind: csvimport.KindKey, Key: fieldname.Email},
		csvimport.Column{Kind: csvimport.KindNewCustomField, Key: "joined_on", Label: "Joined on", FieldType: string(customfieldtype.Datetime), DateFormat: csvimport.DateDMYSlash},
	))
	params := siteapi.SiteContactImportsRunParams{WorkspaceID: eid(fixtures.AcmeID), ImportID: eid(imp.Import.ID)}

	_, err := john.SiteContactImportsRun(t.Context(), params)

	require.NoError(t, err)
	done := endedImport(t, env, imp)
	assert.Equal(t, 2, done.Import.Created)
	assert.Equal(t, 1, done.Import.Dropped)
	assert.Equal(t, 1, done.ReportRows, "the value not read is reported")
	field := scoped.New(env.DB, fixtures.AcmeID).CustomField().Query().Where(customfield.Key("joined_on")).OnlyX(t.Context())
	assert.Equal(t, "Joined on", field.Name)
	assert.Equal(t, customfieldtype.Datetime, field.Type)
	ann := contactByEmail(t, env, "ann@example.com")
	zed := contactByEmail(t, env, "zed@example.com")
	assert.Equal(t, "2024-03-05", ann.CustomFields["joined_on"], "read day first")
	assert.NotContains(t, zed.CustomFields, "joined_on")
}

// A new field's key the Workspace has a field of already is refused when the mapping is saved: the
// Member maps the column to that field instead. The key is read without its spaces.
func TestSiteContactImportsSaveMappingRefusesANewCustomFieldOfAKeyTaken(t *testing.T) {
	for name, key := range map[string]string{
		"as it is": fixtures.CustomFieldAcmePlanKey,
		"padded":   " " + fixtures.CustomFieldAcmePlanKey + " ",
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			imp := uploadedImport(t, env, fixtures.AcmeOwnerMembershipID, "email,plan\nann@example.com,gold\n")
			params := siteapi.SiteContactImportsSaveMappingParams{WorkspaceID: eid(fixtures.AcmeID), ImportID: eid(imp.Import.ID)}
			form := fakeImportMappingForm(gofakeit.New(1), emailColumn(), newFieldColumn(key, "Plan", siteapi.CustomFieldTypeString, noDateFormat))

			_, err := john.SiteContactImportsSaveMapping(t.Context(), form, params)

			refused := testhelper.SiteRefusal(t, err, http.StatusConflict)
			assert.Contains(t, testhelper.SiteMessage(refused), fixtures.CustomFieldAcmePlanKey)
		})
	}
}

// The preview reads a new field's column in its chosen type before any field exists, counts the
// fields the run would create, and creates none.
func TestSiteContactImportsPreviewCountsTheNewCustomFields(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	imp := readyImport(t, env, fixtures.AcmeOwnerMembershipID, "email,score,vip\nann@example.com,abc,yes\n", mappedColumns(
		csvimport.Column{Kind: csvimport.KindKey, Key: fieldname.Email},
		csvimport.Column{Kind: csvimport.KindNewCustomField, Key: "score", Label: "Score", FieldType: string(customfieldtype.Number)},
		csvimport.Column{Kind: csvimport.KindNewCustomField, Key: "vip", Label: "VIP", FieldType: string(customfieldtype.Bool)},
	))
	params := siteapi.SiteContactImportsPreviewParams{WorkspaceID: eid(fixtures.AcmeID), ImportID: eid(imp.Import.ID)}

	preview, err := john.SiteContactImportsPreview(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, int32(2), preview.NewCustomFields)
	rowNumbers := previewRowNumbers(preview.Rows)
	require.Equal(t, []int32{1}, rowNumbers)
	dropped := issueReasons(preview.Rows[0].Dropped)
	assert.Equal(t, []siteapi.ContactImportIssueReason{siteapi.ContactImportIssueReasonNotNumber}, dropped)
	assert.True(t, preview.Rows[0].Refusal.Null)
	created := scoped.New(env.DB, fixtures.AcmeID).CustomField().Query().Where(customfield.KeyIn("score", "vip")).IDsX(t.Context())
	assert.Empty(t, created, "a preview writes nothing")
}
