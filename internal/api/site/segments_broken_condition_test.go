package site_test

import (
	"net/http"
	"testing"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A stored Condition is checked when it is written, so one the contract cannot read is a broken
// row: the read fails with a server error, never answering the Segment without its Condition.
func TestASegmentWhoseStoredConditionDoesNotDecodeFailsTheRead(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.CrackedOwnerEmail)
	params := siteapi.SiteSegmentsGetParams{WorkspaceID: eid(fixtures.CrackedID), SegmentID: eid(fixtures.SegmentCrackedUndecodableID)}

	_, err := owner.SiteSegmentsGet(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusInternalServerError)
}
