package site_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

const (
	versionTagFirst  = `{"kind":"group","combinator":"and","entries":[{"kind":"tag","name":"first","operator":"has"}]}`
	versionTagSecond = `{"kind":"group","combinator":"and","entries":[{"kind":"tag","name":"second","operator":"has"}]}`
	// versionTagFirstSpelledOtherwise is versionTagFirst with its keys in another order.
	versionTagFirstSpelledOtherwise = `{"entries":[{"operator":"has","name":"first","kind":"tag"}],"combinator":"and","kind":"group"}`
)

func versionNumbers(items []siteapi.SegmentVersionResource) []siteapi.VersionNumber {
	return lo.Map(items, func(v siteapi.SegmentVersionResource, _ int) siteapi.VersionNumber { return v.Number })
}

func listSegmentVersions(t *testing.T, c *siteapi.Client, segment siteapi.EntityId) []siteapi.SegmentVersionResource {
	t.Helper()
	page, err := c.SiteSegmentVersionsList(t.Context(), siteapi.SiteSegmentVersionsListParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), SegmentId: segment,
	})
	require.NoError(t, err)
	return page.Items
}

// A new Segment has version 1, and a save that changes its Condition makes the next one with its
// author (ADR 0316): the versions read newest first, each with its Condition.
func TestSiteSegmentSavesVersionsOfItsCondition(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	ws := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)

	created, err := c.SiteSegmentsCreate(ctx, &siteapi.CreateSegmentInput{
		Name: "Versioned", Condition: testhelper.ConditionInput[siteapi.SegmentConditionInput](t, versionTagFirst),
	}, siteapi.SiteSegmentsCreateParams{WorkspaceId: ws})
	require.NoError(t, err)
	updated, err := c.SiteSegmentsUpdate(ctx, &siteapi.SiteUpdateSegmentInput{
		Condition: siteapi.NewOptSegmentConditionInput(testhelper.ConditionInput[siteapi.SegmentConditionInput](t, versionTagSecond)),
	}, siteapi.SiteSegmentsUpdateParams{WorkspaceId: ws, SegmentId: created.ID})
	require.NoError(t, err)

	versions := listSegmentVersions(t, c, created.ID)
	assert.EqualValues(t, 1, created.Version)
	assert.EqualValues(t, 2, updated.Version)
	assert.Equal(t, []siteapi.VersionNumber{2, 1}, versionNumbers(versions))
	want1 := testhelper.Document(t, updated.Condition)
	got1 := testhelper.Document(t, versions[0].Condition)
	assert.JSONEq(t, want1, got1)
	want2 := testhelper.Document(t, created.Condition)
	got2 := testhelper.Document(t, versions[1].Condition)
	assert.JSONEq(t, want2, got2)
	author, ok := versions[0].Author.Get()
	require.True(t, ok, "a save by a person names its author")
	assert.Equal(t, siteapi.AuthorKindUser, author.Kind)
	assert.Equal(t, "John", author.User.Value.Name)
}

// A rename, an archive, an unarchive and a save of the same Condition (spelled otherwise or not) make
// no version, and a rename still moves the Revision (ADR 0316).
func TestSiteSegmentSavesThatLeaveTheConditionMakeNoVersion(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	ws := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)
	created, err := c.SiteSegmentsCreate(ctx, &siteapi.CreateSegmentInput{
		Name: "Steady", Condition: testhelper.ConditionInput[siteapi.SegmentConditionInput](t, versionTagFirst),
	}, siteapi.SiteSegmentsCreateParams{WorkspaceId: ws})
	require.NoError(t, err)
	params := siteapi.SiteSegmentsUpdateParams{WorkspaceId: ws, SegmentId: created.ID}

	renamed, err := c.SiteSegmentsUpdate(ctx, &siteapi.SiteUpdateSegmentInput{Name: siteapi.NewOptName("Steadier")}, params)
	require.NoError(t, err)
	_, err = c.SiteSegmentsUpdate(ctx, &siteapi.SiteUpdateSegmentInput{
		Condition: siteapi.NewOptSegmentConditionInput(testhelper.ConditionInput[siteapi.SegmentConditionInput](t, versionTagFirst)),
	}, params)
	require.NoError(t, err)
	_, err = c.SiteSegmentsUpdate(ctx, &siteapi.SiteUpdateSegmentInput{
		Condition: siteapi.NewOptSegmentConditionInput(testhelper.ConditionInput[siteapi.SegmentConditionInput](t, versionTagFirstSpelledOtherwise)),
	}, params)
	require.NoError(t, err)
	_, err = c.SiteSegmentsArchive(ctx, siteapi.SiteSegmentsArchiveParams{WorkspaceId: ws, SegmentId: created.ID})
	require.NoError(t, err)
	unarchived, err := c.SiteSegmentsUnarchive(ctx, siteapi.SiteSegmentsUnarchiveParams{WorkspaceId: ws, SegmentId: created.ID})
	require.NoError(t, err)

	assert.Greater(t, renamed.Revision, created.Revision, "weak assert: a rename moves the Revision")
	assert.EqualValues(t, 1, renamed.Version)
	assert.EqualValues(t, 1, unarchived.Version)
	stored := listSegmentVersions(t, c, created.ID)
	assert.Equal(t, []siteapi.VersionNumber{1}, versionNumbers(stored))
}

// A Segment's versions are read a page at a time, newest first, and one by its number; a version of
// another Workspace's Segment is not found.
func TestSiteSegmentVersionsPageAndReadByNumber(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	ws := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)
	created, err := c.SiteSegmentsCreate(ctx, &siteapi.CreateSegmentInput{
		Name: "Paged", Condition: testhelper.ConditionInput[siteapi.SegmentConditionInput](t, versionTagFirst),
	}, siteapi.SiteSegmentsCreateParams{WorkspaceId: ws})
	require.NoError(t, err)
	_, err = c.SiteSegmentsUpdate(ctx, &siteapi.SiteUpdateSegmentInput{
		Condition: siteapi.NewOptSegmentConditionInput(testhelper.ConditionInput[siteapi.SegmentConditionInput](t, versionTagSecond)),
	}, siteapi.SiteSegmentsUpdateParams{WorkspaceId: ws, SegmentId: created.ID})
	require.NoError(t, err)

	second, err := c.SiteSegmentVersionsList(ctx, siteapi.SiteSegmentVersionsListParams{
		WorkspaceId: ws, SegmentId: created.ID, PageSize: siteapi.NewOptInt32(1), Page: siteapi.NewOptInt32(2),
	})
	require.NoError(t, err)
	first, err := c.SiteSegmentVersionsGet(ctx, siteapi.SiteSegmentVersionsGetParams{WorkspaceId: ws, SegmentId: created.ID, Number: 1})
	require.NoError(t, err)
	_, errNumber := c.SiteSegmentVersionsGet(ctx, siteapi.SiteSegmentVersionsGetParams{WorkspaceId: ws, SegmentId: created.ID, Number: 3})
	_, errForeign := c.SiteSegmentVersionsGet(ctx, siteapi.SiteSegmentVersionsGetParams{WorkspaceId: ws, SegmentId: idStr(fixtures.SegmentGlobexID), Number: 1})

	assert.Equal(t, []siteapi.VersionNumber{1}, versionNumbers(second.Items))
	want3 := testhelper.Document(t, created.Condition)
	got3 := testhelper.Document(t, first.Condition)
	assert.JSONEq(t, want3, got3)
	testhelper.SiteRefusal(t, errNumber, http.StatusNotFound)
	testhelper.SiteRefusal(t, errForeign, http.StatusNotFound, "another workspace's segment has no version here")
}

// A Segment that existed before versions were kept has version 1, equal to its Condition (the
// migration's, which the fixtures repeat).
func TestSiteSegmentOfTheFixturesHasVersionOneEqualToItsCondition(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	segment, err := c.SiteSegmentsGet(t.Context(), siteapi.SiteSegmentsGetParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), SegmentId: idStr(fixtures.SegmentProPlanID)})
	require.NoError(t, err)
	versions := listSegmentVersions(t, c, segment.ID)

	assert.EqualValues(t, 1, segment.Version)
	assert.Equal(t, []siteapi.VersionNumber{1}, versionNumbers(versions))
	want4 := testhelper.Document(t, segment.Condition)
	got4 := testhelper.Document(t, versions[0].Condition)
	assert.JSONEq(t, want4, got4)
}
