package site_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/ent/capturedmessage"
	"github.com/getsphericon/sphericon/ent/integration"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/identity/suspension"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/channels"
	"github.com/getsphericon/sphericon/internal/kernel/systemevent"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func inboxInput() siteapi.SiteCreateIntegrationConfigInput {
	return siteapi.SiteCreateIntegrationConfigInput{
		OneOf: siteapi.NewInboxConfigInputSiteCreateIntegrationConfigInputSum(siteapi.InboxConfigInput{
			Kind: siteapi.InboxConfigInputKindInbox,
		}),
	}
}

func createInbox(t *testing.T, c *siteapi.Client, workspace siteapi.EntityId) (*siteapi.SiteIntegrationResource, error) {
	t.Helper()
	return c.SiteIntegrationsCreate(t.Context(), &siteapi.SiteCreateIntegrationInput{
		Name: siteapi.NewOptName("Test inbox"), Config: inboxInput(),
	}, siteapi.SiteIntegrationsCreateParams{WorkspaceId: workspace})
}

// makeDefault picks an Integration as its Workspace's default, the way any Integration is chosen.
func makeDefault(t *testing.T, c *siteapi.Client, workspace siteapi.EntityId, id int64) {
	t.Helper()
	// test writes: the choice of the default Integration is the routing the callers assert: a send goes to the Test inbox or to the Integration chosen
	_, err := c.SiteIntegrationsUpdate(t.Context(), &siteapi.SiteUpdateIntegrationInput{
		IsDefault: siteapi.NewOptBool(true),
	}, siteapi.SiteIntegrationsUpdateParams{WorkspaceId: workspace, ID: idStr(id)})
	require.NoError(t, err)
}

func sendGlobexTransactional(t *testing.T, env *testhelper.TestEnv, to string) (*externalapi.MessageResource, error) {
	t.Helper()
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.GlobexID, apitokens.ScopeEmailsSend))
	// test writes: the transactional send through the Test inbox: callers assert what the inbox captures, what is skipped or refused, or that nothing reaches it
	res, err := c.EmailsSend(t.Context(), &externalapi.SendTransactionalEmailInput{
		TemplateId: testhelper.EID[externalapi.EntityId](fixtures.TemplateGlobexID), Destination: externalapi.EmailAddress(to),
	}, externalapi.EmailsSendParams{})
	if err != nil {
		return nil, err
	}
	return res, nil
}

// newGlobexCaptures are the messages Globex's Test inbox captured besides its fixture ones and
// those of kept, oldest first.
func newGlobexCaptures(t *testing.T, env *testhelper.TestEnv, kept ...int64) []*ent.CapturedMessage {
	t.Helper()
	known := append([]int64{fixtures.CapturedMessageGlobexWelcomeID, fixtures.CapturedMessageGlobexNewsletterID}, kept...)
	captured, err := env.Unscoped.CapturedMessage.Query().
		Where(capturedmessage.WorkspaceID(fixtures.GlobexID), capturedmessage.IDNotIn(known...)).
		Order(ent.Asc(capturedmessage.FieldID)).All(t.Context())
	require.NoError(t, err)
	return captured
}

func capturedRecipients(captured []*ent.CapturedMessage) []string {
	return lo.Map(captured, func(m *ent.CapturedMessage, _ int) string { return m.Recipient })
}

func capturedSummaryIDs(items []siteapi.SiteCapturedMessageSummary) []int64 {
	return lo.Map(items, func(m siteapi.SiteCapturedMessageSummary, _ int) int64 { return testhelper.Key(m.ID) })
}

func TestSiteTestInboxIsCreatedWithoutCredentialsAndIsNotTheDefault(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	created, err := createInbox(t, c, testhelper.EID[siteapi.EntityId](fixtures.AcmeID))

	require.NoError(t, err)
	assert.Equal(t, siteapi.IntegrationProviderInbox, created.Provider)
	assert.Equal(t, siteapi.IntegrationChannelEmail, created.Channel)
	assert.False(t, created.IsDefault, "a Test inbox never becomes the default by itself")
	kind, ok := created.Config.OneOf.GetInboxConfig()
	require.True(t, ok)
	assert.Equal(t, siteapi.InboxConfigKindInbox, kind.Kind)
	defaults := env.Unscoped.Integration.Query().
		Where(integration.WorkspaceID(fixtures.AcmeID), integration.ChannelEQ(channels.Email), integration.IsDefault(true)).IDsX(t.Context())
	assert.Equal(t, []int64{fixtures.IntegrationAcmeDefaultID}, defaults, "the existing default is untouched")
	env.PerformEnqueuedJobs(t, integrations.RefreshQuotaArgs{})
	reread, err := c.SiteIntegrationsGet(t.Context(), siteapi.SiteIntegrationsGetParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: created.ID})
	require.NoError(t, err)
	limit := reread.ProviderLimit.PerDay
	assert.Equal(t, int32(200), limit.Limit.Value, "it reports its own ceiling")
	assert.Equal(t, siteapi.NewNilProviderLimitSource(siteapi.ProviderLimitSourceProvider), limit.Source)
}

func TestSiteTestInboxCanBeChosenAsTheDefaultLikeAnyIntegration(t *testing.T) {
	env := testhelper.Setup(t)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)

	makeDefault(t, jane, testhelper.EID[siteapi.EntityId](fixtures.GlobexID), fixtures.IntegrationGlobexInboxID)

	row := env.Unscoped.Integration.GetX(t.Context(), fixtures.IntegrationGlobexInboxID)
	assert.True(t, row.IsDefault)
}

func TestSiteSecondTestInboxIsRefusedNamingTheRule(t *testing.T) {
	env := testhelper.Setup(t)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)

	// Globex keeps a Test inbox already.
	_, err := createInbox(t, jane, testhelper.EID[siteapi.EntityId](fixtures.GlobexID))

	refused := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Contains(t, refused.Detail.Value, "at most one Test inbox")
}

func TestSiteDeletingATestInboxFreesThePlaceForAnother(t *testing.T) {
	env := testhelper.Setup(t)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	err := jane.SiteIntegrationsDelete(t.Context(),
		siteapi.SiteIntegrationsDeleteParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.GlobexID), ID: idStr(fixtures.IntegrationGlobexInboxID)})
	require.NoError(t, err)

	_, err = createInbox(t, jane, testhelper.EID[siteapi.EntityId](fixtures.GlobexID))
	assert.NoError(t, err, "the deleted one frees the place")
}

func TestSiteCapturedMessagesAreListedNewestFirstAndOnlyForTheOwnWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	ivy := env.SiteActor(t, fixtures.InboxesOwnerIvyEmail)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)

	page, err := ivy.SiteCapturedMessagesList(t.Context(), siteapi.SiteCapturedMessagesListParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.InboxesID)})
	require.NoError(t, err)
	acme, err := john.SiteCapturedMessagesList(t.Context(), siteapi.SiteCapturedMessagesListParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	require.NoError(t, err)

	require.Equal(t, []int64{fixtures.CapturedMessageInboxesWelcomeID, fixtures.CapturedMessageInboxesNewsletterID}, capturedSummaryIDs(page.Items), "newest first")
	assert.Equal(t, int32(2), page.TotalItems)
	welcome := page.Items[0]
	assert.Equal(t, siteapi.CapturedMessageSurfaceTransactional, welcome.Surface)
	assert.Equal(t, fixtures.CapturedMessageInboxesWelcomeSubject, welcome.Subject)
	assert.True(t, welcome.FromUnverified)
	assert.True(t, welcome.OutboundMessageId.Null, "a message with no Outbound message names none")
	acmeIDs := capturedSummaryIDs(acme.Items)
	assert.Contains(t, acmeIDs, int64(fixtures.CapturedMessageAcmeArchivedInboxID), "a Workspace sees its own, archived inbox included")
	assert.NotContains(t, acmeIDs, int64(fixtures.CapturedMessageInboxesWelcomeID))
	assert.NotContains(t, acmeIDs, int64(fixtures.CapturedMessageInboxesNewsletterID))
}

func TestSiteCapturedMessagesArePaginated(t *testing.T) {
	env := testhelper.Setup(t)
	ivy := env.SiteActor(t, fixtures.InboxesOwnerIvyEmail)

	page, err := ivy.SiteCapturedMessagesList(t.Context(), siteapi.SiteCapturedMessagesListParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.InboxesID), Page: siteapi.NewOptInt32(2), PageSize: siteapi.NewOptInt32(1),
	})
	require.NoError(t, err)

	assert.Equal(t, []int64{fixtures.CapturedMessageInboxesNewsletterID}, capturedSummaryIDs(page.Items))
	assert.Equal(t, int32(2), page.TotalPages)
}

// With no verified Sending domain a send through SMTP is Held, and the same send through the Test
// inbox is Sent and captured with the From as it was, flagged unverified.
func TestTransactionalSendWithoutAVerifiedDomainIsHeldThroughSMTPAndCapturedThroughTheTestInbox(t *testing.T) {
	env := testhelper.Setup(t)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	makeDefault(t, jane, testhelper.EID[siteapi.EntityId](fixtures.GlobexID), fixtures.IntegrationGlobexID)

	_, held := sendGlobexTransactional(t, env, "held@example.com")

	testhelper.ExternalRefusal(t, held, http.StatusBadRequest)
	makeDefault(t, jane, testhelper.EID[siteapi.EntityId](fixtures.GlobexID), fixtures.IntegrationGlobexInboxID)

	ok, err := sendGlobexTransactional(t, env, "Ada@Example.com")

	require.NoError(t, err)
	assert.Equal(t, externalapi.MessageDeliveryStateSent, ok.DeliveryState)
	captured := newGlobexCaptures(t, env)
	recipients := capturedRecipients(captured)
	require.Equal(t, []string{"ada@example.com"}, recipients, "only the send through the Test inbox is captured")
	kept := captured[0]
	assert.Equal(t, capturedmessage.SurfaceTransactional, kept.Surface)
	assert.True(t, kept.FromUnverified)
	assert.EqualValues(t, fixtures.IntegrationGlobexInboxID, kept.IntegrationID)
	assert.EqualValues(t, fixtures.GlobexID, kept.WorkspaceID)
	assert.Contains(t, kept.HTML, "Globex.")
	require.NotNil(t, kept.OutboundMessageID)
	assert.Equal(t, testhelper.Key(ok.ID), *kept.OutboundMessageID)
}

func TestTheOutboundMessageOfACapturedSendIsStampedDeliveredOnceAndNothingBounces(t *testing.T) {
	env := testhelper.Setup(t)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	makeDefault(t, jane, testhelper.EID[siteapi.EntityId](fixtures.GlobexID), fixtures.IntegrationGlobexInboxID)

	sent, err := sendGlobexTransactional(t, env, "ada@example.com")

	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	row := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.ID(testhelper.Key(sent.ID))).OnlyX(t.Context())
	assert.NotNil(t, row.DeliveredAt)
	assert.Nil(t, row.BouncedAt)
	assert.Nil(t, row.ComplainedAt)
	env.QueuedOne(t, systemevent.EmailDelivered, map[string]any{"outboundMessageId": sent.ID})
	bounced := env.QueuedMatching(t, systemevent.EmailBounced, map[string]any{"outboundMessageId": sent.ID})
	assert.Empty(t, bounced)
	complained := env.QueuedMatching(t, systemevent.EmailComplained, map[string]any{"outboundMessageId": sent.ID})
	assert.Empty(t, complained)
}

func TestABroadcastThroughTheTestInboxWithoutAVerifiedDomainIsCaptured(t *testing.T) {
	env := testhelper.Setup(t)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	makeDefault(t, jane, testhelper.EID[siteapi.EntityId](fixtures.GlobexID), fixtures.IntegrationGlobexInboxID)

	_, err := jane.SiteBroadcastsSend(t.Context(), &siteapi.RevisionInput{Revision: siteapi.Revision(env.BroadcastRevision(t.Context(), t, testhelper.Key(idStr(fixtures.BroadcastGlobexID))))}, siteapi.SiteBroadcastsSendParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.GlobexID), ID: idStr(fixtures.BroadcastGlobexID),
	})
	require.NoError(t, err)
	env.DeliverQueuedBroadcasts(t)

	captures := newGlobexCaptures(t, env)
	recipients := capturedRecipients(captures)
	assert.Equal(t, []string{fixtures.ContactGlobexReaderEmail}, recipients, "the one Contact of Globex that can be mailed received it in the inbox, the Contact unsubscribed from Broadcasts is skipped as for any Integration")
	readerCapture, found := lo.Find(captures, func(m *ent.CapturedMessage) bool { return m.Recipient == fixtures.ContactGlobexReaderEmail })
	require.True(t, found)
	captured, err := jane.SiteCapturedMessagesGet(t.Context(), siteapi.SiteCapturedMessagesGetParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.GlobexID), ID: idStr(readerCapture.ID),
	})
	require.NoError(t, err)
	assert.Regexp(t, "(?s)unsubscribe</a>.*100 Market Street.*<br>.*Springfield.*IL.*62701.*<br>.*United States", captured.HTML)
	assert.Contains(t, captured.Text, "100 Market Street\r\nSpringfield, IL 62701\r\nUnited States")
	assert.Equal(t, fixtures.ContactGlobexReaderEmail, captured.Recipient)
	assert.Equal(t, siteapi.CapturedMessageSurfaceBroadcast, captured.Surface)
	assert.False(t, captured.SendingSource.Null, "a marketing send carries its Sending source")
	status := env.Unscoped.Broadcast.GetX(t.Context(), fixtures.BroadcastGlobexID).SendState
	assert.Equal(t, broadcast.SendStateSent, status)
}

func TestABroadcastThroughSMTPWithoutAVerifiedDomainIsRefusedAndNothingIsCaptured(t *testing.T) {
	env := testhelper.Setup(t)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	makeDefault(t, jane, testhelper.EID[siteapi.EntityId](fixtures.GlobexID), fixtures.IntegrationGlobexID)
	id := idStr(fixtures.BroadcastGlobexID)

	_, err := jane.SiteBroadcastsSend(t.Context(), &siteapi.RevisionInput{Revision: siteapi.Revision(env.BroadcastRevision(t.Context(), t, testhelper.Key(id)))}, siteapi.SiteBroadcastsSendParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.GlobexID), ID: id,
	})
	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	_, reviewErr := jane.SiteBroadcastsReview(t.Context(), siteapi.SiteBroadcastsReviewParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.GlobexID), ID: id})

	assert.Contains(t, testhelper.FieldDetails(refused.Errors), "/content/fromEmail", "the refusal is placed on the From")
	testhelper.SiteRefusal(t, reviewErr, http.StatusBadRequest)
	delivered := env.TryDeliverQueuedBroadcasts(t)
	captured := newGlobexCaptures(t, env)
	require.NoError(t, delivered, "nothing was queued")
	assert.Empty(t, captured)
	row := env.Unscoped.Broadcast.GetX(t.Context(), fixtures.BroadcastGlobexID)
	assert.Equal(t, broadcast.SendStateDraft, row.SendState)
}

// A Broadcast through the Test inbox is never refused for its From: the inbox keeps its mail and
// takes any address (ADR 0233).
func TestABroadcastThroughTheTestInboxIsNotRefusedForItsFrom(t *testing.T) {
	env := testhelper.Setup(t)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	makeDefault(t, jane, testhelper.EID[siteapi.EntityId](fixtures.GlobexID), fixtures.IntegrationGlobexInboxID)
	id := idStr(fixtures.BroadcastGlobexID)

	_, reviewErr := jane.SiteBroadcastsReview(t.Context(), siteapi.SiteBroadcastsReviewParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.GlobexID), ID: id})
	_, err := jane.SiteBroadcastsSend(t.Context(), &siteapi.RevisionInput{Revision: siteapi.Revision(env.BroadcastRevision(t.Context(), t, testhelper.Key(id)))}, siteapi.SiteBroadcastsSendParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.GlobexID), ID: id,
	})

	require.NoError(t, reviewErr)
	require.NoError(t, err)
}

// Globex's Test inbox as its default: its suppressed bounce@globex.test is not sent to, and once
// Globex is suspended nothing is.
func TestSuppressionAndAFreezeApplyToTheTestInboxAsToAnyIntegration(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	makeDefault(t, jane, testhelper.EID[siteapi.EntityId](fixtures.GlobexID), fixtures.IntegrationGlobexInboxID)

	suppressedResult, err := sendGlobexTransactional(t, env, fixtures.SuppressionGlobexDestination)
	require.NoError(t, err)
	// test writes: the suspension is the transition under test: nothing reaches the inbox once frozen
	suspended, err := testhelper.Module[*suspension.Suspender](env).Suspend(ctx, fixtures.GlobexID, suspension.SuspendInput{By: suspension.StaffMember(4242), Reason: "abuse report"})
	require.NoError(t, err)
	require.True(t, suspended)
	_, frozen := sendGlobexTransactional(t, env, "free@example.com")

	assert.Equal(t, externalapi.MessageDeliveryStateSkipped, suppressedResult.DeliveryState)
	heldResult := testhelper.ExternalRefusal(t, frozen, http.StatusBadRequest)
	assert.Equal(t, "the message was not sent: sending is suspended for this workspace", heldResult.Detail.Value)
	captured := newGlobexCaptures(t, env)
	assert.Empty(t, captured, "neither message reached the inbox")
}

// Disabling the Test inbox stops it capturing; what it kept stays readable until it expires.
func TestDisablingTheTestInboxStopsCapturingAndKeepsWhatWasCaptured(t *testing.T) {
	env := testhelper.Setup(t)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	makeDefault(t, jane, testhelper.EID[siteapi.EntityId](fixtures.GlobexID), fixtures.IntegrationGlobexInboxID)
	kept := env.Unscoped.CapturedMessage.GetX(t.Context(), fixtures.CapturedMessageGlobexWelcomeID)

	_, err := jane.SiteIntegrationsUpdate(t.Context(), &siteapi.SiteUpdateIntegrationInput{
		Enabled: siteapi.NewOptBool(false),
	}, siteapi.SiteIntegrationsUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.GlobexID), ID: idStr(fixtures.IntegrationGlobexInboxID)})
	require.NoError(t, err)
	_, err = sendGlobexTransactional(t, env, "grace@example.com")
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest, "without the Test inbox the send goes to the default, which refuses it")

	captured := newGlobexCaptures(t, env, kept.ID)
	assert.Empty(t, captured, "nothing is captured once the Test inbox is disabled")
	_, err = jane.SiteCapturedMessagesGet(t.Context(), siteapi.SiteCapturedMessagesGetParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.GlobexID), ID: idStr(kept.ID),
	})
	require.NoError(t, err, "what was captured stays readable")
}
