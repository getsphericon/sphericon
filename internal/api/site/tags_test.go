package site_test

import (
	"net/http"
	"slices"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

func siteTagNames(items []siteapi.SiteTagResource) []string {
	return lo.Map(items, func(t siteapi.SiteTagResource, _ int) string { return t.Name })
}

// Fixtures: workspace "acme" has tags vip (contacts 1, 3), newsletter (contact 1)
// and unused; contact 2 has none.
func TestSiteTagsListApplyRemove(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()

	listed, err := c.SiteTagsList(ctx, siteapi.SiteTagsListParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)
	assert.Equal(t, []string{"vip", "newsletter", "unused", "renewal-due"}, siteTagNames(listed.Items))

	mine, err := c.SiteTagsListForContact(ctx, siteapi.SiteTagsListForContactParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), ContactID: idStr(fixtures.ContactAliceID)})
	require.NoError(t, err)
	assert.Equal(t, []string{"newsletter", "vip"}, siteTagNames(mine.Items))

	tag, err := c.SiteTagsApply(ctx, &siteapi.ApplyTagInput{Name: "churn-risk"}, siteapi.SiteTagsApplyParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), ContactID: idStr(fixtures.ContactBobID)})
	require.NoError(t, err)
	assert.Equal(t, "churn-risk", tag.Name)

	mine, err = c.SiteTagsListForContact(ctx, siteapi.SiteTagsListForContactParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), ContactID: idStr(fixtures.ContactBobID)})
	require.NoError(t, err)
	assert.Equal(t, []string{"churn-risk"}, siteTagNames(mine.Items))

	err = c.SiteTagsRemove(ctx, siteapi.SiteTagsRemoveParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), ContactID: idStr(fixtures.ContactBobID), TagID: tag.ID})
	require.NoError(t, err)
	mine, err = c.SiteTagsListForContact(ctx, siteapi.SiteTagsListForContactParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), ContactID: idStr(fixtures.ContactBobID)})
	require.NoError(t, err)
	assert.Empty(t, mine.Items)

	// Errors: unknown contact, blank name, unknown workspace.
	_, err = c.SiteTagsApply(ctx, &siteapi.ApplyTagInput{Name: "x"}, siteapi.SiteTagsApplyParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), ContactID: testhelper.EID[siteapi.EntityID](999999)})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	_, err = c.SiteTagsApply(ctx, &siteapi.ApplyTagInput{Name: " "}, siteapi.SiteTagsApplyParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), ContactID: idStr(fixtures.ContactBobID)})
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	_, err = c.SiteTagsList(ctx, siteapi.SiteTagsListParams{WorkspaceID: testhelper.EID[siteapi.EntityID](999999)})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

func TestSiteTagsApplyRefusesAForeignContact(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()

	_, err := c.SiteTagsApply(ctx, &siteapi.ApplyTagInput{Name: "brand-new"}, siteapi.SiteTagsApplyParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), ContactID: idStr(fixtures.ContactGlobexID)})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)

	all, err := c.SiteTagsList(ctx, siteapi.SiteTagsListParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)
	assert.NotContains(t, siteTagNames(all.Items), "brand-new", "a refused apply creates no Tag")
}

// contactIDs are the Contacts as a call for several names them.
func contactIDs(ids ...int64) []siteapi.EntityID {
	return lo.Map(ids, func(id int64, _ int) siteapi.EntityID { return testhelper.EID[siteapi.EntityID](id) })
}

// tagChanges are the Contacts the queued Events of the action name, in the order of their ids.
func tagChanges(t *testing.T, env *testhelper.TestEnv, action string) []int64 {
	t.Helper()
	changes := testhelper.Queued[*contactevents.ContactTagChange](t, env, action)
	return slices.Sorted(slices.Values(lo.Map(changes, func(e *contactevents.ContactTagChange, _ int) int64 { return e.ContactID })))
}

func TestSiteTagApplicationsChangeOnlyTheContactsWithoutTheTag(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	acme := env.DB.Scoped(fixtures.AcmeID)
	params := siteapi.SiteTagApplicationsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)}
	aliceBefore := testhelper.ContactRevisionIn(ctx, t, acme, fixtures.ContactAliceID)
	bobBefore := testhelper.ContactRevisionIn(ctx, t, acme, fixtures.ContactBobID)
	carolBefore := testhelper.ContactRevisionIn(ctx, t, acme, fixtures.ContactCarolID)

	// Alice has it already.
	req := &siteapi.SiteContactsTagInput{Name: fixtures.TagNewsletterName, ContactIds: contactIDs(fixtures.ContactCarolID, fixtures.ContactAliceID, fixtures.ContactBobID)}
	require.NoError(t, c.SiteTagApplicationsCreate(ctx, req, params))

	tagged := tagChanges(t, env, systemevent.ContactTagged)
	assert.Equal(t, []int64{fixtures.ContactBobID, fixtures.ContactCarolID}, tagged)
	aliceAfter := testhelper.ContactRevisionIn(ctx, t, acme, fixtures.ContactAliceID)
	bobAfter := testhelper.ContactRevisionIn(ctx, t, acme, fixtures.ContactBobID)
	carolAfter := testhelper.ContactRevisionIn(ctx, t, acme, fixtures.ContactCarolID)
	assert.Equal(t, aliceBefore, aliceAfter)
	assert.Greater(t, bobAfter, bobBefore)
	assert.Greater(t, carolAfter, carolBefore)
	bobs, err := c.SiteTagsListForContact(ctx, siteapi.SiteTagsListForContactParams{WorkspaceID: params.WorkspaceID, ContactID: idStr(fixtures.ContactBobID)})
	require.NoError(t, err)
	assert.Equal(t, []string{"newsletter"}, siteTagNames(bobs.Items))

	// The same call again changes and records nothing.
	require.NoError(t, c.SiteTagApplicationsCreate(ctx, req, params))
	afterRepeat := tagChanges(t, env, systemevent.ContactTagged)
	assert.Equal(t, []int64{fixtures.ContactBobID, fixtures.ContactCarolID}, afterRepeat)
}

func TestSiteTagApplicationsPassOverAForeignContact(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	params := siteapi.SiteTagApplicationsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)}

	require.NoError(t, c.SiteTagApplicationsCreate(ctx, &siteapi.SiteContactsTagInput{Name: "brand-new", ContactIds: contactIDs(fixtures.ContactGlobexID)}, params))
	all, err := c.SiteTagsList(ctx, siteapi.SiteTagsListParams{WorkspaceID: params.WorkspaceID})
	require.NoError(t, err)
	assert.NotContains(t, siteTagNames(all.Items), "brand-new", "a call that tags nobody creates no Tag")

	require.NoError(t, c.SiteTagApplicationsCreate(ctx, &siteapi.SiteContactsTagInput{Name: "brand-new", ContactIds: contactIDs(fixtures.ContactBobID, fixtures.ContactGlobexID)}, params))
	tagged := tagChanges(t, env, systemevent.ContactTagged)
	assert.Equal(t, []int64{fixtures.ContactBobID}, tagged)
}

func TestSiteTagApplicationsRefuseABlankName(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	err := c.SiteTagApplicationsCreate(t.Context(), &siteapi.SiteContactsTagInput{Name: " ", ContactIds: contactIDs(fixtures.ContactBobID)},
		siteapi.SiteTagApplicationsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
}

func TestSiteTagRemovalsChangeOnlyTheContactsWithTheTag(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	params := siteapi.SiteTagRemovalsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)}
	everyone := contactIDs(fixtures.ContactAliceID, fixtures.ContactBobID, fixtures.ContactCarolID)

	// Bob does not have it.
	require.NoError(t, c.SiteTagRemovalsCreate(ctx, &siteapi.SiteContactsTagInput{Name: "VIP", ContactIds: everyone}, params))
	untagged := tagChanges(t, env, systemevent.ContactUntagged)
	assert.Equal(t, []int64{fixtures.ContactAliceID, fixtures.ContactCarolID}, untagged)
	alices, err := c.SiteTagsListForContact(ctx, siteapi.SiteTagsListForContactParams{WorkspaceID: params.WorkspaceID, ContactID: idStr(fixtures.ContactAliceID)})
	require.NoError(t, err)
	assert.Equal(t, []string{"newsletter"}, siteTagNames(alices.Items))

	// A name no Tag has changes and records nothing.
	require.NoError(t, c.SiteTagRemovalsCreate(ctx, &siteapi.SiteContactsTagInput{Name: "never-existed", ContactIds: everyone}, params))
	afterUnknown := tagChanges(t, env, systemevent.ContactUntagged)
	assert.Equal(t, []int64{fixtures.ContactAliceID, fixtures.ContactCarolID}, afterUnknown)
}
