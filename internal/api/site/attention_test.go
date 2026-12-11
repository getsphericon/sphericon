package site_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/go-faster/jx"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/holdreason"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/needsattentionreport"
)

// What each item of the report is and when it is one is the use case's
// (internal/usecase/needsattentionreport); these tests hold who reads it and how an item reads.

// attentionOf is what needs attention in the Workspace, as the member c reads it.
func attentionOf(t *testing.T, c *siteapi.Client, workspaceID siteapi.EntityId) []siteapi.SiteAttentionItem {
	t.Helper()
	res, err := c.SiteAttentionGet(t.Context(), siteapi.SiteAttentionGetParams{WorkspaceId: workspaceID})
	require.NoError(t, err)
	return res.Items
}

// reportOf is what needs attention in the Workspace as the use case reads it, for a test of how the
// response reads its items.
func reportOf(t *testing.T, env *testhelper.TestEnv, workspaceID int64) []needsattentionreport.Item {
	t.Helper()
	items, err := testhelper.Module[*needsattentionreport.UseCase](env).Items(t.Context(), env.DB.Scoped(workspaceID))
	require.NoError(t, err)
	return items
}

// kinds is the kind of every item, in the order the list gives them.
func kinds(items []siteapi.SiteAttentionItem) []siteapi.AttentionKind {
	return lo.Map(items, func(i siteapi.SiteAttentionItem, _ int) siteapi.AttentionKind { return i.Kind })
}

// Fixtures: Acme's Sending domain lost.acme.com lost its DKIM record. A plain member reads the
// report as it is, in its order, as an Owner does.
func TestEveryMemberReadsWhatNeedsAttention(t *testing.T) {
	env := testhelper.Setup(t)
	report := lo.Map(reportOf(t, env, fixtures.AcmeID), func(i needsattentionreport.Item, _ int) siteapi.AttentionKind {
		return siteapi.AttentionKind(i.Kind)
	})

	items := attentionOf(t, env.SiteActor(t, fixtures.MemberMaryEmail), testhelper.EID[siteapi.EntityId](fixtures.AcmeID))

	assert.Equal(t, report, kinds(items))
	lost, ok := testhelper.AttentionItemAbout(items, siteapi.AttentionKindSendingDomainVerificationLost, fixtures.SendingDomainLostID)
	require.True(t, ok)
	assert.Equal(t, siteapi.AttentionSeverityBlocked, lost.Severity)
	assert.Equal(t, siteapi.SiteAttentionSubject{OneOf: siteapi.NewSiteAttentionSendingDomainSubjectSiteAttentionSubjectSum(siteapi.SiteAttentionSendingDomainSubject{
		Type: siteapi.SiteAttentionSendingDomainSubjectTypeSendingDomain, ID: testhelper.EID[siteapi.EntityId](fixtures.SendingDomainLostID), Name: fixtures.SendingDomainLostDomain,
	})}, lost.Subject.Value)
	assert.EqualValues(t, 1, lost.Count)
	assert.False(t, lost.Since.Null, "the moment the record was found gone")
	assert.True(t, lost.HoldReason.Null)
	assert.True(t, lost.EstimatedCompletionAt.Null)
}

// Fixtures: Acme's default Integration is an enabled SMTP one that names no Preset. A member sets
// one on the Integration as the Preset form does, and the item is gone (ADR 0232).
func TestAnIntegrationWithoutAPresetNeedsAttentionUntilAMemberSetsOne(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	items := attentionOf(t, c, testhelper.EID[siteapi.EntityId](fixtures.AcmeID))

	item, ok := testhelper.AttentionItemAbout(items, siteapi.AttentionKindIntegrationNoPreset, fixtures.IntegrationAcmeDefaultID)
	require.True(t, ok)
	assert.Equal(t, siteapi.AttentionSeverityDegraded, item.Severity)

	_, err := c.SiteIntegrationsUpdate(t.Context(), &siteapi.SiteUpdateIntegrationInput{
		Preset: siteapi.NewOptNilString("generic"),
		Params: siteapi.NewOptJsonObject(siteapi.JsonObject{"secret": jx.Raw(`"whsec_c3BoZXJpY29uLXRlc3Qtc2VjcmV0LTAxMjM0NTY3ODk="`)}),
	}, siteapi.SiteIntegrationsUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: testhelper.EID[siteapi.EntityId](fixtures.IntegrationAcmeDefaultID)})
	require.NoError(t, err)

	items = attentionOf(t, c, testhelper.EID[siteapi.EntityId](fixtures.AcmeID))
	_, ok = testhelper.AttentionItemAbout(items, siteapi.AttentionKindIntegrationNoPreset, fixtures.IntegrationAcmeDefaultID)
	assert.False(t, ok)
}

// A User who is no member of the Workspace finds no report there.
func TestAnOutsiderReadsNoReport(t *testing.T) {
	env := testhelper.Setup(t)

	_, err := env.SiteActor(t, fixtures.OutsiderOscarEmail).SiteAttentionGet(t.Context(),
		siteapi.SiteAttentionGetParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

// The Send cap is the Workspace's own and has no start: its item reads with neither.
func TestAnItemOfTheWorkspaceItselfReadsWithoutASubjectOrAStart(t *testing.T) {
	env := testhelper.Setup(t)
	env.DB.Workspace.UpdateOneID(fixtures.AcmeID).SetSendCap(1).ExecX(t.Context())

	items := attentionOf(t, env.SiteActor(t, fixtures.OwnerJohnEmail), testhelper.EID[siteapi.EntityId](fixtures.AcmeID))

	capped, ok := lo.Find(items, func(i siteapi.SiteAttentionItem) bool { return i.Kind == siteapi.AttentionKindSendCapSpent })
	require.True(t, ok)
	assert.Equal(t, siteapi.AttentionSeverityDegraded, capped.Severity)
	assert.True(t, capped.Subject.Null)
	assert.True(t, capped.Since.Null)
}

// Fixtures: Meridian's scheduled Broadcast from news.meridian.test is held for that unverified domain.
func TestAHeldBroadcastReadsWithItsHoldReason(t *testing.T) {
	env := testhelper.Setup(t)

	items := attentionOf(t, env.SiteActor(t, fixtures.MeridianOwnerMonaEmail), testhelper.EID[siteapi.EntityId](fixtures.MeridianID))

	held, ok := testhelper.AttentionItemAbout(items, siteapi.AttentionKindBroadcastHeld, fixtures.BroadcastMeridianFromNewsID)
	require.True(t, ok)
	assert.Equal(t, siteapi.HoldReasonUnverifiedDomain, held.HoldReason.Value)
	assert.Equal(t, broadcastSubject(fixtures.BroadcastMeridianFromNewsID, fixtures.BroadcastMeridianFromNewsName, siteapi.BroadcastChannelEmail), held.Subject.Value)
}

// broadcastSubject is a Broadcast an item is about, with the Channel whose pages open it.
func broadcastSubject(id int64, name string, channel siteapi.BroadcastChannel) siteapi.SiteAttentionSubject {
	return siteapi.SiteAttentionSubject{OneOf: siteapi.NewSiteAttentionBroadcastSubjectSiteAttentionSubjectSum(siteapi.SiteAttentionBroadcastSubject{
		Type: siteapi.SiteAttentionBroadcastSubjectTypeBroadcast, ID: testhelper.EID[siteapi.EntityId](id), Name: name, Channel: channel,
	})}
}

// A Broadcast reads with its own Channel. Fixtures: Meridian's Telegram Broadcast is scheduled;
// here it is held for want of an Integration.
func TestAHeldTelegramBroadcastReadsWithItsChannel(t *testing.T) {
	env := testhelper.Setup(t)
	require.NoError(t, env.DB.Scoped(fixtures.MeridianID).Broadcast().UpdateOneID(fixtures.BroadcastMeridianTelegramID).
		SetHoldReason(holdreason.NoIntegration).Exec(t.Context()))

	items := attentionOf(t, env.SiteActor(t, fixtures.MeridianOwnerMonaEmail), testhelper.EID[siteapi.EntityId](fixtures.MeridianID))

	held, ok := testhelper.AttentionItemAbout(items, siteapi.AttentionKindBroadcastHeld, fixtures.BroadcastMeridianTelegramID)
	require.True(t, ok)
	assert.Equal(t, broadcastSubject(fixtures.BroadcastMeridianTelegramID, fixtures.BroadcastMeridianTelegramName, siteapi.BroadcastChannelTelegram), held.Subject.Value)
}

// Fixtures: Capton's sooner Broadcast goes to three Contacts, more than a Send cap of 2 lets out at
// its start. The item reads with the report's audience and finish, the finish in whole seconds.
func TestABroadcastOverTheSendCapReadsWithItsAudienceAndItsFinish(t *testing.T) {
	env := testhelper.Setup(t)
	env.DB.Workspace.UpdateOneID(fixtures.CaptonID).SetSendCap(2).ExecX(t.Context())
	start := time.Now().Add(2 * time.Hour)
	capton := env.DB.Scoped(fixtures.CaptonID)
	require.NoError(t, capton.Broadcast().UpdateOneID(fixtures.BroadcastCaptonSoonerID).SetScheduledAt(start).Exec(t.Context()))
	require.NoError(t, capton.Broadcast().UpdateOneID(fixtures.BroadcastCaptonLaterID).SetScheduledAt(start.Add(30*time.Hour)).Exec(t.Context()))
	held, ok := lo.Find(reportOf(t, env, fixtures.CaptonID), func(i needsattentionreport.Item) bool {
		return i.Kind == needsattentionreport.KindScheduledBroadcastOverSendCap
	})
	require.True(t, ok)

	items := attentionOf(t, env.SiteActor(t, fixtures.CaptonOwnerCleoEmail), testhelper.EID[siteapi.EntityId](fixtures.CaptonID))

	item, ok := testhelper.AttentionItemAbout(items, siteapi.AttentionKindScheduledBroadcastOverSendCap, fixtures.BroadcastCaptonSoonerID)
	require.True(t, ok)
	assert.EqualValues(t, held.Count, item.Count)
	assert.Equal(t, broadcastSubject(fixtures.BroadcastCaptonSoonerID, fixtures.BroadcastCaptonSoonerName, siteapi.BroadcastChannelEmail), item.Subject.Value)
	got := time.Time(item.EstimatedCompletionAt.Value)
	assert.True(t, held.EstimatedCompletionAt.Truncate(time.Second).Equal(got), "expected %v in whole seconds, got %v", *held.EstimatedCompletionAt, got)
}

// Severity is what happens to sending now (ADR 0209): a Workspace without a postal address sends no
// marketing email, so its item is blocked; a Sending domain without DMARC has its bulk mail rejected
// or spam-foldered, so its item is degraded. Fixtures: Acme's Sending domain lost.acme.com lost its
// DKIM record, two of its enabled Integrations name no Preset (ADR 0232) and two of its Webhook
// endpoints disabled themselves; its address and the DMARC record
// of mail.acme.com are cleared here.
func TestAMissingPostalAddressBlocksAndADomainWithoutDMARCDegrades(t *testing.T) {
	env := testhelper.Setup(t)
	env.ClearPostalAddress(t, fixtures.AcmeID)
	acme := env.DB.Scoped(fixtures.AcmeID)
	require.NoError(t, acme.SendingDomain().UpdateOneID(fixtures.SendingDomainVerifiedID).ClearDmarcFoundAt().Exec(t.Context()))

	items := attentionOf(t, env.SiteActor(t, fixtures.OwnerJohnEmail), testhelper.EID[siteapi.EntityId](fixtures.AcmeID))

	type graded struct {
		Kind     siteapi.AttentionKind
		Severity siteapi.AttentionSeverity
	}
	got := lo.Map(items, func(i siteapi.SiteAttentionItem, _ int) graded { return graded{i.Kind, i.Severity} })
	assert.Equal(t, []graded{
		{siteapi.AttentionKindSendingDomainVerificationLost, siteapi.AttentionSeverityBlocked},
		{siteapi.AttentionKindPostalAddressMissing, siteapi.AttentionSeverityBlocked},
		{siteapi.AttentionKindIntegrationNoPreset, siteapi.AttentionSeverityDegraded},
		{siteapi.AttentionKindIntegrationNoPreset, siteapi.AttentionSeverityDegraded},
		{siteapi.AttentionKindSendingDomainNotBulkReady, siteapi.AttentionSeverityDegraded},
		{siteapi.AttentionKindWebhookDisabled, siteapi.AttentionSeverityNotice},
		{siteapi.AttentionKindWebhookDisabled, siteapi.AttentionSeverityNotice},
	}, got)
}
