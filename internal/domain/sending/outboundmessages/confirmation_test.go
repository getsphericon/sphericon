package outboundmessages_test

import (
	"regexp"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/messagekind"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
)

// confirmLink finds the confirmation link in a rendered message.
var confirmLink = regexp.MustCompile(regexp.QuoteMeta(paths.ConfirmEndpoint.Link("").On(origin.Origin(trackingBase))) + `([A-Za-z0-9_\-.]+)`)

// acmeConfirmation is the confirmation email Acme sets up, its texts holding what Liquid and HTML
// would read as their own.
var acmeConfirmation = workspaces.ConfirmationEmail{
	FromEmail: "hello@" + fixtures.SendingDomainVerifiedDomain, FromName: "Acme",
	Subject: "Confirm {{ email }}", Intro: "Hi <b>there</b>",
}

func confirmationTo(t *testing.T, env *testhelper.TestEnv, key string, contactID int64, by outboundmessages.ConfirmationAsker) outboundmessages.Request {
	t.Helper()
	c := env.Unscoped.Contact.GetX(t.Context(), contactID)
	return outboundmessages.Confirmation(outboundmessages.ConfirmationMessage{Request: key, Contact: c, AskedBy: by, Email: acmeConfirmation})
}

// The confirmation email (ADR 0013) is the Workspace's From, subject and intro, as written, in a
// fixed frame: the Confirm button carrying the link, the line that nothing happens, the postal
// address and the Brand kit's accent. It carries nothing of marketing: no unsubscribe link or
// header, no pixel, no rewritten link. The link names the address and its Contact.
func TestConfirmationEmailCarriesItsLinkAndNothingOfMarketing(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.AcmeID)

	res, err := newModule(env).Send(t.Context(), s, confirmationTo(t, env, "confirmation:test", fixtures.ContactAliceID, outboundmessages.AskedByWorkspace))
	require.NoError(t, err)
	require.Equal(t, outboundmessages.Sent, res.Outcome)
	msgs := env.CustomerMail.Messages()
	msg := msgs[len(msgs)-1]

	assert.Equal(t, "Confirm {{ email }}", msg.Subject, "the subject is plain text, not a template")
	assert.Equal(t, acmeConfirmation.FromEmail, msg.From)
	require.NotNil(t, msg.DKIMKey)
	assert.Equal(t, fixtures.SendingDomainVerifiedDomain, msg.DKIMKey.Domain)
	assert.Equal(t, fixtures.ContactAliceEmail, msg.To)
	assert.Contains(t, msg.HTML, "Hi &lt;b&gt;there&lt;/b&gt;", "the intro is text")
	assert.Contains(t, msg.HTML, "United States")
	assert.Contains(t, msg.Text, "100 Market Street\r\nSpringfield, IL 62701\r\nUnited States")
	assert.Contains(t, msg.HTML, "#1a73e8", "the Brand kit's accent")
	assert.Empty(t, msg.ListUnsubscribeURL)
	for _, link := range []string{paths.OpenEndpoint.Link("").On(origin.Origin(trackingBase)), paths.ClickEndpoint.Link("").On(origin.Origin(trackingBase)), paths.UnsubscribeEndpoint.Link("").On(origin.Origin(trackingBase))} {
		assert.NotContains(t, msg.HTML, link, "no pixel, rewritten link or unsubscribe link")
	}
	require.Regexp(t, confirmLink, msg.HTML, "the Confirm button carries the link")
	found := confirmLink.FindStringSubmatch(msg.HTML)
	assert.Contains(t, msg.Text, found[0], "the text part carries the link")
	assert.Regexp(t, "^[A-Za-z0-9_-]+$", found[1], "the mailed confirmation token is opaque and URL-safe")
	target, err := messagetoken.New(env.Cipher, "test-secret", trackingBase, time.Now).DecodeConfirm(found[1])
	require.NoError(t, err)
	assert.Equal(t, fixtures.ContactAliceEmail, target.Destination)
	assert.EqualValues(t, fixtures.ContactAliceID, target.ContactID)
	assert.EqualValues(t, fixtures.AcmeID, target.WorkspaceID)

	row, err := s.OutboundMessage().Get(t.Context(), res.MessageID)
	require.NoError(t, err)
	assert.Equal(t, messagekind.Confirmation, row.Kind)
	assert.Nil(t, row.SendingSource)
}

// The button's label and the closing line are the Workspace's words too (ADR 0381), as text: the
// button stays, and still carries the link.
func TestConfirmationEmailCarriesTheWorkspacesButtonLabelAndClosingLineAsText(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.AcmeID)
	email := acmeConfirmation
	email.ButtonLabel, email.Closing = "Yes <i>I confirm</i> ☃", `Not you, Zoé? "Nothing" will <script>happen</script>.`
	c := env.Unscoped.Contact.GetX(t.Context(), fixtures.ContactAliceID)

	res, err := newModule(env).Send(t.Context(), s, outboundmessages.Confirmation(outboundmessages.ConfirmationMessage{
		Request: "confirmation:words", Contact: c, AskedBy: outboundmessages.AskedByWorkspace, Email: email,
	}))
	require.NoError(t, err)
	require.Equal(t, outboundmessages.Sent, res.Outcome)
	mail := env.CustomerMail.To(fixtures.ContactAliceEmail)
	recipients := testhelper.MailRecipients(mail)
	require.Equal(t, []string{fixtures.ContactAliceEmail}, recipients)
	msg := mail[0]

	require.Regexp(t, confirmLink, msg.HTML)
	link := confirmLink.FindString(msg.HTML)
	assert.Regexp(t, regexp.QuoteMeta(link)+`"[^>]*>Yes &lt;i&gt;I confirm&lt;/i&gt; ☃</a>`, msg.HTML)
	assert.Contains(t, msg.HTML, "Not you, Zoé? &#34;Nothing&#34; will &lt;script&gt;happen&lt;/script&gt;.")
	assert.Contains(t, msg.Text, "Yes <i>I confirm</i> ☃")
	assert.Contains(t, msg.Text, link)
	assert.Contains(t, msg.Text, `Not you, Zoé? "Nothing" will <script>happen</script>.`)
}

// Who asked decides what an opt-out of everything does: the Workspace's request is Skipped for it,
// the person's goes out.
func TestConfirmationEmailIsCheckedInTheModeOfWhoAsked(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.AcmeID)
	m := newModule(env)

	byWorkspace, err := m.Send(t.Context(), s, confirmationTo(t, env, "confirmation:ws", fixtures.ContactUnsubscribedEverythingID, outboundmessages.AskedByWorkspace))
	require.NoError(t, err)
	assert.Equal(t, outboundmessages.Skipped, byWorkspace.Outcome)
	assert.Equal(t, skipreason.UnsubscribedEverything, byWorkspace.SkippedReason)

	byPerson, err := m.Send(t.Context(), s, confirmationTo(t, env, "confirmation:person", fixtures.ContactUnsubscribedEverythingID, outboundmessages.AskedByPerson))
	require.NoError(t, err)
	assert.Equal(t, outboundmessages.Sent, byPerson.Outcome)
}
