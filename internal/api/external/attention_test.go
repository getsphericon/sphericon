package external_test

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcastrecipient"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/sending/callbackinterpretation"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/inboundfacts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/inboundadapter"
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
		Bounces: externalapi.NilAttentionBounces{Null: true}, Abuse: externalapi.NilAbuseWarning{Null: true},
	})
}

// Vandelay's fixtures hold bad traffic of the last days (the abuse freeze's, 6 days old), which the
// deliverability warning reads over 7 days (ADR 0273): the clock stands two days on, where the Workspace
// has none of it in its window.
func TestAttentionGetReturnsAnEmptyListForAHealthyWorkspace(t *testing.T) {
	env := testhelper.SetupAtFixturesDaysAgo(t, -2)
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

// The warning names the Sending domain, the rate and the counts behind it, as the console's item
// does (ADR 0273): Vandelay's mail domain had 10 hard bounces of 200 sent over the last 7 days.
func TestAttentionGetShowsTheRateBehindTheDeliverabilityWarning(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithoutLicense(), testhelper.WithClock(func() time.Time { return time.Now().Add(-79 * 24 * time.Hour) }))
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.VandelayID, apitokens.ScopeAttentionRead))

	report, err := c.AttentionGet(t.Context())

	require.NoError(t, err)
	warning, ok := lo.Find(report.Items, func(i externalapi.AttentionItem) bool {
		return i.Kind == externalapi.AttentionKindDeliverabilityWarning
	})
	require.True(t, ok)
	assert.Equal(t, externalapi.AttentionSeverityDegraded, warning.Severity)
	abuse := warning.Abuse.Value
	assert.Equal(t, "mail.vandelay.test", abuse.Domain)
	assert.Equal(t, externalapi.AbuseMetricBounce, abuse.Metric)
	assert.InDelta(t, 0.05, abuse.Rate, 1e-9)
	assert.EqualValues(t, 10, abuse.Count)
	assert.EqualValues(t, 200, abuse.Total)
	assert.True(t, warning.Bounces.Null, "the bounces are the held Broadcast's")
}

// A Broadcast held for its bounces reads with the hard bounces, the messages sent and the Recipients
// left, as the console's item does (ADR 0269). The hold comes of ten hard bounces the provider reports.
func TestAttentionGetShowsTheHardBouncesOfABroadcastHeldForThem(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.BouncedID)
	integration, err := s.Integration().Get(ctx, fixtures.IntegrationBouncedDefaultID)
	require.NoError(t, err)
	recipients := env.Unscoped.BroadcastRecipient.Query().Where(broadcastrecipient.BroadcastID(fixtures.BroadcastBouncedSmallID)).Order(ent.Asc(broadcastrecipient.FieldID)).AllX(ctx)
	for i, rec := range recipients[:10] {
		msg := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.BroadcastRecipientID(rec.ID)).OnlyX(ctx)
		notice := inboundfacts.DeliveryNotice{
			ID: fmt.Sprintf("notice-%d", i), Channel: "email", Destination: msg.Destination, Kind: inboundfacts.Bounce,
			Hard: true, StatusCode: "5.1.1", MessageID: *msg.ProviderMessageID,
		}
		// test writes: the provider's reports of the bounces are the input the hold is read from
		require.NoError(t, testhelper.Module[*callbackinterpretation.Module](env).Interpret(ctx, s, callbackinterpretation.InterpretInput{
			Integration: integration, Adapter: inboundadapter.Adapter("sns"), Result: inboundfacts.Result{Notices: []inboundfacts.DeliveryNotice{notice}},
		}))
	}
	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.BouncedID, apitokens.ScopeAttentionRead))

	report, err := c.AttentionGet(ctx)

	require.NoError(t, err)
	held, ok := lo.Find(report.Items, func(i externalapi.AttentionItem) bool { return i.Kind == externalapi.AttentionKindBroadcastHeld })
	require.True(t, ok)
	assert.EqualValues(t, 10, held.Bounces.Value.HardBounces)
	assert.EqualValues(t, 20, held.Bounces.Value.Sent)
	assert.EqualValues(t, 5, held.Bounces.Value.Left)
}

func TestAttentionGetShowsMissingConsentStatement(t *testing.T) {
	env := testhelper.Setup(t)
	report, err := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.PostlessID, apitokens.ScopeAttentionRead)).AttentionGet(t.Context())
	require.NoError(t, err)
	assert.Contains(t, report.Items, externalapi.AttentionItem{
		Kind: externalapi.AttentionKindConsentStatementMissing, Severity: externalapi.AttentionSeverityBlocked,
		Object: externalapi.NilAttentionObject{Null: true}, Since: externalapi.NilTimestamp{Null: true},
		Count: 1, MailboxProvider: externalapi.NilMailboxProvider{Null: true}, StatusCode: externalapi.NilString{Null: true},
		Bounces: externalapi.NilAttentionBounces{Null: true}, Abuse: externalapi.NilAbuseWarning{Null: true},
	})
}
