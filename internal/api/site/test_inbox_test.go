package site_test

import (
	"net/http"
	"testing"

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
	"github.com/getsphericon/sphericon/internal/kernel/holdreason"
	"github.com/getsphericon/sphericon/internal/kernel/systemevent"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func inboxInput() siteapi.IntegrationConfigInput {
	return siteapi.IntegrationConfigInput{
		OneOf: siteapi.NewInboxConfigInputIntegrationConfigInputSum(siteapi.InboxConfigInput{
			Kind: siteapi.InboxConfigInputKindInbox,
		}),
	}
}

func createInbox(t *testing.T, c *siteapi.Client, workspace siteapi.WorkspaceId) (*siteapi.SiteIntegrationResource, error) {
	t.Helper()
	return c.SiteIntegrationsCreate(t.Context(), &siteapi.CreateIntegrationInput{
		Name: "Test inbox", Config: inboxInput(),
	}, siteapi.SiteIntegrationsCreateParams{WorkspaceId: workspace})
}

// makeDefault picks an Integration as its Workspace's default, the way any Integration is chosen.
func makeDefault(t *testing.T, c *siteapi.Client, workspace siteapi.WorkspaceId, id int64) {
	t.Helper()
	// The choice names the revision it was made on (ADR 0119), so the client reads the Integration first.
	read, err := c.SiteIntegrationsGet(t.Context(), siteapi.SiteIntegrationsGetParams{WorkspaceId: workspace, ID: idStr(id)})
	require.NoError(t, err)
	_, err = c.SiteIntegrationsUpdate(t.Context(), &siteapi.UpdateIntegrationInput{Revision: read.Revision,
		IsDefault: siteapi.NewOptBool(true),
	}, siteapi.SiteIntegrationsUpdateParams{WorkspaceId: workspace, ID: idStr(id)})
	require.NoError(t, err)
}

func sendGlobexTransactional(t *testing.T, env *testhelper.TestEnv, to string) (*externalapi.SendTransactionalEmailResponse, error) {
	t.Helper()
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.GlobexID, apitokens.ScopeEmailsSend))
	return c.EmailsSend(t.Context(), &externalapi.SendTransactionalEmailInput{
		TemplateId: externalapi.EntityId(fixtures.TemplateGlobexID), Destination: externalapi.EmailAddress(to),
	}, externalapi.EmailsSendParams{})
}

func TestSiteTestInboxIsCreatedWithoutCredentialsAndIsNotTheDefault(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	created, err := createInbox(t, c, fixtures.AcmePublicID)

	require.NoError(t, err)
	assert.Equal(t, siteapi.IntegrationProviderInbox, created.Provider)
	assert.Equal(t, siteapi.IntegrationChannelEmail, created.Channel)
	assert.False(t, created.IsDefault, "a Test inbox never becomes the default by itself")
	kind, ok := created.Config.OneOf.GetInboxConfig()
	require.True(t, ok)
	assert.Equal(t, siteapi.InboxConfigKindInbox, kind.Kind)
	defaults := env.DB.Integration.Query().
		Where(integration.WorkspaceID(fixtures.AcmeID), integration.IsDefault(true)).CountX(t.Context())
	assert.Equal(t, 1, defaults, "the existing default is untouched")
	env.PerformEnqueuedJobs(t, integrations.RefreshQuotaArgs{})
	reread, err := c.SiteIntegrationsGet(t.Context(), siteapi.SiteIntegrationsGetParams{WorkspaceId: fixtures.AcmePublicID, ID: created.ID})
	require.NoError(t, err)
	limit := reread.ProviderLimit.PerDay
	assert.Equal(t, int32(200), limit.Limit.Value, "it reports its own ceiling")
	assert.Equal(t, siteapi.NewNilProviderLimitSource(siteapi.ProviderLimitSourceProvider), limit.Source)
}

func TestSiteTestInboxCanBeChosenAsTheDefaultLikeAnyIntegration(t *testing.T) {
	env := testhelper.Setup(t)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)

	makeDefault(t, jane, fixtures.GlobexPublicID, fixtures.IntegrationGlobexInboxID)

	row := env.DB.Integration.GetX(t.Context(), fixtures.IntegrationGlobexInboxID)
	assert.True(t, row.IsDefault)
}

func TestSiteSecondTestInboxIsRefusedNamingTheRule(t *testing.T) {
	env := testhelper.Setup(t)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)

	// Globex keeps a Test inbox already.
	_, err := createInbox(t, jane, fixtures.GlobexPublicID)

	refused := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Contains(t, refused.Detail.Value, "at most one Test inbox")
}

func TestSiteDeletingATestInboxFreesThePlaceForAnother(t *testing.T) {
	env := testhelper.Setup(t)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	err := jane.SiteIntegrationsDelete(t.Context(),
		siteapi.SiteIntegrationsDeleteParams{WorkspaceId: fixtures.GlobexPublicID, ID: idStr(fixtures.IntegrationGlobexInboxID)})
	require.NoError(t, err)

	_, err = createInbox(t, jane, fixtures.GlobexPublicID)
	assert.NoError(t, err, "the deleted one frees the place")
}

func TestSiteCapturedMessagesAreListedNewestFirstAndOnlyForTheOwnWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)

	page, err := jane.SiteCapturedMessagesList(t.Context(), siteapi.SiteCapturedMessagesListParams{WorkspaceId: fixtures.GlobexPublicID})
	require.NoError(t, err)
	empty, err := john.SiteCapturedMessagesList(t.Context(), siteapi.SiteCapturedMessagesListParams{WorkspaceId: fixtures.AcmePublicID})
	require.NoError(t, err)

	require.Len(t, page.Items, 2)
	assert.Equal(t, int32(2), page.TotalItems)
	assert.Equal(t, int64(fixtures.CapturedMessageGlobexWelcomeID), int64(page.Items[0].ID), "newest first")
	assert.Equal(t, int64(fixtures.CapturedMessageGlobexNewsletterID), int64(page.Items[1].ID))
	welcome := page.Items[0]
	assert.Equal(t, siteapi.CapturedMessageSurfaceTransactional, welcome.Surface)
	assert.Equal(t, fixtures.CapturedMessageGlobexWelcomeSubject, welcome.Subject)
	assert.True(t, welcome.FromUnverified)
	assert.True(t, welcome.OutboundMessageId.Null, "a message with no Outbound message names none")
	require.Len(t, empty.Items, 1)
	assert.Equal(t, int64(fixtures.CapturedMessageAcmeArchivedInboxID), int64(empty.Items[0].ID), "a Workspace sees only its own, archived inbox included")
}

func TestSiteCapturedMessagesArePaginated(t *testing.T) {
	env := testhelper.Setup(t)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)

	page, err := jane.SiteCapturedMessagesList(t.Context(), siteapi.SiteCapturedMessagesListParams{
		WorkspaceId: fixtures.GlobexPublicID, Page: siteapi.NewOptInt32(2), PageSize: siteapi.NewOptInt32(1),
	})
	require.NoError(t, err)

	require.Len(t, page.Items, 1)
	assert.Equal(t, int64(fixtures.CapturedMessageGlobexNewsletterID), int64(page.Items[0].ID))
	assert.Equal(t, int32(2), page.TotalPages)
}

// With no verified Sending domain a send through SMTP is Held, and the same send through the Test
// inbox is Sent and captured with the From as it was, flagged unverified.
func TestTransactionalSendWithoutAVerifiedDomainIsHeldThroughSMTPAndCapturedThroughTheTestInbox(t *testing.T) {
	env := testhelper.Setup(t)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	makeDefault(t, jane, fixtures.GlobexPublicID, fixtures.IntegrationGlobexID)

	_, held := sendGlobexTransactional(t, env, "held@example.com")

	testhelper.ExternalRefusal(t, held, http.StatusUnprocessableEntity)
	capturedBefore := env.DB.CapturedMessage.Query().CountX(t.Context())
	makeDefault(t, jane, fixtures.GlobexPublicID, fixtures.IntegrationGlobexInboxID)

	ok, err := sendGlobexTransactional(t, env, "Ada@Example.com")

	require.NoError(t, err)
	assert.Equal(t, externalapi.TransactionalSendStatusSent, ok.Status)
	kept := env.DB.CapturedMessage.Query().Order(ent.Desc(capturedmessage.FieldID)).FirstX(t.Context())
	assert.Equal(t, capturedBefore+1, env.DB.CapturedMessage.Query().CountX(t.Context()))
	assert.Equal(t, "ada@example.com", kept.Recipient)
	assert.Equal(t, capturedmessage.SurfaceTransactional, kept.Surface)
	assert.True(t, kept.FromUnverified)
	assert.EqualValues(t, fixtures.IntegrationGlobexInboxID, kept.IntegrationID)
	assert.EqualValues(t, fixtures.GlobexID, kept.WorkspaceID)
	assert.Contains(t, kept.HTML, "Globex.")
	require.NotNil(t, kept.OutboundMessageID)
	assert.Equal(t, int64(ok.ID), *kept.OutboundMessageID)
}

func TestTheOutboundMessageOfACapturedSendIsStampedDeliveredOnceAndNothingBounces(t *testing.T) {
	env := testhelper.Setup(t)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	makeDefault(t, jane, fixtures.GlobexPublicID, fixtures.IntegrationGlobexInboxID)

	sent, err := sendGlobexTransactional(t, env, "ada@example.com")

	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	row := env.DB.OutboundMessage.Query().Where(outboundmessage.ID(int64(sent.ID))).OnlyX(t.Context())
	assert.NotNil(t, row.DeliveredAt)
	assert.Nil(t, row.BouncedAt)
	assert.Nil(t, row.ComplainedAt)
	assert.Equal(t, 1, env.QueuedCount(t, systemevent.EmailDelivered, map[string]any{"outboundMessageId": sent.ID}))
	assert.Zero(t, env.QueuedCount(t, systemevent.EmailBounced, map[string]any{"outboundMessageId": sent.ID}))
	assert.Zero(t, env.QueuedCount(t, systemevent.EmailComplained, map[string]any{"outboundMessageId": sent.ID}))
}

func TestABroadcastThroughTheTestInboxWithoutAVerifiedDomainIsCaptured(t *testing.T) {
	env := testhelper.Setup(t)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	makeDefault(t, jane, fixtures.GlobexPublicID, fixtures.IntegrationGlobexInboxID)
	before := env.DB.CapturedMessage.Query().Where(capturedmessage.WorkspaceID(fixtures.GlobexID)).CountX(t.Context())

	_, err := jane.SiteBroadcastsSend(t.Context(), &siteapi.RevisionInput{Revision: siteapi.Revision(env.BroadcastRevision(t.Context(), t, int64(idStr(fixtures.BroadcastGlobexID))))}, siteapi.SiteBroadcastsSendParams{
		WorkspaceId: fixtures.GlobexPublicID, ID: idStr(fixtures.BroadcastGlobexID),
	})
	require.NoError(t, err)
	env.DeliverQueuedBroadcasts(t)

	after := env.DB.CapturedMessage.Query().Where(capturedmessage.WorkspaceID(fixtures.GlobexID)).CountX(t.Context())
	assert.Equal(t, before+1, after, "the one Contact of Globex that can be mailed received it in the inbox")
	page, err := jane.SiteCapturedMessagesList(t.Context(), siteapi.SiteCapturedMessagesListParams{WorkspaceId: fixtures.GlobexPublicID})
	require.NoError(t, err)
	require.NotEmpty(t, page.Items)
	captured, err := jane.SiteCapturedMessagesGet(t.Context(), siteapi.SiteCapturedMessagesGetParams{
		WorkspaceId: fixtures.GlobexPublicID, ID: page.Items[0].ID,
	})
	require.NoError(t, err)
	assert.Regexp(t, "(?s)unsubscribe</a>.*100 Market Street.*<br>.*Springfield.*IL.*62701.*<br>.*United States", captured.HTML)
	assert.Contains(t, captured.Text, "100 Market Street\r\nSpringfield, IL 62701\r\nUnited States")
	assert.Equal(t, fixtures.ContactGlobexReaderEmail, captured.Recipient)
	assert.Equal(t, siteapi.CapturedMessageSurfaceBroadcast, captured.Surface)
	assert.False(t, captured.SendingSource.Null, "a marketing send carries its Sending source")
	unsubscribed := env.DB.CapturedMessage.Query().Where(capturedmessage.Recipient(fixtures.ContactGlobexEmail)).CountX(t.Context())
	assert.Zero(t, unsubscribed, "a Contact unsubscribed from Broadcasts is skipped as for any Integration")
	status := env.DB.Broadcast.GetX(t.Context(), fixtures.BroadcastGlobexID).Status
	assert.Equal(t, broadcast.StatusSent, status)
}

func TestABroadcastThroughSMTPWithoutAVerifiedDomainIsHeldAndNothingIsCaptured(t *testing.T) {
	env := testhelper.Setup(t)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	makeDefault(t, jane, fixtures.GlobexPublicID, fixtures.IntegrationGlobexID)
	before := env.DB.CapturedMessage.Query().CountX(t.Context())

	_, err := jane.SiteBroadcastsSend(t.Context(), &siteapi.RevisionInput{Revision: siteapi.Revision(env.BroadcastRevision(t.Context(), t, int64(idStr(fixtures.BroadcastGlobexID))))}, siteapi.SiteBroadcastsSendParams{
		WorkspaceId: fixtures.GlobexPublicID, ID: idStr(fixtures.BroadcastGlobexID),
	})
	require.NoError(t, err)
	delivered := env.TryDeliverQueuedBroadcasts(t)

	require.ErrorIs(t, delivered, testhelper.ErrBroadcastWaits)
	assert.Equal(t, before, env.DB.CapturedMessage.Query().CountX(t.Context()))
	held := env.DB.Broadcast.GetX(t.Context(), fixtures.BroadcastGlobexID)
	assert.NotEqual(t, broadcast.StatusSent, held.Status, "held, not sent")
	require.NotNil(t, held.HoldReason)
	assert.Equal(t, holdreason.UnverifiedDomain, *held.HoldReason)
}

// Globex's Test inbox as its default: its suppressed bounce@globex.test is not sent to, and once
// Globex is suspended nothing is.
func TestSuppressionAndAFreezeApplyToTheTestInboxAsToAnyIntegration(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	makeDefault(t, jane, fixtures.GlobexPublicID, fixtures.IntegrationGlobexInboxID)
	before := env.DB.CapturedMessage.Query().Where(capturedmessage.WorkspaceID(fixtures.GlobexID)).CountX(ctx)

	suppressedResult, err := sendGlobexTransactional(t, env, fixtures.SuppressionGlobexDestination)
	require.NoError(t, err)
	suspended, err := testhelper.Module[*suspension.Suspender](env).Suspend(ctx, fixtures.GlobexID, suspension.SuspendInput{By: suspension.StaffMember("op-42"), Reason: "abuse report"})
	require.NoError(t, err)
	require.True(t, suspended)
	_, frozen := sendGlobexTransactional(t, env, "free@example.com")

	assert.Equal(t, externalapi.TransactionalSendStatusSuppressed, suppressedResult.Status)
	heldResult := testhelper.ExternalRefusal(t, frozen, http.StatusUnprocessableEntity)
	assert.Equal(t, "the message was not sent: sending is suspended for this workspace", heldResult.Detail.Value)
	after := env.DB.CapturedMessage.Query().Where(capturedmessage.WorkspaceID(fixtures.GlobexID)).CountX(ctx)
	assert.Equal(t, before, after, "neither message reached the inbox")
}

// Disabling the Test inbox stops it capturing; what it kept stays readable until it expires.
func TestDisablingTheTestInboxStopsCapturingAndKeepsWhatWasCaptured(t *testing.T) {
	env := testhelper.Setup(t)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	makeDefault(t, jane, fixtures.GlobexPublicID, fixtures.IntegrationGlobexInboxID)
	sent, err := sendGlobexTransactional(t, env, "ada@example.com")
	require.NoError(t, err)
	kept := env.DB.CapturedMessage.Query().Where(capturedmessage.OutboundMessageID(int64(sent.ID))).OnlyX(t.Context())
	before := env.DB.CapturedMessage.Query().Where(capturedmessage.WorkspaceID(fixtures.GlobexID)).CountX(t.Context())

	_, err = jane.SiteIntegrationsUpdate(t.Context(), &siteapi.UpdateIntegrationInput{Revision: siteapi.Revision(env.IntegrationRevision(t.Context(), t, int64(idStr(fixtures.IntegrationGlobexInboxID)))),
		Enabled: siteapi.NewOptBool(false),
	}, siteapi.SiteIntegrationsUpdateParams{WorkspaceId: fixtures.GlobexPublicID, ID: idStr(fixtures.IntegrationGlobexInboxID)})
	require.NoError(t, err)
	_, err = sendGlobexTransactional(t, env, "grace@example.com")
	testhelper.ExternalRefusal(t, err, http.StatusUnprocessableEntity, "without the Test inbox the send goes to the default, which refuses it")

	after := env.DB.CapturedMessage.Query().Where(capturedmessage.WorkspaceID(fixtures.GlobexID)).CountX(t.Context())
	assert.Equal(t, before, after, "nothing is captured once the Test inbox is disabled")
	_, err = jane.SiteCapturedMessagesGet(t.Context(), siteapi.SiteCapturedMessagesGetParams{
		WorkspaceId: fixtures.GlobexPublicID, ID: idStr(kept.ID),
	})
	require.NoError(t, err, "what was captured stays readable")
}
