package contacts_test

import (
	"encoding/json"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/customfield"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/createdvia"
	"github.com/getsphericon/sphericon/internal/vocabulary/customfieldtype"
)

func fieldType(t *testing.T, env *testhelper.TestEnv, key string) customfieldtype.Type {
	t.Helper()
	f, err := env.Unscoped.CustomField.Query().
		Where(customfield.WorkspaceID(fixtures.AcmeID), customfield.Key(key)).Only(t.Context())
	require.NoError(t, err)
	return f.Type
}

func TestUpdateReplacesCustomFieldsAndDeclaresThemTyped(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*contacts.Module](env)
	ctx := t.Context()

	c, err := m.Update(ctx, scoped.New(env.DB, fixtures.AcmeID), fixtures.ContactAliceID, contacts.UpdateInput{Origin: createdvia.Manual, Revision: new(testhelper.ContactRevisionIn(ctx, t, scoped.New(env.DB, fixtures.AcmeID), fixtures.ContactAliceID)),
		CustomFields: patch.Set(map[string]any{"vip": true, "visits": float64(3), "plan": "pro", "": "ignored"}),
	})
	require.NoError(t, err)
	assert.Equal(t, map[string]any{"vip": true, "visits": json.Number("3"), "plan": "pro"}, map[string]any(c.CustomFields), "the blank key is dropped")
	vip := fieldType(t, env, "vip")
	assert.Equal(t, customfieldtype.Bool, vip)
	visits := fieldType(t, env, "visits")
	assert.Equal(t, customfieldtype.Number, visits)
	plan := fieldType(t, env, "plan")
	assert.Equal(t, customfieldtype.String, plan)

	replaced, err := m.Update(ctx, scoped.New(env.DB, fixtures.AcmeID), fixtures.ContactAliceID, contacts.UpdateInput{Origin: createdvia.Manual, Revision: new(testhelper.ContactRevisionIn(ctx, t, scoped.New(env.DB, fixtures.AcmeID), fixtures.ContactAliceID)),
		CustomFields: patch.Set(map[string]any{"plan": "free"}),
	})
	require.NoError(t, err)
	assert.Equal(t, map[string]any{"plan": "free"}, map[string]any(replaced.CustomFields), "the given set replaces the stored one")
}

func TestUpdateClearsExplicitlyClearedAttributes(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*contacts.Module](env)
	ctx := t.Context()

	cleared, err := m.Update(ctx, scoped.New(env.DB, fixtures.StarkID), fixtures.ContactStarkFullID, contacts.UpdateInput{Origin: createdvia.Manual, Revision: new(testhelper.ContactRevisionIn(ctx, t, scoped.New(env.DB, fixtures.StarkID), fixtures.ContactStarkFullID)),
		SubjectID: patch.Clear[string](), Email: patch.Clear[string](), Phone: patch.Clear[string](),
		FirstName: patch.Clear[string](), LastName: patch.Clear[string](), TimeZone: patch.Clear[string](),
		Country: patch.Clear[string](), CustomFields: patch.Clear[map[string]any](),
	})
	require.NoError(t, err)
	assert.Nil(t, cleared.SubjectID)
	assert.Nil(t, cleared.Email)
	assert.Nil(t, cleared.Phone)
	assert.Nil(t, cleared.FirstName)
	assert.Nil(t, cleared.LastName)
	assert.Nil(t, cleared.TimeZone)
	assert.Nil(t, cleared.Country)
	assert.Empty(t, cleared.CustomFields)

	stored, err := env.Unscoped.Contact.Get(ctx, fixtures.ContactStarkFullID)
	require.NoError(t, err)
	assert.Nil(t, stored.Email, "clearing is persisted")
}

func TestCreateAndUpdateSetTheTagsAndReturnTheContactWithThem(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*contacts.Module](env)
	ctx := t.Context()
	s := scoped.New(env.DB, fixtures.AcmeID)

	// test writes: Create is the operation under test, with its tags
	creation, err := m.Create(ctx, s, createdvia.Manual, contacts.CreateInput{
		Email: new("tagged@example.com"), Tags: []string{"beta", "alpha"},
	})
	require.NoError(t, err)
	created := creation.Contact
	assert.Equal(t, []string{"alpha", "beta"}, tagNames(created), "Create returns the Contact with its tags")

	renamed, err := m.Update(ctx, s, created.ID, contacts.UpdateInput{Origin: createdvia.Manual, Revision: new(testhelper.ContactRevisionIn(ctx, t, s, created.ID)), FirstName: patch.Set("Tag")})
	require.NoError(t, err)
	assert.Equal(t, []string{"alpha", "beta"}, tagNames(renamed), "absent tags keep the tag set")

	retagged, err := m.Update(ctx, s, created.ID, contacts.UpdateInput{Origin: createdvia.Manual, Revision: new(testhelper.ContactRevisionIn(ctx, t, s, created.ID)), Tags: patch.Set([]string{"gamma"})})
	require.NoError(t, err)
	assert.Equal(t, []string{"gamma"}, tagNames(retagged), "set tags become the complete tag set")
	assert.Equal(t, "Tag", lo.FromPtr(retagged.FirstName))
}

func TestUpdateKeepsAnAliasKeySetBlank(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*contacts.Module](env)

	c, err := m.Update(t.Context(), scoped.New(env.DB, fixtures.AcmeID), fixtures.ContactAliceID,
		contacts.UpdateInput{Origin: createdvia.Manual, Revision: new(testhelper.ContactRevisionIn(t.Context(), t, scoped.New(env.DB, fixtures.AcmeID), fixtures.ContactAliceID)), Email: patch.Set("  ")})
	require.NoError(t, err)
	assert.Equal(t, fixtures.ContactAliceEmail, lo.FromPtr(c.Email).String())
}

func tagNames(c *ent.Contact) []string {
	return lo.Map(c.Edges.Tags, func(t *ent.Tag, _ int) string { return t.Name })
}

func TestUpsertEnrichesAnExistingContactFoundByAnotherKey(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*contacts.Module](env)
	ctx := t.Context()

	res, err := m.Upsert(ctx, scoped.New(env.DB, fixtures.StarkID), createdvia.Manual, contacts.UpsertInput{
		Phone: new(fixtures.ContactStarkPhoneOnlyPhone), Email: new("Filled.In@Example.com"), SubjectID: new("sub-9"),
		CustomFields: map[string]any{"tier": "gold"},
	})
	require.NoError(t, err)
	assert.False(t, res.Created)
	assert.EqualValues(t, fixtures.ContactStarkPhoneOnlyID, res.Contact.ID)
	assert.Equal(t, "filled.in@example.com", lo.FromPtr(res.Contact.Email).String(), "missing keys are filled")
	assert.Equal(t, "sub-9", lo.FromPtr(res.Contact.SubjectID))
	assert.Equal(t, "gold", res.Contact.CustomFields["tier"])

	again, err := m.Upsert(ctx, scoped.New(env.DB, fixtures.StarkID), createdvia.Manual, contacts.UpsertInput{Phone: new(fixtures.ContactStarkPhoneOnlyPhone), CustomFields: map[string]any{"visits": float64(1)}})
	require.NoError(t, err)
	assert.Equal(t, map[string]any{"tier": "gold", "visits": json.Number("1")}, map[string]any(again.Contact.CustomFields), "custom fields merge")
}

func TestUpsertIsScopedToTheWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*contacts.Module](env)

	res, err := m.Upsert(t.Context(), scoped.New(env.DB, fixtures.GlobexID), createdvia.Manual, contacts.UpsertInput{Email: new(fixtures.ContactAliceEmail)})
	require.NoError(t, err)
	assert.True(t, res.Created, "Acme's Alice is not Globex's contact")
	assert.NotEqual(t, int64(fixtures.ContactAliceID), res.Contact.ID)
	assert.EqualValues(t, fixtures.GlobexID, res.Contact.WorkspaceID)
}

func TestResolvePrefersSubjectThenEmailThenPhone(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	got, err := testhelper.Module[*contacts.Module](env).Resolve(ctx, scoped.New(env.DB, fixtures.AcmeID), contacts.AliasKeys{SubjectID: new(" user:export-subject "), Email: new(fixtures.ContactAliceEmail)})
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.EqualValues(t, fixtures.ContactExportSubjectID, got.ID, "subject_id wins over email")

	got, err = testhelper.Module[*contacts.Module](env).Resolve(ctx, scoped.New(env.DB, fixtures.AcmeID), contacts.AliasKeys{SubjectID: new("unknown"), Email: new("nobody@example.com"), Phone: new(fixtures.ContactTexterPhone)})
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.EqualValues(t, fixtures.ContactTexterID, got.ID, "falls through to the next key")

	got, err = testhelper.Module[*contacts.Module](env).Resolve(ctx, scoped.New(env.DB, fixtures.GlobexID), contacts.AliasKeys{Email: new(fixtures.ContactAliceEmail)})
	require.NoError(t, err)
	assert.Nil(t, got, "another workspace's contact does not resolve")

	got, err = testhelper.Module[*contacts.Module](env).Resolve(ctx, scoped.New(env.DB, fixtures.AcmeID), contacts.AliasKeys{})
	require.NoError(t, err)
	assert.Nil(t, got, "no key resolves nothing")
}

func TestEnsureCustomFieldsWithoutValuesDeclaresNothing(t *testing.T) {
	env := testhelper.Setup(t)
	before, err := env.Unscoped.CustomField.Query().Order(ent.Asc(customfield.FieldID)).IDs(t.Context())
	require.NoError(t, err)

	typed, err := testhelper.Module[*contacts.Module](env).EnsureCustomFields(t.Context(), scoped.New(env.DB, fixtures.AcmeID), nil)
	require.NoError(t, err)
	assert.Nil(t, typed)
	after, err := env.Unscoped.CustomField.Query().Order(ent.Asc(customfield.FieldID)).IDs(t.Context())
	require.NoError(t, err)
	assert.Equal(t, before, after, "no Custom field is declared")
}

// Keys sent beside proven ones agree when each names the same key as Resolve matches it: the
// phone as an international number, and a phone that is no number is still a key, never "not sent".
func TestAliasKeysAgreeAsResolveMatchesThem(t *testing.T) {
	proven := contacts.AliasKeys{SubjectID: new("u-1"), Email: new("bob@example.com"), Phone: new("+14155550810")}
	cases := map[string]struct {
		sent  contacts.AliasKeys
		agree bool
	}{
		"nothing sent":                {contacts.AliasKeys{}, true},
		"blank keys":                  {contacts.AliasKeys{SubjectID: new(" "), Email: new(""), Phone: new("  ")}, true},
		"the same keys written apart": {contacts.AliasKeys{SubjectID: new(" u-1 "), Email: new("Bob@Example.com"), Phone: new("+1 (415) 555-0810")}, true},
		"another email":               {contacts.AliasKeys{Email: new("alice@example.com")}, false},
		"another phone":               {contacts.AliasKeys{Phone: new("+14155550811")}, false},
		"a phone that is no number":   {contacts.AliasKeys{Phone: new("garbage")}, false},
		"a key the proof lacks":       {contacts.AliasKeys{SubjectID: new("u-1")}, true},
	}
	for name, c := range cases {
		assert.Equal(t, c.agree, c.sent.AgreeWith(proven), name)
	}
	withoutPhone := contacts.AliasKeys{Email: new("bob@example.com")}
	assert.False(t, contacts.AliasKeys{Phone: new("+14155550810")}.AgreeWith(withoutPhone), "a key asserted where the proof has none")
}
