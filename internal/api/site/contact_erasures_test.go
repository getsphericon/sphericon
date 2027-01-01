package site_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/scoped"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/bulkerasure"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/createdvia"
)

var selectionParams = siteapi.SiteContactErasuresCreateParams{WorkspaceID: idStr(fixtures.InitechID)}

// The erasure of Contacts chosen in the list takes those of them the Workspace has, and no other.
func TestSiteContactErasuresCreateErasesTheChosenContactsAlone(t *testing.T) {
	env := testhelper.Setup(t)
	olga := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	params := siteapi.SiteContactErasuresCreateParams{WorkspaceID: eid(fixtures.InitechID)}
	form := &siteapi.SiteStartContactErasureInput{ContactIds: contactIDs(fixtures.ContactErasableID, fixtures.ContactGlobexID), ConfirmedCount: 1}

	started, err := olga.SiteContactErasuresCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, int32(1), started.Count)
	assert.Equal(t, siteapi.SiteContactErasureStateRunning, started.Erasure.Value.ProgressState)
	env.PerformEnqueuedJobs(t, bulkerasure.RunArgs{})
	left := env.Unscoped.Contact.Query().
		Where(contact.IDIn(fixtures.ContactErasableID, fixtures.ContactBystanderID, fixtures.ContactGlobexID)).IDsX(t.Context())
	assert.ElementsMatch(t, []int64{fixtures.ContactBystanderID, fixtures.ContactGlobexID}, left)
}

// An erasure of a selection leaves one Audit entry, which names the Member and no Segment.
func TestSiteContactErasuresCreateIsAudited(t *testing.T) {
	env := testhelper.Setup(t)
	olga := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	params := siteapi.SiteContactErasuresCreateParams{WorkspaceID: eid(fixtures.InitechID)}
	form := &siteapi.SiteStartContactErasureInput{ContactIds: contactIDs(fixtures.ContactErasableID), ConfirmedCount: 1}

	_, err := olga.SiteContactErasuresCreate(t.Context(), form, params)

	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, bulkerasure.RunArgs{})
	entries := env.AuditEntries(t, fixtures.InitechID, auditaction.ContactErasure)
	actors := lo.Map(entries, func(e *events.AuditEntry, _ int) string { return e.Actor.ID })
	require.Equal(t, []string{testhelper.ID(fixtures.InitechOwnerOlgaID)}, actors)
	assert.Equal(t, "contact", entries[0].TargetType)
	assert.Empty(t, entries[0].TargetID)
	assert.Equal(t, events.Became(float64(1)), entries[0].Diff["erased"])
	assert.NotContains(t, entries[0].Diff, "segment_version")
}

func TestSiteContactErasuresListShowsWhatAnErasureDid(t *testing.T) {
	env := testhelper.Setup(t)
	rhea := env.SiteActor(t, fixtures.ContactRecordsOwnerRheaEmail)
	params := siteapi.SiteContactErasuresListParams{WorkspaceID: eid(fixtures.ContactRecordsID)}

	erasures, err := rhea.SiteContactErasuresList(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, []siteapi.SiteContactErasure{
		{ID: eid(fixtures.SegmentErasureContactRecordsDoneID), ProgressState: siteapi.SiteContactErasureStateCompleted, Total: 1, Erased: 1, Kept: 0},
	}, erasures.Items)
}

// "Select all" is the list's filter. A confirmed count that is not the count of its Contacts starts nothing,
// and the answer carries the count to confirm.
func TestSiteContactErasuresCreateStartsNothingOnAStaleCount(t *testing.T) {
	env := testhelper.Setup(t)
	olga := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	params := siteapi.SiteContactErasuresCreateParams{WorkspaceID: eid(fixtures.InitechID), Tags: []string{fixtures.TagInitechName}}
	form := &siteapi.SiteStartContactErasureInput{ConfirmedCount: 5}

	started, err := olga.SiteContactErasuresCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, int32(2), started.Count)
	assert.False(t, started.Erasure.Set)
}

// The filter's Contacts are fixed at the confirmation: one who comes to match it later is kept, one who no
// longer matches it is erased all the same.
func TestSiteContactErasuresCreateTakesTheContactsOfTheConfirmation(t *testing.T) {
	env := testhelper.Setup(t)
	olga := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	params := siteapi.SiteContactErasuresCreateParams{WorkspaceID: eid(fixtures.InitechID), Tags: []string{fixtures.TagInitechName}}
	form := &siteapi.SiteStartContactErasureInput{ConfirmedCount: 2}

	started, err := olga.SiteContactErasuresCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.True(t, started.Erasure.Set)
	workspace, module := scoped.New(env.DB, fixtures.InitechID), testhelper.Module[*contacts.Module](env)
	// test writes: a sequence under test: this write changes what the filter matches after the confirmation, which the erasure must not follow
	_, err = module.Update(t.Context(), workspace, fixtures.ContactBystanderID, contacts.UpdateInput{Origin: createdvia.Manual, Tags: patch.Clear[[]string]()})
	require.NoError(t, err)
	// test writes: a sequence under test: a Contact added after the confirmation, which the erasure must not follow either
	late, err := module.Create(t.Context(), workspace, createdvia.Manual, contacts.CreateInput{
		Email: new("late@example.com"), Tags: []string{fixtures.TagInitechName},
	})
	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, bulkerasure.RunArgs{})
	left := workspace.Contact().Query().
		Where(contact.IDIn(fixtures.ContactErasableID, fixtures.ContactBystanderID, late.Contact.ID)).IDsX(t.Context())
	assert.Equal(t, []int64{late.Contact.ID}, left)
}

// A choice of nobody is never the erasure of everybody.
func TestSiteContactErasuresCreateRefusesAChoiceOfNobody(t *testing.T) {
	env := testhelper.Setup(t)
	olga := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	params := siteapi.SiteContactErasuresCreateParams{WorkspaceID: eid(fixtures.InitechID)}
	form := &siteapi.SiteStartContactErasureInput{ContactIds: []siteapi.EntityID{}, ConfirmedCount: 1}

	_, err := olga.SiteContactErasuresCreate(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
}

func TestSiteContactErasuresCreateIsRefusedToAMember(t *testing.T) {
	env := testhelper.Setup(t)
	initechMax := env.SiteActor(t, fixtures.InitechMemberMaxEmail)
	params := siteapi.SiteContactErasuresCreateParams{WorkspaceID: eid(fixtures.InitechID)}
	form := &siteapi.SiteStartContactErasureInput{ContactIds: contactIDs(fixtures.ContactErasableID), ConfirmedCount: 1}

	_, err := initechMax.SiteContactErasuresCreate(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusForbidden)
}

func TestSiteContactErasuresListIsRefusedToAMember(t *testing.T) {
	env := testhelper.Setup(t)
	initechMax := env.SiteActor(t, fixtures.InitechMemberMaxEmail)
	params := siteapi.SiteContactErasuresListParams{WorkspaceID: eid(fixtures.InitechID)}

	_, err := initechMax.SiteContactErasuresList(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusForbidden)
}

// One erasure of many Contacts runs in a Workspace, a Segment's or a selection's.
func TestSiteContactErasuresCreateIsRefusedWhileOneRuns(t *testing.T) {
	env := testhelper.Setup(t)
	rhea := env.SiteActor(t, fixtures.ContactRecordsOwnerRheaEmail)
	params := siteapi.SiteContactErasuresCreateParams{WorkspaceID: eid(fixtures.ContactRecordsBusyID)}
	form := &siteapi.SiteStartContactErasureInput{ContactIds: contactIDs(fixtures.ContactRecordsBusyLeftID), ConfirmedCount: 1}

	_, err := rhea.SiteContactErasuresCreate(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusConflict)
}

// The erasure of a selection re-checks no Condition, so it holds no Tag while it runs.
func TestSiteTagsDeleteIsNotHeldByTheErasureOfASelection(t *testing.T) {
	env := testhelper.Setup(t)
	rhea := env.SiteActor(t, fixtures.ContactRecordsOwnerRheaEmail)
	params := siteapi.SiteTagsDeleteParams{WorkspaceID: eid(fixtures.ContactRecordsBusyID), TagID: eid(fixtures.TagContactRecordsBusyID)}

	err := rhea.SiteTagsDelete(t.Context(), params)

	require.NoError(t, err)
}
