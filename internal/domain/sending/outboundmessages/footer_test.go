package outboundmessages_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The author writes the footer with {{ unsubscribe_url }} and {{ postal_address }}; a marketing send
// appends only what the body lacks, the unsubscribe line first (ADR 0255).

const (
	// footerAddress is Acme's address line as the footer writes it.
	footerAddress = "100 Market Street"
	// footerSentence is the fallback unsubscribe sentence in the Instance's language.
	footerSentence = "If you no longer wish to receive these emails"
)

// sendFooter sends body as a marketing email of the surface ("broadcast" or "automation") and returns
// what reached the provider.
func sendFooter(t *testing.T, surface string, track bool, body string) messaging.EmailMessage {
	t.Helper()
	env := testhelper.Setup(t)
	key := fmt.Sprintf("footer:%s:%v", surface, track)
	req := marketing(t, env, key, fixtures.ContactAliceID)
	if surface == "automation" {
		req = automationRequest(t, env, key)
	}
	req.Track = track
	req.Content = outboundmessages.EmailContent{Subject: "News", Body: body}
	// test writes: the send is the operation under test, and the message it delivers is what every caller checks
	res, err := newModule(env).Send(t.Context(), env.DB.Scoped(fixtures.AcmeID), req)
	require.NoError(t, err)
	require.Equal(t, outboundmessages.Sent, res.Outcome)
	msgs := env.CustomerMail.Messages()
	return msgs[len(msgs)-1]
}

// eachSend runs check for a Broadcast and an Automation email, tracked and untracked.
func eachSend(t *testing.T, body string, check func(t *testing.T, msg messaging.EmailMessage)) {
	t.Helper()
	for _, surface := range []string{"broadcast", "automation"} {
		for _, track := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s tracked=%v", surface, track), func(t *testing.T) {
				check(t, sendFooter(t, surface, track, body))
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

// A tag inside a Liquid condition counts as used, even where the condition is false.
func TestATagInsideAConditionCountsAsUsed(t *testing.T) {
	eachSend(t, `{% if first_name == "nobody" %}<a href="{{ unsubscribe_url }}">x</a>{{ postal_address }}{% endif %}<p>Hi</p>`, func(t *testing.T, msg messaging.EmailMessage) {
		t.Helper()
		assert.NotContains(t, msg.HTML, footerSentence)
		assert.NotContains(t, msg.HTML, footerAddress)
	})
}

// The author's footer link is not wrapped by click tracking and opts out of the message's source.
func TestTheFootersLinkIsNotClickWrapped(t *testing.T) {
	msg := sendFooter(t, "broadcast", true, `<p><a href="https://example.com/x">Offer</a> <a href="{{ unsubscribe_url }}">Leave</a></p>{{ postal_address }}`)

	assert.Equal(t, 1, strings.Count(msg.HTML, "/e/c/"), "only the offer is click-wrapped")
	assert.Equal(t, 1, strings.Count(msg.HTML, `href="`+msg.ListUnsubscribeURL+`"`), "the footer link is the one List-Unsubscribe names")
}
