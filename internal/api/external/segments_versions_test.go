package external_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/segmentversion"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

const extVersionSecond = `{"kind":"group","combinator":"and","entries":[{"kind":"tag","name":"second","operator":"has"}]}`

func extVersionNumbers(items []externalapi.SegmentVersionResource) []externalapi.VersionNumber {
	return lo.Map(items, func(v externalapi.SegmentVersionResource, _ int) externalapi.VersionNumber { return v.Number })
}

// storedSegmentVersions are the version numbers stored for the Segment, oldest first.
func storedSegmentVersions(t *testing.T, env *testhelper.TestEnv, segmentID int64) []int {
	t.Helper()
	versions, err := env.Unscoped.SegmentVersion.Query().Where(segmentversion.SegmentID(segmentID)).Order(ent.Asc(segmentversion.FieldNumber)).All(t.Context())
	require.NoError(t, err)
	return lo.Map(versions, func(v *ent.SegmentVersion, _ int) int { return int(v.Number) })
}

// /api makes a version for each save that changes the Condition (ADR 0316).
func TestExternalSegmentsAChangeOfTheConditionMakesAVersion(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeSegmentsWrite)
	params := externalapi.SegmentsUpdateParams{SegmentID: entityIDString(fixtures.SegmentActiveID), IfMatch: testhelper.ETag(1)}
	form := &externalapi.UpdateSegmentInput{Condition: externalapi.NewOptSegmentConditionInput(testhelper.ConditionInput[externalapi.SegmentConditionInput](t, extVersionSecond))}

	changed, err := c.SegmentsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, externalapi.VersionNumber(2), changed.Response.Version)
	stored := env.Unscoped.Segment.GetX(t.Context(), fixtures.SegmentActiveID)
	assert.Equal(t, testhelper.ETag(stored.Revision), changed.ETag)
	second := env.Unscoped.SegmentVersion.Query().
		Where(segmentversion.SegmentID(fixtures.SegmentActiveID), segmentversion.Number(2)).OnlyX(t.Context())
	kept := testhelper.JSONOf(t, &changed.Response.Condition)
	assert.JSONEq(t, extVersionSecond, kept)
	written := testhelper.Document(t, second.Condition)
	assert.JSONEq(t, extVersionSecond, written)
}

// A rename makes no version and still moves the Revision.
func TestExternalSegmentsARenameMakesNoVersion(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeSegmentsWrite)
	params := externalapi.SegmentsUpdateParams{SegmentID: entityIDString(fixtures.SegmentRenewalAudienceID), IfMatch: testhelper.ETag(2)}
	form := &externalapi.UpdateSegmentInput{Name: externalapi.NewOptName("Renamed")}

	renamed, err := c.SegmentsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, externalapi.VersionNumber(2), renamed.Response.Version)
	assert.Equal(t, externalapi.Revision(3), renamed.Response.Revision)
	versions := storedSegmentVersions(t, env, fixtures.SegmentRenewalAudienceID)
	assert.Equal(t, []int{1, 2}, versions)
	stored := env.Unscoped.Segment.GetX(t.Context(), fixtures.SegmentRenewalAudienceID)
	assert.Equal(t, testhelper.ETag(stored.Revision), renamed.ETag)
}

// An edit on a stale Revision is refused (ADR 0316). The fixture Segment is at revision 3.
func TestExternalSegmentsUpdateOnAStaleRevisionIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.SegStatesID, apitokens.ScopeSegmentsWrite))
	params := externalapi.SegmentsUpdateParams{SegmentID: entityIDString(fixtures.SegmentStatesAuthoredID), IfMatch: testhelper.ETag(2)}
	form := &externalapi.UpdateSegmentInput{Name: externalapi.NewOptName("Stale")}

	_, err := c.SegmentsUpdate(t.Context(), form, params)

	refused := testhelper.ExternalRefusal(t, err, http.StatusPreconditionFailed)
	assert.Equal(t, externalapi.ProblemCodeRevisionChanged, refused.Code)
	stored, err := env.Unscoped.Segment.Get(t.Context(), fixtures.SegmentStatesAuthoredID)
	require.NoError(t, err)
	assert.Equal(t, "Written by three", stored.Name)
	assert.Equal(t, int64(3), stored.Revision)
}

// The versions are listed newest first by page number (ADR 0342), and the totals count every one.
func TestExternalSegmentVersionsList(t *testing.T) {
	for name, tc := range map[string]struct {
		page    int32
		numbers []externalapi.VersionNumber
	}{
		"the first page": {1, []externalapi.VersionNumber{2}},
		"the next one":   {2, []externalapi.VersionNumber{1}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.ExternalScoped(t, apitokens.ScopeSegmentsRead)
			params := externalapi.SegmentVersionsListParams{
				SegmentID: entityIDString(fixtures.SegmentRenewalAudienceID), PageSize: externalapi.NewOptInt32(1), Page: externalapi.NewOptInt32(tc.page),
			}

			list, err := c.SegmentVersionsList(t.Context(), params)

			require.NoError(t, err)
			numbers := extVersionNumbers(list.Items)
			assert.Equal(t, tc.numbers, numbers)
			assert.Equal(t, int32(2), list.TotalItems)
			assert.Equal(t, int32(2), list.TotalPages)
		})
	}
}

// A version is read by number: version 1 holds the Condition the Segment had then.
func TestExternalSegmentVersionsGet(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeSegmentsRead)
	params := externalapi.SegmentVersionsGetParams{SegmentID: entityIDString(fixtures.SegmentRenewalAudienceID), SegmentVersionNumber: 1}

	version, err := c.SegmentVersionsGet(t.Context(), params)

	require.NoError(t, err)
	read := testhelper.JSONOf(t, &version.Condition)
	assert.JSONEq(t, `{"kind":"group","combinator":"and","entries":[{"kind":"tag","name":"renewal-due","operator":"has"}]}`, read)
}

// A version of another Workspace's Segment is not found, and the read needs the Segment read scope.
func TestExternalSegmentVersionsGetIsRefused(t *testing.T) {
	for name, tc := range map[string]struct {
		scope     apitokens.Scope
		segmentID int64
		status    int
	}{
		"another Workspace's Segment": {apitokens.ScopeSegmentsRead, fixtures.SegmentGlobexID, http.StatusNotFound},
		"without the scope":           {apitokens.ScopeContactsRead, fixtures.SegmentRenewalAudienceID, http.StatusForbidden},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.ExternalScoped(t, tc.scope)

			_, err := c.SegmentVersionsGet(t.Context(), externalapi.SegmentVersionsGetParams{SegmentID: entityIDString(tc.segmentID), SegmentVersionNumber: 1})

			testhelper.ExternalRefusal(t, err, tc.status)
		})
	}
}
