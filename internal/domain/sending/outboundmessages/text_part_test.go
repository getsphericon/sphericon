package outboundmessages_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/content/brandkits"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/emailrender"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// trackingBase is the origin newModule's tracker builds a Workspace's links on while it has no
// serving Tracking domain.
const trackingBase = "http://local"

// umbrellaLinks is the origin Umbrella's links are built on: its serving Tracking domain
// (ADR 0071).
const umbrellaLinks = "https://" + fixtures.TrackingDomainServingHost

// The text part of a send is derived from its final HTML (ADR 0056): tracked links, the unsubscribe
// link and the postal address are in it, the pixel, the hidden preheader and the CSS are not.
const textPartBody = `<style>p{color:#123456}</style>` +
	`<div style="display:none;max-height:0;overflow:hidden">Hidden preview words</div>` +
	`<p>Hi {{ name }}</p><p><a href="https://example.com/offer">Offer</a></p>`

// sendUmbrella sends one message from Umbrella (the Workspace with a postal address) and
// returns the message that reached the provider.
func sendUmbrella(t *testing.T, env *testhelper.TestEnv, req outboundmessages.Request) messaging.EmailMessage {
	t.Helper()
	return sendUmbrellaBody(t, env, req, textPartBody)
}

// sendUmbrellaBody is sendUmbrella with a body of the test's own.
func sendUmbrellaBody(t *testing.T, env *testhelper.TestEnv, req outboundmessages.Request, body string) messaging.EmailMessage {
	t.Helper()
	req.Destination = "reader@example.com"
	req.Content = outboundmessages.EmailContent{Subject: "News", Body: body, FromEmail: "news@" + fixtures.SendingDomainUmbrellaDomain}
	req.Variables = map[string]any{"name": "Grace"}
	// test writes: Send is the operation under test: every caller asserts the message it sends
	res, err := newModule(env).Send(t.Context(), env.DB.Scoped(fixtures.UmbrellaID), req)
	require.NoError(t, err)
	require.Equal(t, outboundmessages.Sent, res.Outcome)
	msgs := env.CustomerMail.Messages()
	return msgs[len(msgs)-1]
}

func marketingRequest(t *testing.T, key string, track bool) outboundmessages.Request {
	t.Helper()
	return outboundmessages.Request{
		Key:   key,
		Track: track,
		Ref:   broadcastIn(t, fixtures.UmbrellaID),
	}
}

func requireCleanText(t *testing.T, text string) {
	t.Helper()
	assert.Contains(t, text, "Hi Grace", "merge tags are resolved")
	assert.NotContains(t, text, "Hidden preview words", "the preheader is hidden from readers")
	assert.NotContains(t, text, "color:#123456", "no CSS")
	assert.NotContains(t, text, umbrellaLinks+"/e/o/", "no open pixel")
}

func TestTrackedMarketingTextPartCarriesTrackedLinksUnsubscribeAndAddress(t *testing.T) {
	env := testhelper.Setup(t)
	msg := sendUmbrella(t, env, marketingRequest(t, "tp:tracked", true))

	requireCleanText(t, msg.Text)
	assert.Contains(t, msg.Text, "Offer")
	assert.Contains(t, msg.Text, umbrellaLinks+"/e/c/", "the tracked URL")
	assert.NotContains(t, msg.Text, "https://example.com/offer", "not the raw URL")
	unsubscribeLinks := strings.Count(msg.Text, umbrellaLinks+"/e/u/")
	addresses := strings.Count(msg.Text, "Raccoon City")
	assert.Equal(t, 1, unsubscribeLinks, "the unsubscribe link, once")
	assert.Contains(t, msg.Text, "1 Umbrella Plaza")
	assert.Equal(t, 1, addresses, "the postal address, once")
	assert.Contains(t, msg.Text, "1 Umbrella Plaza\r\nRaccoon City, IL 62701\r\nUnited States")
}

func TestUntrackedMarketingTextPartCarriesUnsubscribeAndAddress(t *testing.T) {
	env := testhelper.Setup(t)
	msg := sendUmbrella(t, env, marketingRequest(t, "tp:untracked", false))

	requireCleanText(t, msg.Text)
	assert.Contains(t, msg.Text, "https://example.com/offer", "untracked links stay as written")
	unsubscribeLinks := strings.Count(msg.Text, umbrellaLinks+"/e/u/")
	addresses := strings.Count(msg.Text, "Raccoon City")
	assert.Equal(t, 1, unsubscribeLinks, "the unsubscribe link, once")
	assert.Equal(t, 1, addresses, "the postal address, once")
	assert.Contains(t, msg.Text, "1 Umbrella Plaza\r\nRaccoon City, IL 62701\r\nUnited States")
}

func transactionalRequest(key string, track bool) outboundmessages.Request {
	return outboundmessages.Request{Key: key, Track: track, Ref: outboundmessages.TransactionalRef{}}
}

func TestTrackedTransactionalTextPartCarriesTrackedLinksAndNoFooter(t *testing.T) {
	env := testhelper.Setup(t)
	msg := sendUmbrella(t, env, transactionalRequest("tp:tx-tracked", true))

	requireCleanText(t, msg.Text)
	assert.Contains(t, msg.Text, "Offer")
	assert.Contains(t, msg.Text, umbrellaLinks+"/e/c/", "the tracked URL")
	assert.NotContains(t, msg.Text, "https://example.com/offer", "not the raw URL")
	assert.NotContains(t, msg.Text, umbrellaLinks+"/e/u/", "no unsubscribe link")
	assert.NotContains(t, msg.Text, "Raccoon City", "no postal address")
	assert.Empty(t, msg.ListUnsubscribeURL)
}

// An untracked Transactional send's text part is the rendered HTML's as it always was, a link read
// as its URL, but for the preheader, which it leaves out as every send's text part does.
func TestUntrackedTransactionalTextPartIsUnchangedButForThePreheader(t *testing.T) {
	env := testhelper.Setup(t)
	msg := sendUmbrella(t, env, transactionalRequest("tp:tx-untracked", false))

	assert.Equal(t, "Hi Grace\r\n\r\nhttps://example.com/offer", msg.Text)
}

// A body built from a document whose texts and image description hold Liquid with quotes, `<` and
// `>` is sent with its links tracked and its text part reading what each tag gave.
func TestABodyWithQuotedAndComparingTagsKeepsItsTrackedLinksAndTextPart(t *testing.T) {
	const tag = `{{ name | default: "<nobody>" }}{% if name != "x > y" %} <3{% endif %}`
	doc, err := json.Marshal([]map[string]any{
		{"type": "paragraph", "content": []map[string]any{{"type": "link", "href": "https://example.com/offer", "content": []map[string]any{
			{"type": "text", "text": "Offer for " + tag, "styles": map[string]any{}},
		}}}},
		{"type": "image", "props": map[string]any{"url": "https://media.example.com/a.png", "name": "Photo of " + tag}},
		{"type": "button", "props": map[string]any{"text": "Buy, " + tag, "url": "https://example.com/buy"}},
	})
	require.NoError(t, err)
	body, err := emailrender.Build(emailrender.Written{Style: brandkits.Defaults().Style(), Doc: doc})
	require.NoError(t, err)
	env := testhelper.Setup(t)
	req := marketingRequest(t, "tp:liquid", true)

	msg := sendUmbrellaBody(t, env, req, body)

	assert.Contains(t, msg.HTML, `alt="Photo of Grace &lt;3"`)
	assert.Contains(t, msg.Text, "Offer for Grace <3 <"+umbrellaLinks+"/e/c/")
	assert.Contains(t, msg.Text, "Buy, Grace <3 <"+umbrellaLinks+"/e/c/")
	assert.NotContains(t, msg.HTML, `href="https://example.com/`)
}
