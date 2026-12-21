package external_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func tagNames(items []externalapi.TagResource) []string {
	return lo.Map(items, func(t externalapi.TagResource, _ int) string { return t.Name })
}

// Fixtures: tag "vip" on contacts 1 and 3, "newsletter" on contact 1, "unused" on
// nobody; contact 2 has none.
func TestExternalTagsListAndPerContact(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsRead)
	ctx := t.Context()

	listed, err := c.TagsList(ctx, externalapi.TagsListParams{})
	require.NoError(t, err)
	assert.ElementsMatch(t, []string{"newsletter", "renewal-due", "unused", "vip"}, tagNames(listed.Items))

	contactTags, err := c.TagsListForContact(ctx, externalapi.TagsListForContactParams{ContactID: entityIDString(fixtures.ContactAliceID)})
	require.NoError(t, err)
	assert.ElementsMatch(t, []string{"newsletter", "vip"}, tagNames(contactTags.Items))

	_, err = c.TagsListForContact(ctx, externalapi.TagsListForContactParams{ContactID: entityIDString(999999)})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
}

// /api and /site answer the same Tags in the same order for the same page (ADR 0342): both read the
// module's one list.
func TestExternalTagsListIsInTheOrderOfTheConsole(t *testing.T) {
	env := testhelper.Setup(t)
	api := env.ExternalScoped(t, apitokens.ScopeContactsRead)
	console := env.SiteActor(t, fixtures.OwnerJohnEmail)

	for _, page := range []int32{1, 2, 3} {
		fromAPI, err := api.TagsList(t.Context(), externalapi.TagsListParams{Page: externalapi.NewOptInt32(page), PageSize: externalapi.NewOptInt32(2)})
		require.NoError(t, err)
		fromConsole, err := console.SiteTagsList(t.Context(), siteapi.SiteTagsListParams{
			WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID),
			Page:        siteapi.NewOptInt32(page), PageSize: siteapi.NewOptInt32(2),
		})
		require.NoError(t, err)

		assert.Equal(t, tagNames(fromAPI.Items), lo.Map(fromConsole.Items, func(t siteapi.SiteTagResource, _ int) string { return t.Name }), "page %d", page)
		assert.Equal(t, int(fromConsole.TotalItems), int(fromAPI.TotalItems))
		assert.Equal(t, int(fromConsole.TotalPages), int(fromAPI.TotalPages))
	}
}

// The Tags of a Contact are in the order of the console too (ADR 0342): both read the module's one list.
func TestExternalContactTagsListIsInTheOrderOfTheConsole(t *testing.T) {
	env := testhelper.Setup(t)
	api := env.ExternalScoped(t, apitokens.ScopeContactsRead)
	console := env.SiteActor(t, fixtures.OwnerJohnEmail)

	fromAPI, err := api.TagsListForContact(t.Context(), externalapi.TagsListForContactParams{ContactID: entityIDString(fixtures.ContactAliceID), PageSize: externalapi.NewOptInt32(1)})
	require.NoError(t, err)
	fromConsole, err := console.SiteTagsListForContact(t.Context(), siteapi.SiteTagsListForContactParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), ContactID: testhelper.EID[siteapi.EntityID](fixtures.ContactAliceID), PageSize: siteapi.NewOptInt32(1),
	})
	require.NoError(t, err)

	assert.Equal(t, tagNames(fromAPI.Items), lo.Map(fromConsole.Items, func(t siteapi.SiteTagResource, _ int) string { return t.Name }))
	assert.Equal(t, int(fromConsole.TotalItems), int(fromAPI.TotalItems))
	assert.Equal(t, int(fromConsole.TotalPages), int(fromAPI.TotalPages))
}

func TestExternalTagsApplyAndRemove(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsRead, apitokens.ScopeContactsWrite)
	ctx := t.Context()

	// First use creates the Tag and applies it.
	tag, err := c.TagsApply(ctx, &externalapi.ApplyTagInput{Name: "churn-risk"}, externalapi.TagsApplyParams{ContactID: entityIDString(fixtures.ContactBobID)})
	require.NoError(t, err)
	assert.Equal(t, "churn-risk", tag.Name)

	mine, err := c.TagsListForContact(ctx, externalapi.TagsListForContactParams{ContactID: entityIDString(fixtures.ContactBobID)})
	require.NoError(t, err)
	assert.Equal(t, []string{"churn-risk"}, tagNames(mine.Items))

	// The new Tag is in the workspace catalogue.
	all, err := c.TagsList(ctx, externalapi.TagsListParams{})
	require.NoError(t, err)
	assert.Contains(t, tagNames(all.Items), "churn-risk")

	// Removed by the Tag's id, the Tag leaves the Contact and stays in the catalogue.
	err = c.TagsRemove(ctx, externalapi.TagsRemoveParams{ContactID: entityIDString(fixtures.ContactBobID), TagID: tag.ID})
	require.NoError(t, err)

	mine, err = c.TagsListForContact(ctx, externalapi.TagsListForContactParams{ContactID: entityIDString(fixtures.ContactBobID)})
	require.NoError(t, err)
	assert.Empty(t, mine.Items)
	all, err = c.TagsList(ctx, externalapi.TagsListParams{})
	require.NoError(t, err)
	assert.Contains(t, tagNames(all.Items), "churn-risk", "removing a Tag from a Contact keeps it in the Workspace")

	// A name no path could carry is still removed by its id.
	odd, err := c.TagsApply(ctx, &externalapi.ApplyTagInput{Name: "plan / pro?"}, externalapi.TagsApplyParams{ContactID: entityIDString(fixtures.ContactBobID)})
	require.NoError(t, err)
	err = c.TagsRemove(ctx, externalapi.TagsRemoveParams{ContactID: entityIDString(fixtures.ContactBobID), TagID: odd.ID})
	require.NoError(t, err)
	mine, err = c.TagsListForContact(ctx, externalapi.TagsListForContactParams{ContactID: entityIDString(fixtures.ContactBobID)})
	require.NoError(t, err)
	assert.Empty(t, mine.Items)

	// Removing a Tag the Contact does not have changes nothing.
	err = c.TagsRemove(ctx, externalapi.TagsRemoveParams{ContactID: entityIDString(fixtures.ContactBobID), TagID: tag.ID})
	require.NoError(t, err)

	// Unknown contact and blank name.
	_, err = c.TagsApply(ctx, &externalapi.ApplyTagInput{Name: "x"}, externalapi.TagsApplyParams{ContactID: entityIDString(999999)})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
	_, err = c.TagsApply(ctx, &externalapi.ApplyTagInput{Name: "  "}, externalapi.TagsApplyParams{ContactID: entityIDString(fixtures.ContactBobID)})
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
}

func TestExternalTagsRequireScopes(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	readOnly := env.ExternalScoped(t, apitokens.ScopeContactsRead)
	_, err := readOnly.TagsApply(ctx, &externalapi.ApplyTagInput{Name: "x"}, externalapi.TagsApplyParams{ContactID: entityIDString(fixtures.ContactAliceID)})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	err = readOnly.TagsRemove(ctx, externalapi.TagsRemoveParams{ContactID: entityIDString(fixtures.ContactAliceID), TagID: tagIDNamed(ctx, t, readOnly, "vip")})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)

	writeOnly := env.ExternalScoped(t, apitokens.ScopeContactsWrite)
	_, err = writeOnly.TagsList(ctx, externalapi.TagsListParams{})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
}

func TestExternalTagsApplyRefusesAForeignContact(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsRead, apitokens.ScopeContactsWrite)
	ctx := t.Context()

	_, err := c.TagsApply(ctx, &externalapi.ApplyTagInput{Name: "brand-new"}, externalapi.TagsApplyParams{ContactID: entityIDString(fixtures.ContactGlobexID)})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)

	all, err := c.TagsList(ctx, externalapi.TagsListParams{})
	require.NoError(t, err)
	assert.NotContains(t, tagNames(all.Items), "brand-new", "a refused apply creates no Tag")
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

// A Tag the Workspace does not hold, unknown or another Workspace's, is not found when it is
// removed from a Contact.
func TestExternalTagsRemoveOfATagOutsideTheWorkspaceIsNotFound(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeContactsRead, apitokens.ScopeContactsWrite)
	foreign := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.GlobexID, apitokens.ScopeContactsRead, apitokens.ScopeContactsWrite))
	globexTag, err := foreign.TagsApply(ctx, &externalapi.ApplyTagInput{Name: "globex-only"}, externalapi.TagsApplyParams{ContactID: entityIDString(fixtures.ContactGlobexID)})
	require.NoError(t, err)

	for name, id := range map[string]externalapi.EntityID{"unknown": testhelper.EID[externalapi.EntityID](999999), "foreign": globexTag.ID} {
		t.Run(name, func(t *testing.T) {
			err := c.TagsRemove(ctx, externalapi.TagsRemoveParams{ContactID: entityIDString(fixtures.ContactAliceID), TagID: id})
			testhelper.ExternalRefusal(t, err, http.StatusNotFound)
		})
	}
}
