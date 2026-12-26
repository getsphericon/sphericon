package site_test

import (
	"fmt"
	"net/http"
	"slices"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/kernel/bounds/contactbounds"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/contactsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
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

// bulkApplyParams and bulkRemoveParams are Initech's list, whose Contacts Erin (in Germany) and Ben share
// the Tag TagInitech and whose others have none.
var (
	bulkApplyParams  = siteapi.SiteBulkTagApplicationsCreateParams{WorkspaceID: idStr(fixtures.InitechID)}
	bulkRemoveParams = siteapi.SiteBulkTagRemovalsCreateParams{WorkspaceID: idStr(fixtures.InitechID)}
)

func TestSiteBulkTagApplicationsTagWhatTheFilterMatchedAtTheConfirmation(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	ctx := t.Context()
	params := bulkApplyParams
	params.Country = []siteapi.CountryCode{"DE"}

	started, err := c.SiteBulkTagApplicationsCreate(ctx, &siteapi.SiteBulkTagInput{Name: "win-back"}, params)
	require.NoError(t, err)
	assert.Equal(t, int32(1), started.Count)
	before := tagChanges(t, env, systemevent.ContactTagged)
	assert.Empty(t, before, "the Contacts are tagged by the job")

	// Ben moves to Germany after the confirmation.
	// test writes: a Contact that comes to match before the job runs is what the test is about
	require.NoError(t, env.DB.Scoped(fixtures.InitechID).Contact().UpdateOneID(fixtures.ContactBystanderID).SetCountry("DE").Exec(ctx))
	env.PerformEnqueuedJobs(t, contacts.TagBatchArgs{})

	tagged := tagChanges(t, env, systemevent.ContactTagged)
	assert.Equal(t, []int64{fixtures.ContactErasableID}, tagged)
}

func TestSiteBulkTagRemovalsReachTheMatchingContactsThatHaveTheTag(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	ctx := t.Context()
	german := bulkRemoveParams
	german.Country = []siteapi.CountryCode{"DE"}
	req := &siteapi.SiteBulkTagInput{Name: fixtures.TagInitechName}

	started, err := c.SiteBulkTagRemovalsCreate(ctx, req, german)
	require.NoError(t, err)
	assert.Equal(t, int32(1), started.Count)
	env.PerformEnqueuedJobs(t, contacts.TagBatchArgs{})
	untagged := tagChanges(t, env, systemevent.ContactUntagged)
	assert.Equal(t, []int64{fixtures.ContactErasableID}, untagged)

	// Of the whole list only Ben has it still.
	started, err = c.SiteBulkTagRemovalsCreate(ctx, req, bulkRemoveParams)
	require.NoError(t, err)
	assert.Equal(t, int32(1), started.Count)
}

func TestABulkTagChangeIsRefusedWhileOneOfTheSameTagIsUnderWay(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	ctx := t.Context()
	same := &siteapi.SiteBulkTagInput{Name: fixtures.TagInitechName}

	_, err := c.SiteBulkTagApplicationsCreate(ctx, same, bulkApplyParams)
	require.NoError(t, err)
	_, err = c.SiteBulkTagRemovalsCreate(ctx, same, bulkRemoveParams)
	testhelper.SiteRefusal(t, err, http.StatusConflict)
	_, err = c.SiteBulkTagApplicationsCreate(ctx, &siteapi.SiteBulkTagInput{Name: "another"}, bulkApplyParams)
	require.NoError(t, err, "another Tag is free")
	_, err = c.SiteBulkTagRemovalsCreate(ctx, &siteapi.SiteBulkTagInput{Name: "another"}, bulkRemoveParams)
	testhelper.SiteRefusal(t, err, http.StatusConflict) // though no Contact has it yet

	env.PerformEnqueuedJobs(t, contacts.TagBatchArgs{})
	_, err = c.SiteBulkTagRemovalsCreate(ctx, same, bulkRemoveParams)
	require.NoError(t, err)
}

func TestSiteBulkTagApplicationsReachMoreContactsThanOneBatch(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	ctx := t.Context()
	many := contactbounds.SelectionMaxItems + 1
	initech := env.DB.Scoped(fixtures.InitechID).Contact()
	builders := make([]*ent.ContactScopedCreate, many)
	for i := range builders {
		// test writes: more Contacts than one batch takes, which no fixture has
		builders[i] = initech.Create().SetSource(contactsource.Manual).SetEmail(emailaddress.Address(fmt.Sprintf("many-%d@example.com", i))).SetCountry("PT")
	}
	// test writes: more Contacts than one batch takes, which no fixture has
	created, err := initech.CreateBulk(builders...).Save(ctx)
	require.NoError(t, err)
	want := slices.Sorted(slices.Values(lo.Map(created, func(c *ent.Contact, _ int) int64 { return c.ID })))
	params := bulkApplyParams
	params.Country = []siteapi.CountryCode{"PT"}

	started, err := c.SiteBulkTagApplicationsCreate(ctx, &siteapi.SiteBulkTagInput{Name: "win-back"}, params)
	require.NoError(t, err)
	assert.Equal(t, int32(many), started.Count)
	env.PerformEnqueuedJobs(t, contacts.TagBatchArgs{})

	tagged := tagChanges(t, env, systemevent.ContactTagged)
	assert.Equal(t, want, tagged)
}

func TestSiteBulkTagApplicationsForNobodyCreateNoTag(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	ctx := t.Context()
	params := bulkApplyParams
	params.Search = siteapi.NewOptString("nobody-has-this-name")

	started, err := c.SiteBulkTagApplicationsCreate(ctx, &siteapi.SiteBulkTagInput{Name: "brand-new"}, params)
	require.NoError(t, err)
	assert.Equal(t, int32(0), started.Count)

	all, err := c.SiteTagsList(ctx, siteapi.SiteTagsListParams{WorkspaceID: params.WorkspaceID})
	require.NoError(t, err)
	assert.NotContains(t, siteTagNames(all.Items), "brand-new")
}

func TestSiteBulkTagApplicationsDoNotBringBackADeletedTag(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	ctx := t.Context()

	_, err := c.SiteBulkTagApplicationsCreate(ctx, &siteapi.SiteBulkTagInput{Name: "short-lived"}, bulkApplyParams)
	require.NoError(t, err)
	created, err := c.SiteTagsList(ctx, siteapi.SiteTagsListParams{WorkspaceID: bulkApplyParams.WorkspaceID, Search: siteapi.NewOptString("short-lived")})
	require.NoError(t, err)
	require.Equal(t, []string{"short-lived"}, siteTagNames(created.Items))
	require.NoError(t, c.SiteTagsDelete(ctx, siteapi.SiteTagsDeleteParams{WorkspaceID: bulkApplyParams.WorkspaceID, TagID: created.Items[0].ID}))
	env.PerformEnqueuedJobs(t, contacts.TagBatchArgs{})

	tagged := tagChanges(t, env, systemevent.ContactTagged)
	assert.Empty(t, tagged)
	after, err := c.SiteTagsList(ctx, siteapi.SiteTagsListParams{WorkspaceID: bulkApplyParams.WorkspaceID})
	require.NoError(t, err)
	assert.NotContains(t, siteTagNames(after.Items), "short-lived")
}

func TestSiteContactTagCountsAreOfTheContactsTheFilterMatches(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	params := siteapi.SiteContactTagCountsListParams{WorkspaceID: idStr(fixtures.AcmeID)}

	// vip is Alice's, Carol's and the export subject's, newsletter Alice's and the export subject's.
	all, err := c.SiteContactTagCountsList(ctx, params)
	require.NoError(t, err)
	assert.Equal(t, []siteapi.SiteContactTagCount{{Name: fixtures.TagVipName, Count: 3}, {Name: fixtures.TagNewsletterName, Count: 2}}, all.Items)

	params.Search = siteapi.NewOptString("carol")
	carols, err := c.SiteContactTagCountsList(ctx, params)
	require.NoError(t, err)
	assert.Equal(t, []siteapi.SiteContactTagCount{{Name: fixtures.TagVipName, Count: 1}}, carols.Items)
	assert.Equal(t, int32(1), carols.TotalItems)
}
