package contacts_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/createdvia"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// Fixtures: workspace Acme owns contacts Alice and Bob. No other workspace owns them.

func createdEvents(t *testing.T, env *testhelper.TestEnv, contactID int64) []testhelper.QueuedMessage {
	t.Helper()
	return env.QueuedMatching(t, systemevent.ContactCreated, map[string]any{"contactId": contactID})
}

func TestCreatePersistsAndPublishesContactCreated(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*contacts.Module](env)

	// test writes: Create is the operation under test: it stores the Contact with a normalized email and publishes contact.created
	out, err := m.Create(t.Context(), scoped.New(env.DB, fixtures.AcmeID), createdvia.Manual, contacts.CreateInput{
		Email:        new("  New.Person@Example.com "),
		FirstName:    new("New"),
		CustomFields: map[string]any{"plan": "pro"},
	})
	require.NoError(t, err)

	c := out.Contact
	assert.Equal(t, "new.person@example.com", lo.FromPtr(c.Email).String(), "email alias key is normalized")
	assert.Equal(t, "New", lo.FromPtr(c.FirstName))
	assert.Equal(t, "pro", c.CustomFields["plan"])
	// contact.created published once, in the same transaction.
	env.QueuedOne(t, systemevent.ContactCreated, map[string]any{"contactId": c.ID})
}

// A create warns of a likely typo of the domain and of nothing else (ADR 0238): ADR 0117's
// disposable and role traits are the intake's. The address is stored uncorrected.
func TestCreateWarnsOfALikelyTypoAndOfNoOtherTrait(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*contacts.Module](env)
	create := func(email string) contacts.Creation {
		t.Helper()
		// test writes: Create is the operation under test
		out, err := m.Create(t.Context(), scoped.New(env.DB, fixtures.AcmeID), createdvia.Manual, contacts.CreateInput{Email: &email})
		require.NoError(t, err)
		return out
	}

	// gmial.com is on the disposable list as well, and info@ is a role's.
	typo := create("Info@gmial.com")
	disposable := create("sales@mailinator.com")

	assert.Equal(t, []contacts.Warning{contacts.WarningEmailTypo}, typo.Warnings)
	assert.Equal(t, "info@gmail.com", typo.SuggestedEmail)
	stored := lo.FromPtr(typo.Contact.Email).String()
	assert.Equal(t, "info@gmial.com", stored)
	assert.Empty(t, disposable.Warnings)
	assert.Empty(t, disposable.SuggestedEmail)
}

func TestCreateConflictOnAliasKey(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*contacts.Module](env)

	// Case and whitespace do not make a different email.
	// test writes: the refused Create is the operation under test
	_, err := m.Create(t.Context(), scoped.New(env.DB, fixtures.AcmeID), createdvia.Manual, contacts.CreateInput{Email: new(" ALICE@example.com ")})
	require.ErrorIs(t, err, contacts.ErrEmailTaken)
	assert.Equal(t, contacts.FieldEmail, contacts.ErrEmailTaken.Field())
	assert.Equal(t, "email already exists", contacts.ErrEmailTaken.Message())
}

func TestCreateConflictOnPhone(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*contacts.Module](env)

	// test writes: the refused Create is the operation under test
	_, err := m.Create(t.Context(), scoped.New(env.DB, fixtures.AcmeID), createdvia.Manual, contacts.CreateInput{Phone: new(fixtures.ContactTexterPhone)})
	require.ErrorIs(t, err, contacts.ErrPhoneTaken)
}

func TestCreateConflictOnSubjectID(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*contacts.Module](env)

	// test writes: the refused Create is the operation under test
	_, err := m.Create(t.Context(), scoped.New(env.DB, fixtures.AcmeID), createdvia.Manual, contacts.CreateInput{SubjectID: new("job-anon")})
	require.ErrorIs(t, err, contacts.ErrSubjectIDTaken)
}

func TestUpdateChangesOnlyGivenAttributes(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*contacts.Module](env)

	c, err := m.Update(t.Context(), scoped.New(env.DB, fixtures.AcmeID), fixtures.ContactAliceID, contacts.UpdateInput{Origin: createdvia.Manual, Revision: new(testhelper.ContactRevisionIn(t.Context(), t, scoped.New(env.DB, fixtures.AcmeID), fixtures.ContactAliceID)), LastName: patch.Set("Jones")})
	require.NoError(t, err)
	assert.Equal(t, "Jones", lo.FromPtr(c.LastName))
	assert.Equal(t, "Alice", lo.FromPtr(c.FirstName), "untouched attribute stays")
	assert.Equal(t, fixtures.ContactAliceEmail, lo.FromPtr(c.Email).String())
	created := createdEvents(t, env, fixtures.ContactAliceID)
	assert.Empty(t, created, "an update is not a creation")
}

func TestUpdateNotFoundAcrossWorkspaces(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*contacts.Module](env)

	_, err := m.Update(t.Context(), scoped.New(env.DB, fixtures.AcmeID), 999999, contacts.UpdateInput{Origin: createdvia.Manual, Revision: new(testhelper.ContactRevisionIn(t.Context(), t, scoped.New(env.DB, fixtures.AcmeID), 999999))})
	require.ErrorIs(t, err, contacts.ErrNotFound)

	_, err = m.Update(t.Context(), scoped.New(env.DB, fixtures.GlobexID), fixtures.ContactAliceID, contacts.UpdateInput{Origin: createdvia.Manual, Revision: new(testhelper.ContactRevisionIn(t.Context(), t, scoped.New(env.DB, fixtures.GlobexID), fixtures.ContactAliceID)), LastName: patch.Set("X")})
	assert.ErrorIs(t, err, contacts.ErrNotFound, "another workspace cannot touch the contact")
}

func TestUpdateConflict(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*contacts.Module](env)

	_, err := m.Update(t.Context(), scoped.New(env.DB, fixtures.AcmeID), fixtures.ContactAliceID, contacts.UpdateInput{Origin: createdvia.Manual, Revision: new(testhelper.ContactRevisionIn(t.Context(), t, scoped.New(env.DB, fixtures.AcmeID), fixtures.ContactAliceID)), Email: patch.Set(fixtures.ContactBobEmail)})
	require.ErrorIs(t, err, contacts.ErrEmailTaken)
}

func TestUpsertResolvesExistingContactByAliasKey(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*contacts.Module](env)

	res, err := m.Upsert(t.Context(), scoped.New(env.DB, fixtures.AcmeID), createdvia.Manual, contacts.UpsertInput{
		Email:        new("Alice@example.com"),
		Phone:        new("+14155550116"),
		FirstName:    patch.Set("Alicia"),
		CustomFields: map[string]any{"plan": "team"},
	})
	require.NoError(t, err)
	assert.False(t, res.Created)
	assert.Equal(t, int64(fixtures.ContactAliceID), res.Contact.ID)
	assert.Equal(t, "+14155550116", lo.FromPtr(res.Contact.Phone), "a missing alias key is filled in")
	assert.Equal(t, "team", res.Contact.CustomFields["plan"])
	assert.Equal(t, "Alicia", lo.FromPtr(res.Contact.FirstName), "an asserted attribute overwrites the stored one")
	created := createdEvents(t, env, fixtures.ContactAliceID)
	assert.Empty(t, created)

	// The newly added phone now resolves the same contact.
	again, err := m.Upsert(t.Context(), scoped.New(env.DB, fixtures.AcmeID), createdvia.Manual, contacts.UpsertInput{Phone: new("+14155550116")})
	require.NoError(t, err)
	assert.Equal(t, int64(fixtures.ContactAliceID), again.Contact.ID)
}

func TestUpsertCreatesAndPublishesOnce(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*contacts.Module](env)

	res, err := m.Upsert(t.Context(), scoped.New(env.DB, fixtures.AcmeID), createdvia.Manual, contacts.UpsertInput{SubjectID: new("user-77"), Email: new("u77@example.com")})
	require.NoError(t, err)
	assert.True(t, res.Created)
	env.QueuedOne(t, systemevent.ContactCreated, map[string]any{"contactId": res.Contact.ID})

	again, err := m.Upsert(t.Context(), scoped.New(env.DB, fixtures.AcmeID), createdvia.Manual, contacts.UpsertInput{SubjectID: new("user-77")})
	require.NoError(t, err)
	assert.False(t, again.Created)
	assert.Equal(t, res.Contact.ID, again.Contact.ID)
	// Still published once.
	env.QueuedOne(t, systemevent.ContactCreated, map[string]any{"contactId": res.Contact.ID})
}

func TestUpsertRequiresAnAliasKey(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*contacts.Module](env)

	_, err := m.Upsert(t.Context(), scoped.New(env.DB, fixtures.AcmeID), createdvia.Manual, contacts.UpsertInput{FirstName: patch.Set("Nobody"), Email: new("  ")})
	assert.ErrorIs(t, err, contacts.ErrIdentityRequired)
}

func TestUpsertDoesNotResolveAnotherWorkspacesContact(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*contacts.Module](env)

	res, err := m.Upsert(t.Context(), scoped.New(env.DB, fixtures.GlobexID), createdvia.Manual, contacts.UpsertInput{Email: new(fixtures.ContactAliceEmail)})
	require.NoError(t, err)
	assert.True(t, res.Created, "Alice's email is free in Globex, so a new contact is made")
	assert.NotEqual(t, int64(fixtures.ContactAliceID), res.Contact.ID)
	assert.Equal(t, int64(fixtures.GlobexID), res.Contact.WorkspaceID)

	found, err := testhelper.Module[*contacts.Module](env).Resolve(t.Context(), scoped.New(env.DB, fixtures.GlobexID), contacts.AliasKeys{Email: new(fixtures.ContactBobEmail)})
	require.NoError(t, err)
	assert.Nil(t, found, "an Acme contact is invisible to a Globex-scoped resolve")
}

func TestResolveIDFindsExistingContactsOnly(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	id, err := testhelper.Module[*contacts.Module](env).ResolveID(ctx, scoped.New(env.DB, fixtures.AcmeID), contacts.AliasKeys{Email: new(fixtures.ContactAliceEmail)})
	require.NoError(t, err)
	assert.EqualValues(t, fixtures.ContactAliceID, id)

	id, err = testhelper.Module[*contacts.Module](env).ResolveID(ctx, scoped.New(env.DB, fixtures.AcmeID), contacts.AliasKeys{Email: new("nobody@example.com")})
	require.NoError(t, err)
	assert.Zero(t, id, "never creates")

	id, err = testhelper.Module[*contacts.Module](env).ResolveID(ctx, scoped.New(env.DB, fixtures.GlobexID), contacts.AliasKeys{Email: new(fixtures.ContactAliceEmail)})
	require.NoError(t, err)
	assert.Zero(t, id, "another workspace's contact is not resolved")
}
