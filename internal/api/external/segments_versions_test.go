package external_test

import (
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

const (
	extVersionFirst  = `{"kind":"group","combinator":"and","entries":[{"kind":"tag","name":"first","operator":"has"}]}`
	extVersionSecond = `{"kind":"group","combinator":"and","entries":[{"kind":"tag","name":"second","operator":"has"}]}`
)

func extVersionNumbers(items []externalapi.SegmentVersionResource) []externalapi.VersionNumber {
	return lo.Map(items, func(v externalapi.SegmentVersionResource, _ int) externalapi.VersionNumber { return v.Number })
}

// /api makes a version for each save that changes the Condition, lists the versions newest first by
// page number (ADR 0342) and reads one by number; a rename makes none and still moves the Revision, and an edit on a
// stale Revision is refused as before (ADR 0316).
func TestExternalSegmentVersions(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeSegmentsWrite, apitokens.ScopeSegmentsRead)
	ctx := t.Context()
	created, err := c.SegmentsCreate(ctx, &externalapi.CreateSegmentInput{
		Name: "Versioned", Condition: testhelper.ConditionInput[externalapi.SegmentConditionInput](t, extVersionFirst),
	}, externalapi.SegmentsCreateParams{})
	require.NoError(t, err)
	segment := created.Response
	changed, err := c.SegmentsUpdate(ctx, &externalapi.UpdateSegmentInput{
		Condition: externalapi.NewOptSegmentConditionInput(testhelper.ConditionInput[externalapi.SegmentConditionInput](t, extVersionSecond)),
	}, externalapi.SegmentsUpdateParams{SegmentID: segment.ID, IfMatch: testhelper.ETag(int64(segment.Revision))})
	require.NoError(t, err)
	renamed, err := c.SegmentsUpdate(ctx, &externalapi.UpdateSegmentInput{Name: externalapi.NewOptName("Renamed")},
		externalapi.SegmentsUpdateParams{SegmentID: segment.ID, IfMatch: testhelper.ETag(int64(changed.Response.Revision))})
	require.NoError(t, err)
	_, stale := c.SegmentsUpdate(ctx, &externalapi.UpdateSegmentInput{Name: externalapi.NewOptName("Stale")},
		externalapi.SegmentsUpdateParams{SegmentID: segment.ID, IfMatch: testhelper.ETag(int64(segment.Revision))})

	list, err := c.SegmentVersionsList(ctx, externalapi.SegmentVersionsListParams{SegmentID: segment.ID, PageSize: externalapi.NewOptInt32(1)})
	require.NoError(t, err)
	next, err := c.SegmentVersionsList(ctx, externalapi.SegmentVersionsListParams{SegmentID: segment.ID, PageSize: externalapi.NewOptInt32(1), Page: externalapi.NewOptInt32(2)})
	require.NoError(t, err)
	one, err := c.SegmentVersionsGet(ctx, externalapi.SegmentVersionsGetParams{SegmentID: segment.ID, SegmentVersionNumber: 1})
	require.NoError(t, err)

	assert.EqualValues(t, 1, segment.Version)
	assert.EqualValues(t, 2, changed.Response.Version)
	assert.EqualValues(t, 2, renamed.Response.Version)
	assert.Greater(t, renamed.Response.Revision, changed.Response.Revision, "weak assert: a rename moves the Revision")
	testhelper.ExternalRefusal(t, stale, http.StatusPreconditionFailed)
	assert.Equal(t, []externalapi.VersionNumber{2}, extVersionNumbers(list.Items))
	assert.Equal(t, []externalapi.VersionNumber{1}, extVersionNumbers(next.Items))
	assert.Equal(t, int32(2), list.TotalItems, "the totals count every version")
	assert.Equal(t, int32(2), list.TotalPages)
	want1 := testhelper.Document(t, segment.Condition)
	got1 := testhelper.Document(t, one.Condition)
	assert.JSONEq(t, want1, got1)
}

// A version of another Workspace's Segment is not found, and the read needs the Segment read scope.
func TestExternalSegmentVersionOfAnotherWorkspaceIsNotFound(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeSegmentsRead)

	_, err := c.SegmentVersionsGet(t.Context(), externalapi.SegmentVersionsGetParams{SegmentID: entityIDString(fixtures.SegmentGlobexID), SegmentVersionNumber: 1})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)

	noScope := env.ExternalScoped(t, apitokens.ScopeContactsRead)
	_, err = noScope.SegmentVersionsGet(t.Context(), externalapi.SegmentVersionsGetParams{SegmentID: entityIDString(fixtures.SegmentProPlanID), SegmentVersionNumber: 1})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
}
