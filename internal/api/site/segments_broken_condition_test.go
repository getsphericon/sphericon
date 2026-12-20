package site_test

import (
	"errors"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A stored Condition is checked when it is written, so one the contract cannot read is a broken
// row: the read fails with a server error, never answering the Segment without its Condition.
func TestASegmentWhoseStoredConditionDoesNotDecodeFailsTheRead(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.CrackedOwnerEmail)

	_, err := c.SiteSegmentsGet(t.Context(), siteapi.SiteSegmentsGetParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.CrackedID), SegmentId: idStr(fixtures.SegmentCrackedUndecodableID)})

	failed, ok := errors.AsType[*siteapi.ProblemDetailsStatusCodeWithHeaders](err)
	require.True(t, ok, "a problem: %v", err)
	require.Equal(t, http.StatusInternalServerError, failed.StatusCode)
}
