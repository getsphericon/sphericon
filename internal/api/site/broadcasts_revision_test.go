package site_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
)

// Send now from an editor loaded before the draft's segment was changed names the revision it showed:
// it is refused, and nothing is sent (ADR 0119).
func TestSiteBroadcastsSendRefusesAStaleRevision(t *testing.T) {
	env := testhelper.Setup(t)
	// test writes: a stale revision after a concurrent edit is the rule: the segment change is that edit
	_, err := testhelper.Module[*broadcasts.Module](env).SetSegment(t.Context(), scoped.New(env.DB, fixtures.AcmeID), fixtures.BroadcastDraftID,
		broadcasts.SetSegmentInput{Revision: 1, SegmentID: fixtures.SegmentProPlanID})
	require.NoError(t, err)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteBroadcastsSendParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastDraftID)}
	form := &siteapi.RevisionInput{Revision: 1}

	_, err = john.SiteBroadcastsSend(t.Context(), form, params)

	refused := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Equal(t, "the broadcast changed since it was opened", refused.Form.Value)
	stored := env.Unscoped.Broadcast.GetX(t.Context(), fixtures.BroadcastDraftID)
	assert.Equal(t, sendstate.Draft, stored.SendState)
}

// Schedule names the revision it was made on and is compared too (ADR 0119).
func TestSiteBroadcastsScheduleRefusesAStaleRevision(t *testing.T) {
	env := testhelper.Setup(t)
	renameAs(t, env, aliceInApp, "Saved since")
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteBroadcastsScheduleParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastDraftID)}
	form := scheduleForm(testhelper.SiteLocal(time.Now().Add(time.Hour)))

	_, err := john.SiteBroadcastsSchedule(t.Context(), form, params)

	refused := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Equal(t, "the broadcast changed since it was opened", refused.Form.Value)
	stored := env.Unscoped.Broadcast.GetX(t.Context(), fixtures.BroadcastDraftID)
	assert.Equal(t, sendstate.Draft, stored.SendState)
}

// The revision a Save carries is not compared: a Save made on an old read is written over a newer
// one (ADR 0205).
func TestSiteBroadcastsUpdateOnAnOldRevisionWritesOverANewerOne(t *testing.T) {
	env := testhelper.Setup(t)
	renameAs(t, env, aliceInApp, "Saved since")
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastDraftID)}
	form := fakeBroadcastForm(gofakeit.New(1))
	form.Revision = asRead(1)

	updated, err := john.SiteEmailBroadcastsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, form.Name, updated.Name)
}

// A Broadcast past draft is refused for what it is, whatever revision the request carries: reading
// it again would change nothing, so the refusal does not say it changed.
func TestSiteBroadcastsUpdateRefusesASentBroadcastBeforeItsRevision(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastSentID)}
	form := fakeBroadcastForm(gofakeit.New(1))
	form.Revision = asRead(6)

	_, err := john.SiteEmailBroadcastsUpdate(t.Context(), form, params)

	refused := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Equal(t, "only draft broadcasts can be changed", refused.Form.Value)
}

func TestSiteBroadcastsSendRefusesASentBroadcastBeforeItsRevision(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteBroadcastsSendParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastSentID)}
	form := &siteapi.RevisionInput{Revision: 6}

	_, err := john.SiteBroadcastsSend(t.Context(), form, params)

	refused := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Equal(t, "only draft or scheduled broadcasts can be sent or scheduled", refused.Form.Value)
}
