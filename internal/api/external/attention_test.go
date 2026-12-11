package external_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/holdreason"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// attentionAbout is the item of the report of that kind about the object.
func attentionAbout(items []externalapi.AttentionItem, kind externalapi.AttentionKind, object externalapi.AttentionObjectSum) (externalapi.AttentionItem, bool) {
	return lo.Find(items, func(item externalapi.AttentionItem) bool {
		return item.Kind == kind && item.Object == externalapi.NewNilAttentionObject(externalapi.AttentionObject{OneOf: object})
	})
}

// A read-scoped token sees the same lost Sending domain as a Workspace member.
func TestAttentionGetShowsTheLostDomain(t *testing.T) {
	env := testhelper.Setup(t)
	report, err := env.ExternalScoped(t, apitokens.ScopeAttentionRead).AttentionGet(t.Context())
	require.NoError(t, err)
	lost, ok := attentionAbout(report.Response.Items, externalapi.AttentionKindSendingDomainVerificationLost,
		externalapi.NewAttentionSendingDomainObjectAttentionObjectSum(externalapi.AttentionSendingDomainObject{
			Type: externalapi.AttentionSendingDomainObjectTypeSendingDomain, ID: testhelper.EID[externalapi.EntityId](fixtures.SendingDomainLostID),
		}))
	require.True(t, ok)
	assert.Equal(t, externalapi.AttentionSeverityBlocked, lost.Severity)
	assert.False(t, lost.Since.Null)
}

// A held Broadcast reads with the Channel it sends on. Fixtures: Meridian's newsletter is held for
// its unverified domain; its Telegram Broadcast is held here for want of an Integration.
func TestAttentionGetShowsAHeldBroadcastWithItsChannel(t *testing.T) {
	env := testhelper.Setup(t)
	require.NoError(t, env.DB.Scoped(fixtures.MeridianID).Broadcast().UpdateOneID(fixtures.BroadcastMeridianTelegramID).
		SetHoldReason(holdreason.NoIntegration).Exec(t.Context()))
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.MeridianID, apitokens.ScopeAttentionRead))
	report, err := c.AttentionGet(t.Context())
	require.NoError(t, err)

	email, ok := attentionAbout(report.Response.Items, externalapi.AttentionKindBroadcastHeld, heldBroadcast(fixtures.BroadcastMeridianFromNewsID, externalapi.BroadcastChannelEmail))
	require.True(t, ok)
	assert.Equal(t, externalapi.AttentionSeverityBlocked, email.Severity)
	assert.True(t, email.Since.Null)
	_, ok = attentionAbout(report.Response.Items, externalapi.AttentionKindBroadcastHeld, heldBroadcast(fixtures.BroadcastMeridianTelegramID, externalapi.BroadcastChannelTelegram))
	assert.True(t, ok)
}

// heldBroadcast is the object of an item about a Broadcast of the Channel.
func heldBroadcast(id int64, channel externalapi.BroadcastChannel) externalapi.AttentionObjectSum {
	return externalapi.NewAttentionBroadcastObjectAttentionObjectSum(externalapi.AttentionBroadcastObject{
		Type: externalapi.AttentionBroadcastObjectTypeBroadcast, ID: testhelper.EID[externalapi.EntityId](id), Channel: channel,
	})
}

func TestAttentionGetShowsMissingPostalAddress(t *testing.T) {
	env := testhelper.Setup(t)
	env.ClearPostalAddress(t, fixtures.AcmeID)
	report, err := env.ExternalScoped(t, apitokens.ScopeAttentionRead).AttentionGet(t.Context())
	require.NoError(t, err)
	assert.Contains(t, report.Response.Items, externalapi.AttentionItem{
		Kind: externalapi.AttentionKindPostalAddressMissing, Severity: externalapi.AttentionSeverityBlocked,
		Object: externalapi.NilAttentionObject{Null: true}, Since: externalapi.NilTimestamp{Null: true},
	})
}

func TestAttentionGetReturnsAnEmptyListForAHealthyWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.VandelayID, apitokens.ScopeAttentionRead))
	report, err := c.AttentionGet(t.Context())
	require.NoError(t, err)
	assert.Empty(t, report.Response.Items)
}

func TestAttentionGetRequiresItsReadScope(t *testing.T) {
	env := testhelper.Setup(t)
	_, err := env.ExternalScoped(t, apitokens.ScopeContactsRead).AttentionGet(t.Context())
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
}

func TestAttentionGetOmitsWorkspaceStanding(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	client := env.ExternalScoped(t, apitokens.ScopeAttentionRead)
	before, err := client.AttentionGet(ctx)
	require.NoError(t, err)
	now := env.FixturesNow()
	env.SuspendWorkspace(ctx, fixtures.AcmeID, now)
	env.ExtendHold(ctx, fixtures.AcmeID, fixtures.HoldAcmeLapsedID, now.Add(time.Hour))
	after, err := client.AttentionGet(ctx)
	require.NoError(t, err)
	require.ElementsMatch(t, before.Response.Items, after.Response.Items)
}
