package site_test

import (
	"net/http"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The frontend's mapping form holds the mapping as read and sends it as it is (ADR 0206); these
// tests save it as the form would.

// consentColumn is a consent column on email of the value yes, its evidence as given.
func consentColumn(evidence siteapi.ContactImportConsentEvidenceInput) siteapi.ContactImportColumnInput {
	return siteapi.ContactImportColumnInput{OneOf: siteapi.NewContactImportConsentColumnInputContactImportColumnInputSum(siteapi.ContactImportConsentColumnInput{
		Kind: siteapi.ContactImportConsentColumnInputKindConsent, Channel: siteapi.ContactImportConsentChannelEmail,
		Values: []string{"yes"}, Evidence: evidence,
	})}
}

// trackingColumn is an Engagement tracking column on email: yes grants it, no denies it.
func trackingColumn() siteapi.ContactImportColumnInput {
	return siteapi.ContactImportColumnInput{OneOf: siteapi.NewContactImportEngagementTrackingColumnInputContactImportColumnInputSum(siteapi.ContactImportEngagementTrackingColumnInput{
		Kind: siteapi.ContactImportEngagementTrackingColumnInputKindEngagementTracking, Channel: siteapi.ContactImportConsentChannelEmail,
		Granted: []string{"yes"}, Denied: []string{"no"},
	})}
}

// noDateFormat is the format of a column that writes no date.
var noDateFormat = siteapi.NilContactImportDateFormat{Null: true}

// A mapping is kept as the Member gives it, each kind of column with what it records, and the import is
// ready to run.
func TestSiteContactImportsSaveMappingKeepsEachKindOfColumn(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	imp := uploadedImport(t, env, fixtures.AcmeOwnerMembershipID,
		"email,born,plan,tier,status,left at,opted in,tracking,notes\nann@example.com,03/04/1990,pro,gold,unsubscribed,2026-01-02T10:00:00Z,yes,no,-\n")
	params := siteapi.SiteContactImportsSaveMappingParams{WorkspaceID: eid(fixtures.AcmeID), ImportID: eid(imp.Import.ID)}
	form := fakeImportMappingForm(gofakeit.New(1),
		emailColumn(),
		attributeColumn(siteapi.ContactImportAttributeBirthday, siteapi.NewNilContactImportDateFormat(siteapi.ContactImportDateFormatDdSlashMmSlashYyyy)),
		siteapi.ContactImportColumnInput{OneOf: siteapi.NewContactImportCustomFieldColumnInputContactImportColumnInputSum(siteapi.ContactImportCustomFieldColumnInput{
			Kind: siteapi.ContactImportCustomFieldColumnInputKindCustomField, Key: fixtures.CustomFieldAcmePlanKey, DateFormat: noDateFormat,
		})},
		newFieldColumn("tier", "Tier", siteapi.CustomFieldTypeString, noDateFormat),
		refusalColumn(siteapi.ContactImportRefusalChannelEmail, siteapi.ContactImportRefusalUnsubscribeEverything, "unsubscribed"),
		timeColumn(4),
		consentColumn(fakeConsentEvidence(gofakeit.New(1))),
		trackingColumn(),
		skipImportColumn(),
	)
	form.OnlyAddNew = true
	form.AsNewSignUps = true

	saved, err := john.SiteContactImportsSaveMapping(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.ContactImportProgressStateReady, saved.ProgressState)
	kept := testhelper.Resend[siteapi.ContactImportMappingInput](t, &saved.Mapping)
	assert.Equal(t, *form, kept)
}

// A Member types a blank Tag, leaves a date format on a column moved off the birthday, and types
// a wording before choosing the column that holds it: the mapping saves with no Tag, no format on
// that column and the wording read from its column.
func TestSiteContactImportsSaveMappingSavesTheFormAsTheFrontendHoldsIt(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	imp := uploadedImport(t, env, fixtures.AcmeOwnerMembershipID, "email,first name,opted in,wording\nann@example.com,Ann,yes,Send me news\n")
	params := siteapi.SiteContactImportsSaveMappingParams{WorkspaceID: eid(fixtures.AcmeID), ImportID: eid(imp.Import.ID)}
	form := fakeImportMappingForm(gofakeit.New(1),
		emailColumn(),
		attributeColumn(siteapi.ContactImportAttributeFirstName, siteapi.NewNilContactImportDateFormat(siteapi.ContactImportDateFormatDdSlashMmSlashYyyy)),
		consentColumn(siteapi.ContactImportConsentEvidenceInput{
			Wording: "Typed before the column was chosen", WordingColumn: siteapi.NewNilInt32(3),
			Source: " Signup form ", SourceColumn: siteapi.NilInt32{Null: true},
			Brand: "Acme", BrandColumn: siteapi.NilInt32{Null: true},
		}),
		skipImportColumn(),
	)
	form.Tag = "  "

	saved, err := john.SiteContactImportsSaveMapping(t.Context(), form, params)

	require.NoError(t, err)
	assert.Empty(t, saved.Mapping.Tag, "a blank Tag is none")
	assert.True(t, saved.Mapping.Columns[1].OneOf.ContactImportAttributeColumn.DateFormat.Null, "a column that writes no date keeps no format")
	assert.Equal(t, siteapi.ContactImportConsentEvidence{
		Wording: "", WordingColumn: siteapi.NewNilInt32(3),
		Source: "Signup form", SourceColumn: siteapi.NilInt32{Null: true},
		Brand: "Acme", BrandColumn: siteapi.NilInt32{Null: true},
	}, saved.Mapping.Columns[2].OneOf.ContactImportConsentColumn.Evidence, "a part read from a column ignores its text, a given one is trimmed")
}

// A save refused for a field of a column names that field by its place in the request, which the
// frontend shows the refusal under; a refusal of what a column writes names the column.
func TestSiteContactImportsSaveMappingRefusalNamesTheField(t *testing.T) {
	blankWording := fakeConsentEvidence(gofakeit.New(1))
	blankWording.Wording = "  "
	for name, tc := range map[string]struct {
		column siteapi.ContactImportColumnInput
		field  string
	}{
		"a column left undecided": {field: "columns[1]", column: siteapi.ContactImportColumnInput{
			OneOf: siteapi.NewContactImportUndecidedColumnInputContactImportColumnInputSum(siteapi.ContactImportUndecidedColumnInput{Kind: siteapi.ContactImportUndecidedColumnInputKindUndecided}),
		}},
		"what another column writes": {field: "columns[1]", column: emailColumn()},
		"a date without its format": {
			field:  "columns[1].dateFormat",
			column: attributeColumn(siteapi.ContactImportAttributeBirthday, noDateFormat),
		},
		"a blank refusal value": {
			field:  "columns[1].values[1].value",
			column: refusalColumn(siteapi.ContactImportRefusalChannelEmail, siteapi.ContactImportRefusalUnsubscribeEverything, "unsubscribed", "  "),
		},
		"an opt-out of broadcasts on SMS": {
			field:  "columns[1].values[0].refusal",
			column: refusalColumn(siteapi.ContactImportRefusalChannelSMS, siteapi.ContactImportRefusalUnsubscribeBroadcasts, "unsubscribed"),
		},
		"a consent without its wording": {field: "columns[1].evidence.wording", column: consentColumn(blankWording)},
		"a new field without a label":   {field: "columns[1].label", column: newFieldColumn("joined", " ", siteapi.CustomFieldTypeString, noDateFormat)},
		"a verified column with no value": {
			field:  "columns[1].values",
			column: verifiedColumn("   "),
		},
		"a Topic of another Workspace": {
			field:  "columns[1].values[0].topicId",
			column: topicRefusalColumn(siteapi.ContactImportRefusalChannelEmail, fixtures.TopicGlobexID, "promo"),
		},
		"an archived Topic": {
			field:  "columns[1].values[0].topicId",
			column: topicRefusalColumn(siteapi.ContactImportRefusalChannelEmail, fixtures.TopicArchivedID, "promo"),
		},
		"a Topic refusal that names no Topic": {
			field:  "columns[1].values[0].topicId",
			column: refusalColumn(siteapi.ContactImportRefusalChannelEmail, siteapi.ContactImportRefusalUnsubscribeTopic, "promo"),
		},
		"a Topic on SMS, whose opt-outs are Channel-wide": {
			field:  "columns[1].values[0].refusal",
			column: topicRefusalColumn(siteapi.ContactImportRefusalChannelSMS, fixtures.TopicPromotionsID, "promo"),
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			imp := uploadedImport(t, env, fixtures.AcmeOwnerMembershipID, "email,other\nann@example.com,promo\n")
			params := siteapi.SiteContactImportsSaveMappingParams{WorkspaceID: eid(fixtures.AcmeID), ImportID: eid(imp.Import.ID)}
			form := fakeImportMappingForm(gofakeit.New(1), emailColumn(), tc.column)

			_, err := john.SiteContactImportsSaveMapping(t.Context(), form, params)

			refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Contains(t, map[string]string(refused.Fields), tc.field)
		})
	}
}

// Every column of the file needs a decision: a mapping of fewer is refused.
func TestSiteContactImportsSaveMappingRefusesAMappingThatLeavesAColumnOut(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	imp := uploadedImport(t, env, fixtures.AcmeOwnerMembershipID, "email,first name\nann@example.com,Ann\n")
	params := siteapi.SiteContactImportsSaveMappingParams{WorkspaceID: eid(fixtures.AcmeID), ImportID: eid(imp.Import.ID)}
	form := fakeImportMappingForm(gofakeit.New(1), emailColumn())

	_, err := john.SiteContactImportsSaveMapping(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
}
