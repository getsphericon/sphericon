package contacts_test

import (
	"testing"

	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/vocabulary/createdvia"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/tag"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/contacts/tags"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Fixtures (workspace 1): tag 1 "vip" on contacts 1 and 3; tag 2 "newsletter" on
// contact 1; tag 3 "unused" on nobody. Contact 2 has no tags.
// allTags is a page as large as any catalogue of these tests.
var allTags = pagination.Params{Page: 1, PageSize: 100}

func catalogueNames(ts []*ent.Tag) []string {
	return lo.Map(ts, func(t *ent.Tag, _ int) string { return t.Name })
}

func TestApplyAutoCreatesOnFirstUseAndIsIdempotent(t *testing.T) {
	env := testhelper.Setup(t)
	acme := scoped.New(env.DB, fixtures.AcmeID)
	m, c := testhelper.Module[*tags.Module](env), testhelper.Module[*contacts.Module](env)
	ctx := t.Context()

	got, err := c.ApplyTag(ctx, acme, fixtures.ContactBobID, "  churn-risk ")
	require.NoError(t, err)
	assert.Equal(t, "churn-risk", got.Name, "names are trimmed")

	again, err := c.ApplyTag(ctx, acme, fixtures.ContactBobID, "churn-risk")
	require.NoError(t, err)
	assert.Equal(t, got.ID, again.ID, "applying twice reuses the one Tag")

	created, err := env.Unscoped.Tag.Query().Where(tag.WorkspaceID(fixtures.AcmeID), tag.Name("churn-risk")).Only(ctx)
	require.NoError(t, err, "one Tag of the name is created")
	assert.Equal(t, got.ID, created.ID)

	has, err := m.ForContact(ctx, acme, fixtures.ContactBobID, allTags)
	require.NoError(t, err)
	assert.Equal(t, []string{"churn-risk"}, catalogueNames(has.Items))

	// An existing Tag is reused, not duplicated.
	vip, err := c.ApplyTag(ctx, acme, fixtures.ContactBobID, fixtures.TagVipName)
	require.NoError(t, err)
	assert.Equal(t, int64(fixtures.TagVipID), vip.ID)
}

func TestApplyRejectsBlankNameAndUnknownContact(t *testing.T) {
	env := testhelper.Setup(t)
	acme, globex := scoped.New(env.DB, fixtures.AcmeID), scoped.New(env.DB, fixtures.GlobexID)
	c := testhelper.Module[*contacts.Module](env)
	ctx := t.Context()

	_, err := c.ApplyTag(ctx, acme, fixtures.ContactAliceID, "   ")
	require.ErrorIs(t, err, validation.ErrNameBlank)

	_, err = c.ApplyTag(ctx, acme, 999999, "x")
	require.ErrorIs(t, err, contacts.ErrNotFound)
	_, err = c.ApplyTag(ctx, globex, fixtures.ContactAliceID, "x")
	require.ErrorIs(t, err, contacts.ErrNotFound)

	made, err := env.Unscoped.Tag.Query().Where(tag.Name("x")).IDs(ctx)
	require.NoError(t, err)
	assert.Empty(t, made, "a failed apply creates no Tag")
}

func TestRemoveDetachesAndKeepsTheTag(t *testing.T) {
	env := testhelper.Setup(t)
	acme, globex := scoped.New(env.DB, fixtures.AcmeID), scoped.New(env.DB, fixtures.GlobexID)
	m, c := testhelper.Module[*tags.Module](env), testhelper.Module[*contacts.Module](env)
	ctx := t.Context()

	require.NoError(t, c.RemoveTag(ctx, acme, fixtures.ContactAliceID, fixtures.TagVipName))
	got, err := m.ForContact(ctx, acme, fixtures.ContactAliceID, allTags)
	require.NoError(t, err)
	assert.Equal(t, []string{"newsletter"}, catalogueNames(got.Items))

	// The Tag stays in the catalogue, and contact 3 keeps it.
	exists, err := env.Unscoped.Tag.Query().Where(tag.Name(fixtures.TagVipName)).Exist(ctx)
	require.NoError(t, err)
	assert.True(t, exists)
	c3, err := m.ForContact(ctx, acme, fixtures.ContactCarolID, allTags)
	require.NoError(t, err)
	assert.Equal(t, []string{fixtures.TagVipName}, catalogueNames(c3.Items))

	// Idempotent: removing an absent or unknown tag succeeds.
	require.NoError(t, c.RemoveTag(ctx, acme, fixtures.ContactAliceID, fixtures.TagVipName))
	require.NoError(t, c.RemoveTag(ctx, acme, fixtures.ContactAliceID, "never-existed"))

	require.ErrorIs(t, c.RemoveTag(ctx, acme, 999999, fixtures.TagVipName), contacts.ErrNotFound)
	require.ErrorIs(t, c.RemoveTag(ctx, globex, fixtures.ContactCarolID, fixtures.TagVipName), contacts.ErrNotFound)
}

func TestSetMakesTheNamedTagsTheContactsCompleteSet(t *testing.T) {
	env := testhelper.Setup(t)
	acme := scoped.New(env.DB, fixtures.AcmeID)
	m := tags.New()
	ctx := t.Context()
	set := func(contactID int64, names []string) error {
		_, err := testhelper.Module[*contacts.Module](env).Update(ctx, acme, contactID, contacts.UpdateInput{Origin: createdvia.Manual, Tags: patch.Set(names)})
		return err
	}

	// Alice has vip and newsletter: keep vip, drop newsletter, create a new tag; blank and repeated names change nothing.
	require.NoError(t, set(fixtures.ContactAliceID, []string{fixtures.TagVipName, " fresh ", "fresh", " "}))
	got, err := m.ForContact(ctx, acme, fixtures.ContactAliceID, allTags)
	require.NoError(t, err)
	assert.Equal(t, []string{"fresh", fixtures.TagVipName}, catalogueNames(got.Items))

	// A held Tag named in another case is kept, and two names of one Tag apply it once (tagname).
	require.NoError(t, set(fixtures.ContactAliceID, []string{"VIP", "vip", "Fresh"}))
	got, err = m.ForContact(ctx, acme, fixtures.ContactAliceID, allTags)
	require.NoError(t, err)
	assert.Equal(t, []string{"fresh", fixtures.TagVipName}, catalogueNames(got.Items))

	require.NoError(t, set(fixtures.ContactAliceID, []string{}))
	got, err = m.ForContact(ctx, acme, fixtures.ContactAliceID, allTags)
	require.NoError(t, err)
	assert.Empty(t, got.Items)

	require.ErrorIs(t, set(999999, []string{"x"}), contacts.ErrNotFound)
}

func TestForeignContactIsRefusedOnEveryOperation(t *testing.T) {
	env := testhelper.Setup(t)
	acme, globex := scoped.New(env.DB, fixtures.AcmeID), scoped.New(env.DB, fixtures.GlobexID)
	m, c := testhelper.Module[*tags.Module](env), testhelper.Module[*contacts.Module](env)
	ctx := t.Context()

	_, err := c.ApplyTag(ctx, acme, fixtures.ContactGlobexID, "vip")
	require.ErrorIs(t, err, contacts.ErrNotFound)
	_, err = m.ForContact(ctx, acme, fixtures.ContactGlobexID, allTags)
	require.ErrorIs(t, err, tags.ErrContactNotFound)
	require.ErrorIs(t, c.RemoveTag(ctx, acme, fixtures.ContactGlobexID, fixtures.TagGlobexName), contacts.ErrNotFound)

	// The foreign contact was left untouched.
	got, err := m.ForContact(ctx, globex, fixtures.ContactGlobexID, allTags)
	require.NoError(t, err)
	assert.Empty(t, got.Items)
}

// Applying to a contact of another workspace is refused inside the transaction and
// rolls back: the tag is not auto-created.
func TestApplyToAnotherWorkspacesContactCreatesNoTag(t *testing.T) {
	env := testhelper.Setup(t)
	m, c := testhelper.Module[*tags.Module](env), testhelper.Module[*contacts.Module](env)
	ctx := t.Context()
	otherWsID := scoped.New(env.DB, fixtures.GlobexID)

	_, err := c.ApplyTag(ctx, otherWsID, fixtures.ContactAliceID, "sneaky")
	require.ErrorIs(t, err, contacts.ErrNotFound)

	got, err := m.List(ctx, otherWsID, "", allTags)
	require.NoError(t, err)
	for _, tg := range got.Items {
		assert.NotEqual(t, "sneaky", tg.Name)
	}
	err = c.RemoveTag(ctx, otherWsID, fixtures.ContactAliceID, fixtures.TagVipName)
	assert.ErrorIs(t, err, contacts.ErrNotFound)
}
