package site_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The console's mapping form holds the mapping as read and sends it as it is (ADR 0206); these
// tests save it as the form would.

// consentColumn is a consent column on email of the value yes, its evidence as given.
func consentColumn(evidence siteapi.ContactImportConsentEvidenceInput) siteapi.ContactImportColumnInput {
	return siteapi.ContactImportColumnInput{OneOf: siteapi.NewContactImportConsentColumnInputContactImportColumnInputSum(siteapi.ContactImportConsentColumnInput{
		Kind: siteapi.ContactImportConsentColumnInputKindConsent, Channel: siteapi.ContactImportConsentChannelEmail,
		Values: []string{"yes"}, Evidence: evidence,
	})}
}

// A Member types a blank Tag, leaves a date format on a column moved off the birthday, and types
// a wording before choosing the column that holds it: the mapping saves with no Tag, no format on
// that column and the wording read from its column, and the mapping read back saves unchanged.
func TestAContactImportMappingSavesAsTheConsoleHoldsIt(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	imp := uploaded(t, owner, "email,first name,opted in,wording\nann@example.com,Ann,yes,Send me news\n")
	in := mappingInput(t, imp)
	in.Tag = "  "
	in.Columns[3] = skipImportColumn()
	in.Columns[1] = siteapi.ContactImportColumnInput{OneOf: siteapi.NewContactImportAttributeColumnInputContactImportColumnInputSum(siteapi.ContactImportAttributeColumnInput{
		Kind: siteapi.ContactImportAttributeColumnInputKindAttribute, Attribute: siteapi.ContactImportAttributeFirstName,
		DateFormat: siteapi.NewNilContactImportDateFormat(siteapi.ContactImportDateFormatDdSlashMmSlashYyyy),
	})}
	in.Columns[2] = consentColumn(siteapi.ContactImportConsentEvidenceInput{
		Wording: "Typed before the column was chosen", WordingColumn: siteapi.NewNilInt32(3),
		Source: " Signup form ", SourceColumn: siteapi.NilInt32{Null: true},
		Brand: "Acme", BrandColumn: siteapi.NilInt32{Null: true},
	})

	saved, err := saveMapping(t, owner, imp, in)
	require.NoError(t, err)
	again, err := saveMapping(t, owner, imp, mappingInput(t, saved))
	require.NoError(t, err)

	assert.Empty(t, saved.Mapping.Tag, "a blank Tag is none")
	firstName, ok := saved.Mapping.Columns[1].OneOf.GetContactImportAttributeColumn()
	require.True(t, ok)
	assert.True(t, firstName.DateFormat.Null, "a column that writes no date keeps no format")
	consent, ok := saved.Mapping.Columns[2].OneOf.GetContactImportConsentColumn()
	require.True(t, ok)
	assert.Equal(t, siteapi.ContactImportConsentEvidence{
		Wording: "", WordingColumn: siteapi.NewNilInt32(3),
		Source: "Signup form", SourceColumn: siteapi.NilInt32{Null: true},
		Brand: "Acme", BrandColumn: siteapi.NilInt32{Null: true},
	}, consent.Evidence, "a part read from a column ignores its text, a given one is trimmed")
	assert.Equal(t, saved.Mapping, again.Mapping, "the mapping read back saves unchanged")
}

// A save refused for a field of a column names that field by its place in the request, which the
// console shows the refusal under; a refusal of what a column writes names the column.
func TestAContactImportMappingRefusalNamesTheFieldRefused(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	imp := uploaded(t, owner, "email,birthday,status,opted in,joined\nann@example.com,03/04/1990,unsubscribed,yes,2026-01-02\n")
	valid := func() *siteapi.ContactImportMappingInput {
		in := mappingInput(t, imp)
		in.Columns[1].OneOf.ContactImportAttributeColumnInput.DateFormat = siteapi.NewNilContactImportDateFormat(siteapi.ContactImportDateFormatDdSlashMmSlashYyyy)
		in.Columns[2] = refusalColumn(siteapi.ContactImportRefusalChannelEmail, siteapi.ContactImportRefusalUnsubscribeEverything, "unsubscribed")
		in.Columns[3] = consentColumn(siteapi.ContactImportConsentEvidenceInput{
			Wording: "Send me news", WordingColumn: siteapi.NilInt32{Null: true},
			Source: "Signup form", SourceColumn: siteapi.NilInt32{Null: true},
			Brand: "Acme", BrandColumn: siteapi.NilInt32{Null: true},
		})
		in.Columns[4] = newFieldColumn("joined", "Joined", siteapi.CustomFieldTypeString, siteapi.NilContactImportDateFormat{Null: true})
		return in
	}
	_, err := saveMapping(t, owner, imp, valid())
	require.NoError(t, err, "the mapping before each edit saves")

	for path, edit := range map[string]func(in *siteapi.ContactImportMappingInput){
		"/columns/1/dateFormat": func(in *siteapi.ContactImportMappingInput) {
			in.Columns[1].OneOf.ContactImportAttributeColumnInput.DateFormat = siteapi.NilContactImportDateFormat{Null: true}
		},
		"/columns/2/values/1/value": func(in *siteapi.ContactImportMappingInput) {
			in.Columns[2] = refusalColumn(siteapi.ContactImportRefusalChannelEmail, siteapi.ContactImportRefusalUnsubscribeEverything, "unsubscribed", "  ")
		},
		"/columns/2/values/0/refusal": func(in *siteapi.ContactImportMappingInput) {
			in.Columns[2] = refusalColumn(siteapi.ContactImportRefusalChannelSMS, siteapi.ContactImportRefusalUnsubscribeBroadcasts, "unsubscribed")
		},
		"/columns/3/evidence/wording": func(in *siteapi.ContactImportMappingInput) {
			in.Columns[3].OneOf.ContactImportConsentColumnInput.Evidence.Wording = "  "
		},
		"/columns/4/label": func(in *siteapi.ContactImportMappingInput) {
			in.Columns[4].OneOf.ContactImportNewCustomFieldColumnInput.Label = " "
		},
		"/columns/4": func(in *siteapi.ContactImportMappingInput) {
			in.Columns[4] = in.Columns[0]
		},
	} {
		t.Run(path, func(t *testing.T) {
			in := valid()
			edit(in)

			_, err := saveMapping(t, owner, imp, in)

			refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Contains(t, testhelper.FieldDetails(refused.Errors), path)
		})
	}
}
