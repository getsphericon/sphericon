package external_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/contact"
	enttag "github.com/getsphericon/sphericon/ent/tag"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func tagNames(items []externalapi.TagResource) []string {
	return lo.Map(items, func(t externalapi.TagResource, _ int) string { return t.Name })
}

func TestExternalTagsList(t *testing.T) {
	env := testhelper.Setup(t)
	api := env.ExternalScoped(t, apitokens.ScopeContactsRead)
	params := externalapi.TagsListParams{}

	page, err := api.TagsList(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, []string{"vip", "newsletter", "unused", "renewal-due"}, tagNames(page.Items))
}

// Fixtures: Alice carries "newsletter" and "vip".
func TestExternalTagsListForContact(t *testing.T) {
	env := testhelper.Setup(t)
	api := env.ExternalScoped(t, apitokens.ScopeContactsRead)
	params := externalapi.TagsListForContactParams{ContactID: entityIDString(fixtures.ContactAliceID)}

	page, err := api.TagsListForContact(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, []string{"newsletter", "vip"}, tagNames(page.Items))
}

func TestExternalTagsListForContactRefusesAForeignContact(t *testing.T) {
	env := testhelper.Setup(t)
	api := env.ExternalScoped(t, apitokens.ScopeContactsRead)
	params := externalapi.TagsListForContactParams{ContactID: entityIDString(fixtures.ContactGlobexID)}

	_, err := api.TagsListForContact(t.Context(), params)

	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
}

// The pages of Acme's Tags, two Tags each. /api and /ui answer the same Tags in the same order for the
// same page (ADR 0342): both surfaces are held to this one table.
var acmeTagPages = map[string]struct {
	page  int32
	names []string
}{
	"first page":  {page: 1, names: []string{"vip", "newsletter"}},
	"second page": {page: 2, names: []string{"unused", "renewal-due"}},
	"past it":     {page: 3, names: []string{}},
}

func TestExternalTagsListPages(t *testing.T) {
	for name, tt := range acmeTagPages {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			api := env.ExternalScoped(t, apitokens.ScopeContactsRead)
			params := externalapi.TagsListParams{Page: externalapi.NewOptInt32(tt.page), PageSize: externalapi.NewOptInt32(2)}

			page, err := api.TagsList(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, tt.names, tagNames(page.Items))
			assert.Equal(t, int32(4), page.TotalItems)
			assert.Equal(t, int32(2), page.TotalPages)
		})
	}
}

func TestExternalTagsListPagesOfTheFrontend(t *testing.T) {
	for name, tt := range acmeTagPages {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteTagsListParams{
				WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID),
				Page:        siteapi.NewOptInt32(tt.page), PageSize: siteapi.NewOptInt32(2),
			}

			page, err := john.SiteTagsList(t.Context(), params)

			require.NoError(t, err)
			names := lo.Map(page.Items, func(t siteapi.SiteTagResource, _ int) string { return t.Name })
			assert.Equal(t, tt.names, names)
			assert.Equal(t, int32(4), page.TotalItems)
			assert.Equal(t, int32(2), page.TotalPages)
		})
	}
}

// The Tags of a Contact are in the order of the frontend too (ADR 0342).
func TestExternalContactTagsListPage(t *testing.T) {
	env := testhelper.Setup(t)
	api := env.ExternalScoped(t, apitokens.ScopeContactsRead)
	params := externalapi.TagsListForContactParams{ContactID: entityIDString(fixtures.ContactAliceID), PageSize: externalapi.NewOptInt32(1)}

	page, err := api.TagsListForContact(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, []string{"newsletter"}, tagNames(page.Items))
	assert.Equal(t, int32(2), page.TotalItems)
	assert.Equal(t, int32(2), page.TotalPages)
}

func TestExternalContactTagsListPageOfTheFrontend(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteTagsListForContactParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID),
		ContactID:   testhelper.EID[siteapi.EntityID](fixtures.ContactAliceID),
		PageSize:    siteapi.NewOptInt32(1),
	}

	page, err := john.SiteTagsListForContact(t.Context(), params)

	require.NoError(t, err)
	names := lo.Map(page.Items, func(t siteapi.SiteTagResource, _ int) string { return t.Name })
	assert.Equal(t, []string{"newsletter"}, names)
	assert.Equal(t, int32(2), page.TotalItems)
	assert.Equal(t, int32(2), page.TotalPages)
}

// The first use of a name creates the Tag and applies it.
func TestExternalTagsApplyCreatesTheTag(t *testing.T) {
	env := testhelper.Setup(t)
	api := env.ExternalScoped(t, apitokens.ScopeContactsWrite)
	params := externalapi.TagsApplyParams{ContactID: entityIDString(fixtures.ContactBobID)}
	form := &externalapi.ApplyTagInput{Name: "churn-risk"}

	tag, err := api.TagsApply(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, "churn-risk", tag.Name)
	catalogued, err := env.Unscoped.Tag.Query().Where(enttag.WorkspaceID(fixtures.AcmeID), enttag.Name("churn-risk")).OnlyID(t.Context())
	require.NoError(t, err)
	assert.Equal(t, testhelper.Key(tag.ID), catalogued)
	applied := contactTagNames(t, env, fixtures.ContactBobID)
	assert.Equal(t, []string{string(form.Name)}, applied)
}

// A Tag removed from a Contact stays in the Workspace's catalogue.
func TestExternalTagsRemove(t *testing.T) {
	env := testhelper.Setup(t)
	api := env.ExternalScoped(t, apitokens.ScopeContactsWrite)
	params := externalapi.TagsRemoveParams{
		ContactID: entityIDString(fixtures.ContactAliceID),
		TagID:     testhelper.EID[externalapi.EntityID](fixtures.TagVipID),
	}

	err := api.TagsRemove(t.Context(), params)

	require.NoError(t, err)
	kept := contactTagNames(t, env, fixtures.ContactAliceID)
	assert.Equal(t, []string{"newsletter"}, kept)
	catalogued, err := env.Unscoped.Tag.Query().Where(enttag.ID(fixtures.TagVipID)).Exist(t.Context())
	require.NoError(t, err)
	assert.True(t, catalogued)
}

// A name no path could carry is removed by the Tag's id.
func TestExternalTagsRemoveOfANameNoPathCouldCarry(t *testing.T) {
	env := testhelper.Setup(t)
	api := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.PeopleDeskID, apitokens.ScopeContactsWrite))
	params := externalapi.TagsRemoveParams{
		ContactID: entityIDString(fixtures.ContactPeopleDeskPatID),
		TagID:     testhelper.EID[externalapi.EntityID](fixtures.TagPeopleDeskOddNameID),
	}

	err := api.TagsRemove(t.Context(), params)

	require.NoError(t, err)
	kept := contactTagNames(t, env, fixtures.ContactPeopleDeskPatID)
	assert.Empty(t, kept)
}

// Removing a Tag the Contact does not carry changes nothing.
func TestExternalTagsRemoveOfATagTheContactDoesNotCarry(t *testing.T) {
	env := testhelper.Setup(t)
	api := env.ExternalScoped(t, apitokens.ScopeContactsWrite)
	params := externalapi.TagsRemoveParams{
		ContactID: entityIDString(fixtures.ContactAliceID),
		TagID:     testhelper.EID[externalapi.EntityID](fixtures.TagUnusedID),
	}

	err := api.TagsRemove(t.Context(), params)

	require.NoError(t, err)
	kept := contactTagNames(t, env, fixtures.ContactAliceID)
	assert.Equal(t, []string{"newsletter", "vip"}, kept)
}

func TestExternalTagsApplyRefusesABlankName(t *testing.T) {
	env := testhelper.Setup(t)
	api := env.ExternalScoped(t, apitokens.ScopeContactsWrite)
	params := externalapi.TagsApplyParams{ContactID: entityIDString(fixtures.ContactBobID)}
	form := &externalapi.ApplyTagInput{Name: "  "}

	_, err := api.TagsApply(t.Context(), form, params)

	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	applied := contactTagNames(t, env, fixtures.ContactBobID)
	assert.Empty(t, applied)
	catalogue := env.Unscoped.Tag.Query().Where(enttag.WorkspaceID(fixtures.AcmeID)).Order(enttag.ByName()).Select(enttag.FieldName).StringsX(t.Context())
	assert.Equal(t, []string{"newsletter", "renewal-due", "unused", "vip"}, catalogue)
}

// A refused apply creates no Tag.
func TestExternalTagsApplyRefusesAForeignContact(t *testing.T) {
	env := testhelper.Setup(t)
	api := env.ExternalScoped(t, apitokens.ScopeContactsWrite)
	params := externalapi.TagsApplyParams{ContactID: entityIDString(fixtures.ContactGlobexID)}
	form := &externalapi.ApplyTagInput{Name: "brand-new"}

	_, err := api.TagsApply(t.Context(), form, params)

	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
	created, err := env.Unscoped.Tag.Query().Where(enttag.Name(string(form.Name))).Exist(t.Context())
	require.NoError(t, err)
	assert.False(t, created)
}

// A Tag the Workspace does not hold, unknown or another Workspace's, is not found when it is
// removed from a Contact.
func TestExternalTagsRemoveOfATagOutsideTheWorkspaceIsNotFound(t *testing.T) {
	for name, id := range map[string]int64{"unknown": 999999, "of another Workspace": fixtures.TagGlobexID} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			api := env.ExternalScoped(t, apitokens.ScopeContactsWrite)
			params := externalapi.TagsRemoveParams{ContactID: entityIDString(fixtures.ContactAliceID), TagID: testhelper.EID[externalapi.EntityID](id)}

			err := api.TagsRemove(t.Context(), params)

			testhelper.ExternalRefusal(t, err, http.StatusNotFound)
			kept := contactTagNames(t, env, fixtures.ContactAliceID)
			assert.Equal(t, []string{"newsletter", "vip"}, kept)
		})
	}
}

// tagIDNamed is the id of the Workspace's Tag with the name, read through the API.
func tagIDNamed(ctx context.Context, t *testing.T, c *externalapi.Client, name string) externalapi.EntityID {
	t.Helper()
	all, err := c.TagsList(ctx, externalapi.TagsListParams{})
	require.NoError(t, err)
	tag, ok := lo.Find(all.Items, func(tag externalapi.TagResource) bool { return tag.Name == name })
	require.True(t, ok, "no Tag %q", name)
	return tag.ID
}

// contactTagNames is the stored Tags of the Contact, by name.
func contactTagNames(t *testing.T, env *testhelper.TestEnv, contactID int64) []string {
	t.Helper()
	names, err := env.Unscoped.Tag.Query().
		Where(enttag.HasContactsWith(contact.ID(contactID))).
		Order(enttag.ByName()).Select(enttag.FieldName).Strings(t.Context())
	require.NoError(t, err)
	return names
}
