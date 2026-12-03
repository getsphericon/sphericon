package site_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/broadcast"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// An archived Segment or Integration leaves new work: a Broadcast cannot be created with one.
func TestSiteBroadcastsCreateRefusesAnArchivedSegmentOrIntegration(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspaceID := siteapi.SiteBroadcastsCreateParams{WorkspaceId: fixtures.AcmeID}

	_, err := c.SiteBroadcastsCreate(ctx, &siteapi.CreateBroadcastInput{
		Name:      "retired",
		Content:   testhelper.SiteEmail(siteapi.EmailBroadcastContentInput{}),
		SegmentId: siteapi.NewOptEntityId(idStr(fixtures.SegmentArchivedID)),
	}, workspaceID)
	testhelper.SiteRefusal(t, err, http.StatusUnprocessableEntity)

	_, err = c.SiteBroadcastsCreate(ctx, &siteapi.CreateBroadcastInput{
		Name:          "retired",
		Content:       testhelper.SiteEmail(siteapi.EmailBroadcastContentInput{}),
		IntegrationId: siteapi.NewOptNilEntityId(idStr(fixtures.IntegrationAcmeArchivedID)),
		SegmentId:     siteapi.NewOptEntityId(fixtures.SegmentAllContactsAcmeID),
	}, workspaceID)
	testhelper.SiteRefusal(t, err, http.StatusUnprocessableEntity)

	stored := env.DB.Broadcast.Query().Where(broadcast.Name("retired")).IDsX(ctx)
	assert.Empty(t, stored, "a refused create stores nothing")
}

// An update that changes the Segment or Integration to an archived one is refused; one that writes
// back the stored Segment, archived since, is not checked again, so the draft stays editable.
func TestSiteBroadcastsUpdateRefusesAnArchivedSegmentOrIntegration(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	params := siteapi.SiteBroadcastsUpdateParams{WorkspaceId: fixtures.AcmeID, ID: idStr(fixtures.BroadcastDraftID)}
	before := env.DB.Broadcast.GetX(ctx, fixtures.BroadcastDraftID)

	_, err := c.SiteBroadcastsUpdate(ctx, testhelper.SiteEdit(ctx, t, c, fixtures.AcmeID, int64(params.ID), func(in *siteapi.SiteUpdateBroadcastInput) {
		in.SegmentId = siteapi.NewNilEntityId(idStr(fixtures.SegmentArchivedID))
	}), params)
	problem := testhelper.SiteRefusal(t, err, http.StatusUnprocessableEntity)
	assert.Contains(t, problem.Errors.Or(nil), "segmentId", "the refusal is placed on segmentId")

	_, err = c.SiteBroadcastsUpdate(ctx, testhelper.SiteEdit(ctx, t, c, fixtures.AcmeID, int64(params.ID), func(in *siteapi.SiteUpdateBroadcastInput) {
		in.IntegrationId = siteapi.NewNilEntityId(idStr(fixtures.IntegrationAcmeArchivedID))
	}), params)
	testhelper.SiteRefusal(t, err, http.StatusUnprocessableEntity)

	after := env.DB.Broadcast.GetX(ctx, fixtures.BroadcastDraftID)
	assert.Equal(t, before.SegmentID, after.SegmentID, "a refused update changes nothing")
	assert.Equal(t, before.IntegrationID, after.IntegrationID)

	// The draft's Segment is archived after it was chosen: a rename writes it back unchanged.
	_, err = c.SiteBroadcastsUpdate(ctx, testhelper.SiteEdit(ctx, t, c, fixtures.AcmeID, int64(params.ID), func(in *siteapi.SiteUpdateBroadcastInput) {
		in.SegmentId = siteapi.NewNilEntityId(idStr(fixtures.SegmentProPlanID))
	}), params)
	require.NoError(t, err)
	_, err = c.SiteSegmentsArchive(ctx, siteapi.SiteSegmentsArchiveParams{WorkspaceId: fixtures.AcmeID, ID: idStr(fixtures.SegmentProPlanID)})
	require.NoError(t, err)
	renamed, err := c.SiteBroadcastsUpdate(ctx, testhelper.SiteEdit(ctx, t, c, fixtures.AcmeID, int64(params.ID), func(in *siteapi.SiteUpdateBroadcastInput) {
		in.Name = "Renamed"
	}), params)
	require.NoError(t, err)
	assert.EqualValues(t, fixtures.SegmentProPlanID, renamed.SegmentId.Or(0))
}
