package site_test

import (
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/go-faster/jx"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/emailtemplate"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
)

// Content and audience entities emit entries with a diff, a name snapshot and the User.

func TestSiteTemplatesCreateIsAudited(t *testing.T) {
	env := testhelper.Setup(t)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	params := siteapi.SiteTemplatesCreateParams{WorkspaceID: eid(fixtures.GlobexID)}
	form := fakeNewEmailTemplateForm(gofakeit.New(1))
	form.Name = "Audited template"

	created, err := jane.SiteTemplatesCreate(t.Context(), form, params)

	require.NoError(t, err)
	entry := onlyAuditEntry(t, env, fixtures.GlobexID, auditaction.TemplateCreate)
	assert.Equal(t, string(created.ID), entry.TargetID)
	assert.Equal(t, "Audited template", entry.TargetName)
	assert.Equal(t, events.ActorUser, entry.Actor.Kind)
	assert.Equal(t, testhelper.ID(fixtures.OwnerJaneID), entry.Actor.ID)
}

func TestSiteTemplatesUpdateIsAuditedWithWhatChanged(t *testing.T) {
	env := testhelper.Setup(t)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	params := siteapi.SiteTemplatesUpdateParams{WorkspaceID: eid(fixtures.GlobexID), TemplateID: eid(fixtures.TemplateGlobexID)}
	form := &siteapi.SiteUpdateTemplateInput{Subject: siteapi.NewOptString("Hello")}

	_, err := jane.SiteTemplatesUpdate(t.Context(), form, params)

	require.NoError(t, err)
	entry := onlyAuditEntry(t, env, fixtures.GlobexID, auditaction.TemplateUpdate)
	assert.Equal(t, testhelper.ID(fixtures.TemplateGlobexID), entry.TargetID)
	assert.Equal(t, map[string]any{emailtemplate.FieldSubject: events.Change("Globex", "Hello")}, entry.Diff)
}

func TestSiteTemplatesDeleteIsAudited(t *testing.T) {
	env := testhelper.Setup(t)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	params := siteapi.SiteTemplatesDeleteParams{WorkspaceID: eid(fixtures.GlobexID), TemplateID: eid(fixtures.TemplateGlobexID)}

	err := jane.SiteTemplatesDelete(t.Context(), params)

	require.NoError(t, err)
	entry := onlyAuditEntry(t, env, fixtures.GlobexID, auditaction.TemplateDelete)
	assert.Equal(t, testhelper.ID(fixtures.TemplateGlobexID), entry.TargetID)
	assert.Equal(t, "Globex template", entry.TargetName)
}

func TestSiteSegmentsCreateIsAudited(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteSegmentsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeNewSegmentForm(t, gofakeit.New(1))
	form.Name = "Audited segment"

	created, err := john.SiteSegmentsCreate(t.Context(), form, params)

	require.NoError(t, err)
	entry := onlyAuditEntry(t, env, fixtures.AcmeID, auditaction.SegmentCreate)
	assert.Equal(t, string(created.ID), entry.TargetID)
	assert.Equal(t, "Audited segment", entry.TargetName)
}

// A Contact entry holds the id and the names of changed fields, never a value.

func TestSiteContactsCreateIsAuditedByFieldNamesOnly(t *testing.T) {
	env := testhelper.Setup(t)
	mel := env.SiteActor(t, fixtures.VehementMemberMelEmail)
	params := siteapi.SiteContactsCreateParams{WorkspaceID: eid(fixtures.VehementID)}
	form := fakeNewContactForm(gofakeit.New(1))
	form.Email = siteapi.NewOptString("leak.check@example.org")
	form.FirstName = siteapi.NewOptString("Leakyname")

	created, err := mel.SiteContactsCreate(t.Context(), form, params)

	require.NoError(t, err)
	entry := onlyAuditEntry(t, env, fixtures.VehementID, auditaction.ContactCreate)
	assert.Equal(t, string(created.ID), entry.TargetID)
	assert.Empty(t, entry.TargetName)
	// A creation names every field of the Contact, set or not.
	assert.Equal(t, changedFields(
		contact.FieldAvatar, contact.FieldBirthday, contact.FieldCity, contact.FieldCountry, "created_via",
		contact.FieldCustomFields, contact.FieldEmail, contact.FieldEmailVerifiedAt, contact.FieldEmailVerifiedCaptured, contact.FieldEmailVerifiedConnectionID,
		contact.FieldEmailVerifiedVia, contact.FieldFirstName, contact.FieldLastName, contact.FieldLocale, contact.FieldPhone,
		contact.FieldSubjectID, contact.FieldTimeZone, contact.FieldUserConsentAppliedAt, contact.FieldUserID,
	), entry.Diff)
	log := auditedText(t, env)
	assert.NotContains(t, log, "example.org")
	assert.NotContains(t, log, "Leakyname")
}

// changedFields is the diff of an entry that says which fields changed and not what they hold.
func changedFields(names ...string) map[string]any {
	return lo.SliceToMap(names, func(name string) (string, any) { return name, "changed" })
}

// The site API writes no custom fields (ADR 0203): the external API does.
func TestContactsUpdateIsAuditedByFieldNamesOnly(t *testing.T) {
	for name, tc := range map[string]struct {
		form *externalapi.UpdateContactInput
		diff map[string]any
	}{
		"a last name":    {&externalapi.UpdateContactInput{LastName: externalapi.NewOptNilContactName("leak-value")}, map[string]any{"last_name": "changed"}},
		"a custom field": {&externalapi.UpdateContactInput{CustomFields: externalapi.NewOptNilJSONObject(externalapi.JSONObject{"plan": jx.Raw(`"leak-value"`)})}, map[string]any{"custom_fields": "changed"}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			mel := env.ExternalWithToken(t, melsToken)
			revision := env.ContactRevision(t.Context(), t, fixtures.ContactVehementVicID)
			params := externalapi.ContactsUpdateParams{ContactID: testhelper.EID[externalapi.EntityID](fixtures.ContactVehementVicID), IfMatch: testhelper.ETag(revision)}

			// test writes: the edit through the external API is the operation under test: its entry is asserted
			_, err := mel.ContactsUpdate(t.Context(), tc.form, params)

			require.NoError(t, err)
			entry := onlyAuditEntry(t, env, fixtures.VehementID, auditaction.ContactUpdate)
			assert.Equal(t, testhelper.ID(fixtures.ContactVehementVicID), entry.TargetID)
			assert.Empty(t, entry.TargetName)
			assert.Equal(t, tc.diff, entry.Diff)
			log := auditedText(t, env)
			assert.NotContains(t, log, "leak-value")
		})
	}
}

func TestSiteContactsUpdateIsAuditedByFieldNamesOnly(t *testing.T) {
	env := testhelper.Setup(t)
	mel := env.SiteActor(t, fixtures.VehementMemberMelEmail)
	params := siteapi.SiteContactsUpdateParams{WorkspaceID: eid(fixtures.VehementID), ContactID: eid(fixtures.ContactVehementVicID)}
	form := fakeContactForm(gofakeit.New(1))
	form.LastName = "Lastleak"

	_, err := mel.SiteContactsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	entry := onlyAuditEntry(t, env, fixtures.VehementID, auditaction.ContactUpdate)
	assert.Equal(t, testhelper.ID(fixtures.ContactVehementVicID), entry.TargetID)
	assert.Empty(t, entry.TargetName)
	assert.Equal(t, changedFields(
		contact.FieldEmail, contact.FieldFirstName, contact.FieldLastName, contact.FieldCity, contact.FieldTimeZone,
		contact.FieldCountry, contact.FieldBirthday,
	), entry.Diff)
	log := auditedText(t, env)
	assert.NotContains(t, log, "Lastleak")
	assert.NotContains(t, log, fixtures.ContactVehementVicEmail)
}

func TestSiteContactsDeleteIsAuditedWithoutTheContactsData(t *testing.T) {
	env := testhelper.Setup(t)
	ada := env.SiteActor(t, fixtures.VehementAdminAdaEmail)
	params := siteapi.SiteContactsDeleteParams{WorkspaceID: eid(fixtures.VehementID), ContactID: eid(fixtures.ContactVehementVicID)}

	err := ada.SiteContactsDelete(t.Context(), params)

	require.NoError(t, err)
	entry := onlyAuditEntry(t, env, fixtures.VehementID, auditaction.ContactDelete)
	assert.Equal(t, testhelper.ID(fixtures.ContactVehementVicID), entry.TargetID)
	assert.Empty(t, entry.TargetName)
	log := auditedText(t, env)
	assert.NotContains(t, log, fixtures.ContactVehementVicEmail)
	assert.NotContains(t, log, `"Vic"`)
}
