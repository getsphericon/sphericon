package site_test

import (
	"net/http"
	"slices"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/tag"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

func siteTagNames(items []siteapi.SiteTagResource) []string {
	return lo.Map(items, func(t siteapi.SiteTagResource, _ int) string { return t.Name })
}

// Fixtures: Acme has the Tags vip (Alice, Carol and the export subject), newsletter (Alice and the export
// subject), unused and renewal-due; Bob has none.
func TestSiteTagsListTheWorkspacesTags(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteTagsListParams{WorkspaceID: eid(fixtures.AcmeID)}

	tags, err := john.SiteTagsList(t.Context(), params)

	require.NoError(t, err)
	names := siteTagNames(tags.Items)
	assert.Equal(t, []string{"vip", "newsletter", "unused", "renewal-due"}, names)
}

func TestSiteTagsListForContactListsItsTagsByName(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteTagsListForContactParams{WorkspaceID: eid(fixtures.AcmeID), ContactID: eid(fixtures.ContactAliceID)}

	tags, err := john.SiteTagsListForContact(t.Context(), params)

	require.NoError(t, err)
	names := siteTagNames(tags.Items)
	assert.Equal(t, []string{"newsletter", "vip"}, names)
}

// A Tag is created on its first use.
func TestSiteTagsApplyCreatesTheTag(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteTagsApplyParams{WorkspaceID: eid(fixtures.AcmeID), ContactID: eid(fixtures.ContactBobID)}
	form := &siteapi.ApplyTagInput{Name: "churn-risk"}

	applied, err := john.SiteTagsApply(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, "churn-risk", applied.Name)
	bobs := tagsOfContact(t, env, fixtures.ContactBobID)
	assert.Equal(t, []string{"churn-risk"}, bobs)
	all := tagsOfWorkspace(t, env, fixtures.AcmeID)
	assert.Equal(t, []string{"vip", "newsletter", "unused", "renewal-due", "churn-risk"}, all)
}

// tagsOfContact are the names of the Contact's Tags as stored, in alphabetical order.
func tagsOfContact(t *testing.T, env *testhelper.TestEnv, contactID int64) []string {
	t.Helper()
	names, err := env.Unscoped.Contact.Query().Where(contact.ID(contactID)).QueryTags().Order(ent.Asc(tag.FieldName)).Select(tag.FieldName).Strings(t.Context())
	require.NoError(t, err)
	return names
}

// tagsOfWorkspace are the names of the Workspace's Tags as stored, in the order they were made.
func tagsOfWorkspace(t *testing.T, env *testhelper.TestEnv, workspaceID int64) []string {
	t.Helper()
	names, err := env.Unscoped.Tag.Query().Where(tag.WorkspaceID(workspaceID)).Order(ent.Asc(tag.FieldID)).Select(tag.FieldName).Strings(t.Context())
	require.NoError(t, err)
	return names
}

// A Tag taken off its last or any Contact stays in the Workspace.
func TestSiteTagsRemoveTakesTheTagOffTheContact(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteTagsRemoveParams{WorkspaceID: eid(fixtures.AcmeID), ContactID: eid(fixtures.ContactAliceID), TagID: eid(fixtures.TagVipID)}

	err := john.SiteTagsRemove(t.Context(), params)

	require.NoError(t, err)
	alices := tagsOfContact(t, env, fixtures.ContactAliceID)
	assert.Equal(t, []string{"newsletter"}, alices)
	all := tagsOfWorkspace(t, env, fixtures.AcmeID)
	assert.Equal(t, []string{"vip", "newsletter", "unused", "renewal-due"}, all)
}

// A name of spaces alone is no Tag.
func TestSiteTagsApplyRefusesABlankName(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteTagsApplyParams{WorkspaceID: eid(fixtures.AcmeID), ContactID: eid(fixtures.ContactBobID)}
	form := &siteapi.ApplyTagInput{Name: " "}

	_, err := john.SiteTagsApply(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	all := tagsOfWorkspace(t, env, fixtures.AcmeID)
	assert.Equal(t, []string{"vip", "newsletter", "unused", "renewal-due"}, all)
	bobs := tagsOfContact(t, env, fixtures.ContactBobID)
	assert.Empty(t, bobs)
}

// Another Workspace's Contact is not found, and the refused call creates no Tag.
func TestSiteTagsApplyRefusesAForeignContact(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteTagsApplyParams{WorkspaceID: eid(fixtures.AcmeID), ContactID: eid(fixtures.ContactGlobexID)}
	form := &siteapi.ApplyTagInput{Name: "brand-new"}

	_, err := john.SiteTagsApply(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	all := tagsOfWorkspace(t, env, fixtures.AcmeID)
	assert.Equal(t, []string{"vip", "newsletter", "unused", "renewal-due"}, all)
}

// contactIDs are the Contacts as a call for several names them.
func contactIDs(ids ...int64) []siteapi.EntityID {
	return lo.Map(ids, func(id int64, _ int) siteapi.EntityID { return eid(id) })
}

// tagChanges are the Contacts the queued Events of the action name, in the order of their ids.
func tagChanges(t *testing.T, env *testhelper.TestEnv, action string) []int64 {
	t.Helper()
	changes := testhelper.Queued[*contactevents.ContactTagChange](t, env, action)
	return slices.Sorted(slices.Values(lo.Map(changes, func(e *contactevents.ContactTagChange, _ int) int64 { return e.ContactID })))
}

// Alice has the Tag already: she is not changed, and no Event names her.
func TestSiteTagApplicationsChangeOnlyTheContactsWithoutTheTag(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteTagApplicationsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := &siteapi.SiteContactsTagInput{
		Name: fixtures.TagNewsletterName, ContactIds: contactIDs(fixtures.ContactCarolID, fixtures.ContactAliceID, fixtures.ContactBobID),
	}
	aliceBefore := env.Unscoped.Contact.GetX(t.Context(), fixtures.ContactAliceID)
	bobBefore := env.Unscoped.Contact.GetX(t.Context(), fixtures.ContactBobID)
	carolBefore := env.Unscoped.Contact.GetX(t.Context(), fixtures.ContactCarolID)

	err := john.SiteTagApplicationsCreate(t.Context(), form, params)

	require.NoError(t, err)
	tagged := tagChanges(t, env, systemevent.ContactTagged)
	assert.Equal(t, []int64{fixtures.ContactBobID, fixtures.ContactCarolID}, tagged)
	bobs := tagsOfContact(t, env, fixtures.ContactBobID)
	assert.Equal(t, []string{"newsletter"}, bobs)
	alice := env.Unscoped.Contact.GetX(t.Context(), fixtures.ContactAliceID)
	assert.Equal(t, aliceBefore.Revision, alice.Revision)
	bob := env.Unscoped.Contact.GetX(t.Context(), fixtures.ContactBobID)
	assert.Equal(t, bobBefore.Revision+1, bob.Revision)
	carols := tagsOfContact(t, env, fixtures.ContactCarolID)
	assert.Equal(t, []string{"newsletter", "vip"}, carols)
	carol := env.Unscoped.Contact.GetX(t.Context(), fixtures.ContactCarolID)
	assert.Equal(t, carolBefore.Revision+1, carol.Revision)
}

// A call for nobody the Workspace has creates no Tag.
func TestSiteTagApplicationsForAForeignContactCreateNoTag(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteTagApplicationsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := &siteapi.SiteContactsTagInput{Name: "brand-new", ContactIds: contactIDs(fixtures.ContactGlobexID)}

	err := john.SiteTagApplicationsCreate(t.Context(), form, params)

	require.NoError(t, err)
	all := tagsOfWorkspace(t, env, fixtures.AcmeID)
	assert.Equal(t, []string{"vip", "newsletter", "unused", "renewal-due"}, all)
}

func TestSiteTagApplicationsPassOverAForeignContact(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteTagApplicationsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := &siteapi.SiteContactsTagInput{Name: "brand-new", ContactIds: contactIDs(fixtures.ContactBobID, fixtures.ContactGlobexID)}

	err := john.SiteTagApplicationsCreate(t.Context(), form, params)

	require.NoError(t, err)
	tagged := tagChanges(t, env, systemevent.ContactTagged)
	assert.Equal(t, []int64{fixtures.ContactBobID}, tagged)
	bobs := tagsOfContact(t, env, fixtures.ContactBobID)
	assert.Equal(t, []string{"brand-new"}, bobs)
	all := tagsOfWorkspace(t, env, fixtures.AcmeID)
	assert.Equal(t, []string{"vip", "newsletter", "unused", "renewal-due", "brand-new"}, all)
}

// Bob does not have the Tag, which is named in any case.
func TestSiteTagRemovalsChangeOnlyTheContactsWithTheTag(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteTagRemovalsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := &siteapi.SiteContactsTagInput{
		Name: "VIP", ContactIds: contactIDs(fixtures.ContactAliceID, fixtures.ContactBobID, fixtures.ContactCarolID),
	}

	err := john.SiteTagRemovalsCreate(t.Context(), form, params)

	require.NoError(t, err)
	untagged := tagChanges(t, env, systemevent.ContactUntagged)
	assert.Equal(t, []int64{fixtures.ContactAliceID, fixtures.ContactCarolID}, untagged)
	alices := tagsOfContact(t, env, fixtures.ContactAliceID)
	assert.Equal(t, []string{"newsletter"}, alices)
}

func TestSiteTagRemovalsOfANameNoTagHasChangeNothing(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteTagRemovalsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := &siteapi.SiteContactsTagInput{Name: "never-existed", ContactIds: contactIDs(fixtures.ContactAliceID, fixtures.ContactCarolID)}

	err := john.SiteTagRemovalsCreate(t.Context(), form, params)

	require.NoError(t, err)
	untagged := tagChanges(t, env, systemevent.ContactUntagged)
	assert.Empty(t, untagged)
	all := tagsOfWorkspace(t, env, fixtures.AcmeID)
	assert.Equal(t, []string{"vip", "newsletter", "unused", "renewal-due"}, all)
}

// tagBatches are the Contacts of each batch of a bulk Tag change that waits to run (ADR 0144).
func tagBatches(t *testing.T, env *testhelper.TestEnv) [][]any {
	t.Helper()
	batches := env.JobsOf(t, contacts.TagBatchArgs{}.Kind())
	return lo.Map(batches, func(args map[string]any, _ int) []any { return args["contact_ids"].([]any) })
}

// Initech's Contacts Erin (ContactErasable, in Germany) and Ben (ContactBystander) share the Tag
// TagInitech; its others have none. The confirmation fixes whom the change reaches: a Contact that comes
// to match before the batch runs is not in it.
func TestSiteBulkTagApplicationsFixTheContactsAtTheConfirmation(t *testing.T) {
	env := testhelper.Setup(t)
	olga := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	params := siteapi.SiteBulkTagApplicationsCreateParams{WorkspaceID: eid(fixtures.InitechID), Country: []siteapi.CountryCode{"DE"}}
	form := &siteapi.SiteBulkTagInput{Name: "win-back"}

	started, err := olga.SiteBulkTagApplicationsCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, int32(1), started.Count)
	tagged := tagChanges(t, env, systemevent.ContactTagged)
	assert.Empty(t, tagged, "the Contacts are tagged by the job")
	batches := tagBatches(t, env)
	assert.Equal(t, [][]any{{float64(fixtures.ContactErasableID)}}, batches)
	all := tagsOfWorkspace(t, env, fixtures.InitechID)
	assert.Equal(t, []string{fixtures.TagInitechName, "win-back"}, all)
}

func TestSiteBulkTagRemovalsReachTheMatchingContactsThatHaveTheTag(t *testing.T) {
	for name, tc := range map[string]struct {
		countries []siteapi.CountryCode
		count     int32
		want      []int64
	}{
		"the whole list": {nil, 2, []int64{fixtures.ContactErasableID, fixtures.ContactBystanderID}},
		"in Germany":     {[]siteapi.CountryCode{"DE"}, 1, []int64{fixtures.ContactErasableID}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			olga := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
			params := siteapi.SiteBulkTagRemovalsCreateParams{WorkspaceID: eid(fixtures.InitechID), Country: tc.countries}
			form := &siteapi.SiteBulkTagInput{Name: fixtures.TagInitechName}

			started, err := olga.SiteBulkTagRemovalsCreate(t.Context(), form, params)

			require.NoError(t, err)
			assert.Equal(t, tc.count, started.Count)
			env.PerformEnqueuedJobs(t, contacts.TagBatchArgs{})
			untagged := tagChanges(t, env, systemevent.ContactUntagged)
			assert.Equal(t, tc.want, untagged)
		})
	}
}

// A second change of a Tag would be mixed with the batches of the first that are still to run, so it is
// refused while one of them waits, whether or not a Contact has the Tag yet.
func TestABulkTagChangeIsRefusedWhileOneOfTheSameTagIsUnderWay(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteBulkTagRemovalsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := &siteapi.SiteBulkTagInput{Name: fixtures.TagUnusedName}
	env.EnqueueJob(t, contacts.TagBatchArgs{WorkspaceID: fixtures.AcmeID, TagID: fixtures.TagUnusedID, ContactIDs: []int64{fixtures.ContactBobID}})

	_, err := john.SiteBulkTagRemovalsCreate(t.Context(), form, params)

	refused := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Equal(t, "a bulk change of this tag is still under way: try again once it is done", testhelper.SiteMessage(refused))
	batches := tagBatches(t, env)
	assert.Equal(t, [][]any{{float64(fixtures.ContactBobID)}}, batches, "the refused change queues none")
}

func TestABulkTagChangeStartsWhileOneOfAnotherTagIsUnderWay(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteBulkTagRemovalsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := &siteapi.SiteBulkTagInput{Name: fixtures.TagVipName}
	env.EnqueueJob(t, contacts.TagBatchArgs{WorkspaceID: fixtures.AcmeID, TagID: fixtures.TagUnusedID, ContactIDs: []int64{fixtures.ContactBobID}})

	started, err := john.SiteBulkTagRemovalsCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, int32(3), started.Count)
	batches := tagBatches(t, env)
	assert.Equal(t, [][]any{
		{float64(fixtures.ContactBobID)},
		{float64(fixtures.ContactAliceID), float64(fixtures.ContactCarolID), float64(fixtures.ContactExportSubjectID)},
	}, batches)
}

func TestABulkTagChangeStartsOnceTheLastOneOfTheTagIsDone(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteBulkTagRemovalsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := &siteapi.SiteBulkTagInput{Name: fixtures.TagUnusedName}
	env.EnqueueJob(t, contacts.TagBatchArgs{WorkspaceID: fixtures.AcmeID, TagID: fixtures.TagUnusedID, ContactIDs: []int64{fixtures.ContactBobID}})
	env.PerformEnqueuedJobs(t, contacts.TagBatchArgs{})

	started, err := john.SiteBulkTagRemovalsCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, int32(1), started.Count)
}

// Gable has one Contact more than a batch takes.
func TestSiteBulkTagApplicationsReachMoreContactsThanOneBatch(t *testing.T) {
	env := testhelper.Setup(t)
	grace := env.SiteActor(t, fixtures.GableOwnerGraceEmail)
	params := siteapi.SiteBulkTagApplicationsCreateParams{WorkspaceID: eid(fixtures.GableID)}
	form := &siteapi.SiteBulkTagInput{Name: "win-back"}

	started, err := grace.SiteBulkTagApplicationsCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, int32(101), started.Count)
	sizes := lo.Map(tagBatches(t, env), func(ids []any, _ int) int { return len(ids) })
	assert.Equal(t, []int{100, 1}, sizes)
	env.PerformEnqueuedJobs(t, contacts.TagBatchArgs{})
	tagged := tagChanges(t, env, systemevent.ContactTagged)
	assert.Equal(t, lo.RangeFrom(int64(4400300), 101), tagged)
}

func TestSiteBulkTagApplicationsForNobodyCreateNoTag(t *testing.T) {
	env := testhelper.Setup(t)
	olga := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	params := siteapi.SiteBulkTagApplicationsCreateParams{WorkspaceID: eid(fixtures.InitechID), Search: siteapi.NewOptString("nobody-has-this-name")}
	form := &siteapi.SiteBulkTagInput{Name: "brand-new"}

	started, err := olga.SiteBulkTagApplicationsCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, int32(0), started.Count)
	all := tagsOfWorkspace(t, env, fixtures.InitechID)
	assert.Equal(t, []string{fixtures.TagInitechName}, all)
}

// A Tag deleted while its batch waited is not made again by the batch.
func TestABulkTagApplicationDoesNotBringBackADeletedTag(t *testing.T) {
	env := testhelper.Setup(t)
	const deletedTag = 4400099 // no Tag has this id, as none has a deleted one's
	env.EnqueueJob(t, contacts.TagBatchArgs{WorkspaceID: fixtures.InitechID, TagID: deletedTag, ContactIDs: []int64{fixtures.ContactErasableID}})

	env.PerformEnqueuedJobs(t, contacts.TagBatchArgs{})

	tagged := tagChanges(t, env, systemevent.ContactTagged)
	assert.Empty(t, tagged)
	all := tagsOfWorkspace(t, env, fixtures.InitechID)
	assert.Equal(t, []string{fixtures.TagInitechName}, all)
}

func TestSiteContactTagCountsAreOfTheContactsTheFilterMatches(t *testing.T) {
	for name, tc := range map[string]struct {
		search siteapi.OptString
		total  int32
		want   []siteapi.SiteContactTagCount
	}{
		"the whole list": {
			siteapi.OptString{}, 2, []siteapi.SiteContactTagCount{{Name: fixtures.TagVipName, Count: 3}, {Name: fixtures.TagNewsletterName, Count: 2}},
		},
		"Carol alone": {
			siteapi.NewOptString("carol"), 1, []siteapi.SiteContactTagCount{{Name: fixtures.TagVipName, Count: 1}},
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteContactTagCountsListParams{WorkspaceID: eid(fixtures.AcmeID), Search: tc.search}

			counts, err := john.SiteContactTagCountsList(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, tc.want, counts.Items)
			assert.Equal(t, tc.total, counts.TotalItems)
		})
	}
}
