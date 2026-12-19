package site_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestSiteEnrollmentTargetsSearchPages(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.SiteActor(t, fixtures.DuffOwnerDanEmail)
	params := siteapi.SiteAutomationEnrollmentTargetsListParams{
		WorkspaceId:        idStr(fixtures.EnrollmentTargetWorkspaceID),
		SourceAutomationId: siteapi.NewOptEntityId(idStr(fixtures.EnrollmentTargetSourceID)),
		Search:             siteapi.NewOptString("TARGET"),
		PageSize:           siteapi.NewOptInt32(1),
	}
	first, err := c.SiteAutomationEnrollmentTargetsList(ctx, params)
	require.NoError(t, err)
	assert.EqualValues(t, 2, first.TotalItems)
	assert.EqualValues(t, 2, first.TotalPages)
	assert.Equal(t, []siteapi.EnrollmentTarget{
		{ID: idStr(fixtures.EnrollmentTargetDraftDateID), Name: fixtures.EnrollmentTargetDraftDateName},
	}, first.Items)
	params.Page = siteapi.NewOptInt32(2)
	second, err := c.SiteAutomationEnrollmentTargetsList(ctx, params)
	require.NoError(t, err)
	assert.Equal(t, []siteapi.EnrollmentTarget{
		{ID: idStr(fixtures.EnrollmentTargetDraftSegmentWithLiveID), Name: fixtures.EnrollmentTargetDraftSegmentWithLiveName},
	}, second.Items)

	// A Rule has no source Automation, so the Step’s source is a valid target too.
	params.SourceAutomationId = siteapi.OptEntityId{}
	params.Page = siteapi.NewOptInt32(3)
	withoutSource, err := c.SiteAutomationEnrollmentTargetsList(ctx, params)
	require.NoError(t, err)
	assert.EqualValues(t, 3, withoutSource.TotalItems)
	assert.Equal(t, []siteapi.EnrollmentTarget{
		{ID: idStr(fixtures.EnrollmentTargetSourceID), Name: fixtures.EnrollmentTargetSourceName},
	}, withoutSource.Items)
}

func TestSiteEnrollmentTargetsResolveSavedReference(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.SiteActor(t, fixtures.DuffOwnerDanEmail)
	workspace := idStr(fixtures.EnrollmentTargetWorkspaceID)
	for _, tt := range []struct {
		name      string
		id        int64
		workspace siteapi.EntityId
		reason    siteapi.EnrollmentTargetUnavailableReason
	}{
		{"draft date", fixtures.EnrollmentTargetDraftDateID, workspace, ""},
		{"draft segment with a live event", fixtures.EnrollmentTargetDraftSegmentWithLiveID, workspace, ""},
		{"draft segment", fixtures.EnrollmentTargetDraftSegmentID, workspace, "segmentEntry"},
		{"live date with a draft event", fixtures.EnrollmentTargetLiveDateWithDraftID, workspace, "dateTrigger"},
		{"source Automation", fixtures.EnrollmentTargetSourceID, workspace, "self"},
		{"archived Automation", fixtures.AutomationDuffArchivedID, idStr(fixtures.DuffID), "archived"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := c.SiteAutomationEnrollmentTargetsGet(ctx, siteapi.SiteAutomationEnrollmentTargetsGetParams{
				WorkspaceId:        tt.workspace,
				TargetId:           idStr(tt.id),
				SourceAutomationId: siteapi.NewOptEntityId(idStr(fixtures.EnrollmentTargetSourceID)),
			})
			require.NoError(t, err)
			assert.Equal(t, idStr(tt.id), got.ID)
			assert.NotEmpty(t, got.Name)
			assert.Equal(t, siteapi.NilEnrollmentTargetUnavailableReason{
				Value: tt.reason,
				Null:  tt.reason == "",
			}, got.UnavailableReason)
		})
	}

	_, err := c.SiteAutomationEnrollmentTargetsGet(ctx, siteapi.SiteAutomationEnrollmentTargetsGetParams{
		WorkspaceId: workspace,
		TargetId:    idStr(fixtures.AutomationDuffArchivedID),
	})
	require.Error(t, err)
	var problem *siteapi.ProblemDetailsStatusCodeWithHeaders
	require.ErrorAs(t, err, &problem)
	assert.Equal(t, http.StatusNotFound, problem.StatusCode)
}
