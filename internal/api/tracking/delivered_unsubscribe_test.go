package tracking_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/pagelinks"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The links here are taken from the message as its recipient got it, and used as the recipient's mail
// client, a scanner or the recipient uses them: the next Broadcast skips who left and reaches who was
// only scanned.
func TestTheLinksOfADeliveredBroadcastStopTheNextOneForWhoUsedThem(t *testing.T) {
	env := testhelper.Setup(t)
	byClient, byFooter, scanned := fixtures.ContactAliceEmail, fixtures.ContactLiamEmail, fixtures.ContactEmmaEmail
	first := deliveredTo(t, env, fixtures.BroadcastDraftID)

	oneClick := httptest.NewRequestWithContext(t.Context(), http.MethodPost, requestURI(t, first[byClient].ListUnsubscribeURL), http.NoBody)
	require.Equal(t, http.StatusNoContent, env.Serve(oneClick).Code)
	leaveFromFooter(t, env, first[byFooter])
	for _, method := range []string{http.MethodHead, http.MethodGet} {
		prefetch := httptest.NewRequestWithContext(t.Context(), method, requestURI(t, first[scanned].ListUnsubscribeURL), http.NoBody)
		require.Equal(t, http.StatusSeeOther, env.Serve(prefetch).Code, method)
	}

	second := deliveredTo(t, env, fixtures.BroadcastAuthoredID)
	assert.NotContains(t, second, byClient)
	assert.NotContains(t, second, byFooter)
	assert.Contains(t, second, scanned, "a scan opts nobody out")
}

// deliveredTo sends Acme's draft, as its Owner does, and returns the messages of that send by recipient.
func deliveredTo(t *testing.T, env *testhelper.TestEnv, broadcastID int64) map[string]messaging.EmailMessage {
	t.Helper()
	before := env.CustomerMail.Messages()
	// test writes: the send is the step whose messages, and whose recipients, the test asserts on
	_, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteBroadcastsSend(t.Context(),
		&siteapi.RevisionInput{Revision: siteapi.Revision(env.BroadcastRevision(t.Context(), t, broadcastID))},
		siteapi.SiteBroadcastsSendParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), BroadcastID: testhelper.EID[siteapi.EntityID](broadcastID)})
	require.NoError(t, err)
	env.DeliverQueuedBroadcasts(t)
	return lo.KeyBy(env.CustomerMail.Messages()[len(before):], func(m messaging.EmailMessage) string { return m.To })
}

// leaveFromFooter follows the unsubscribe link of the message's footer to the Preference page and
// presses its first action.
func leaveFromFooter(t *testing.T, env *testhelper.TestEnv, m messaging.EmailMessage) {
	t.Helper()
	link := testhelper.LinkTo(t, m.HTML, paths.UnsubscribeEndpoint.Link(""))
	followed := trackingGet(t, env, link.RequestURI())
	require.Equal(t, http.StatusSeeOther, followed.Code)
	page, err := url.Parse(followed.Header().Get("Location"))
	require.NoError(t, err)
	require.Equal(t, pagelinks.Preferences().String(), page.Path)
	// test writes: the page's first action is the opt-out under test
	_, err = env.SiteAnonymous(t).SitePublicPreferencesCreateOptOut(t.Context(), &siteapi.SitePreferenceOptOutInput{},
		siteapi.SitePublicPreferencesCreateOptOutParams{Token: page.Query().Get("token")})
	require.NoError(t, err)
}

// requestURI is the path and query of a link to the app, which the in-memory server dispatches on.
func requestURI(t *testing.T, link string) string {
	t.Helper()
	u, err := url.Parse(link)
	require.NoError(t, err)
	return u.RequestURI()
}
