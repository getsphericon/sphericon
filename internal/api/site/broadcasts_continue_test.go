package site_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
)

// A member continues a Broadcast held for its bounces (ADR 0269): the hold is lifted, and the Audit
// log records who accepted its bounces.
func TestSiteBroadcastsContinueLiftsTheHoldForBouncesAndIsAudited(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.DuetOwnerEmail)
	params := siteapi.SiteBroadcastsContinueParams{WorkspaceID: eid(fixtures.DuetID), BroadcastID: eid(fixtures.BroadcastDuetHeldID)}
	form := &siteapi.RevisionInput{Revision: 1}

	continued, err := owner.SiteBroadcastsContinue(t.Context(), form, params)

	require.NoError(t, err)
	assert.True(t, continued.HoldReason.Null)
	assert.Equal(t, siteapi.BroadcastSendStateSending, continued.SendState)
	entries := env.AuditEntries(t, fixtures.DuetID, "broadcast.update")
	require.Equal(t, []auditaction.Action{"broadcast.update"}, lo.Map(entries, func(e *events.AuditEntry, _ int) auditaction.Action { return e.Action }))
	diff, err := json.Marshal(entries[0].Diff)
	require.NoError(t, err)
	assert.Contains(t, string(diff), "bounces_accepted_at")
	assert.Equal(t, fixtures.DuetOwnerName, entries[0].Actor.Name, "the Audit entry names who accepted the bounces")
}

func TestSiteBroadcastsContinueRefusesAStaleRevision(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.DuetOwnerEmail)
	params := siteapi.SiteBroadcastsContinueParams{WorkspaceID: eid(fixtures.DuetID), BroadcastID: eid(fixtures.BroadcastDuetHeldID)}
	form := &siteapi.RevisionInput{Revision: 1000}

	_, err := owner.SiteBroadcastsContinue(t.Context(), form, params)

	refused := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Equal(t, "the broadcast changed since it was opened", refused.Form.Value)
	stored := env.Unscoped.Broadcast.GetX(t.Context(), fixtures.BroadcastDuetHeldID)
	assert.Equal(t, new(holdreason.HighBounces), stored.HoldReason, "a refused Continue lifts nothing")
}

func TestSiteBroadcastsContinueRefusesABroadcastNotHeldForItsBounces(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteBroadcastsContinueParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastSendingID)}
	form := &siteapi.RevisionInput{Revision: 1}

	_, err := john.SiteBroadcastsContinue(t.Context(), form, params)

	refused := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Equal(t, "only a broadcast held for hard bounces or content refusals can be continued", refused.Form.Value)
}

// Needs attention carries the held Broadcast with the hard bounces, the messages sent and the
// Recipients left.
func TestAHoldForBouncesIsAnAttentionItemWithItsFigures(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.DuetOwnerEmail)
	params := siteapi.SiteAttentionGetParams{WorkspaceID: eid(fixtures.DuetID)}

	attention, err := owner.SiteAttentionGet(t.Context(), params)

	require.NoError(t, err)
	held, ok := testhelper.AttentionItemAbout(attention.Items, siteapi.AttentionKindBroadcastHeld, fixtures.BroadcastDuetHeldID)
	require.True(t, ok)
	assert.Equal(t, siteapi.HoldReasonHighBounces, held.HoldReason.Value)
	assert.Equal(t, siteapi.AttentionBounces{HardBounces: 0, Sent: 8, Left: 4}, held.Bounces.Value)
	assert.False(t, held.Since.Null, "it began when it was held")
}
