package needsattentionreport_test

import (
	"context"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/integrationproviderstate"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/needsattentionreport"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
)

// itemsOf is what needs attention in the Workspace, as the Instance's report reads it.
func itemsOf(t *testing.T, env *testhelper.TestEnv, workspaceID int64) []needsattentionreport.Item {
	t.Helper()
	items, err := testhelper.Module[*needsattentionreport.UseCase](env).Items(t.Context(), env.DB.Scoped(workspaceID))
	require.NoError(t, err)
	return items
}

// kinds is the kind of every item, in the order the report gives them.
func kinds(items []needsattentionreport.Item) []needsattentionreport.Kind {
	return lo.Map(items, func(i needsattentionreport.Item, _ int) needsattentionreport.Kind { return i.Kind })
}

// itemAbout is the item of the kind about the subject id, and whether there is one.
func itemAbout(items []needsattentionreport.Item, kind needsattentionreport.Kind, id int64) (needsattentionreport.Item, bool) {
	return lo.Find(items, func(i needsattentionreport.Item) bool {
		return i.Kind == kind && i.Subject != nil && i.Subject.ID == id
	})
}

// itemOfKind is the item of the kind, and whether there is one.
func itemOfKind(items []needsattentionreport.Item, kind needsattentionreport.Kind) (needsattentionreport.Item, bool) {
	return lo.Find(items, func(i needsattentionreport.Item) bool { return i.Kind == kind })
}

func TestAHealthyWorkspaceNeedsNoAttention(t *testing.T) {
	// Vandelay's mail of the last 7 days is a scenario of the deliverability warning's: at day 60 it has none.
	env := testhelper.Setup(t, testhelper.WithClock(daysAgo(quietDay)))

	items := itemsOf(t, env, fixtures.VandelayID)

	assert.Empty(t, items)
}

func TestAFailedReaderFailsTheRead(t *testing.T) {
	env := testhelper.Setup(t)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	items, err := testhelper.Module[*needsattentionreport.UseCase](env).Items(ctx, env.DB.Scoped(fixtures.AcmeID))

	require.Error(t, err)
	assert.Nil(t, items)
}

// Fixtures: Acme's Sending domain lost.acme.com lost its DKIM record, and two of its Webhook
// endpoints disabled themselves; two of its enabled email Integrations name no Inbound adapter.
func TestWhatStopsMailComesBeforeWhatFailed(t *testing.T) {
	env := testhelper.Setup(t)

	items := itemsOf(t, env, fixtures.AcmeID)

	assert.Equal(t, []needsattentionreport.Kind{
		needsattentionreport.KindSendingDomainVerificationLost,
		needsattentionreport.KindIntegrationNoInboundAdapter,
		needsattentionreport.KindIntegrationNoInboundAdapter,
		needsattentionreport.KindWebhookDisabled,
		needsattentionreport.KindWebhookDisabled,
	}, kinds(items))
	lost := items[0]
	assert.Equal(t, needsattentionreport.SeverityBlocked, lost.Severity)
	assert.Equal(t, &needsattentionreport.Subject{Type: needsattentionreport.ObjectSendingDomain, ID: fixtures.SendingDomainLostID, Name: fixtures.SendingDomainLostDomain}, lost.Subject)
	assert.NotNil(t, lost.Since, "the moment the record was found gone")
	disabled, ok := itemAbout(items, needsattentionreport.KindWebhookDisabled, fixtures.WebhookCodebasicsDisabledID)
	require.True(t, ok)
	assert.Equal(t, needsattentionreport.SeverityNotice, disabled.Severity)
	assert.NotNil(t, disabled.Since, "the moment it disabled itself")
}

// Which Broadcasts are held, and that a Workspace-level hold is left to the layout, is the broadcasts
// module's to test (Held). Fixtures: Meridian's scheduled Broadcast from news.meridian.test is held
// for that unverified domain.
func TestAHeldBroadcastIsABlockedItemThatSaysWhy(t *testing.T) {
	env := testhelper.Setup(t)

	items := itemsOf(t, env, fixtures.MeridianID)

	held, ok := itemAbout(items, needsattentionreport.KindBroadcastHeld, fixtures.BroadcastMeridianFromNewsID)
	require.True(t, ok)
	assert.Equal(t, needsattentionreport.SeverityBlocked, held.Severity)
	assert.Equal(t, new(holdreason.UnverifiedDomain), held.HoldReason)
}

// Fixtures: Meridian's stopped relay was stopped by its provider; its default is on probation and in
// its provider's sandbox. An item names the Integration's Channel, whose settings page holds it.
func TestTheProviderStandingOfAnIntegrationIsAnItem(t *testing.T) {
	env := testhelper.Setup(t)

	items := itemsOf(t, env, fixtures.MeridianID)

	stopped, ok := itemAbout(items, needsattentionreport.KindIntegrationProviderStopped, fixtures.IntegrationMeridianStoppedID)
	require.True(t, ok)
	assert.Equal(t, needsattentionreport.SeverityBlocked, stopped.Severity)
	require.NotNil(t, stopped.Subject)
	assert.Equal(t, channels.Email, stopped.Subject.Channel)
	probation, ok := itemAbout(items, needsattentionreport.KindIntegrationProviderProbation, fixtures.IntegrationMeridianDefaultID)
	require.True(t, ok)
	assert.Equal(t, needsattentionreport.SeverityDegraded, probation.Severity)
	sandbox, ok := itemAbout(items, needsattentionreport.KindIntegrationProviderSandbox, fixtures.IntegrationMeridianDefaultID)
	require.True(t, ok)
	assert.Equal(t, needsattentionreport.SeverityDegraded, sandbox.Severity)
}

// Fixtures: Refused's relay had its credentials refused at the moment its provider state holds.
func TestAnIntegrationWhoseCredentialsTheProviderRefusedIsABlockedItemSinceTheRefusal(t *testing.T) {
	env := testhelper.Setup(t)
	refusedAt := *env.Unscoped.IntegrationProviderState.Query().
		Where(integrationproviderstate.IntegrationID(fixtures.IntegrationRefusedRelayID)).OnlyX(t.Context()).ProviderRefusedAt

	items := itemsOf(t, env, fixtures.RefusedID)

	refused, ok := itemAbout(items, needsattentionreport.KindIntegrationProviderRefused, fixtures.IntegrationRefusedRelayID)
	require.True(t, ok)
	assert.Equal(t, needsattentionreport.SeverityBlocked, refused.Severity)
	require.NotNil(t, refused.Since)
	assert.True(t, refusedAt.Equal(*refused.Since), "since is when the provider refused, got %v", *refused.Since)
}

// When a provider limit is spent is the integrations module's to test (ProviderStandings).
// Fixtures: Strained's default Integration sent two messages over the last 24 hours, under a
// Provider limit of one a day.
func TestASpentProviderLimitIsAnItem(t *testing.T) {
	env := testhelper.Setup(t)

	items := itemsOf(t, env, fixtures.StrainedID)

	spent, ok := itemAbout(items, needsattentionreport.KindProviderLimitSpent, fixtures.IntegrationStrainedDefaultID)
	require.True(t, ok)
	assert.Equal(t, needsattentionreport.SeverityDegraded, spent.Severity)
}

// Fixtures: Strained sent two messages over the last 24 hours under a Send cap of one; the harness
// runs in the saas Mode, which has Send caps.
func TestASpentSendCapIsAnItemOfTheWorkspaceItself(t *testing.T) {
	env := testhelper.Setup(t)

	items := itemsOf(t, env, fixtures.StrainedID)

	capped, ok := itemOfKind(items, needsattentionreport.KindSendCapSpent)
	require.True(t, ok)
	assert.Equal(t, needsattentionreport.SeverityDegraded, capped.Severity)
	assert.Nil(t, capped.Subject, "the Send cap is the Workspace's own")
}

// Fixtures: two Enrollments of Meridian's welcome failed within the last hours, a third eight days ago.
func TestTheRunsOfAnAutomationThatFailedThisWeekAreOneItemWithTheirCount(t *testing.T) {
	env := testhelper.Setup(t)

	items := itemsOf(t, env, fixtures.MeridianID)

	failed, ok := itemAbout(items, needsattentionreport.KindEnrollmentsFailed, fixtures.AutomationMeridianWelcomeID)
	require.True(t, ok)
	assert.Equal(t, 2, failed.Count, "the run of eight days ago is no longer an item")
	assert.Equal(t, needsattentionreport.SeverityNotice, failed.Severity)
	assert.NotNil(t, failed.Since, "when the first of them failed")
}

// Fixtures: Noticing's Broadcast BroadcastNoticingFailed failed a day ago.
func TestABroadcastThatFailedThisWeekIsAnItemSinceItFailed(t *testing.T) {
	env := testhelper.Setup(t)
	failedAt := *env.Unscoped.Broadcast.GetX(t.Context(), fixtures.BroadcastNoticingFailedID).FailedAt

	items := itemsOf(t, env, fixtures.NoticingID)

	failed, ok := itemAbout(items, needsattentionreport.KindBroadcastFailed, fixtures.BroadcastNoticingFailedID)
	require.True(t, ok)
	assert.Equal(t, needsattentionreport.SeverityNotice, failed.Severity)
	require.NotNil(t, failed.Since)
	assert.True(t, failedAt.Equal(*failed.Since), "since is when it failed, got %v", *failed.Since)
}

// Fixtures: Noticing's Broadcast BroadcastNoticingFailedLongAgo failed eight days ago and was edited
// an hour ago.
func TestABroadcastThatFailedLongAgoIsNoItemAfterAnEdit(t *testing.T) {
	env := testhelper.Setup(t)

	items := itemsOf(t, env, fixtures.NoticingID)

	_, failed := itemAbout(items, needsattentionreport.KindBroadcastFailed, fixtures.BroadcastNoticingFailedLongAgoID)
	assert.False(t, failed, "a rename does not bring back a failure of eight days ago")
}

// Within a severity the older problem comes first, whichever reader found it; one with no start
// comes last (TestABlockedItemWithAStartComesBeforeOneWithNone).
// Fixtures: Noticing's Webhook endpoint WebhookNoticingDisabled was disabled three days ago and
// WebhookNoticingGone disabled itself five hours ago; its failed Broadcast failed a day ago, after
// the first and before the second.
func TestNoticesComeOldestFirst(t *testing.T) {
	env := testhelper.Setup(t)

	items := itemsOf(t, env, fixtures.NoticingID)

	type about struct {
		Kind needsattentionreport.Kind
		ID   int64
	}
	notices := lo.FilterMap(items, func(i needsattentionreport.Item, _ int) (about, bool) {
		return about{i.Kind, lo.FromPtr(i.Subject).ID}, i.Severity == needsattentionreport.SeverityNotice
	})
	assert.Equal(t, []about{
		{needsattentionreport.KindWebhookDisabled, fixtures.WebhookNoticingDisabledID},
		{needsattentionreport.KindBroadcastFailed, fixtures.BroadcastNoticingFailedID},
		{needsattentionreport.KindWebhookDisabled, fixtures.WebhookNoticingGoneID},
	}, notices)
}

// A blocked problem with a start comes before one with none, though its reader yields it later.
// Fixtures: Refused's default Integration was stopped by its provider, which records no start, and
// its relay, read after it, had its credentials refused.
func TestABlockedItemWithAStartComesBeforeOneWithNone(t *testing.T) {
	env := testhelper.Setup(t)

	items := itemsOf(t, env, fixtures.RefusedID)

	first, ok := lo.Find(items, func(i needsattentionreport.Item) bool { return i.Severity == needsattentionreport.SeverityBlocked })
	require.True(t, ok)
	assert.Equal(t, needsattentionreport.KindIntegrationProviderRefused, first.Kind)
	assert.Equal(t, &needsattentionreport.Subject{Type: needsattentionreport.ObjectIntegration, ID: fixtures.IntegrationRefusedRelayID, Name: fixtures.IntegrationRefusedRelayName, Channel: channels.Email}, first.Subject)
}

// A verified Sending domain whose last DMARC lookup found no record is not bulk-ready (ADR 0012), which
// the sendingdomains module tests (NotBulkReady): Gmail and Yahoo reject or spam-folder its bulk mail,
// so it is degraded (ADR 0209), an item that names it. Fixtures: mail.acme.com is verified and its
// last lookup found a record; Strained's verified domain's last lookup found none.
func TestAVerifiedDomainWithoutADMARCRecordIsDegraded(t *testing.T) {
	env := testhelper.Setup(t)
	withRecord := itemsOf(t, env, fixtures.AcmeID)

	items := itemsOf(t, env, fixtures.StrainedID)

	_, acmeListed := itemAbout(withRecord, needsattentionreport.KindSendingDomainNotBulkReady, fixtures.SendingDomainVerifiedID)
	assert.False(t, acmeListed)
	degraded, ok := itemAbout(items, needsattentionreport.KindSendingDomainNotBulkReady, fixtures.SendingDomainStrainedID)
	require.True(t, ok)
	assert.Equal(t, needsattentionreport.SeverityDegraded, degraded.Severity)
	assert.Equal(t, fixtures.SendingDomainStrainedDomain, degraded.Subject.Name)
	assert.Nil(t, degraded.Since)
}

// Fixtures: Acme has email Integrations and an address; Postless has email Integrations and none.
// While its postal address is empty a Workspace's marketing email cannot be armed (ADR 0156), so the
// item is blocked (ADR 0209).
func TestAWorkspaceWithAnEmailIntegrationAndNoPostalAddressNeedsAttention(t *testing.T) {
	env := testhelper.Setup(t)
	withAddress := kinds(itemsOf(t, env, fixtures.AcmeID))

	items := itemsOf(t, env, fixtures.PostlessID)

	assert.NotContains(t, withAddress, needsattentionreport.KindPostalAddressMissing)
	missing, ok := itemOfKind(items, needsattentionreport.KindPostalAddressMissing)
	require.True(t, ok)
	assert.Equal(t, needsattentionreport.SeverityBlocked, missing.Severity)
	assert.Nil(t, missing.Subject, "the address is the Workspace's own")
}
