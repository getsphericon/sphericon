package site_test

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/capturedmessage"
	"github.com/getsphericon/sphericon/ent/event"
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

	res, err := c.SiteEmailBroadcastsTestSend(ctx, &siteapi.SiteTestSendEmailBroadcastInput{Email: "stranger@example.com"},
		siteapi.SiteEmailBroadcastsTestSendParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.GlobexID), ID: idStr(fixtures.BroadcastGlobexReaderLinkID)})
	require.NoError(t, err)
	assert.True(t, res.Captured)

	mail := env.Unscoped.CapturedMessage.Query().Where(capturedmessage.WorkspaceID(fixtures.GlobexID), capturedmessage.Recipient("stranger@example.com")).OnlyX(ctx)
	assert.Equal(t, "[Test] Globex reader link", mail.Subject)
	assert.Contains(t, mail.HTML, "nsubscribe", "the footer's unsubscribe line")
	assert.Contains(t, mail.Text, "nsubscribe", "and the text part says it too")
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

	assert.ElementsMatch(t, messagesBefore, env.Unscoped.OutboundMessage.Query().IDsX(ctx), "no Outbound message")
	assert.Empty(t, env.Unscoped.Event.Query().Where(event.IDNotIn(eventsBefore...), event.ActionIn(systemevent.EmailSent, systemevent.EmailOpened, systemevent.EmailClicked, systemevent.EmailUnsubscribed)).IDsX(ctx))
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
