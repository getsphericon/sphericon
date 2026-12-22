package tags_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/tag"
	"github.com/getsphericon/sphericon/internal/domain/contacts/tags"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Fixtures (workspace 1): tag 1 "vip" on contacts 1 and 3; tag 2 "newsletter" on
// contact 1; tag 3 "unused" on nobody. Contact 2 has no tags.
func names(ts []*ent.Tag) []string {
	return lo.Map(ts, func(t *ent.Tag, _ int) string { return t.Name })
}

// everything is a page as large as any catalogue of these tests.
var everything = pagination.Params{Page: 1, PageSize: 100}

func TestListReturnsTheWorkspaceCatalogue(t *testing.T) {
	env := testhelper.Setup(t)
	acme, globex := env.DB.Scoped(fixtures.AcmeID), env.DB.Scoped(fixtures.GlobexID)
	m := tags.New()

	got, err := m.List(t.Context(), acme, "", everything)
	require.NoError(t, err)
	assert.Equal(t, []string{fixtures.TagVipName, "newsletter", "unused", fixtures.TagRenewalDueName}, names(got.Items), "ascending by id")
	assert.Equal(t, 4, got.TotalItems)

	second, err := m.List(t.Context(), acme, "", pagination.Params{Page: 2, PageSize: 3})
	require.NoError(t, err)
	assert.Equal(t, []string{fixtures.TagRenewalDueName}, names(second.Items), "a page is read in SQL, in the order of the catalogue")
	assert.Equal(t, 4, second.TotalItems)
	assert.Equal(t, 2, second.TotalPages)

	other, err := m.List(t.Context(), globex, "", everything)
	require.NoError(t, err)
	assert.Equal(t, []string{fixtures.TagGlobexName}, names(other.Items), "each workspace sees only its own tags")
}

func TestForContactListsOnlyItsTags(t *testing.T) {
	env := testhelper.Setup(t)
	acme, globex := env.DB.Scoped(fixtures.AcmeID), env.DB.Scoped(fixtures.GlobexID)
	m := tags.New()
	ctx := t.Context()

	got, err := m.ForContact(ctx, acme, fixtures.ContactAliceID, everything)
	require.NoError(t, err)
	assert.Equal(t, []string{"newsletter", fixtures.TagVipName}, names(got.Items))

	none, err := m.ForContact(ctx, acme, fixtures.ContactBobID, everything)
	require.NoError(t, err)
	assert.Empty(t, none.Items)

	_, err = m.ForContact(ctx, acme, 999999, everything)
	require.ErrorIs(t, err, tags.ErrContactNotFound)
	_, err = m.ForContact(ctx, globex, fixtures.ContactAliceID, everything)
	require.ErrorIs(t, err, tags.ErrContactNotFound, "a contact of another workspace is invisible")
}

// A name that differs from a Tag's only in case or surrounding space is that Tag: applying it
// creates nothing, and the Tag keeps the name it was first written with (tagname).
func TestANameDifferingInCaseIsTheSameTag(t *testing.T) {
	env := testhelper.Setup(t)
	acme := env.DB.Scoped(fixtures.AcmeID)
	ctx := t.Context()
	before, err := acme.Tag().Query().Order(ent.Asc(tag.FieldID)).IDs(ctx)
	require.NoError(t, err)

	var got *ent.Tag
	require.NoError(t, env.Bus.WithinTx(ctx, func(tx *ent.Client, _ events.Publisher) error {
		got, err = tags.New().EnsureIn(ctx, tx.Scoped(fixtures.AcmeID), " VIP ")
		return err
	}))

	assert.Equal(t, int64(fixtures.TagVipID), got.ID)
	assert.Equal(t, fixtures.TagVipName, got.Name)
	after, err := acme.Tag().Query().Order(ent.Asc(tag.FieldID)).IDs(ctx)
	require.NoError(t, err)
	assert.Equal(t, before, after, "no Tag is created")
}
