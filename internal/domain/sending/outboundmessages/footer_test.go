package outboundmessages_test

import (
	"fmt"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/libs/email-editor/emailblocks"
	"github.com/getsphericon/sphericon/libs/email-editor/emailblocksrender"
)

// The author writes the footer with {{ unsubscribe_url }} and {{ postal_address }}; a marketing send
// appends only what the body lacks, the unsubscribe line first (ADR 0255).

// footerAddress is Acme's address line as the footer writes it.
const footerAddress = "100 Market Street"

// footerSentence is the fallback unsubscribe sentence in English, up to its link:
// read from the catalog the send reads it from, not written out here.
var footerSentence = func() string {
	const link = "\x00"
	sentence, _, _ := strings.Cut(i18n.TIn(i18n.English, i18n.EmailFooterUnsubscribe, map[string]any{"Link": link}), link)
	return strings.TrimSpace(sentence)
}()

// sendFooter sends body as a marketing email of the source (the Broadcasts or the hold demo
// Automation) and returns what reached the provider.
func sendFooter(t *testing.T, source sendingsource.Source, track bool, body string, options ...testhelper.Option) messaging.EmailMessage {
	t.Helper()
	env := testhelper.Setup(t, options...)
	key := fmt.Sprintf("footer:%s:%v", source.Kind(), track)
	req := marketing(t, env, key, fixtures.ContactAliceID)
	if source.Kind() == sendingsource.KindAutomation {
		req = automationRequest(t, env, key)
	}
	req.Track = track
	req.Content = outboundmessages.EmailContent{Subject: "News", Body: body}
	// test writes: the send is the operation under test, and the message it delivers is what every caller checks
	res, err := newModule(env).Send(t.Context(), scoped.New(env.DB, fixtures.AcmeID), req)
	require.NoError(t, err)
	require.Equal(t, outboundmessages.Sent, res.Outcome)
	msgs := env.CustomerMail.Messages()
	return msgs[len(msgs)-1]
}

// eachSend runs check for a Broadcast and an Automation email, tracked and untracked.
func eachSend(t *testing.T, body string, check func(t *testing.T, msg messaging.EmailMessage)) {
	t.Helper()
	for _, source := range []sendingsource.Source{sendingsource.Broadcasts(), sendingsource.Automation(fixtures.AutomationHoldDemoID)} {
		for _, track := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s tracked=%v", source.Kind(), track), func(t *testing.T) {
				check(t, sendFooter(t, source, track, body))
			})
		}
	}
}

func requireOnce(t *testing.T, msg messaging.EmailMessage, needle string, want int) {
	t.Helper()
	assert.Equal(t, want, strings.Count(msg.HTML, needle), "%q in the HTML", needle)
	assert.Equal(t, want, strings.Count(msg.Text, needle), "%q in the text part", needle)
}

func TestABodyWithBothTagsGetsNothingAppended(t *testing.T) {
	eachSend(t, `<p>Hi</p><p><a href="{{ unsubscribe_url }}">Leave</a></p><p>{{ postal_address }}</p>`, func(t *testing.T, msg messaging.EmailMessage) {
		t.Helper()
		requireOnce(t, msg, "/e/u/", 1)
		requireOnce(t, msg, footerAddress, 1)
		assert.NotContains(t, msg.HTML, footerSentence)
		assert.NotEmpty(t, msg.ListUnsubscribeURL)
	})
}

func TestABodyWithNeitherTagGetsTheLineThenTheAddress(t *testing.T) {
	eachSend(t, `<p>Hi</p>`, func(t *testing.T, msg messaging.EmailMessage) {
		t.Helper()
		requireOnce(t, msg, "/e/u/", 1)
		requireOnce(t, msg, footerAddress, 1)
		requireOnce(t, msg, footerSentence, 1)
		assert.Less(t, strings.Index(msg.HTML, footerSentence), strings.Index(msg.HTML, footerAddress), "the line, then the address")
	})
}

func TestABodyWithOnlyTheLinkGetsTheAddress(t *testing.T) {
	eachSend(t, `<p><a href="{{ unsubscribe_url }}">Leave</a></p>`, func(t *testing.T, msg messaging.EmailMessage) {
		t.Helper()
		requireOnce(t, msg, "/e/u/", 1)
		requireOnce(t, msg, footerAddress, 1)
		assert.NotContains(t, msg.HTML, footerSentence)
	})
}

func TestABodyWithOnlyTheAddressGetsTheLine(t *testing.T) {
	eachSend(t, `<p>{{ postal_address }}</p>`, func(t *testing.T, msg messaging.EmailMessage) {
		t.Helper()
		requireOnce(t, msg, "/e/u/", 1)
		requireOnce(t, msg, footerAddress, 1)
		requireOnce(t, msg, footerSentence, 1)
	})
}

// The one-line tag is the address too: it shows once, on one line, and nothing is appended.
func TestABodyWithTheOneLineAddressGetsNoAddressAppended(t *testing.T) {
	eachSend(t, `<p><a href="{{ unsubscribe_url }}">Leave</a></p><p>Acme, {{ postal_address_line }}</p>`, func(t *testing.T, msg messaging.EmailMessage) {
		t.Helper()
		requireOnce(t, msg, "Acme, 100 Market Street, Springfield, IL 62701, United States", 1)
		requireOnce(t, msg, footerAddress, 1)
		assert.NotContains(t, msg.HTML, footerSentence)
	})
}

// A tag inside a Liquid condition counts as used, even where the condition is false.
func TestATagInsideAConditionCountsAsUsed(t *testing.T) {
	eachSend(t, `{% if first_name == "nobody" %}<a href="{{ unsubscribe_url }}">x</a>{{ postal_address }}{% endif %}<p>Hi</p>`, func(t *testing.T, msg messaging.EmailMessage) {
		t.Helper()
		assert.NotContains(t, msg.HTML, footerSentence)
		assert.NotContains(t, msg.HTML, footerAddress)
	})
}

// A tag's name a render reads no variable from is text (ADR 0255): the send supplies the line and
// the address. Which places count is liquid.Reads'.
func TestATagsNameNoRenderReadsGetsTheLineAndTheAddress(t *testing.T) {
	body := `<p>Write unsubscribe_url and postal_address here</p>` +
		`{% comment %}{{ unsubscribe_url }} {{ postal_address }}{% endcomment %}` +
		`<p>{{ event.properties.unsubscribe_url }} {{ event.properties.postal_address }}</p>`

	msg := sendFooter(t, sendingsource.Broadcasts(), false, body)

	requireOnce(t, msg, "/e/u/", 1)
	requireOnce(t, msg, footerAddress, 1)
	requireOnce(t, msg, footerSentence, 1)
}

func TestAFilteredTagAndAConditionOnATagCountAsUsed(t *testing.T) {
	body := `<p><a href="{{ unsubscribe_url | escape }}">Leave</a></p>{% if postal_address %}<p>{{ postal_address }}</p>{% endif %}`

	msg := sendFooter(t, sendingsource.Broadcasts(), false, body)

	requireOnce(t, msg, "/e/u/", 1)
	requireOnce(t, msg, footerAddress, 1)
	assert.NotContains(t, msg.HTML, footerSentence)
}

// The author's footer link is not wrapped by click tracking and opts out of the message's source.
func TestTheFootersLinkIsNotClickWrapped(t *testing.T) {
	msg := sendFooter(t, sendingsource.Broadcasts(), true, `<p><a href="https://example.com/x">Offer</a> <a href="{{ unsubscribe_url }}">Leave</a></p>{{ postal_address }}`)

	assert.Equal(t, 1, strings.Count(msg.HTML, "/e/c/"), "only the offer is click-wrapped")
	assert.Equal(t, 1, strings.Count(msg.HTML, `href="`+msg.ListUnsubscribeURL+`"`), "the footer link is the one List-Unsubscribe names")
}

// A tag inside a formatted run (bold, italic, underline) counts as used, so nothing is appended.
func TestATagInsideAFormattedRunCountsAsUsed(t *testing.T) {
	eachSend(t, `<p><strong><em><a href="{{ unsubscribe_url }}"><u>Leave</u></a></em></strong></p><p><em><strong>{{ postal_address }}</strong></em></p>`, func(t *testing.T, msg messaging.EmailMessage) {
		t.Helper()
		requireOnce(t, msg, "/e/u/", 1)
		requireOnce(t, msg, footerAddress, 1)
		assert.NotContains(t, msg.HTML, footerSentence)
		assert.NotContains(t, msg.Text, footerSentence)
	})
}

var unsubscribeLink = regexp.MustCompile(`href="([^"]*/e/u/([^"/]+))"`)

// unsubscribeTarget is what the footer's unsubscribe link in msg opts out of, read from its token.
func unsubscribeTarget(t *testing.T, msg messaging.EmailMessage) (link string, target linktarget.Unsubscribe) {
	t.Helper()
	found := unsubscribeLink.FindStringSubmatch(msg.HTML)
	require.NotNil(t, found, "the footer's unsubscribe link in %q", msg.HTML)
	assert.Regexp(t, "^[A-Za-z0-9_-]+$", found[2], "the mailed unsubscribe token is opaque and URL-safe")
	target, err := messagetoken.New(testhelper.Cipher(t), "test-secret", "http://local", time.Now).DecodeUnsub(found[2])
	require.NoError(t, err)
	return found[1], target
}

// The footer's link opts the Contact out of the message's own Sending source, whether the author
// wrote the link or the send added it, and it is the link List-Unsubscribe names (ADR 0255, ADR 0012).
func TestTheFooterLinkOptsOutOfTheMessagesSendingSource(t *testing.T) {
	for name, body := range map[string]string{
		"the author's link": `<p><a href="{{ unsubscribe_url }}">Leave</a></p>{{ postal_address }}`,
		"the appended line": `<p>Hi</p>`,
	} {
		for _, source := range []sendingsource.Source{sendingsource.Broadcasts(), sendingsource.Automation(fixtures.AutomationHoldDemoID)} {
			t.Run(fmt.Sprintf("%s of %s", name, source.Kind()), func(t *testing.T) {
				msg := sendFooter(t, source, false, body)

				link, target := unsubscribeTarget(t, msg)

				assert.Equal(t, source, target.Source, "the link opts out of the message's own source")
				assert.Equal(t, channels.Email, target.Channel)
				assert.EqualValues(t, fixtures.AcmeID, target.WorkspaceID)
				assert.Equal(t, fixtures.ContactAliceEmail, target.Destination)
				assert.Equal(t, link, msg.ListUnsubscribeURL, "the List-Unsubscribe URL is the footer's link")
			})
		}
	}
}

// The line the send adds is the app's words in English around its link, whatever the Instance's
// language is (ADR 0381).
func TestTheAppendedLineIsEnglishOnARussianInstance(t *testing.T) {
	msg := sendFooter(t, sendingsource.Broadcasts(), false, `<p>Hi</p>`, testhelper.WithLocale(t, "ru"))

	assert.Contains(t, msg.HTML, `If you no longer wish to receive these emails, <a href="`+msg.ListUnsubscribeURL+`">unsubscribe or change your preferences</a>.`)
}

// What the send adds is written in the message's own style: its body font and text color, as an
// ordinary paragraph of the renderer, not a style of its own.
func TestTheAppendedFooterIsInTheMessagesStyle(t *testing.T) {
	style := emailblocks.Style{
		BackgroundColor: "#fefefe", TextColor: "#123456", AccentColor: "#2563eb", ButtonTextColor: "#ffffff",
		HeadingFont: "Georgia, serif", BodyFont: "Georgia, serif", ButtonRadius: 4,
	}
	body, err := emailblocksrender.Render([]byte(`[{"type":"paragraph","content":[{"type":"text","text":"Hi","styles":{}}]}]`), style, "")
	require.NoError(t, err)

	eachSend(t, body, func(t *testing.T, msg messaging.EmailMessage) {
		t.Helper()
		cell := `<tr><td style="padding:0 24px;font-family:Georgia, serif;color:#123456;font-size:16px;line-height:1.5">`
		assert.Equal(t, 3, strings.Count(msg.HTML, cell), "the message's row, then the line and the address in rows of the same style")
		assert.Contains(t, msg.HTML, cell+`<p style="margin:0 0 12px">`+footerSentence)
		assert.Contains(t, msg.HTML, cell+`<p style="margin:0 0 12px">`+`<span`, "the address is an ordinary paragraph too")
		assert.NotContains(t, msg.HTML, "#888888")
		assert.Less(t, strings.Index(msg.HTML, footerSentence), strings.Index(msg.HTML, "</body>"), "inside the message, not after it")
	})
}

// A variable of an address tag shows its fallback where the message has no address to bind, as a
// Transactional send has none, and the address as its markup where it has one (ADR 0391).
func TestAnAddressTagShowsItsFallbackOnlyWithoutAnAddress(t *testing.T) {
	const body = `<p><a href="{{ unsubscribe_url }}">Leave</a></p>` +
		`<p>{{ postal_address | default: "by mail" }}</p><p>{{ postal_address_line | default: "on one line" }}</p>`

	t.Run("without an address", func(t *testing.T) {
		env := testhelper.Setup(t)
		req := transactional("footer:fallback", "reader@example.com")
		req.Content = outboundmessages.EmailContent{Subject: "Receipt", Body: body}

		// test writes: the send is the operation under test, and the message it delivers is what the test checks
		res, err := newModule(env).Send(t.Context(), scoped.New(env.DB, fixtures.AcmeID), req)

		require.NoError(t, err)
		require.Equal(t, outboundmessages.Sent, res.Outcome)
		msgs := env.CustomerMail.Messages()
		html := msgs[len(msgs)-1].HTML
		assert.Contains(t, html, "by mail")
		assert.Contains(t, html, "on one line")
	})
	t.Run("with an address", func(t *testing.T) {
		msg := sendFooter(t, sendingsource.Broadcasts(), false, body)

		assert.NotContains(t, msg.HTML, "by mail")
		assert.NotContains(t, msg.HTML, "on one line")
		requireOnce(t, msg, footerAddress, 2)
	})
}
