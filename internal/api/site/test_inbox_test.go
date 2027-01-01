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
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/sending/confirmationrequests"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging/inbox"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/capturedheader"
	"github.com/getsphericon/sphericon/internal/vocabulary/capturedsurface"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// builtInInput is a sender of the Built-in provider with no Connection and no value.
func builtInInput(providerID string) siteapi.SiteCreateIntegrationConfigInput {
	return siteapi.SiteCreateIntegrationConfigInput{
		OneOf: siteapi.NewSiteGenericConfigInputSiteCreateIntegrationConfigInputSum(siteapi.SiteGenericConfigInput{
			ProviderID: providerID, Channel: siteapi.IntegrationChannelEmail, Values: siteapi.SiteSenderValues{},
		}),
	}
}

func inboxInput() siteapi.SiteCreateIntegrationConfigInput { return builtInInput(string(inbox.ID)) }

// inboxSend is a transactional send of the Template to the address.
func inboxSend(templateID int64, to externalapi.EmailAddress) *externalapi.SendTransactionalEmailInput {
	return &externalapi.SendTransactionalEmailInput{TemplateID: testhelper.EID[externalapi.EntityID](templateID), Destination: to}
}

// newCapturesIn are the messages the Workspace's Test inboxes captured besides the known ones, oldest first.
func newCapturesIn(t *testing.T, env *testhelper.TestEnv, workspace int64, known ...int64) []*ent.CapturedMessage {
	t.Helper()
	captured, err := env.Unscoped.CapturedMessage.Query().
		Where(capturedmessage.WorkspaceID(workspace), capturedmessage.IDNotIn(known...)).
		Order(ent.Asc(capturedmessage.FieldID)).All(t.Context())
	require.NoError(t, err)
	return captured
}

// oneCaptureIn is the one message the Workspace's Test inboxes captured besides the known ones.
func oneCaptureIn(t *testing.T, env *testhelper.TestEnv, workspace int64, known ...int64) *ent.CapturedMessage {
	t.Helper()
	captured, err := env.Unscoped.CapturedMessage.Query().
		Where(capturedmessage.WorkspaceID(workspace), capturedmessage.IDNotIn(known...)).Only(t.Context())
	require.NoError(t, err)
	return captured
}

func capturedRecipients(captured []*ent.CapturedMessage) []string {
	return lo.Map(captured, func(m *ent.CapturedMessage, _ int) string { return m.Recipient })
}

// capturedHeader are the values of the message's headers of the name, in any case.
func capturedHeader(message *ent.CapturedMessage, name string) []string {
	return lo.FilterMap(message.Headers, func(h capturedheader.Header, _ int) (string, bool) { return h.Value, strings.EqualFold(h.Name, name) })
}

// A Test inbox never becomes the default by itself: Acme's default stays.
func TestSiteTestInboxIsCreatedWithoutCredentialsAndIsNotTheDefault(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteIntegrationsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := &siteapi.SiteCreateIntegrationInput{Name: siteapi.NewOptName("Test inbox"), Config: inboxInput()}

	created, err := john.SiteIntegrationsCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.IntegrationChannelEmail, created.Channel)
	assert.False(t, created.IsDefault)
	assert.Equal(t, "Test inbox", created.Name)
	config, ok := created.Config.OneOf.GetSiteGenericConfig()
	require.True(t, ok)
	assert.Equal(t, string(inbox.ID), config.ProviderID)
	assert.False(t, config.ConnectionID.IsSet(), "a Built-in provider's sender has no Connection")
	defaults := env.Unscoped.Integration.Query().
		Where(integration.WorkspaceID(fixtures.AcmeID), integration.ChannelEQ(channels.Email), integration.IsDefault(true)).IDsX(t.Context())
	assert.Equal(t, []int64{fixtures.IntegrationAcmeDefaultID}, defaults)
	stored := env.Unscoped.Integration.GetX(t.Context(), testhelper.Key(created.ID))
	assert.Equal(t, int64(fixtures.AcmeID), stored.WorkspaceID)
	assert.Equal(t, "Test inbox", stored.Name)
	assert.Equal(t, channels.Email, stored.Channel)
	assert.True(t, stored.Enabled)
	assert.Nil(t, stored.ConnectionID)
	settings, err := env.Cipher.Decrypt(stored.ConfigEncrypted)
	require.NoError(t, err)
	assert.Contains(t, string(settings), string(inbox.ID))
}

// The first sender of a Channel becomes its default, unless the Provider is a Built-in one: real
// sends never go to the Test inbox by accident (ADR 0319).
func TestSiteFirstSenderOfAWorkspaceIsNotTheDefaultWhenItIsABuiltInProviders(t *testing.T) {
	for name, tc := range map[string]struct {
		provider string
		options  func(t *testing.T) []testhelper.Option
	}{
		"the Test inbox": {string(inbox.ID), func(*testing.T) []testhelper.Option { return nil }},
		"a made-up Built-in provider": {testhelper.FixtureBuiltInProviderID, func(t *testing.T) []testhelper.Option {
			t.Helper()
			return []testhelper.Option{testhelper.WithProviderExecutor(testhelper.FixtureBuiltInExecutor(t))}
		}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t, tc.options(t)...)
			olga := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
			params := siteapi.SiteIntegrationsCreateParams{WorkspaceID: eid(fixtures.InitechID)}
			form := &siteapi.SiteCreateIntegrationInput{Config: builtInInput(tc.provider)}

			created, err := olga.SiteIntegrationsCreate(t.Context(), form, params)

			require.NoError(t, err)
			assert.False(t, created.IsDefault)
			config, ok := created.Config.OneOf.GetSiteGenericConfig()
			require.True(t, ok)
			assert.False(t, config.ConnectionID.IsSet())
			stored := env.Unscoped.Integration.GetX(t.Context(), testhelper.Key(created.ID))
			assert.Equal(t, int64(fixtures.InitechID), stored.WorkspaceID)
			assert.False(t, stored.IsDefault)
			assert.Nil(t, stored.ConnectionID)
			settings, err := env.Cipher.Decrypt(stored.ConfigEncrypted)
			require.NoError(t, err)
			assert.Contains(t, string(settings), tc.provider)
		})
	}
}

// Picking a Test inbox as the default by hand works, as of any Integration (ADR 0319): Globex's takes the
// place of its SMTP sender.
func TestSiteTestInboxIsMadeTheDefaultByHand(t *testing.T) {
	env := testhelper.Setup(t)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	params := siteapi.SiteIntegrationsUpdateParams{WorkspaceID: eid(fixtures.GlobexID), IntegrationID: eid(fixtures.IntegrationGlobexInboxID)}
	form := &siteapi.SiteUpdateIntegrationInput{IsDefault: siteapi.NewOptBool(true)}

	updated, err := jane.SiteIntegrationsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.True(t, updated.IsDefault)
	defaults := env.Unscoped.Integration.Query().
		Where(integration.WorkspaceID(fixtures.GlobexID), integration.ChannelEQ(channels.Email), integration.IsDefault(true)).IDsX(t.Context())
	assert.Equal(t, []int64{fixtures.IntegrationGlobexInboxID}, defaults)
}

// The Test inbox is a catalog entry like any adapter's.
func TestSiteCatalogListsTheTestInboxAsBuiltIn(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteConnectionsCatalogParams{WorkspaceID: eid(fixtures.AcmeID)}

	catalog, err := john.SiteConnectionsCatalog(t.Context(), params)

	require.NoError(t, err)
	entry, ok := lo.Find(catalog, func(e siteapi.SiteProviderCatalogEntry) bool { return e.ProviderID == string(inbox.ID) })
	require.True(t, ok)
	assert.True(t, entry.BuiltIn)
	uses := lo.Keys(entry.UseSchemas)
	assert.Equal(t, []string{"emailSend"}, uses)
}

// A Workspace's Captured messages are its own, the newest first; they need no Outbound message.
func TestSiteCapturedMessagesAreListedNewestFirstAndOnlyForTheOwnWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	ivy := env.SiteActor(t, fixtures.InboxesOwnerIvyEmail)
	params := siteapi.SiteCapturedMessagesListParams{WorkspaceID: eid(fixtures.InboxesID)}

	page, err := ivy.SiteCapturedMessagesList(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, int32(2), page.TotalItems)
	ids := lo.Map(page.Items, func(message siteapi.SiteCapturedMessageSummary, _ int) siteapi.EntityID { return message.ID })
	require.Equal(t, []siteapi.EntityID{eid(fixtures.CapturedMessageInboxesWelcomeID), eid(fixtures.CapturedMessageInboxesNewsletterID)}, ids)
	welcome := page.Items[0]
	assert.Equal(t, siteapi.CapturedMessageSurfaceTransactional, welcome.Surface)
	assert.Equal(t, fixtures.CapturedMessageInboxesWelcomeSubject, welcome.Subject)
	assert.True(t, welcome.FromUnverified)
	assert.True(t, welcome.OutboundMessageID.Null)
}

// The messages of an archived Test inbox stay listed.
func TestSiteCapturedMessagesListThoseOfAnArchivedInbox(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteCapturedMessagesListParams{WorkspaceID: eid(fixtures.AcmeID)}

	page, err := john.SiteCapturedMessagesList(t.Context(), params)

	require.NoError(t, err)
	ids := lo.Map(page.Items, func(m siteapi.SiteCapturedMessageSummary, _ int) siteapi.EntityID { return m.ID })
	assert.Equal(t, []siteapi.EntityID{eid(fixtures.CapturedMessageAcmeArchivedInboxID)}, ids)
}

func TestSiteCapturedMessagesArePaginated(t *testing.T) {
	env := testhelper.Setup(t)
	ivy := env.SiteActor(t, fixtures.InboxesOwnerIvyEmail)
	params := siteapi.SiteCapturedMessagesListParams{WorkspaceID: eid(fixtures.InboxesID), Page: siteapi.NewOptInt32(2), PageSize: siteapi.NewOptInt32(1)}

	page, err := ivy.SiteCapturedMessagesList(t.Context(), params)

	require.NoError(t, err)
	ids := lo.Map(page.Items, func(m siteapi.SiteCapturedMessageSummary, _ int) siteapi.EntityID { return m.ID })
	assert.Equal(t, []siteapi.EntityID{eid(fixtures.CapturedMessageInboxesNewsletterID)}, ids)
	assert.Equal(t, int32(2), page.TotalPages)
}

// An SMTP sender whose From stands on no verified Sending domain cannot take the Test inbox's place as the
// default.
func TestAnUnverifiedSMTPFromCannotReplaceTheTestInboxAsDefault(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.InboxFirstOwnerEmail)
	params := siteapi.SiteIntegrationsUpdateParams{WorkspaceID: eid(fixtures.InboxFirstID), IntegrationID: eid(fixtures.IntegrationInboxFirstSmtpID)}
	form := &siteapi.SiteUpdateIntegrationInput{IsDefault: siteapi.NewOptBool(true)}

	_, err := owner.SiteIntegrationsUpdate(t.Context(), form, params)

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, []string{"config"}, lo.Keys(map[string]string(refused.Fields)))
	assert.Contains(t, refused.Fields["config"], "hello@inboxfirst.test")
	defaults := env.Unscoped.Integration.Query().Where(integration.WorkspaceID(fixtures.InboxFirstID), integration.IsDefault(true)).IDsX(t.Context())
	assert.Equal(t, []int64{fixtures.IntegrationInboxFirstInboxID}, defaults)
}

// A send through the Test inbox is Sent and captured with the From as it was, flagged unverified.
func TestATransactionalSendThroughTheTestInboxIsCaptured(t *testing.T) {
	env := testhelper.Setup(t)
	server := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.InboxFirstID, apitokens.ScopeEmailsSend))
	form := inboxSend(fixtures.TemplateInboxFirstID, "Ada@Example.com")

	// test writes: the Transactional send is the operation under test
	sent, err := server.EmailsSend(t.Context(), form, externalapi.EmailsSendParams{})

	require.NoError(t, err)
	assert.Equal(t, externalapi.MessageDeliveryStateSent, sent.DeliveryState)
	captured := oneCaptureIn(t, env, fixtures.InboxFirstID, fixtures.CapturedMessageInboxFirstWelcomeID)
	assert.Equal(t, "ada@example.com", captured.Recipient)
	assert.Equal(t, capturedsurface.Transactional, captured.Surface)
	assert.True(t, captured.FromUnverified)
	assert.Equal(t, int64(fixtures.IntegrationInboxFirstInboxID), captured.IntegrationID)
	assert.Contains(t, captured.HTML, "InboxFirst.")
	assert.Equal(t, new(testhelper.Key(sent.ID)), captured.OutboundMessageID)
}

func TestTheOutboundMessageOfACapturedSendIsStampedDeliveredOnceAndNothingBounces(t *testing.T) {
	env := testhelper.Setup(t)
	server := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.InboxFirstID, apitokens.ScopeEmailsSend))
	form := inboxSend(fixtures.TemplateInboxFirstID, "ada@example.com")

	// test writes: the Transactional send is the operation under test
	sent, err := server.EmailsSend(t.Context(), form, externalapi.EmailsSendParams{})

	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	message := env.Unscoped.OutboundMessage.GetX(t.Context(), testhelper.Key(sent.ID))
	assert.NotNil(t, message.DeliveredAt)
	assert.Nil(t, message.BouncedAt)
	assert.Nil(t, message.ComplainedAt)
	env.QueuedOne(t, systemevent.MessageDelivered, map[string]any{"outboundMessageId": sent.ID})
	failures := env.QueuedMessages(t, systemevent.EmailBounced, systemevent.EmailComplained)
	assert.Empty(t, failures)
}

// Globex has no verified Sending domain. Its one Contact that can be mailed receives the Broadcast in the
// inbox, with the footer's link, the Postal address, and the one-click headers of RFC 8058 (ADR 0012): the
// List-Unsubscribe header is the footer's own link, and List-Unsubscribe-Post is exactly the directive.
func TestABroadcastThroughTheTestInboxWithoutAVerifiedDomainIsCaptured(t *testing.T) {
	env := testhelper.Setup(t)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	params := siteapi.SiteBroadcastsSendParams{WorkspaceID: eid(fixtures.GlobexID), BroadcastID: eid(fixtures.BroadcastGlobexPinnedInboxID)}
	form := &siteapi.RevisionInput{Revision: 1}

	_, err := jane.SiteBroadcastsSend(t.Context(), form, params)

	require.NoError(t, err)
	env.DeliverQueuedBroadcasts(t)
	captured := oneCaptureIn(t, env, fixtures.GlobexID, fixtures.CapturedMessageGlobexWelcomeID, fixtures.CapturedMessageGlobexNewsletterID)
	assert.Equal(t, fixtures.ContactGlobexReaderEmail, captured.Recipient)
	assert.Equal(t, capturedsurface.Broadcast, captured.Surface)
	assert.Equal(t, new(sendingsource.KindBroadcasts), captured.SendingSource)
	assert.Regexp(t, "(?s)unsubscribe or change your preferences</a>.*100 Market Street.*<br>.*Springfield.*IL.*62701.*<br>.*United States", captured.HTML)
	assert.Contains(t, captured.Text, "100 Market Street\r\nSpringfield, IL 62701\r\nUnited States")
	link := regexp.MustCompile(`href="([^"]*/e/u/[^"]*)"`).FindStringSubmatch(captured.HTML)
	require.NotEmpty(t, link, "the footer's unsubscribe link")
	unsubscribe := capturedHeader(captured, "List-Unsubscribe")
	assert.Equal(t, []string{"<" + link[1] + ">"}, unsubscribe)
	oneClick := capturedHeader(captured, "List-Unsubscribe-Post")
	assert.Equal(t, []string{"List-Unsubscribe=One-Click"}, oneClick)
	broadcast := env.Unscoped.Broadcast.GetX(t.Context(), fixtures.BroadcastGlobexPinnedInboxID)
	assert.Equal(t, sendstate.Sent, broadcast.SendState)
}

// The review shows the refusal the unverified From has through SMTP, and none through the Test inbox.
func TestTheReviewRefusesAnUnverifiedFromThroughSMTPAlone(t *testing.T) {
	for name, tc := range map[string]struct {
		broadcastID int64
		want        []string
	}{
		"through the Test inbox": {fixtures.BroadcastGlobexPinnedInboxID, []string{}},
		"through SMTP":           {fixtures.BroadcastGlobexPinnedSmtpID, []string{"fromEmail"}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
			params := siteapi.SiteBroadcastsReviewParams{WorkspaceID: eid(fixtures.GlobexID), BroadcastID: eid(tc.broadcastID)}

			review, err := jane.SiteBroadcastsReview(t.Context(), params)

			require.NoError(t, err)
			fields := lo.Map(review.Refusals, func(r siteapi.SiteReviewRefusal, _ int) string { return r.Field.Value })
			assert.Equal(t, tc.want, fields)
		})
	}
}

func TestABroadcastThroughSMTPWithoutAVerifiedDomainIsRefusedAndNothingIsCaptured(t *testing.T) {
	env := testhelper.Setup(t)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	params := siteapi.SiteBroadcastsSendParams{WorkspaceID: eid(fixtures.GlobexID), BroadcastID: eid(fixtures.BroadcastGlobexPinnedSmtpID)}
	form := &siteapi.RevisionInput{Revision: 1}

	_, err := jane.SiteBroadcastsSend(t.Context(), form, params)

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, []string{"fromEmail"}, lo.Keys(map[string]string(refused.Fields)))
	delivered := env.TryDeliverQueuedBroadcasts(t)
	require.NoError(t, delivered, "nothing was queued")
	captured := newCapturesIn(t, env, fixtures.GlobexID, fixtures.CapturedMessageGlobexWelcomeID, fixtures.CapturedMessageGlobexNewsletterID)
	assert.Empty(t, captured)
	broadcast := env.Unscoped.Broadcast.GetX(t.Context(), fixtures.BroadcastGlobexPinnedSmtpID)
	assert.Equal(t, sendstate.Draft, broadcast.SendState)
}

// InboxFirst's suppressed address is not sent to, through the Test inbox as through any Integration.
func TestASuppressedAddressIsSkippedByTheTestInbox(t *testing.T) {
	env := testhelper.Setup(t)
	server := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.InboxFirstID, apitokens.ScopeEmailsSend))
	form := inboxSend(fixtures.TemplateInboxFirstID, fixtures.SuppressionInboxFirstDestination)

	// test writes: the Transactional send is the operation under test
	skipped, err := server.EmailsSend(t.Context(), form, externalapi.EmailsSendParams{})

	require.NoError(t, err)
	assert.Equal(t, externalapi.MessageDeliveryStateSkipped, skipped.DeliveryState)
	captured := newCapturesIn(t, env, fixtures.InboxFirstID, fixtures.CapturedMessageInboxFirstWelcomeID)
	assert.Empty(t, captured)
}

// Nothing reaches the Test inbox of a suspended Workspace, nor one that is disabled.
func TestATransactionalSendThatTheTestInboxCannotTakeIsRefused(t *testing.T) {
	for name, tc := range map[string]struct {
		workspaceID, templateID int64
		want                    string
	}{
		"a suspended Workspace": {fixtures.ThimbleID, fixtures.TemplateThimbleID, "the message was not sent: sending is suspended for this workspace"},
		"a disabled Test inbox": {fixtures.MarlowID, fixtures.TemplateMarlowID, "the message was not sent: no sender of the channel can send: the one named is disabled, archived or of another channel, or the channel has no default"},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			server := env.ExternalWithToken(t, env.ScopedBearerFor(t, tc.workspaceID, apitokens.ScopeEmailsSend))
			form := inboxSend(tc.templateID, "grace@example.com")

			// test writes: the Transactional send is the operation under test
			_, err := server.EmailsSend(t.Context(), form, externalapi.EmailsSendParams{})

			refused := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
			assert.Equal(t, tc.want, refused.Detail.Value)
			captured := newCapturesIn(t, env, tc.workspaceID)
			assert.Empty(t, captured)
		})
	}
}

// Disabling the Test inbox keeps what it captured, until it expires.
func TestDisablingTheTestInboxKeepsWhatWasCaptured(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.InboxFirstOwnerEmail)
	params := siteapi.SiteIntegrationsUpdateParams{WorkspaceID: eid(fixtures.InboxFirstID), IntegrationID: eid(fixtures.IntegrationInboxFirstInboxID)}
	form := &siteapi.SiteUpdateIntegrationInput{Enabled: siteapi.NewOptBool(false)}

	updated, err := owner.SiteIntegrationsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.False(t, updated.Enabled)
	stored := env.Unscoped.Integration.GetX(t.Context(), fixtures.IntegrationInboxFirstInboxID)
	assert.False(t, stored.Enabled)
	kept := env.Unscoped.CapturedMessage.Query().Where(capturedmessage.WorkspaceID(fixtures.InboxFirstID)).IDsX(t.Context())
	assert.Equal(t, []int64{fixtures.CapturedMessageInboxFirstWelcomeID}, kept)
}

// Kanto's address is Japan's, its region picked from the list. In the Test inbox it reads as its country
// writes it (ADR 0255): the country first, in its own language, the region in the country's script.
const (
	kantoAddressHTML = "(?s)日本.*<br>.*〒.*100-0001.*<br>.*東京都.*Chiyoda-ku.*<br>.*1-1 Chiyoda" //nolint:gosmopolitan // the test asserts the native-script layout
	kantoAddressText = "日本\r\n〒100-0001\r\n東京都Chiyoda-ku\r\n1-1 Chiyoda"                     //nolint:gosmopolitan // the test asserts the native-script layout
)

func TestAMarketingEmailInTheTestInboxCarriesTheAddressInItsCountrysLayout(t *testing.T) {
	env := testhelper.Setup(t)
	kenji := env.SiteActor(t, fixtures.KantoOwnerEmail)
	params := siteapi.SiteBroadcastsSendParams{WorkspaceID: eid(fixtures.KantoID), BroadcastID: eid(fixtures.BroadcastKantoInboxID)}
	form := &siteapi.RevisionInput{Revision: 1}

	_, err := kenji.SiteBroadcastsSend(t.Context(), form, params)

	require.NoError(t, err)
	env.DeliverQueuedBroadcasts(t)
	captured := oneCaptureIn(t, env, fixtures.KantoID)
	assert.Equal(t, fixtures.ContactKantoReaderEmail, captured.Recipient)
	assert.Regexp(t, kantoAddressHTML, captured.HTML)
	assert.NotContains(t, captured.HTML, "Japan")
	assert.Contains(t, captured.Text, kantoAddressText)
}

// The confirmation email writes the address the same way.
func TestAConfirmationEmailInTheTestInboxCarriesTheAddressInItsCountrysLayout(t *testing.T) {
	env := testhelper.Setup(t)
	kenji := env.SiteActor(t, fixtures.KantoOwnerEmail)
	params := siteapi.SiteConfirmationRequestsCreateParams{WorkspaceID: eid(fixtures.KantoID), ContactID: eid(fixtures.ContactKantoReaderID)}

	_, err := kenji.SiteConfirmationRequestsCreate(t.Context(), params)

	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, confirmationrequests.SendArgs{})
	captured := oneCaptureIn(t, env, fixtures.KantoID)
	assert.Equal(t, capturedsurface.Confirmation, captured.Surface)
	assert.Regexp(t, kantoAddressHTML, captured.HTML)
	assert.Contains(t, captured.Text, kantoAddressText)
}

// A Transactional send of a transactional Template has no Sending source and no footer (ADR 0255):
// what the Test inbox captures carries no unsubscribe line, no Postal address and no
// List-Unsubscribe header, in the HTML, the text and the headers.
func TestATransactionalSendInTheTestInboxCarriesNoFooterNoHeaderAndNoTag(t *testing.T) {
	env := testhelper.Setup(t)
	server := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.KantoID, apitokens.ScopeEmailsSend))
	form := inboxSend(fixtures.TemplateKantoID, "ada@example.com")

	// test writes: the Transactional send is the operation under test
	sent, err := server.EmailsSend(t.Context(), form, externalapi.EmailsSendParams{})

	require.NoError(t, err)
	captured := oneCaptureIn(t, env, fixtures.KantoID)
	assert.Equal(t, capturedsurface.Transactional, captured.Surface)
	assert.Equal(t, new(testhelper.Key(sent.ID)), captured.OutboundMessageID)
	for _, part := range []string{captured.HTML, captured.Text} {
		assert.NotContains(t, strings.ToLower(part), "unsubscribe")
		assert.NotContains(t, part, "postal_address")
		assert.NotContains(t, part, "100-0001", "the Postal address is the marketing footer's")
	}
	names := lo.Map(captured.Headers, func(h capturedheader.Header, _ int) string { return strings.ToLower(h.Name) })
	assert.NotContains(t, names, "list-unsubscribe")
	assert.NotContains(t, names, "list-unsubscribe-post")
}
