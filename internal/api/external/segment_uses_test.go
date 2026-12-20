package external_test

import (
	"net/http"
	"testing"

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
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeSegmentsRead)

	uses, err := c.SegmentUsesList(t.Context(), externalapi.SegmentUsesListParams{SegmentId: entityIDString(fixtures.SegmentRenewalAudienceID)})
	require.NoError(t, err)
	type shown struct {
		ID      externalapi.EntityId
		Kind    externalapi.UsedByKind
		Name    string
		Version int
	}
	got := make([]shown, 0, len(uses.Items))
	for _, use := range uses.Items {
		got = append(got, shown{use.ID, use.Kind, string(use.Name), int(use.SegmentVersion)})
	}
	assert.Equal(t, []shown{{entityIDString(fixtures.BroadcastScheduledRenewalID), externalapi.UsedByKindBroadcast, "Renewal reminder", 1}}, got)

	none, err := c.SegmentUsesList(t.Context(), externalapi.SegmentUsesListParams{SegmentId: entityIDString(fixtures.SegmentActiveID)})
	require.NoError(t, err)
	assert.Empty(t, none.Items)

	_, err = c.SegmentUsesList(t.Context(), externalapi.SegmentUsesListParams{SegmentId: entityIDString(999999)})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
}
