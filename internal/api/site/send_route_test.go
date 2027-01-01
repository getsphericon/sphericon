package site_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/definitionstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
)

// A draft's step may name a disabled Integration; publishing the Automation arms every send step,
// so it is a 409 while any step's Integration cannot send, though the other step's can.
func TestSiteAutomationPublishIsAConflictWhileAStepsIntegrationCannotSend(t *testing.T) {
	env := testhelper.Setup(t)
	quinn := env.SiteActor(t, fixtures.QuillOwnerQuinnEmail)
	params := siteapi.SiteAutomationsPublishParams{WorkspaceID: eid(fixtures.QuillID), AutomationID: eid(fixtures.AutomationQuillRouteID)}
	form := &siteapi.RevisionInput{Revision: 1}

	_, err := quinn.SiteAutomationsPublish(t.Context(), form, params)

	refused := testhelper.SiteRefusal(t, err, http.StatusConflict)
	message := testhelper.SiteMessage(refused)
	assert.Contains(t, message, "cannot send")
	stored := env.Unscoped.Automation.GetX(t.Context(), fixtures.AutomationQuillRouteID)
	assert.Equal(t, definitionstate.ActivityStateInactive, stored.ActivityState)
}

// A draft may name a disabled Integration; scheduling the Broadcast arms its send, so it is a 409
// while the Integration cannot send, and the Broadcast stays a draft.
func TestSiteBroadcastScheduleIsAConflictWhileItsIntegrationCannotSend(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteBroadcastsScheduleParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastDraftOnDisabledSesID)}
	form := inAnHour(1)

	_, err := john.SiteBroadcastsSchedule(t.Context(), form, params)

	refused := testhelper.SiteRefusal(t, err, http.StatusConflict)
	message := testhelper.SiteMessage(refused)
	assert.Contains(t, message, "cannot send")
	stored := env.Unscoped.Broadcast.GetX(t.Context(), fixtures.BroadcastDraftOnDisabledSesID)
	assert.Equal(t, sendstate.Draft, stored.SendState)
	assert.Nil(t, stored.ScheduledAt)
}
