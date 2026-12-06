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
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A read-scoped token sees the same lost Sending domain as a Workspace member.
func TestAttentionGetShowsTheLostDomain(t *testing.T) {
	env := testhelper.Setup(t)
	report, err := env.ExternalScoped(t, apitokens.ScopeAttentionRead).AttentionGet(t.Context())
	require.NoError(t, err)
	lost, ok := lo.Find(report.Items, func(item externalapi.AttentionItem) bool {
		return item.Kind == externalapi.AttentionKindSendingDomainVerificationLost && item.Object.Value.ID == fixtures.SendingDomainLostID
	})
	require.True(t, ok)
	assert.Equal(t, externalapi.AttentionObjectTypeSendingDomain, lost.Object.Value.Type)
	assert.Equal(t, externalapi.AttentionSeverityBlocked, lost.Severity)
	assert.False(t, lost.Since.Null)
}

func TestAttentionGetShowsAHeldBroadcast(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.MeridianID, apitokens.ScopeAttentionRead))
	report, err := c.AttentionGet(t.Context())
	require.NoError(t, err)
	held, ok := lo.Find(report.Items, func(item externalapi.AttentionItem) bool {
		return item.Kind == externalapi.AttentionKindBroadcastHeld && item.Object.Value.ID == fixtures.BroadcastMeridianFromNewsID
	})
	require.True(t, ok)
	assert.Equal(t, externalapi.AttentionObjectTypeBroadcast, held.Object.Value.Type)
	assert.Equal(t, externalapi.AttentionSeverityBlocked, held.Severity)
	assert.True(t, held.Since.Null)
}

func TestAttentionGetShowsMissingPostalAddress(t *testing.T) {
	env := testhelper.Setup(t)
	env.ClearPostalAddress(t, fixtures.AcmeID)
	report, err := env.ExternalScoped(t, apitokens.ScopeAttentionRead).AttentionGet(t.Context())
	require.NoError(t, err)
	assert.Contains(t, report.Items, externalapi.AttentionItem{
		Kind: externalapi.AttentionKindPostalAddressMissing, Severity: externalapi.AttentionSeverityBlocked,
		Object: externalapi.NilAttentionObject{Null: true}, Since: externalapi.NilTimestamp{Null: true},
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
	require.ElementsMatch(t, before.Items, after.Items)
}
