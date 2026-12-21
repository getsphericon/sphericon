package site_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
)

// An edit's step may name a disabled Integration; publishing the Automation arms every send step,
// so it is a 409 while any step's Integration cannot send, though the other step's can.
func TestSiteAutomationPublishIsAConflictWhileAStepsIntegrationCannotSend(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspaceID := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	id := idStr(fixtures.AutomationHoldDemoID)
	_, err := c.SiteAutomationsUpdate(ctx, &siteapi.SiteUpdateAutomationInput{
		Steps: testhelper.SitePathEdit(
			siteEmailStepVia(siteapi.OptNilEntityID{}),
			siteEmailStepVia(siteapi.NewOptNilEntityID(idStr(fixtures.IntegrationAcmeSesID))),
		),
	}, siteapi.SiteAutomationsUpdateParams{WorkspaceID: workspaceID, AutomationID: id})
	require.NoError(t, err)

	_, err = c.SiteAutomationsPublish(ctx, &siteapi.RevisionInput{Revision: siteapi.Revision(env.AutomationRevision(ctx, t, testhelper.Key(id)))}, siteapi.SiteAutomationsPublishParams{WorkspaceID: workspaceID, AutomationID: id})

	conflict := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Contains(t, testhelper.SiteMessage(conflict), "cannot send")
}

// An edit may name a disabled Integration; scheduling the Broadcast arms its send, so it is a 409
// while the Integration cannot send, and the Broadcast stays a draft.
func TestSiteBroadcastScheduleIsAConflictWhileItsIntegrationCannotSend(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspaceID := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	id := idStr(fixtures.BroadcastDraftID)
	_, err := c.SiteEmailBroadcastsUpdate(ctx, testhelper.SiteEmailEdit(ctx, t, c, fixtures.AcmeID, testhelper.Key(id), func(in *siteapi.SiteUpdateEmailBroadcastInput) {
		in.IntegrationID = siteapi.NewNilEntityID(idStr(fixtures.IntegrationAcmeSesID))
	}), siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceID: workspaceID, BroadcastID: id})
	require.NoError(t, err)

	_, err = c.SiteBroadcastsSchedule(ctx, &siteapi.SiteScheduleBroadcastInput{Revision: siteapi.Revision(env.BroadcastRevision(ctx, t, testhelper.Key(id))),
		Schedule: testhelper.SiteMoment(time.Now().Add(time.Hour)),
	}, siteapi.SiteBroadcastsScheduleParams{WorkspaceID: workspaceID, BroadcastID: id})

	conflict := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Contains(t, testhelper.SiteMessage(conflict), "cannot send")
	status := env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastDraftID).SendState
	assert.Equal(t, sendstate.Draft, status)
}
