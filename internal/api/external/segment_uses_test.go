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

// A token with the Segment read scope alone reads where a Segment is used (ADR 0316): the scheduled
// Broadcast of the Segment's fixture pinned version 1 while the Segment is at version 2, and a
// Segment nothing armed uses has none.
func TestExternalSegmentUsesNameTheArmedUsesWithTheirPinnedVersion(t *testing.T) {
	type shown struct {
		ID      externalapi.EntityID
		Kind    externalapi.UsedByKind
		Name    string
		Version int
	}
	for name, tc := range map[string]struct {
		segmentID int64
		uses      []shown
	}{
		"a scheduled Broadcast pins it": {fixtures.SegmentRenewalAudienceID,
			[]shown{{entityIDString(fixtures.BroadcastScheduledRenewalID), externalapi.UsedByKindBroadcast, "Renewal reminder", 1}}},
		"nothing armed uses it": {fixtures.SegmentActiveID, []shown{}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.ExternalScoped(t, apitokens.ScopeSegmentsRead)

			uses, err := c.SegmentUsesList(t.Context(), externalapi.SegmentUsesListParams{SegmentID: entityIDString(tc.segmentID)})

			require.NoError(t, err)
			got := lo.Map(uses.Items, func(use externalapi.SegmentUse, _ int) shown {
				return shown{use.ID, use.Kind, string(use.Name), int(use.SegmentVersion)}
			})
			assert.Equal(t, tc.uses, got)
		})
	}
}

// A Segment of another Workspace is not found, not one that nothing uses.
func TestExternalSegmentUsesOfAnotherWorkspacesSegmentAreNotFound(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeSegmentsRead)

	_, err := c.SegmentUsesList(t.Context(), externalapi.SegmentUsesListParams{SegmentID: entityIDString(fixtures.SegmentGlobexID)})

	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
}
