package site_test

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/broadcastrecipient"
	"github.com/getsphericon/sphericon/ent/capturedmessage"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/unsubscribe"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

var (
	testSendPixel = regexp.MustCompile(`/e/o/[A-Za-z0-9_.-]+`)
	testSendClick = regexp.MustCompile(`/e/c/[A-Za-z0-9_.-]+`)
)

// A Test send is the real mail (ADR 0256): the footer, the List-Unsubscribe headers, the wrapped
// links and the pixel of a send of the Broadcast, every token inert, and nothing recorded.
func TestSiteTestSendOnATestInboxCapturesTheMarketingMailWithInertTokens(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.SiteActor(t, fixtures.OwnerJaneEmail)
	messagesBefore := env.Unscoped.OutboundMessage.Query().IDsX(ctx)
	eventsBefore := env.Unscoped.Event.Query().IDsX(ctx)
	unsubscribesBefore := env.Unscoped.Unsubscribe.Query().Where(unsubscribe.WorkspaceID(fixtures.GlobexID)).IDsX(ctx)
	recipientsBefore := env.Unscoped.BroadcastRecipient.Query().Where(broadcastrecipient.BroadcastID(fixtures.BroadcastGlobexReaderLinkID)).IDsX(ctx)
	broadcastBefore := env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastGlobexReaderLinkID)

	res, err := c.SiteEmailBroadcastsTestSend(ctx, &siteapi.SiteTestSendEmailBroadcastInput{Email: "stranger@example.com"},
		siteapi.SiteEmailBroadcastsTestSendParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.GlobexID), BroadcastID: idStr(fixtures.BroadcastGlobexReaderLinkID)})
	require.NoError(t, err)
	assert.True(t, res.Captured)

	mail := env.Unscoped.CapturedMessage.Query().Where(capturedmessage.WorkspaceID(fixtures.GlobexID), capturedmessage.Recipient("stranger@example.com")).OnlyX(ctx)
	assert.Equal(t, "[Test] Globex reader link", mail.Subject)
	fallback := "If you no longer wish to receive these emails, "
	assert.Contains(t, mail.HTML, fallback, "the system's unsubscribe line, the author's footer having none")
	assert.Contains(t, mail.Text, fallback, "and the text part says it too")
	assert.Contains(t, mail.HTML, "unsubscribe or change your preferences")
	assert.Contains(t, mail.Text, "unsubscribe or change your preferences")
	headers := map[string]string{}
	for _, h := range mail.Headers {
		headers[h.Name] = h.Value
	}
	assert.Contains(t, headers["List-Unsubscribe"], "/e/u/")
	assert.Equal(t, "List-Unsubscribe=One-Click", headers["List-Unsubscribe-Post"])
	pixel := testSendPixel.FindString(mail.HTML)
	click := testSendClick.FindString(mail.HTML)
	require.NotEmpty(t, pixel, "the pixel")
	require.NotEmpty(t, click, "the wrapped link")
	assert.NotContains(t, mail.HTML, "link_identity", "no Link identity token")

	serve := func(method, path string) *httptest.ResponseRecorder {
		return env.Serve(httptest.NewRequestWithContext(ctx, method, path, nil))
	}
	assert.Equal(t, http.StatusFound, serve(http.MethodGet, click).Code)
	assert.Equal(t, http.StatusOK, serve(http.MethodGet, pixel).Code)
	unsub := testSendUnsubPath(t, headers["List-Unsubscribe"])
	assert.Equal(t, http.StatusNoContent, serve(http.MethodPost, unsub).Code)
	page := serve(http.MethodGet, unsub)
	assert.Equal(t, http.StatusSeeOther, page.Code)
	visitor := env.SiteAnonymous(t)
	token := tokenAfter(t, unsub, "/e/u/")
	preferences, err := visitor.SitePublicPreferencesRead(ctx, siteapi.SitePublicPreferencesReadParams{Token: token})
	require.NoError(t, err)
	assert.True(t, preferences.Test)
	assert.False(t, preferences.Destination.Set)
	assert.Empty(t, preferences.Sources)
	performed, err := visitor.SitePublicPreferencesCreateOptOut(ctx, &siteapi.SitePreferenceOptOutInput{}, siteapi.SitePublicPreferencesCreateOptOutParams{Token: token})
	require.NoError(t, err)
	assert.True(t, performed.Test)

	returned, err := visitor.SitePublicPreferencesCreateReturn(ctx, &siteapi.SitePreferenceReturnInput{
		Source: siteapi.SendingSourceInput{Kind: siteapi.SendingSourceKindBroadcasts},
	}, siteapi.SitePublicPreferencesCreateReturnParams{Token: token})
	require.NoError(t, err)
	assert.True(t, returned.Test)
	fresh, err := visitor.SitePublicPreferencesCreateFreshLink(ctx, siteapi.SitePublicPreferencesCreateFreshLinkParams{Token: token})
	require.NoError(t, err)
	assert.True(t, fresh.Test)
	confirmation, err := visitor.SitePublicPreferencesCreateConfirmationRequest(ctx, siteapi.SitePublicPreferencesCreateConfirmationRequestParams{Token: token})
	require.NoError(t, err)
	assert.True(t, confirmation.Test)
	grant, err := visitor.SitePublicPreferencesCreateEngagementTrackingGrant(ctx, siteapi.SitePublicPreferencesCreateEngagementTrackingGrantParams{Token: token})
	require.NoError(t, err)
	assert.True(t, grant.Test)
	refusal, err := visitor.SitePublicPreferencesCreateEngagementTrackingRefusal(ctx, siteapi.SitePublicPreferencesCreateEngagementTrackingRefusalParams{Token: token})
	require.NoError(t, err)
	assert.True(t, refusal.Test)

	messagesAfter := env.Unscoped.OutboundMessage.Query().IDsX(ctx)
	unsubscribesAfter := env.Unscoped.Unsubscribe.Query().Where(unsubscribe.WorkspaceID(fixtures.GlobexID)).IDsX(ctx)
	recorded := env.Unscoped.Event.Query().Where(event.IDNotIn(eventsBefore...), event.ActionIn(systemevent.MessageSent, systemevent.EmailOpened, systemevent.MessageClicked, systemevent.EmailUnsubscribed)).IDsX(ctx)
	recipientsAfter := env.Unscoped.BroadcastRecipient.Query().Where(broadcastrecipient.BroadcastID(fixtures.BroadcastGlobexReaderLinkID)).IDsX(ctx)
	broadcastAfter := env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastGlobexReaderLinkID)
	assert.ElementsMatch(t, messagesBefore, messagesAfter, "no Outbound message")
	assert.ElementsMatch(t, unsubscribesBefore, unsubscribesAfter, "no opt-out")
	assert.Empty(t, recorded)
	assert.ElementsMatch(t, recipientsBefore, recipientsAfter, "the Broadcast's recipients are unchanged")
	assert.Equal(t, broadcastBefore.Revision, broadcastAfter.Revision, "the Broadcast is unchanged")
	assert.Equal(t, broadcastBefore.UpdatedAt, broadcastAfter.UpdatedAt, "the Broadcast is unchanged")
}

var inertToken = regexp.MustCompile(`/e/([ocu])/[A-Za-z0-9_.-]+`)

// The Preview of content is the mail a Test send of the same content captured (ADR 0256): the
// same HTML, tokens apart (each is signed afresh), as the author sees it before sending.
func TestSiteEmailPreviewIsWhatATestSendOfTheSameContentCaptured(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.SiteActor(t, fixtures.OwnerJaneEmail)
	workspaceID := testhelper.EID[siteapi.EntityID](fixtures.GlobexID)
	doc := `[{"type":"paragraph","content":[{"type":"text","text":"Hello ","styles":{}},{"type":"variable","props":{"name":"first_name"}}]},` +
		`{"type":"button","props":{"text":"Shop the sale","url":"https://shop.example/sale"}}]`
	created, err := c.SiteEmailBroadcastsCreate(ctx, &siteapi.SiteCreateEmailBroadcastInput{
		Name:          "Compared",
		IntegrationID: siteapi.NewOptNilEntityID(testhelper.EID[siteapi.EntityID](fixtures.IntegrationGlobexInboxID)),
		Variants: testhelper.SiteEmailVariants(siteapi.EmailBroadcastVariantInput{
			Subject: siteapi.NewOptString("Hi"),
			Doc:     testhelper.Blocks[[]siteapi.EmailBlock](t, doc),
		}),
	}, siteapi.SiteEmailBroadcastsCreateParams{WorkspaceID: workspaceID})
	require.NoError(t, err)

	preview, err := c.SiteEmailPreviewCreate(ctx, &siteapi.SitePreviewEmailInput{
		Doc: testhelper.Blocks[[]siteapi.EmailBlock](t, doc),
	}, siteapi.SiteEmailPreviewCreateParams{WorkspaceID: workspaceID})
	require.NoError(t, err)
	checklist := readSetupChecklist(t, c, workspaceID)
	assert.True(t, checklist.CompletedAt.Null)
	_, err = c.SiteEmailBroadcastsTestSend(ctx, &siteapi.SiteTestSendEmailBroadcastInput{Email: "alex@example.com"},
		siteapi.SiteEmailBroadcastsTestSendParams{WorkspaceID: workspaceID, BroadcastID: created.ID})
	require.NoError(t, err)

	mail := env.Unscoped.CapturedMessage.Query().Where(capturedmessage.WorkspaceID(fixtures.GlobexID), capturedmessage.Recipient("alex@example.com")).OnlyX(ctx)
	assert.Equal(t, inertToken.ReplaceAllString(mail.HTML, "/e/$1/TOKEN"), inertToken.ReplaceAllString(preview.Body, "/e/$1/TOKEN"))
}

func testSendUnsubPath(t *testing.T, header string) string {
	t.Helper()
	start := strings.Index(header, "/e/u/")
	require.GreaterOrEqual(t, start, 0, header)
	return strings.TrimRight(header[start:], ">")
}

// The System sender's Test send carries the same footer and header, and names itself.
func TestSiteTestSendFromTheSystemSenderCarriesTheSameFooterAndHeader(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJaneEmail)

	_, err := testSendAsJane(env, c, fixtures.OwnerJaneEmail)
	require.NoError(t, err)

	sent := env.SystemMail.Messages()
	require.Equal(t, []string{fixtures.OwnerJaneEmail}, testhelper.MailRecipients(sent))
	assert.Contains(t, sent[0].ListUnsubscribeURL, "/e/u/")
	assert.Contains(t, sent[0].HTML, "nsubscribe")
	assert.Regexp(t, testSendPixel, sent[0].HTML)
}
