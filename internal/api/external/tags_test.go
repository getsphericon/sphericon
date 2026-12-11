package external_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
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
	assert.ElementsMatch(t, []string{"newsletter", "renewal-due", "unused", "vip"}, tagNames(listed.Response.Items))

	contactTags, err := c.TagsListForContact(ctx, externalapi.TagsListForContactParams{ContactId: entityIDString(fixtures.ContactAliceID)})
	require.NoError(t, err)
	assert.ElementsMatch(t, []string{"newsletter", "vip"}, tagNames(contactTags.Response.Items))

	_, err = c.TagsListForContact(ctx, externalapi.TagsListForContactParams{ContactId: testhelper.EID[externalapi.EntityId](999999)})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
}

func TestExternalTagsApplyAndRemove(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsRead, apitokens.ScopeContactsWrite)
	ctx := t.Context()

	// First use creates the Tag and applies it.
	tag, err := c.TagsApply(ctx, &externalapi.ApplyTagInput{Name: "churn-risk"}, externalapi.TagsApplyParams{ContactId: entityIDString(fixtures.ContactBobID)})
	require.NoError(t, err)
	assert.Equal(t, "churn-risk", tag.Response.Name)

	mine, err := c.TagsListForContact(ctx, externalapi.TagsListForContactParams{ContactId: entityIDString(fixtures.ContactBobID)})
	require.NoError(t, err)
	assert.Equal(t, []string{"churn-risk"}, tagNames(mine.Response.Items))

	// The new Tag is in the workspace catalogue.
	all, err := c.TagsList(ctx, externalapi.TagsListParams{})
	require.NoError(t, err)
	assert.Contains(t, tagNames(all.Response.Items), "churn-risk")

	// Removed by the Tag's id, the Tag leaves the Contact and stays in the catalogue.
	_, err = c.TagsRemove(ctx, externalapi.TagsRemoveParams{ContactId: entityIDString(fixtures.ContactBobID), TagId: tag.Response.ID})
	require.NoError(t, err)

	mine, err = c.TagsListForContact(ctx, externalapi.TagsListForContactParams{ContactId: entityIDString(fixtures.ContactBobID)})
	require.NoError(t, err)
	assert.Empty(t, mine.Response.Items)
	all, err = c.TagsList(ctx, externalapi.TagsListParams{})
	require.NoError(t, err)
	assert.Contains(t, tagNames(all.Response.Items), "churn-risk", "removing a Tag from a Contact keeps it in the Workspace")

	// A name no path could carry is still removed by its id.
	odd, err := c.TagsApply(ctx, &externalapi.ApplyTagInput{Name: "plan / pro?"}, externalapi.TagsApplyParams{ContactId: entityIDString(fixtures.ContactBobID)})
	require.NoError(t, err)
	_, err = c.TagsRemove(ctx, externalapi.TagsRemoveParams{ContactId: entityIDString(fixtures.ContactBobID), TagId: odd.Response.ID})
	require.NoError(t, err)
	mine, err = c.TagsListForContact(ctx, externalapi.TagsListForContactParams{ContactId: entityIDString(fixtures.ContactBobID)})
	require.NoError(t, err)
	assert.Empty(t, mine.Response.Items)

	// Removing a Tag the Contact does not have changes nothing.
	_, err = c.TagsRemove(ctx, externalapi.TagsRemoveParams{ContactId: entityIDString(fixtures.ContactBobID), TagId: tag.Response.ID})
	require.NoError(t, err)

	// Unknown contact and blank name.
	_, err = c.TagsApply(ctx, &externalapi.ApplyTagInput{Name: "x"}, externalapi.TagsApplyParams{ContactId: testhelper.EID[externalapi.EntityId](999999)})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
	_, err = c.TagsApply(ctx, &externalapi.ApplyTagInput{Name: "  "}, externalapi.TagsApplyParams{ContactId: entityIDString(fixtures.ContactBobID)})
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
}

func TestExternalTagsRequireScopes(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	readOnly := env.ExternalScoped(t, apitokens.ScopeContactsRead)
	_, err := readOnly.TagsApply(ctx, &externalapi.ApplyTagInput{Name: "x"}, externalapi.TagsApplyParams{ContactId: entityIDString(fixtures.ContactAliceID)})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	_, err = readOnly.TagsRemove(ctx, externalapi.TagsRemoveParams{ContactId: entityIDString(fixtures.ContactAliceID), TagId: tagIDNamed(ctx, t, readOnly, "vip")})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)

	writeOnly := env.ExternalScoped(t, apitokens.ScopeContactsWrite)
	_, err = writeOnly.TagsList(ctx, externalapi.TagsListParams{})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
}

func TestExternalTagsApplyRefusesAForeignContact(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsRead, apitokens.ScopeContactsWrite)
	ctx := t.Context()

	_, err := c.TagsApply(ctx, &externalapi.ApplyTagInput{Name: "brand-new"}, externalapi.TagsApplyParams{ContactId: entityIDString(fixtures.ContactGlobexID)})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)

	all, err := c.TagsList(ctx, externalapi.TagsListParams{})
	require.NoError(t, err)
	assert.NotContains(t, tagNames(all.Response.Items), "brand-new", "a refused apply creates no Tag")
}

// tagIDNamed is the id of the Workspace's Tag with the name, read through the API.
func tagIDNamed(ctx context.Context, t *testing.T, c *externalapi.Client, name string) externalapi.EntityId {
	t.Helper()
	all, err := c.TagsList(ctx, externalapi.TagsListParams{})
	require.NoError(t, err)
	tag, ok := lo.Find(all.Response.Items, func(tag externalapi.TagResource) bool { return tag.Name == name })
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
	globexTag, err := foreign.TagsApply(ctx, &externalapi.ApplyTagInput{Name: "globex-only"}, externalapi.TagsApplyParams{ContactId: entityIDString(fixtures.ContactGlobexID)})
	require.NoError(t, err)

	for name, id := range map[string]externalapi.EntityId{"unknown": testhelper.EID[externalapi.EntityId](999999), "foreign": globexTag.Response.ID} {
		t.Run(name, func(t *testing.T) {
			_, err := c.TagsRemove(ctx, externalapi.TagsRemoveParams{ContactId: entityIDString(fixtures.ContactAliceID), TagId: id})
			testhelper.ExternalRefusal(t, err, http.StatusNotFound)
		})
	}
}
