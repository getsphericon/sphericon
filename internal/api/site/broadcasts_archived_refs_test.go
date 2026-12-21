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
	workspaceID := siteapi.SiteEmailBroadcastsCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)}

	_, err := c.SiteEmailBroadcastsCreate(ctx, &siteapi.SiteCreateEmailBroadcastInput{
		Name:      "retired",
		Content:   testhelper.SiteEmailContent(siteapi.EmailBroadcastContentInput{}),
		SegmentId: siteapi.NewOptEntityId(idStr(fixtures.SegmentArchivedID)),
	}, workspaceID)
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)

	_, err = c.SiteEmailBroadcastsCreate(ctx, &siteapi.SiteCreateEmailBroadcastInput{
		Name:          "retired",
		Content:       testhelper.SiteEmailContent(siteapi.EmailBroadcastContentInput{}),
		IntegrationId: siteapi.NewOptNilEntityId(idStr(fixtures.IntegrationAcmeArchivedID)),
		SegmentId:     siteapi.NewOptEntityId(testhelper.EID[siteapi.EntityId](fixtures.SegmentAllContactsAcmeID)),
	}, workspaceID)
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)

	stored := env.Unscoped.Broadcast.Query().Where(broadcast.Name("retired")).IDsX(ctx)
	assert.Empty(t, stored, "a refused create stores nothing")
}

// An update that changes the Segment or Integration to an archived one is refused; one that writes
// back the stored Segment, archived since, is not checked again, so the draft stays editable.
func TestSiteBroadcastsUpdateRefusesAnArchivedSegmentOrIntegration(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	params := siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), BroadcastId: idStr(fixtures.BroadcastDraftID)}
	before := env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastDraftID)

	_, err := c.SiteEmailBroadcastsUpdate(ctx, testhelper.SiteEmailEdit(ctx, t, c, fixtures.AcmeID, testhelper.Key(params.BroadcastId), func(in *siteapi.SiteUpdateEmailBroadcastInput) {
		in.SegmentId = siteapi.NewNilEntityId(idStr(fixtures.SegmentArchivedID))
	}), params)
	problem := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.FieldDetails(problem.Errors), "/segmentId", "the refusal is placed on segmentId")

	_, err = c.SiteEmailBroadcastsUpdate(ctx, testhelper.SiteEmailEdit(ctx, t, c, fixtures.AcmeID, testhelper.Key(params.BroadcastId), func(in *siteapi.SiteUpdateEmailBroadcastInput) {
		in.IntegrationId = siteapi.NewNilEntityId(idStr(fixtures.IntegrationAcmeArchivedID))
	}), params)
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)

	after := env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastDraftID)
	assert.Equal(t, before.SegmentID, after.SegmentID, "a refused update changes nothing")
	assert.Equal(t, before.IntegrationID, after.IntegrationID)

	// The draft's Segment is archived after it was chosen: a rename writes it back unchanged.
	_, err = c.SiteEmailBroadcastsUpdate(ctx, testhelper.SiteEmailEdit(ctx, t, c, fixtures.AcmeID, testhelper.Key(params.BroadcastId), func(in *siteapi.SiteUpdateEmailBroadcastInput) {
		in.SegmentId = siteapi.NewNilEntityId(idStr(fixtures.SegmentProPlanID))
	}), params)
	require.NoError(t, err)
	_, err = c.SiteSegmentsArchive(ctx, siteapi.SiteSegmentsArchiveParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), SegmentId: idStr(fixtures.SegmentProPlanID)})
	require.NoError(t, err)
	renamed, err := c.SiteEmailBroadcastsUpdate(ctx, testhelper.SiteEmailEdit(ctx, t, c, fixtures.AcmeID, testhelper.Key(params.BroadcastId), func(in *siteapi.SiteUpdateEmailBroadcastInput) {
		in.Name = "Renamed"
	}), params)
	require.NoError(t, err)
	assert.Equal(t, testhelper.EID[siteapi.EntityId](fixtures.SegmentProPlanID), renamed.SegmentId.Or(testhelper.EID[siteapi.EntityId](0)))
}
