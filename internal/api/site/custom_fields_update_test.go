package site_test

import (
	"net/http"
	"testing"

	"github.com/go-faster/jx"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/customfield"
	"github.com/getsphericon/sphericon/ent/scoped"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/customfieldtype"
)

// A Contact write whose first value of a new key is one of the three ISO forms makes a datetime
// field; any other shape, a slash date included, infers as before. The site API declares no custom
// field (ADR 0415), so the write is the external API's.
func TestAContactWriteMakesADatetimeFieldFromAnISODate(t *testing.T) {
	env := testhelper.Setup(t)
	server := env.ExternalAnchor(t)
	form := &externalapi.CreateContactInput{
		Email: externalapi.NewOptNilEmailAddress("iso@example.com"),
		CustomFields: externalapi.NewOptNilJSONObject(externalapi.JSONObject{
			"d_zulu": jx.Raw(`"2026-01-15T10:00:00Z"`), "d_offset": jx.Raw(`"2026-01-15T10:00:00.5+03:00"`),
			"d_local": jx.Raw(`"2026-01-15T10:00:00"`), "d_bare": jx.Raw(`"2026-01-15"`),
			"d_slash": jx.Raw(`"01/15/2026"`), "d_text": jx.Raw(`"soon"`), "d_number": jx.Raw(`1768435200`),
		}),
	}

	// test writes: the Contact write is the operation under test: its first value of a new key makes the field and its type
	_, err := server.ContactsCreate(t.Context(), form, externalapi.ContactsCreateParams{})

	require.NoError(t, err)
	made := scoped.New(env.DB, fixtures.AcmeID).CustomField().Query().Where(customfield.KeyHasPrefix("d_")).AllX(t.Context())
	types := lo.SliceToMap(made, func(field *ent.CustomField) (string, customfieldtype.Type) { return field.Key, field.Type })
	assert.Equal(t, map[string]customfieldtype.Type{
		"d_zulu": customfieldtype.Datetime, "d_offset": customfieldtype.Datetime,
		"d_local": customfieldtype.Datetime, "d_bare": customfieldtype.Datetime,
		"d_slash": customfieldtype.String, "d_text": customfieldtype.String,
		"d_number": customfieldtype.Number,
	}, types)
}

// A moment test matches a Contact holding each ISO form, and not text or Unix seconds in the field.
// A bare date and a local time are on the day they name in every Workspace time zone (ADR 0087, ADR
// 0206), and 10:00 UTC of the 15th is on the 15th in UTC and in Tokyo, though the 15th began there at
// 15:00 UTC of the 14th. Duff's trial_ends holds zulu, bare and local ISO forms, text and Unix seconds,
// one Contact each, and so does Tokyo's, a Workspace in Asia/Tokyo.
func TestADateLeafReadsEachISOFormOnItsDay(t *testing.T) {
	const before15th = `{"kind":"customField","key":"trial_ends","test":{"kind":"moment","operator":"before","day":"2026-01-15"}}`
	const after14th = `{"kind":"customField","key":"trial_ends","test":{"kind":"moment","operator":"after","day":"2026-01-14"}}`
	for name, tc := range map[string]struct {
		email       string
		workspaceID int64
		leaf        string
		want        int32
	}{
		"before the day in UTC":      {fixtures.DuffOwnerDanEmail, fixtures.DuffID, before15th, 0},
		"after the day before, UTC":  {fixtures.DuffOwnerDanEmail, fixtures.DuffID, after14th, 3},
		"before the day in Tokyo":    {fixtures.TokyoOwnerEmail, fixtures.TokyoID, before15th, 0},
		"after the day before there": {fixtures.TokyoOwnerEmail, fixtures.TokyoID, after14th, 3},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			owner := env.SiteActor(t, tc.email)
			params := siteapi.SiteSegmentsPreviewParams{WorkspaceID: eid(tc.workspaceID)}
			form := previewForm(t, tc.leaf)

			preview, err := owner.SiteSegmentsPreview(t.Context(), form, params)

			require.NoError(t, err)
			assert.Equal(t, tc.want, preview.Count)
		})
	}
}

// Changing a field's type rewrites no stored value: Duff's text field renewal holds "soon" and an ISO
// string, and the leaf test above reads such an ISO string of a datetime field.
func TestChangingATypeRewritesNoStoredValue(t *testing.T) {
	env := testhelper.Setup(t)
	dan := env.SiteActor(t, fixtures.DuffOwnerDanEmail)
	params := siteapi.SiteCustomFieldsUpdateParams{WorkspaceID: eid(fixtures.DuffID), CustomFieldID: eid(fixtures.CustomFieldDuffRenewalID)}
	form := &siteapi.SiteUpdateCustomFieldInput{Type: siteapi.NewOptCustomFieldType(siteapi.CustomFieldTypeDatetime)}
	contacts := scoped.New(env.DB, fixtures.DuffID).Contact()
	before := asText(t, contacts.Query().Order(ent.Asc(contact.FieldID)).AllX(t.Context()))

	updated, err := dan.SiteCustomFieldsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.CustomFieldTypeDatetime, updated.Type)
	assert.Equal(t, "renewal", updated.Key)
	after := asText(t, contacts.Query().Order(ent.Asc(contact.FieldID)).AllX(t.Context()))
	assert.Equal(t, before, after)
	stored := env.Unscoped.CustomField.GetX(t.Context(), fixtures.CustomFieldDuffRenewalID)
	assert.Equal(t, customfieldtype.Datetime, stored.Type)
}

// A type change is refused while a Segment tests the field with an operator the new type does not
// take, naming it: Duff's Segment "Ends soon" tests the datetime ends_on with a date operator.
func TestChangingATypeIsRefusedWhileASegmentUsesTheField(t *testing.T) {
	env := testhelper.Setup(t)
	dan := env.SiteActor(t, fixtures.DuffOwnerDanEmail)
	params := siteapi.SiteCustomFieldsUpdateParams{WorkspaceID: eid(fixtures.DuffID), CustomFieldID: eid(fixtures.CustomFieldDuffEndsOnID)}
	form := &siteapi.SiteUpdateCustomFieldInput{Type: siteapi.NewOptCustomFieldType(siteapi.CustomFieldTypeString)}

	_, err := dan.SiteCustomFieldsUpdate(t.Context(), form, params)

	refusal := testhelper.SiteRefusal(t, err, http.StatusConflict)
	users := lo.Map(refusal.UsedBy, func(u siteapi.SiteErrorUsedBy, _ int) string { return string(u.Kind) + " " + u.Name })
	assert.Equal(t, []string{"segment Ends soon"}, users)
	stored := env.Unscoped.CustomField.GetX(t.Context(), fixtures.CustomFieldDuffEndsOnID)
	assert.Equal(t, customfieldtype.Datetime, stored.Type)
}

// A field used only with an operator every type takes changes: "Has it" tests only that has_it is there.
func TestChangingATypeIsAllowedToAFieldASegmentOnlyTestsForPresence(t *testing.T) {
	env := testhelper.Setup(t)
	dan := env.SiteActor(t, fixtures.DuffOwnerDanEmail)
	params := siteapi.SiteCustomFieldsUpdateParams{WorkspaceID: eid(fixtures.DuffID), CustomFieldID: eid(fixtures.CustomFieldDuffHasItID)}
	form := &siteapi.SiteUpdateCustomFieldInput{Type: siteapi.NewOptCustomFieldType(siteapi.CustomFieldTypeString)}

	updated, err := dan.SiteCustomFieldsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.CustomFieldTypeString, updated.Type)
	stored := env.Unscoped.CustomField.GetX(t.Context(), fixtures.CustomFieldDuffHasItID)
	assert.Equal(t, customfieldtype.String, stored.Type)
}

// An owner and an admin rename a field, and the change is in the audit log. The key never changes.
func TestAnOwnerOrAnAdminRenamesACustomField(t *testing.T) {
	for name, email := range map[string]string{"an owner": fixtures.OwnerJohnEmail, "an admin": fixtures.AdminAliceEmail} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			actor := env.SiteActor(t, email)
			params := siteapi.SiteCustomFieldsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), CustomFieldID: eid(fixtures.CustomFieldAcmePlanID)}
			form := &siteapi.SiteUpdateCustomFieldInput{Name: siteapi.NewOptName("Alias")}

			renamed, err := actor.SiteCustomFieldsUpdate(t.Context(), form, params)

			require.NoError(t, err)
			assert.Equal(t, "Alias", renamed.Name)
			assert.Equal(t, "plan", renamed.Key)
			stored := env.Unscoped.CustomField.GetX(t.Context(), fixtures.CustomFieldAcmePlanID)
			assert.Equal(t, "Alias", stored.Name)
			assert.Equal(t, "plan", stored.Key)
			entries := env.AuditEntries(t, fixtures.AcmeID, "custom_field.update")
			diffs := lo.Map(entries, func(entry *events.AuditEntry, _ int) map[string]any { return entry.Diff })
			assert.Equal(t, []map[string]any{{"name": map[string]any{"from": "Plan", "to": "Alias"}}}, diffs)
		})
	}
}

func TestAMemberCannotRenameACustomField(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	params := siteapi.SiteCustomFieldsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), CustomFieldID: eid(fixtures.CustomFieldAcmePlanID)}
	form := &siteapi.SiteUpdateCustomFieldInput{Name: siteapi.NewOptName("Alias")}

	_, err := mary.SiteCustomFieldsUpdate(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	stored := env.Unscoped.CustomField.GetX(t.Context(), fixtures.CustomFieldAcmePlanID)
	assert.Equal(t, "Plan", stored.Name)
}

// One Custom field is read with the revision its editor opens with.
func TestSiteCustomFieldGetReadsOneField(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteCustomFieldsGetParams{WorkspaceID: eid(fixtures.AcmeID), CustomFieldID: eid(fixtures.CustomFieldAcmePlanID)}

	field, err := john.SiteCustomFieldsGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, eid(fixtures.CustomFieldAcmePlanID), field.ID)
	assert.Equal(t, "plan", field.Key)
	assert.Equal(t, "Plan", field.Name)
	assert.Equal(t, siteapi.CustomFieldTypeString, field.Type)
	assert.Equal(t, siteapi.Revision(1), field.Revision)
}

func TestSiteCustomFieldGetHidesAnotherWorkspacesField(t *testing.T) {
	env := testhelper.Setup(t)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	params := siteapi.SiteCustomFieldsGetParams{WorkspaceID: eid(fixtures.GlobexID), CustomFieldID: eid(fixtures.CustomFieldAcmePlanID)}

	_, err := jane.SiteCustomFieldsGet(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}
