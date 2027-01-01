package site_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// What each item of the report is and when it is one is the use case's
// (internal/usecase/needsattentionreport); these tests hold who reads it and how an item reads.

// Fixtures: Acme's Sending domain lost.acme.com lost its DKIM record. A plain member reads the report as an
// Owner does.
func TestEveryMemberReadsWhatNeedsAttention(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	params := siteapi.SiteAttentionGetParams{WorkspaceID: eid(fixtures.AcmeID)}

	attention, err := mary.SiteAttentionGet(t.Context(), params)

	require.NoError(t, err)
	lost, ok := testhelper.AttentionItemAbout(attention.Items, siteapi.AttentionKindSendingDomainVerificationLost, fixtures.SendingDomainLostID)
	require.True(t, ok)
	assert.Equal(t, siteapi.AttentionSeverityBlocked, lost.Severity)
	assert.Equal(t, siteapi.SiteAttentionSubject{OneOf: siteapi.NewSiteAttentionSendingDomainSubjectSiteAttentionSubjectSum(siteapi.SiteAttentionSendingDomainSubject{
		Type: siteapi.SiteAttentionSendingDomainSubjectTypeSendingDomain, ID: eid(fixtures.SendingDomainLostID), Name: fixtures.SendingDomainLostDomain,
	})}, lost.Subject.Value)
	assert.Equal(t, int32(1), lost.Count)
	assert.False(t, lost.Since.Null, "the moment the record was found gone")
	assert.True(t, lost.HoldReason.Null)
	assert.True(t, lost.EstimatedCompletionAt.Null)
}

// Fixtures: Acme's default Integration is an enabled SMTP one that names no Inbound adapter (ADR 0232).
func TestAnIntegrationWithoutAnInboundAdapterNeedsAttention(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteAttentionGetParams{WorkspaceID: eid(fixtures.AcmeID)}

	attention, err := john.SiteAttentionGet(t.Context(), params)

	require.NoError(t, err)
	item, ok := testhelper.AttentionItemAbout(attention.Items, siteapi.AttentionKindIntegrationNoInboundAdapter, fixtures.IntegrationAcmeDefaultID)
	require.True(t, ok)
	assert.Equal(t, siteapi.AttentionSeverityDegraded, item.Severity)
}

// A User who is no member of the Workspace finds no report there.
func TestAnOutsiderReadsNoReport(t *testing.T) {
	env := testhelper.Setup(t)
	oscar := env.SiteActor(t, fixtures.OutsiderOscarEmail)
	params := siteapi.SiteAttentionGetParams{WorkspaceID: eid(fixtures.AcmeID)}

	_, err := oscar.SiteAttentionGet(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

// The Send cap is the Workspace's own and has no start: its item reads with neither. Fixture:
// Spent's cap of one a day is used up by a message sent two hours ago.
func TestAnItemOfTheWorkspaceItselfReadsWithoutASubjectOrAStart(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.SpentOwnerEmail)
	params := siteapi.SiteAttentionGetParams{WorkspaceID: eid(fixtures.SpentID)}

	attention, err := owner.SiteAttentionGet(t.Context(), params)

	require.NoError(t, err)
	capped, ok := lo.Find(attention.Items, func(i siteapi.SiteAttentionItem) bool { return i.Kind == siteapi.AttentionKindSendCapSpent })
	require.True(t, ok)
	assert.Equal(t, siteapi.AttentionSeverityDegraded, capped.Severity)
	assert.True(t, capped.Subject.Null)
	assert.True(t, capped.Since.Null)
}

// Fixtures: Meridian's scheduled Broadcast from news.meridian.test is held for that unverified domain.
func TestAHeldBroadcastReadsWithItsHoldReason(t *testing.T) {
	env := testhelper.Setup(t)
	mona := env.SiteActor(t, fixtures.MeridianOwnerMonaEmail)
	params := siteapi.SiteAttentionGetParams{WorkspaceID: eid(fixtures.MeridianID)}

	attention, err := mona.SiteAttentionGet(t.Context(), params)

	require.NoError(t, err)
	held, ok := testhelper.AttentionItemAbout(attention.Items, siteapi.AttentionKindBroadcastHeld, fixtures.BroadcastMeridianFromNewsID)
	require.True(t, ok)
	assert.Equal(t, siteapi.HoldReasonUnverifiedDomain, held.HoldReason.Value)
	assert.Equal(t, broadcastSubject(fixtures.BroadcastMeridianFromNewsID, fixtures.BroadcastMeridianFromNewsName, siteapi.BroadcastChannelEmail), held.Subject.Value)
}

// broadcastSubject is a Broadcast an item is about, with the Channel whose pages open it.
func broadcastSubject(id int64, name string, channel siteapi.BroadcastChannel) siteapi.SiteAttentionSubject {
	return siteapi.SiteAttentionSubject{OneOf: siteapi.NewSiteAttentionBroadcastSubjectSiteAttentionSubjectSum(siteapi.SiteAttentionBroadcastSubject{
		Type: siteapi.SiteAttentionBroadcastSubjectTypeBroadcast, ID: eid(id), Name: name, Channel: channel,
	})}
}

// A Broadcast reads with its own Channel. Fixtures: Unrouted's Telegram Broadcast is held for want
// of an Integration.
func TestAHeldTelegramBroadcastReadsWithItsChannel(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.UnroutedOwnerEmail)
	params := siteapi.SiteAttentionGetParams{WorkspaceID: eid(fixtures.UnroutedID)}

	attention, err := owner.SiteAttentionGet(t.Context(), params)

	require.NoError(t, err)
	held, ok := testhelper.AttentionItemAbout(attention.Items, siteapi.AttentionKindBroadcastHeld, fixtures.BroadcastUnroutedTelegramID)
	require.True(t, ok)
	assert.Equal(t, broadcastSubject(fixtures.BroadcastUnroutedTelegramID, fixtures.BroadcastUnroutedTelegramName, siteapi.BroadcastChannelTelegram), held.Subject.Value)
}

// Fixtures: Overcap's sooner Broadcast goes to three Contacts, more than its Send cap of 2 lets out
// at its start. The item reads with its audience and its finish.
func TestABroadcastOverTheSendCapReadsWithItsAudienceAndItsFinish(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OvercapOwnerEmail)
	params := siteapi.SiteAttentionGetParams{WorkspaceID: eid(fixtures.OvercapID)}

	attention, err := owner.SiteAttentionGet(t.Context(), params)

	require.NoError(t, err)
	item, ok := testhelper.AttentionItemAbout(attention.Items, siteapi.AttentionKindScheduledBroadcastOverSendCap, fixtures.BroadcastOvercapSoonerID)
	require.True(t, ok)
	assert.Equal(t, int32(3), item.Count)
	assert.Equal(t, broadcastSubject(fixtures.BroadcastOvercapSoonerID, fixtures.BroadcastOvercapSoonerName, siteapi.BroadcastChannelEmail), item.Subject.Value)
	broadcast, err := env.Unscoped.Broadcast.Get(t.Context(), fixtures.BroadcastOvercapSoonerID)
	require.NoError(t, err)
	// Two go out in the hour it starts in, and the third when all of that hour is a day old.
	finish := broadcast.ScheduledAt.UTC().Truncate(time.Hour).Add(25 * time.Hour)
	estimated := time.Time(item.EstimatedCompletionAt.Value).UTC()
	assert.Equal(t, finish, estimated)
}

// Severity is what happens to sending now (ADR 0209): a Workspace without a postal address sends no
// marketing email, and so does one without a Consent statement where it is required (ADR 0268), so
// their items are blocked; a Sending domain without DMARC has its bulk mail rejected or
// spam-foldered, so its item is degraded. Fixtures: Postless has no address and no statement, and its Sending
// domain mail.postless.test was checked and has no DMARC record, its active Automation cannot send
// without the address and its default Integration names no Inbound adapter.
func TestAMissingPostalAddressBlocksAndADomainWithoutDMARCDegrades(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.PostlessOwnerEmail)
	params := siteapi.SiteAttentionGetParams{WorkspaceID: eid(fixtures.PostlessID)}

	attention, err := owner.SiteAttentionGet(t.Context(), params)

	require.NoError(t, err)
	type graded struct {
		Kind     siteapi.AttentionKind
		Severity siteapi.AttentionSeverity
	}
	got := lo.Map(attention.Items, func(i siteapi.SiteAttentionItem, _ int) graded { return graded{i.Kind, i.Severity} })
	assert.Equal(t, []graded{
		{siteapi.AttentionKindAutomationCannotSend, siteapi.AttentionSeverityBlocked},
		{siteapi.AttentionKindPostalAddressMissing, siteapi.AttentionSeverityBlocked},
		{siteapi.AttentionKindConsentStatementMissing, siteapi.AttentionSeverityBlocked},
		{siteapi.AttentionKindIntegrationNoInboundAdapter, siteapi.AttentionSeverityDegraded},
		{siteapi.AttentionKindSendingDomainNotBulkReady, siteapi.AttentionSeverityDegraded},
	}, got)
}
