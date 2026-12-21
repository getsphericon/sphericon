package site_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
)

// heldForBounces puts Acme's sending Broadcast in the state the check leaves it in (ADR 0269), whose
// own tests are the Broadcasts module's.
func heldForBounces(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	// test writes: the hold is the state the check leaves, which the Broadcasts module's tests reach through bounces
	env.Unscoped.Broadcast.UpdateOneID(fixtures.BroadcastSendingID).
		SetHoldReason(holdreason.HighBounces).SetBounceHeldAt(env.FixturesNow()).ExecX(t.Context())
}

func continueParams(id int64) siteapi.SiteBroadcastsContinueParams {
	return siteapi.SiteBroadcastsContinueParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), BroadcastID: testhelper.EID[siteapi.EntityID](id)}
}

// A member continues a Broadcast held for its bounces: the hold is lifted, the Broadcast keeps
// when it was held, and the Audit log records who accepted its bounces.
func TestSiteContinueLiftsTheHoldForBouncesAndIsAudited(t *testing.T) {
	env := testhelper.Setup(t)
	heldForBounces(t, env)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	held, err := owner.SiteBroadcastsGet(t.Context(), siteapi.SiteBroadcastsGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), BroadcastID: testhelper.EID[siteapi.EntityID](fixtures.BroadcastSendingID)})
	require.NoError(t, err)
	assert.Equal(t, siteapi.HoldReasonHighBounces, held.HoldReason.Value)

	b, err := owner.SiteBroadcastsContinue(t.Context(), &siteapi.RevisionInput{Revision: held.Revision}, continueParams(fixtures.BroadcastSendingID))

	require.NoError(t, err)
	assert.True(t, b.HoldReason.Null)
	assert.Equal(t, siteapi.BroadcastSendStateSending, b.SendState)
	entries := entriesNamed(t, env, fixtures.OwnerJohnEmail, testhelper.EID[siteapi.EntityID](fixtures.AcmeID), "broadcast.update")
	require.NotEmpty(t, entries)
	diff, err := json.Marshal(entries[0].Diff.Value)
	require.NoError(t, err)
	assert.Contains(t, string(diff), "bounces_accepted_at")
	assert.Equal(t, "John", entries[0].Actor.Name.Value, "the Audit entry names who accepted the bounces")
}

func TestSiteContinueIsRefusedWithAStaleRevisionAndOnABroadcastNotHeldForItsBounces(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	revision := siteapi.Revision(env.BroadcastRevision(t.Context(), t, fixtures.BroadcastSendingID))

	_, notHeld := owner.SiteBroadcastsContinue(t.Context(), &siteapi.RevisionInput{Revision: revision}, continueParams(fixtures.BroadcastSendingID))
	heldForBounces(t, env)
	_, stale := owner.SiteBroadcastsContinue(t.Context(), &siteapi.RevisionInput{Revision: revision + 1000}, continueParams(fixtures.BroadcastSendingID))

	testhelper.SiteRefusal(t, notHeld, http.StatusConflict)
	testhelper.SiteRefusal(t, stale, http.StatusConflict)
}

// The Broadcast's page reads how many bounced hard, and Needs attention carries the item with the
// hard bounces, the messages sent and the Recipients left.
func TestAHoldForBouncesIsAnAttentionItemWithItsFigures(t *testing.T) {
	env := testhelper.Setup(t)
	heldForBounces(t, env)

	items := attentionOf(t, env.SiteActor(t, fixtures.OwnerJohnEmail), testhelper.EID[siteapi.EntityID](fixtures.AcmeID))

	item, ok := testhelper.AttentionItemAbout(items, siteapi.AttentionKindBroadcastHeld, fixtures.BroadcastSendingID)
	require.True(t, ok)
	assert.Equal(t, siteapi.HoldReasonHighBounces, item.HoldReason.Value)
	figures, ok := item.Bounces.Get()
	require.True(t, ok, "the item says how many bounced")
	assert.Zero(t, figures.HardBounces)
	assert.False(t, item.Since.Null, "it began when it was held")
}
