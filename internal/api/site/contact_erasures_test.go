package site_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/bulkerasure"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
)

var (
	selectionParams = siteapi.SiteContactErasuresCreateParams{WorkspaceID: idStr(fixtures.InitechID)}
	erasuresParams  = siteapi.SiteContactErasuresListParams{WorkspaceID: idStr(fixtures.InitechID)}
)

// The erasure of Contacts chosen in the list takes those of them the Workspace has, and no other.
func TestContactErasureErasesTheChosenContactsAlone(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	owner := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)

	started, err := owner.SiteContactErasuresCreate(ctx, &siteapi.SiteStartContactErasureInput{
		ContactIds: contactIDs(fixtures.ContactErasableID, fixtures.ContactGlobexID), ConfirmedCount: 1,
	}, selectionParams)
	require.NoError(t, err)
	erasure, set := started.Erasure.Get()
	require.True(t, set)
	assert.Equal(t, siteapi.SiteContactErasureStateRunning, erasure.ProgressState)

	env.PerformEnqueuedJobs(t, bulkerasure.RunArgs{})

	listed, err := owner.SiteContactErasuresList(ctx, erasuresParams)
	require.NoError(t, err)
	assert.Equal(t, siteapi.SiteContactErasure{
		ID: erasure.ID, ProgressState: siteapi.SiteContactErasureStateCompleted, Total: 1, Erased: 1, Kept: 0,
	}, listed.Items[0])
	erased := lookup(t, owner, selectionParams.WorkspaceID, fixtures.ContactErasableEmail)
	assert.False(t, erased.ContactHeld)
	bystander := lookup(t, owner, selectionParams.WorkspaceID, fixtures.ContactBystanderEmail)
	assert.True(t, bystander.ContactHeld)

	audit := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	entries := lo.Filter(audit, func(e *events.AuditEntry, _ int) bool { return e.Action == auditaction.ContactErasure })
	actors := lo.Map(entries, func(e *events.AuditEntry, _ int) string { return e.Actor.ID })
	require.Equal(t, []string{testhelper.ID(fixtures.InitechOwnerOlgaID)}, actors)
	assert.Equal(t, "contact", entries[0].TargetType)
	assert.Empty(t, entries[0].TargetID)
	assert.Equal(t, events.Became(float64(1)), entries[0].Diff["erased"])
	assert.NotContains(t, entries[0].Diff, "segment_version")
}

// "Select all" is the list's filter, whose Contacts are fixed at the confirmation: one who comes to match
// it later is kept, one who no longer matches it is erased all the same.
func TestContactErasureOfTheFilterTakesTheContactsOfTheConfirmation(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	owner := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	tagged := selectionParams
	tagged.Tags = []string{fixtures.TagInitechName}

	stale, err := owner.SiteContactErasuresCreate(ctx, &siteapi.SiteStartContactErasureInput{ConfirmedCount: 5}, tagged)
	require.NoError(t, err)
	assert.EqualValues(t, 2, stale.Count)
	assert.False(t, stale.Erasure.IsSet())

	started, err := owner.SiteContactErasuresCreate(ctx, &siteapi.SiteStartContactErasureInput{ConfirmedCount: 2}, tagged)
	require.NoError(t, err)
	assert.True(t, started.Erasure.IsSet())
	// test writes: these writes change what the filter matches after the confirmation, which the erasure must not follow
	body := testhelper.SiteContactEdit(ctx, t, owner, fixtures.InitechID, fixtures.ContactBystanderID, func(in *siteapi.SiteUpdateContactInput) {
		in.Tags = []string{}
	})
	_, err = owner.SiteContactsUpdate(ctx, body, siteapi.SiteContactsUpdateParams{
		WorkspaceID: selectionParams.WorkspaceID, ContactID: idStr(fixtures.ContactBystanderID),
	})
	require.NoError(t, err)
	late, err := owner.SiteContactsCreate(ctx, &siteapi.SiteCreateContactInput{
		Email: siteapi.NewOptString("late@example.com"), Tags: []string{fixtures.TagInitechName},
	}, siteapi.SiteContactsCreateParams{WorkspaceID: selectionParams.WorkspaceID})
	require.NoError(t, err)

	env.PerformEnqueuedJobs(t, bulkerasure.RunArgs{})

	erased := lookup(t, owner, selectionParams.WorkspaceID, fixtures.ContactErasableEmail)
	assert.False(t, erased.ContactHeld)
	bystander := lookup(t, owner, selectionParams.WorkspaceID, fixtures.ContactBystanderEmail)
	assert.False(t, bystander.ContactHeld)
	_, err = owner.SiteContactsGet(ctx, siteapi.SiteContactsGetParams{WorkspaceID: selectionParams.WorkspaceID, ContactID: late.ID})
	require.NoError(t, err)
}

func TestContactErasureIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	owner := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	member := env.SiteActor(t, fixtures.InitechMemberMaxEmail)
	one := &siteapi.SiteStartContactErasureInput{ContactIds: contactIDs(fixtures.ContactErasableID), ConfirmedCount: 1}

	// A choice of nobody is never the erasure of everybody.
	_, err := owner.SiteContactErasuresCreate(ctx, &siteapi.SiteStartContactErasureInput{ContactIds: []siteapi.EntityID{}, ConfirmedCount: 1}, selectionParams)
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	_, err = member.SiteContactErasuresCreate(ctx, one, selectionParams)
	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	_, err = member.SiteContactErasuresList(ctx, erasuresParams)
	testhelper.SiteRefusal(t, err, http.StatusForbidden)

	// test writes: the first erasure is half of the rule under test: one of many Contacts runs in a Workspace, a Segment's or a selection's
	_, err = owner.SiteSegmentErasuresCreate(ctx, &siteapi.SiteStartSegmentErasureInput{ConfirmedCount: 2}, erasureParams)
	require.NoError(t, err)
	_, err = owner.SiteContactErasuresCreate(ctx, one, selectionParams)
	testhelper.SiteRefusal(t, err, http.StatusConflict)
}

// The erasure of a selection re-checks no Condition, so it holds no Tag while it runs.
func TestContactErasureOfASelectionHoldsNoTag(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	// test writes: the erasure as its start stores it, without a Segment, is what the Tag's removal reads
	started, err := owner.SiteContactErasuresCreate(ctx, &siteapi.SiteStartContactErasureInput{
		ContactIds: contactIDs(fixtures.ContactBobID), ConfirmedCount: 1,
	}, siteapi.SiteContactErasuresCreateParams{WorkspaceID: idStr(fixtures.AcmeID)})
	require.NoError(t, err)
	assert.True(t, started.Erasure.IsSet())

	err = owner.SiteTagsDelete(ctx, siteapi.SiteTagsDeleteParams{WorkspaceID: idStr(fixtures.AcmeID), TagID: idStr(fixtures.TagUnusedID)})
	require.NoError(t, err)
}

// An erasure the Workspace does not have is not found as an erasure: one of a selection has no Segment to
// miss.
func TestContactErasureTheWorkspaceLacksIsNotFound(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)

	_, readErr := owner.SiteContactErasuresGet(t.Context(), siteapi.SiteContactErasuresGetParams{WorkspaceID: selectionParams.WorkspaceID, ErasureID: idStr(999999)})
	_, stopErr := owner.SiteContactErasuresStop(t.Context(), siteapi.SiteContactErasuresStopParams{WorkspaceID: selectionParams.WorkspaceID, ErasureID: idStr(999999)})

	read := testhelper.SiteRefusal(t, readErr, http.StatusNotFound)
	stopped := testhelper.SiteRefusal(t, stopErr, http.StatusNotFound)
	assert.Equal(t, "erasure of contacts not found", testhelper.SiteMessage(read))
	assert.Equal(t, "erasure of contacts not found", testhelper.SiteMessage(stopped))
}
