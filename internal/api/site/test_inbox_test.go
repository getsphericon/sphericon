package site_test

import (
	"net/http"
	"regexp"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/capturedmessage"
	"github.com/getsphericon/sphericon/ent/integration"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/identity/suspension"
	"github.com/getsphericon/sphericon/internal/domain/sending/confirmationrequests"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging/inbox"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/capturedsurface"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// builtInInput is a sender of the Built-in provider with no Connection and no value.
func builtInInput(providerID string) siteapi.SiteCreateIntegrationConfigInput {
	return siteapi.SiteCreateIntegrationConfigInput{
		OneOf: siteapi.NewSiteGenericConfigInputSiteCreateIntegrationConfigInputSum(siteapi.SiteGenericConfigInput{
			ProviderId: providerID, Channel: siteapi.IntegrationChannelEmail, Values: siteapi.SiteSenderValues{},
		}),
	}
}

func inboxInput() siteapi.SiteCreateIntegrationConfigInput { return builtInInput(string(inbox.ID)) }

func createInbox(t *testing.T, c *siteapi.Client, workspace siteapi.EntityId) (*siteapi.SiteIntegrationResource, error) {
	t.Helper()
	// test writes: creating the Test inbox is the operation under test: every caller asserts what it creates or the refusal naming the rule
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
	}, siteapi.SiteIntegrationsUpdateParams{WorkspaceId: workspace, IntegrationId: idStr(id)})
	require.NoError(t, err)
}

func sendInboxFirstTransactional(t *testing.T, env *testhelper.TestEnv, to string) (*externalapi.MessageResource, error) {
	t.Helper()
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.InboxFirstID, apitokens.ScopeEmailsSend))
	// test writes: the transactional send through the Test inbox: callers assert what the inbox captures, what is skipped or refused, or that nothing reaches it
	res, err := c.EmailsSend(t.Context(), &externalapi.SendTransactionalEmailInput{
		TemplateId: testhelper.EID[externalapi.EntityId](fixtures.TemplateInboxFirstID), Destination: externalapi.EmailAddress(to),
	}, externalapi.EmailsSendParams{})
	if err != nil {
		return nil, err
	}
	return res, nil
}

// sendKantoTransactional is sendInboxFirstTransactional through Kanto's Test inbox and Template.
func sendKantoTransactional(t *testing.T, env *testhelper.TestEnv, to string) (*externalapi.MessageResource, error) {
	t.Helper()
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.KantoID, apitokens.ScopeEmailsSend))
	// test writes: the transactional send through the Test inbox is the operation under test: the caller asserts what the inbox captures
	return c.EmailsSend(t.Context(), &externalapi.SendTransactionalEmailInput{
		TemplateId: testhelper.EID[externalapi.EntityId](fixtures.TemplateKantoID), Destination: externalapi.EmailAddress(to),
	}, externalapi.EmailsSendParams{})
}

// assertOneClickHeaders holds the headers of a captured marketing email to RFC 8058 (ADR 0012): the
// List-Unsubscribe header is the footer's own link in angle brackets, and List-Unsubscribe-Post is
// exactly the one-click directive.
func assertOneClickHeaders(t *testing.T, captured *siteapi.SiteCapturedMessageResource) {
	t.Helper()
	header := func(name string) []string {
		var values []string
		for _, h := range captured.Headers {
			if strings.EqualFold(h.Name, name) {
				values = append(values, h.Value)
			}
		}
		return values
	}
	link := regexp.MustCompile(`href="([^"]*/e/u/[^"]*)"`).FindStringSubmatch(captured.HTML)
	require.NotNil(t, link, "the footer's unsubscribe link")
	assert.Equal(t, []string{"<" + link[1] + ">"}, header("List-Unsubscribe"))
	assert.Equal(t, []string{"List-Unsubscribe=One-Click"}, header("List-Unsubscribe-Post"))
}

// newGlobexCaptures are the messages Globex's Test inbox captured besides its fixture ones, oldest first.
func newGlobexCaptures(t *testing.T, env *testhelper.TestEnv) []*ent.CapturedMessage {
	t.Helper()
	return newCapturesIn(t, env, fixtures.GlobexID, fixtures.CapturedMessageGlobexWelcomeID, fixtures.CapturedMessageGlobexNewsletterID)
}

// newInboxFirstCaptures are the messages InboxFirst's Test inbox captured besides its fixture one and
// those of kept, oldest first.
func newInboxFirstCaptures(t *testing.T, env *testhelper.TestEnv, kept ...int64) []*ent.CapturedMessage {
	t.Helper()
	return newCapturesIn(t, env, fixtures.InboxFirstID, append([]int64{fixtures.CapturedMessageInboxFirstWelcomeID}, kept...)...)
}

func newCapturesIn(t *testing.T, env *testhelper.TestEnv, workspace int64, known ...int64) []*ent.CapturedMessage {
	t.Helper()
	captured, err := env.Unscoped.CapturedMessage.Query().
		Where(capturedmessage.WorkspaceID(workspace), capturedmessage.IDNotIn(known...)).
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
	assert.Equal(t, siteapi.IntegrationChannelEmail, created.Channel)
	assert.False(t, created.IsDefault, "a Test inbox never becomes the default by itself")
	assert.Equal(t, "Test inbox", created.Name)
	config, ok := created.Config.OneOf.GetSiteGenericConfig()
	require.True(t, ok)
	assert.Equal(t, string(inbox.ID), config.ProviderId)
	assert.False(t, config.ConnectionId.IsSet(), "a Built-in provider's sender has no Connection")
	defaults := env.Unscoped.Integration.Query().
		Where(integration.WorkspaceID(fixtures.AcmeID), integration.ChannelEQ(channels.Email), integration.IsDefault(true)).IDsX(t.Context())
	assert.Equal(t, []int64{fixtures.IntegrationAcmeDefaultID}, defaults, "the existing default is untouched")
	env.PerformEnqueuedJobs(t, integrations.RefreshQuotaArgs{})
	reread, err := c.SiteIntegrationsGet(t.Context(), siteapi.SiteIntegrationsGetParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), IntegrationId: created.ID})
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

// The first sender of a Channel becomes its default, unless the Provider is a Built-in one: real
// sends never go to the Test inbox by accident. Setting it as the default by hand works (ADR 0319).
func TestSiteFirstSenderOfAWorkspaceIsNotTheDefaultWhenItIsABuiltInProviders(t *testing.T) {
	for name, tc := range map[string]struct {
		provider string
		env      func(t *testing.T) *testhelper.TestEnv
	}{
		"the Test inbox": {string(inbox.ID), func(t *testing.T) *testhelper.TestEnv {
			t.Helper()
			return testhelper.Setup(t)
		}},
		"a made-up Built-in provider": {testhelper.FixtureBuiltInProviderID, func(t *testing.T) *testhelper.TestEnv {
			t.Helper()
			return testhelper.Setup(t, testhelper.WithProviderExecutor(testhelper.FixtureBuiltInExecutor(t)))
		}},
	} {
		t.Run(name, func(t *testing.T) {
			env := tc.env(t)
			c := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
			workspace := testhelper.EID[siteapi.EntityId](fixtures.InitechID)

			// test writes: the first email sender of the Workspace is the operation under test
			created, err := c.SiteIntegrationsCreate(t.Context(), &siteapi.SiteCreateIntegrationInput{Config: builtInInput(tc.provider)},
				siteapi.SiteIntegrationsCreateParams{WorkspaceId: workspace})
			require.NoError(t, err)

			assert.False(t, created.IsDefault, "a Built-in provider's sender is not the default by itself")
			config, ok := created.Config.OneOf.GetSiteGenericConfig()
			require.True(t, ok)
			assert.False(t, config.ConnectionId.IsSet())
			makeDefault(t, c, workspace, testhelper.Key(created.ID))
			row := env.Unscoped.Integration.GetX(t.Context(), testhelper.Key(created.ID))
			assert.True(t, row.IsDefault, "setting it as the default by hand works")
		})
	}
}

func TestSiteCatalogListsTheTestInboxAsBuiltIn(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	catalog, err := c.SiteConnectionsCatalog(t.Context(), siteapi.SiteConnectionsCatalogParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})

	require.NoError(t, err)
	entry, ok := lo.Find(catalog, func(e siteapi.SiteProviderCatalogEntry) bool { return e.ProviderId == string(inbox.ID) })
	require.True(t, ok, "the Test inbox is a catalog entry like any adapter's")
	assert.True(t, entry.BuiltIn)
	assert.Contains(t, lo.Keys(entry.UseSchemas), "emailSend")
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
	jane := env.SiteActor(t, fixtures.InboxFirstOwnerEmail)

	ok, err := sendInboxFirstTransactional(t, env, "Ada@Example.com")
	require.NoError(t, err)
	// test writes: the switch of the default from the Test inbox to SMTP is the routing the test asserts: the same send is held through SMTP
	makeDefault(t, jane, testhelper.EID[siteapi.EntityId](fixtures.InboxFirstID), fixtures.IntegrationInboxFirstSmtpID)
	_, held := sendInboxFirstTransactional(t, env, "held@example.com")

	testhelper.ExternalRefusal(t, held, http.StatusBadRequest)
	assert.Equal(t, externalapi.MessageDeliveryStateSent, ok.DeliveryState)
	captured := newInboxFirstCaptures(t, env)
	recipients := capturedRecipients(captured)
	require.Equal(t, []string{"ada@example.com"}, recipients, "only the send through the Test inbox is captured")
	kept := captured[0]
	assert.Equal(t, capturedsurface.Transactional, kept.Surface)
	assert.True(t, kept.FromUnverified)
	assert.EqualValues(t, fixtures.IntegrationInboxFirstInboxID, kept.IntegrationID)
	assert.EqualValues(t, fixtures.InboxFirstID, kept.WorkspaceID)
	assert.Contains(t, kept.HTML, "InboxFirst.")
	require.NotNil(t, kept.OutboundMessageID)
	assert.Equal(t, testhelper.Key(ok.ID), *kept.OutboundMessageID)
}

func TestTheOutboundMessageOfACapturedSendIsStampedDeliveredOnceAndNothingBounces(t *testing.T) {
	env := testhelper.Setup(t)

	sent, err := sendInboxFirstTransactional(t, env, "ada@example.com")

	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	row := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.ID(testhelper.Key(sent.ID))).OnlyX(t.Context())
	assert.NotNil(t, row.DeliveredAt)
	assert.Nil(t, row.BouncedAt)
	assert.Nil(t, row.ComplainedAt)
	env.QueuedOne(t, systemevent.MessageDelivered, map[string]any{"outboundMessageId": sent.ID})
	bounced := env.QueuedMatching(t, systemevent.EmailBounced, map[string]any{"outboundMessageId": sent.ID})
	assert.Empty(t, bounced)
	complained := env.QueuedMatching(t, systemevent.EmailComplained, map[string]any{"outboundMessageId": sent.ID})
	assert.Empty(t, complained)
}

func TestABroadcastThroughTheTestInboxWithoutAVerifiedDomainIsCaptured(t *testing.T) {
	env := testhelper.Setup(t)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)

	_, err := jane.SiteBroadcastsSend(t.Context(), &siteapi.RevisionInput{Revision: siteapi.Revision(env.BroadcastRevision(t.Context(), t, testhelper.Key(idStr(fixtures.BroadcastGlobexPinnedInboxID))))}, siteapi.SiteBroadcastsSendParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.GlobexID), BroadcastId: idStr(fixtures.BroadcastGlobexPinnedInboxID),
	})
	require.NoError(t, err)
	env.DeliverQueuedBroadcasts(t)

	captures := newGlobexCaptures(t, env)
	recipients := capturedRecipients(captures)
	assert.Equal(t, []string{fixtures.ContactGlobexReaderEmail}, recipients, "the one Contact of Globex that can be mailed received it in the inbox, the Contact unsubscribed from Broadcasts is skipped as for any Integration")
	readerCapture, found := lo.Find(captures, func(m *ent.CapturedMessage) bool { return m.Recipient == fixtures.ContactGlobexReaderEmail })
	require.True(t, found)
	captured, err := jane.SiteCapturedMessagesGet(t.Context(), siteapi.SiteCapturedMessagesGetParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.GlobexID), CapturedMessageId: idStr(readerCapture.ID),
	})
	require.NoError(t, err)
	assert.Regexp(t, "(?s)unsubscribe or change your preferences</a>.*100 Market Street.*<br>.*Springfield.*IL.*62701.*<br>.*United States", captured.HTML)
	assert.Contains(t, captured.Text, "100 Market Street\r\nSpringfield, IL 62701\r\nUnited States")
	assertOneClickHeaders(t, captured)
	assert.Equal(t, fixtures.ContactGlobexReaderEmail, captured.Recipient)
	assert.Equal(t, siteapi.CapturedMessageSurfaceBroadcast, captured.Surface)
	assert.False(t, captured.SendingSource.Null, "a marketing send carries its Sending source")
	status := env.Unscoped.Broadcast.GetX(t.Context(), fixtures.BroadcastGlobexPinnedInboxID).SendState
	assert.Equal(t, sendstate.Sent, status)
}

func TestABroadcastThroughSMTPWithoutAVerifiedDomainIsRefusedAndNothingIsCaptured(t *testing.T) {
	env := testhelper.Setup(t)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	id := idStr(fixtures.BroadcastGlobexPinnedSmtpID)

	_, err := jane.SiteBroadcastsSend(t.Context(), &siteapi.RevisionInput{Revision: siteapi.Revision(env.BroadcastRevision(t.Context(), t, testhelper.Key(id)))}, siteapi.SiteBroadcastsSendParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.GlobexID), BroadcastId: id,
	})
	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	review, reviewErr := jane.SiteBroadcastsReview(t.Context(), siteapi.SiteBroadcastsReviewParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.GlobexID), BroadcastId: id})

	assert.Contains(t, testhelper.FieldDetails(refused.Errors), "/content/fromEmail", "the refusal is placed on the From")
	require.NoError(t, reviewErr, "the review lists the refusal, it does not answer it")
	assert.Contains(t, lo.Map(review.Refusals, func(r siteapi.ReviewRefusal, _ int) string { return r.Field.Value }), "/content/fromEmail")
	delivered := env.TryDeliverQueuedBroadcasts(t)
	captured := newGlobexCaptures(t, env)
	require.NoError(t, delivered, "nothing was queued")
	assert.Empty(t, captured)
	row := env.Unscoped.Broadcast.GetX(t.Context(), fixtures.BroadcastGlobexPinnedSmtpID)
	assert.Equal(t, sendstate.Draft, row.SendState)
}

// A Broadcast through the Test inbox is never refused for its From: the inbox keeps its mail and
// takes any address (ADR 0233).
func TestABroadcastThroughTheTestInboxIsNotRefusedForItsFrom(t *testing.T) {
	env := testhelper.Setup(t)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	id := idStr(fixtures.BroadcastGlobexPinnedInboxID)

	_, reviewErr := jane.SiteBroadcastsReview(t.Context(), siteapi.SiteBroadcastsReviewParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.GlobexID), BroadcastId: id})
	_, err := jane.SiteBroadcastsSend(t.Context(), &siteapi.RevisionInput{Revision: siteapi.Revision(env.BroadcastRevision(t.Context(), t, testhelper.Key(id)))}, siteapi.SiteBroadcastsSendParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.GlobexID), BroadcastId: id,
	})

	require.NoError(t, reviewErr)
	require.NoError(t, err)
}

// InboxFirst's Test inbox as its default: its suppressed bounce@inboxfirst.test is not sent to, and once
// InboxFirst is suspended nothing is.
func TestSuppressionAndAFreezeApplyToTheTestInboxAsToAnyIntegration(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	suppressedResult, err := sendInboxFirstTransactional(t, env, fixtures.SuppressionInboxFirstDestination)
	require.NoError(t, err)
	// test writes: the suspension is the transition under test: nothing reaches the inbox once frozen
	suspended, err := testhelper.Module[*suspension.Suspender](env).Suspend(ctx, fixtures.InboxFirstID, suspension.SuspendInput{By: suspension.StaffMember(4242), Reason: "abuse report"})
	require.NoError(t, err)
	require.True(t, suspended)
	_, frozen := sendInboxFirstTransactional(t, env, "free@example.com")

	assert.Equal(t, externalapi.MessageDeliveryStateSkipped, suppressedResult.DeliveryState)
	heldResult := testhelper.ExternalRefusal(t, frozen, http.StatusBadRequest)
	assert.Equal(t, "the message was not sent: sending is suspended for this workspace", heldResult.Detail.Value)
	captured := newInboxFirstCaptures(t, env)
	assert.Empty(t, captured, "neither message reached the inbox")
}

// Disabling the Test inbox stops it capturing; what it kept stays readable until it expires.
func TestDisablingTheTestInboxStopsCapturingAndKeepsWhatWasCaptured(t *testing.T) {
	env := testhelper.Setup(t)
	jane := env.SiteActor(t, fixtures.InboxFirstOwnerEmail)
	kept := env.Unscoped.CapturedMessage.GetX(t.Context(), fixtures.CapturedMessageInboxFirstWelcomeID)

	_, err := jane.SiteIntegrationsUpdate(t.Context(), &siteapi.SiteUpdateIntegrationInput{
		Enabled: siteapi.NewOptBool(false),
	}, siteapi.SiteIntegrationsUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.InboxFirstID), IntegrationId: idStr(fixtures.IntegrationInboxFirstInboxID)})
	require.NoError(t, err)
	_, err = sendInboxFirstTransactional(t, env, "grace@example.com")
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest, "without the Test inbox the send goes to the default, which refuses it")

	captured := newInboxFirstCaptures(t, env, kept.ID)
	assert.Empty(t, captured, "nothing is captured once the Test inbox is disabled")
	_, err = jane.SiteCapturedMessagesGet(t.Context(), siteapi.SiteCapturedMessagesGetParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.InboxFirstID), CapturedMessageId: idStr(kept.ID),
	})
	require.NoError(t, err, "what was captured stays readable")
}

// The Postal address of an email in the Test inbox reads as its country writes it (ADR 0255): the
// country first, in its own language, the region in the country's script, in the HTML and the text.
// Kanto's address is Japan's, its region picked from the list.
func TestAMarketingEmailInTheTestInboxCarriesTheAddressInItsCountrysLayout(t *testing.T) {
	env := testhelper.Setup(t)
	kenji := env.SiteActor(t, fixtures.KantoOwnerEmail)
	workspace := testhelper.EID[siteapi.EntityId](fixtures.KantoID)

	_, err := kenji.SiteBroadcastsSend(t.Context(), &siteapi.RevisionInput{Revision: siteapi.Revision(env.BroadcastRevision(t.Context(), t, testhelper.Key(idStr(fixtures.BroadcastKantoInboxID))))}, siteapi.SiteBroadcastsSendParams{
		WorkspaceId: workspace, BroadcastId: idStr(fixtures.BroadcastKantoInboxID),
	})
	require.NoError(t, err)
	env.DeliverQueuedBroadcasts(t)

	captures := newCapturesIn(t, env, fixtures.KantoID)
	reader, found := lo.Find(captures, func(m *ent.CapturedMessage) bool { return m.Recipient == fixtures.ContactKantoReaderEmail })
	require.True(t, found)
	captured, err := kenji.SiteCapturedMessagesGet(t.Context(), siteapi.SiteCapturedMessagesGetParams{WorkspaceId: workspace, CapturedMessageId: idStr(reader.ID)})
	require.NoError(t, err)
	assert.Regexp(t, "(?s)日本.*<br>.*〒.*100-0001.*<br>.*東京都.*Chiyoda-ku.*<br>.*1-1 Chiyoda", captured.HTML) //nolint:gosmopolitan // the test asserts the native-script layout
	assert.NotContains(t, captured.HTML, "Japan")
	assert.Contains(t, captured.Text, "日本\r\n〒100-0001\r\n東京都Chiyoda-ku\r\n1-1 Chiyoda") //nolint:gosmopolitan // the test asserts the native-script layout
}

// The confirmation email in the Test inbox writes the address the same way.
func TestAConfirmationEmailInTheTestInboxCarriesTheAddressInItsCountrysLayout(t *testing.T) {
	env := testhelper.Setup(t)
	kenji := env.SiteActor(t, fixtures.KantoOwnerEmail)
	workspace := testhelper.EID[siteapi.EntityId](fixtures.KantoID)

	_, err := kenji.SiteConfirmationRequestsCreate(t.Context(), siteapi.SiteConfirmationRequestsCreateParams{
		WorkspaceId: workspace, ContactId: testhelper.EID[siteapi.EntityId](fixtures.ContactKantoReaderID),
	})
	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, confirmationrequests.SendArgs{})

	captures := newCapturesIn(t, env, fixtures.KantoID)
	require.NotEmpty(t, captures)
	captured, err := kenji.SiteCapturedMessagesGet(t.Context(), siteapi.SiteCapturedMessagesGetParams{WorkspaceId: workspace, CapturedMessageId: idStr(captures[len(captures)-1].ID)})
	require.NoError(t, err)
	assert.Equal(t, siteapi.CapturedMessageSurfaceConfirmation, captured.Surface)
	assert.Regexp(t, "(?s)日本.*<br>.*〒.*100-0001.*<br>.*東京都.*Chiyoda-ku.*<br>.*1-1 Chiyoda", captured.HTML) //nolint:gosmopolitan // the test asserts the native-script layout
	assert.Contains(t, captured.Text, "日本\r\n〒100-0001\r\n東京都Chiyoda-ku\r\n1-1 Chiyoda")                   //nolint:gosmopolitan // the test asserts the native-script layout
}

// A Transactional send of a transactional Template has no Sending source and no footer (ADR 0255):
// what the Test inbox captures carries no unsubscribe line, no Postal address and no
// List-Unsubscribe header, in the HTML, the text and the headers.
func TestATransactionalSendInTheTestInboxCarriesNoFooterNoHeaderAndNoTag(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.KantoOwnerEmail)
	workspace := testhelper.EID[siteapi.EntityId](fixtures.KantoID)

	sent, err := sendKantoTransactional(t, env, "ada@example.com")
	require.NoError(t, err)

	captures := newCapturesIn(t, env, fixtures.KantoID)
	require.NotEmpty(t, captures)
	captured, err := john.SiteCapturedMessagesGet(t.Context(), siteapi.SiteCapturedMessagesGetParams{WorkspaceId: workspace, CapturedMessageId: idStr(captures[0].ID)})
	require.NoError(t, err)
	assert.Equal(t, siteapi.CapturedMessageSurfaceTransactional, captured.Surface)
	assert.EqualValues(t, sent.ID, captured.OutboundMessageId.Value)
	for _, part := range []string{captured.HTML, captured.Text} {
		assert.NotContains(t, strings.ToLower(part), "unsubscribe")
		assert.NotContains(t, part, "unsubscribe_url")
		assert.NotContains(t, part, "postal_address")
		assert.NotContains(t, part, "100-0001", "the Postal address is the marketing footer's")
	}
	for _, h := range captured.Headers {
		assert.NotContains(t, strings.ToLower(h.Name), "list-unsubscribe")
	}
}
