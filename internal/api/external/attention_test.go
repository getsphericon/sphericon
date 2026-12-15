package external_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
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
	lost, ok := attentionAbout(report.Items, externalapi.AttentionKindSendingDomainVerificationLost,
		externalapi.NewAttentionSendingDomainObjectAttentionObjectSum(externalapi.AttentionSendingDomainObject{
			Type: externalapi.AttentionSendingDomainObjectTypeSendingDomain, ID: entityIDString(fixtures.SendingDomainLostID),
		}))
	require.True(t, ok)
	assert.Equal(t, externalapi.AttentionSeverityBlocked, lost.Severity)
	assert.False(t, lost.Since.Null)
}

// A held Broadcast reads with the Channel it sends on. Fixtures: Unrouted's newsletter is held for
// its unverified domain; its Telegram Broadcast is held for want of an Integration.
func TestAttentionGetShowsAHeldBroadcastWithItsChannel(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.UnroutedID, apitokens.ScopeAttentionRead))
	report, err := c.AttentionGet(t.Context())
	require.NoError(t, err)

	email, ok := attentionAbout(report.Items, externalapi.AttentionKindBroadcastHeld, heldBroadcast(fixtures.BroadcastUnroutedNewsletterID, externalapi.BroadcastChannelEmail))
	require.True(t, ok)
	assert.Equal(t, externalapi.AttentionSeverityBlocked, email.Severity)
	assert.True(t, email.Since.Null)
	_, ok = attentionAbout(report.Items, externalapi.AttentionKindBroadcastHeld, heldBroadcast(fixtures.BroadcastUnroutedTelegramID, externalapi.BroadcastChannelTelegram))
	assert.True(t, ok)
}

// heldBroadcast is the object of an item about a Broadcast of the Channel.
func heldBroadcast(id int64, channel externalapi.BroadcastChannel) externalapi.AttentionObjectSum {
	return externalapi.NewAttentionBroadcastObjectAttentionObjectSum(externalapi.AttentionBroadcastObject{
		Type: externalapi.AttentionBroadcastObjectTypeBroadcast, ID: entityIDString(id), Channel: channel,
	})
}

func TestAttentionGetShowsMissingPostalAddress(t *testing.T) {
	env := testhelper.Setup(t)
	report, err := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.PostlessID, apitokens.ScopeAttentionRead)).AttentionGet(t.Context())
	require.NoError(t, err)
	assert.Contains(t, report.Items, externalapi.AttentionItem{
		Kind: externalapi.AttentionKindPostalAddressMissing, Severity: externalapi.AttentionSeverityBlocked,
		Object: externalapi.NilAttentionObject{Null: true}, Since: externalapi.NilTimestamp{Null: true},
		Count: 1, MailboxProvider: externalapi.NilMailboxProvider{Null: true}, StatusCode: externalapi.NilString{Null: true},
	})
}

func TestAttentionGetReturnsAnEmptyListForAHealthyWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.VandelayID, apitokens.ScopeAttentionRead))
	report, err := c.AttentionGet(t.Context())
	require.NoError(t, err)
	assert.Empty(t, report.Items)
}

func TestAttentionGetRequiresItsReadScope(t *testing.T) {
	env := testhelper.Setup(t)
	_, err := env.ExternalScoped(t, apitokens.ScopeContactsRead).AttentionGet(t.Context())
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
}

// Frozen is suspended and held by Staff: its report holds the one item its SMTP Integration earns
// (no Inbound adapter) and none for the suspension or the hold, since the standing is the Workspace's, not an
// item to fix.
func TestAttentionGetOmitsWorkspaceStanding(t *testing.T) {
	env := testhelper.Setup(t)
	client := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.FrozenID, apitokens.ScopeAttentionRead))

	report, err := client.AttentionGet(t.Context())

	require.NoError(t, err)
	kinds := lo.Map(report.Items, func(item externalapi.AttentionItem, _ int) externalapi.AttentionKind { return item.Kind })
	assert.Equal(t, []externalapi.AttentionKind{externalapi.AttentionKindIntegrationNoInboundAdapter}, kinds)
}
