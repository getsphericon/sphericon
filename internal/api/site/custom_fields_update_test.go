package site_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/go-faster/jx"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
)

// writeFields writes one Contact of Acme whose custom fields are the raw JSON values by key, through
// the external API: the site API declares no custom field (ADR 0415).
func writeFields(t *testing.T, api *externalapi.Client, email string, values map[string]string) {
	t.Helper()
	fields := externalapi.JSONObject{}
	for key, raw := range values {
		fields[key] = jx.Raw(raw)
	}
	// test writes: the Contact write is the operation under test: its first value of a new key makes the field and its type
	_, err := api.ContactsCreate(t.Context(), &externalapi.CreateContactInput{
		Email:        externalapi.NewOptNilEmailAddress(externalapi.EmailAddress(email)),
		CustomFields: externalapi.NewOptNilJSONObject(fields),
	}, externalapi.ContactsCreateParams{})
	require.NoError(t, err)
}

// fieldByKey is the Workspace's Custom field with the key, read from the catalogue.
func fieldByKey(t *testing.T, c *siteapi.Client, workspace siteapi.EntityID, key string) siteapi.SiteCustomFieldResource {
	t.Helper()
	list, err := c.SiteCustomFieldsList(t.Context(), siteapi.SiteCustomFieldsListParams{WorkspaceID: workspace})
	require.NoError(t, err)
	field, found := lo.Find(list.Items, func(f siteapi.SiteCustomFieldResource) bool { return f.Key == key })
	require.Truef(t, found, "no custom field %q", key)
	return field
}

func updateField(c *siteapi.Client, workspace, id siteapi.EntityID, in *siteapi.SiteUpdateCustomFieldInput) (*siteapi.SiteCustomFieldResource, error) {
	// test writes: the Custom field update is the operation under test: every caller asserts what it changes, its refusal or the revision it writes over
	return c.SiteCustomFieldsUpdate(context.Background(), in, siteapi.SiteCustomFieldsUpdateParams{WorkspaceID: workspace, CustomFieldID: id})
}

// previewDuff counts Duff's Contacts that match the leaf.
func previewDuff(t *testing.T, c *siteapi.Client, leaf string) int32 {
	t.Helper()
	return previewIn(t, c, fixtures.DuffID, leaf)
}

// previewIn is the count the Segment preview of the Workspace gives for the leaf.
func previewIn(t *testing.T, c *siteapi.Client, workspaceID int64, leaf string) int32 {
	t.Helper()
	def := testhelper.GroupOf(t, conditiontree.And, leaf)
	// test writes: the Segment preview is the operation under test: every caller asserts the count its date leaf reads in the Workspace's time zone
	res, err := c.SiteSegmentsPreview(t.Context(), &siteapi.SitePreviewSegmentInput{
		Condition: siteapi.NewOptSegmentConditionInput(testhelper.ConditionInput[siteapi.SegmentConditionInput](t, def)),
	}, siteapi.SiteSegmentsPreviewParams{WorkspaceID: testhelper.EID[siteapi.EntityID](workspaceID)})
	require.NoError(t, err)
	return res.Count
}

// A Contact write whose first value of a new key is one of the three ISO forms makes a datetime
// field; any other shape, a slash date included, infers as before.
func TestAContactWriteMakesADatetimeFieldFromAnISODate(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	writeFields(t, env.ExternalAnchor(t), "iso@example.com", map[string]string{
		"d_zulu": `"2026-01-15T10:00:00Z"`, "d_offset": `"2026-01-15T10:00:00.5+03:00"`,
		"d_local": `"2026-01-15T10:00:00"`, "d_bare": `"2026-01-15"`,
		"d_slash": `"01/15/2026"`, "d_text": `"soon"`, "d_number": `1768435200`,
	})

	want := map[string]siteapi.CustomFieldType{
		"d_zulu": siteapi.CustomFieldTypeDatetime, "d_offset": siteapi.CustomFieldTypeDatetime,
		"d_local": siteapi.CustomFieldTypeDatetime, "d_bare": siteapi.CustomFieldTypeDatetime,
		"d_slash": siteapi.CustomFieldTypeString, "d_text": siteapi.CustomFieldTypeString,
		"d_number": siteapi.CustomFieldTypeNumber,
	}
	made := lo.MapValues(want, func(_ siteapi.CustomFieldType, key string) siteapi.CustomFieldType {
		return fieldByKey(t, c, testhelper.EID[siteapi.EntityID](fixtures.AcmeID), key).Type
	})
	assert.Equal(t, want, made)
}

// A moment test matches a Contact holding each ISO form, and not text or Unix seconds in the field.
// A bare date and a local time are on the day they name in every Workspace time zone (ADR 0087, ADR
// 0206), and 10:00 UTC of the 15th is on the 15th in UTC and in Tokyo. Duff's trial_ends holds zulu,
// bare and local ISO forms, text and Unix seconds, one Contact each, and so does Tokyo's, a Workspace
// in Asia/Tokyo.
func TestADateLeafReadsEachISOFormOnItsDay(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.DuffOwnerDanEmail)
	const before15th = `{"kind":"customField","key":"trial_ends","test":{"kind":"moment","operator":"before","day":"2026-01-15"}}`
	const after14th = `{"kind":"customField","key":"trial_ends","test":{"kind":"moment","operator":"after","day":"2026-01-14"}}`

	utcBefore := previewDuff(t, c, before15th)
	utcAfter := previewDuff(t, c, after14th)
	tokyo := env.SiteActor(t, fixtures.TokyoOwnerEmail)
	tokyoBefore := previewIn(t, tokyo, fixtures.TokyoID, before15th)
	tokyoAfter := previewIn(t, tokyo, fixtures.TokyoID, after14th)

	assert.Equal(t, int32(0), utcBefore)
	assert.Equal(t, int32(3), utcAfter, "zulu, bare and local: not text, not Unix seconds")
	assert.Equal(t, int32(0), tokyoBefore)
	assert.Equal(t, int32(3), tokyoAfter, "zulu, bare and local, though the 15th began there at 15:00 UTC of the 14th")
}

// Changing a field's type to datetime makes its earlier ISO string values match the date leaves,
// and rewrites none of them. Duff's string field renewal holds "soon" and an ISO string.
func TestChangingATypeToDatetimeMakesEarlierISOStringsMatch(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.DuffOwnerDanEmail)
	field := fieldByKey(t, c, testhelper.EID[siteapi.EntityID](fixtures.DuffID), "renewal")
	require.Equal(t, siteapi.CustomFieldTypeString, field.Type)

	updated, err := updateField(c, testhelper.EID[siteapi.EntityID](fixtures.DuffID), field.ID, &siteapi.SiteUpdateCustomFieldInput{Type: siteapi.NewOptCustomFieldType(siteapi.CustomFieldTypeDatetime)})

	require.NoError(t, err)
	assert.Equal(t, siteapi.CustomFieldTypeDatetime, updated.Type)
	assert.Equal(t, field.Key, updated.Key)
	count := previewDuff(t, c, `{"kind":"customField","key":"renewal","test":{"kind":"moment","operator":"after","day":"2025-12-31"}}`)
	assert.Equal(t, int32(1), count, "the ISO string matches, the text does not")
}

// A type change is refused while a Segment tests the field with an operator the new type does not
// take, naming it; a field used only with an operator every type takes changes. Duff's Segment
// "Ends soon" tests the datetime ends_on with a date operator, "Has it" only that has_it is there.
func TestChangingATypeIsRefusedWhileASegmentUsesTheField(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.DuffOwnerDanEmail)
	toString := func(key string) (siteapi.EntityID, *siteapi.SiteUpdateCustomFieldInput) {
		field := fieldByKey(t, c, testhelper.EID[siteapi.EntityID](fixtures.DuffID), key)
		return field.ID, &siteapi.SiteUpdateCustomFieldInput{Type: siteapi.NewOptCustomFieldType(siteapi.CustomFieldTypeString)}
	}

	endsOn, in := toString("ends_on")
	_, err := updateField(c, testhelper.EID[siteapi.EntityID](fixtures.DuffID), endsOn, in)
	problem := testhelper.SiteRefusal(t, err, http.StatusConflict)
	hasIt, in := toString("has_it")
	_, err = updateField(c, testhelper.EID[siteapi.EntityID](fixtures.DuffID), hasIt, in)
	require.NoError(t, err)

	assert.Equal(t, []string{"Ends soon"}, lo.Map(problem.UsedBy, func(u siteapi.SiteErrorUsedBy, _ int) string { return u.Name }))
	assert.Equal(t, siteapi.SiteErrorUsedByKindSegment, problem.UsedBy[0].Kind)
	endsOnField := fieldByKey(t, c, testhelper.EID[siteapi.EntityID](fixtures.DuffID), "ends_on")
	assert.Equal(t, siteapi.CustomFieldTypeDatetime, endsOnField.Type, "the refused field keeps its type")
}

// A member may not update a field; an owner and an admin may. The key never changes, the name
// does, and each change is in the audit log. Acme's field is plan.
func TestOnlyOwnersAndAdminsUpdateACustomField(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	admin := env.SiteActor(t, fixtures.AdminAliceEmail)
	member := env.SiteActor(t, fixtures.MemberMaryEmail)
	field := fieldByKey(t, owner, testhelper.EID[siteapi.EntityID](fixtures.AcmeID), "plan")

	_, err := updateField(member, testhelper.EID[siteapi.EntityID](fixtures.AcmeID), field.ID, &siteapi.SiteUpdateCustomFieldInput{Name: siteapi.NewOptName("Alias")})
	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	renamed, err := updateField(admin, testhelper.EID[siteapi.EntityID](fixtures.AcmeID), field.ID, &siteapi.SiteUpdateCustomFieldInput{Name: siteapi.NewOptName("Alias")})
	require.NoError(t, err)
	final, err := updateField(owner, testhelper.EID[siteapi.EntityID](fixtures.AcmeID), field.ID, &siteapi.SiteUpdateCustomFieldInput{Name: siteapi.NewOptName("Nick")})
	require.NoError(t, err)

	assert.Equal(t, "Alias", renamed.Name)
	assert.Equal(t, "plan", renamed.Key)
	assert.Equal(t, "Nick", final.Name)
	updates := lo.Filter(testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry), func(e *events.AuditEntry, _ int) bool {
		return e.Action == "custom_field.update"
	})
	renames := lo.Map(updates, func(e *events.AuditEntry, _ int) any { return e.Diff["name"] })
	assert.Equal(t, []any{map[string]any{"from": field.Name, "to": "Alias"}, map[string]any{"from": "Alias", "to": "Nick"}}, renames)
}

// One Custom field reads back as the list shows it, with the revision its editor opens with; another
// Workspace's is a 404.
func TestSiteCustomFieldGetReadsOneField(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	field := fieldByKey(t, c, testhelper.EID[siteapi.EntityID](fixtures.AcmeID), "plan")

	got, err := c.SiteCustomFieldsGet(t.Context(), siteapi.SiteCustomFieldsGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), CustomFieldID: field.ID})
	require.NoError(t, err)
	assert.Equal(t, field, *got)

	_, err = c.SiteCustomFieldsGet(t.Context(), siteapi.SiteCustomFieldsGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.GlobexID), CustomFieldID: field.ID})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}
