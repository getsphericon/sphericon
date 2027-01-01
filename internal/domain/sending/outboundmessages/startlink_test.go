package outboundmessages_test

import (
	"regexp"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/binding"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/starttoken"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

const startLinkBody = `<p>Hi {{ first_name }}</p><p><a href="{{ telegram_start_url }}">Open Telegram</a></p>`

var startLinkIn = regexp.MustCompile(`https://t\.me/[A-Za-z0-9_]+\?start=[A-Za-z0-9_-]+`)

// The tag renders a personal link on the default Telegram bot; whoever starts the bot with it
// binds their chat to the recipient.
func TestAnEmailWithTheStartTagCarriesALinkThatBindsItsRecipient(t *testing.T) {
	env := testhelper.Setup(t)
	bot := env.AcmeTelegram(t)
	req := withBody(marketing(t, env, "bc:start-link", fixtures.ContactAliceID), startLinkBody)

	res, err := testhelper.Module[*outboundmessages.Module](env).Send(t.Context(), scoped.New(env.DB, fixtures.AcmeID), req)
	require.NoError(t, err)
	require.Equal(t, outboundmessages.Sent, res.Outcome)

	msgs := env.CustomerMail.Messages()
	require.Equal(t, []int64{res.MessageID}, outboundIDs(msgs))
	link := startLinkIn.FindString(msgs[0].HTML)
	require.NotEmpty(t, link, msgs[0].HTML)
	assert.Contains(t, link, "https://t.me/"+testhelper.AcmeTelegramUsername+"?start=")
	assert.Contains(t, msgs[0].Text, link, "the text part carries it too")
	env.StartTelegram(t, bot, 10, 6100, link)
	bound := env.Unscoped.Binding.Query().Where(binding.Destination("6100")).OnlyX(t.Context())
	require.NotNil(t, bound.ContactID)
	assert.Equal(t, int64(fixtures.ContactAliceID), *bound.ContactID)
	env.QueuedOne(t, systemevent.TelegramBound, map[string]any{"contactId": fixtures.ContactAliceID})
}

func TestAnEmailWithoutTheStartTagIssuesNoToken(t *testing.T) {
	env := testhelper.Setup(t)
	env.AcmeTelegram(t)
	before := env.Unscoped.StartToken.Query().IDsX(t.Context())

	res, err := testhelper.Module[*outboundmessages.Module](env).Send(t.Context(), scoped.New(env.DB, fixtures.AcmeID), marketing(t, env, "bc:no-tag", fixtures.ContactAliceID))
	require.NoError(t, err)

	assert.Equal(t, outboundmessages.Sent, res.Outcome)
	issued := env.Unscoped.StartToken.Query().Where(starttoken.IDNotIn(before...)).IDsX(t.Context())
	assert.Empty(t, issued)
}

// Each send, each render attempt, is a link of its own.
func TestEachSendIssuesAFreshToken(t *testing.T) {
	env := testhelper.Setup(t)
	env.AcmeTelegram(t)
	before := env.Unscoped.StartToken.Query().IDsX(t.Context())

	for _, key := range []string{"bc:fresh-1", "bc:fresh-2"} {
		req := withBody(marketing(t, env, key, fixtures.ContactAliceID), startLinkBody)
		_, err := testhelper.Module[*outboundmessages.Module](env).Send(t.Context(), scoped.New(env.DB, fixtures.AcmeID), req)
		require.NoError(t, err)
	}

	msgs := env.CustomerMail.Messages()
	require.Equal(t, []string{fixtures.ContactAliceEmail, fixtures.ContactAliceEmail}, testhelper.MailRecipients(msgs))
	assert.NotEqual(t, startLinkIn.FindString(msgs[0].HTML), startLinkIn.FindString(msgs[1].HTML))
	issued := env.Unscoped.StartToken.Query().Where(starttoken.IDNotIn(before...)).AllX(t.Context())
	owners := lo.Map(issued, func(tok *ent.StartToken, _ int) *int64 { return tok.ContactID })
	assert.Equal(t, []*int64{new(int64(fixtures.ContactAliceID)), new(int64(fixtures.ContactAliceID))}, owners)
}

// Nobot has a Telegram Integration, but not a default one.
func TestTheStartTagRendersEmptyWithoutADefaultTelegramBot(t *testing.T) {
	env := testhelper.Setup(t)
	before := env.Unscoped.StartToken.Query().IDsX(t.Context())
	req := withBody(marketing(t, env, "bc:no-bot", fixtures.ContactNobotID), `<p>Join: [{{ telegram_start_url }}]</p>`)

	res, err := testhelper.Module[*outboundmessages.Module](env).Send(t.Context(), scoped.New(env.DB, fixtures.NobotID), req)
	require.NoError(t, err)

	assert.Equal(t, outboundmessages.Sent, res.Outcome)
	msgs := env.CustomerMail.Messages()
	require.Equal(t, []int64{res.MessageID}, outboundIDs(msgs))
	assert.Contains(t, msgs[0].HTML, "Join: []")
	issued := env.Unscoped.StartToken.Query().Where(starttoken.IDNotIn(before...)).IDsX(t.Context())
	assert.Empty(t, issued)
}

// A Test send is a preview: a placeholder link, and nothing is issued.
func TestAPreviewRendersAPlaceholderAndIssuesNothing(t *testing.T) {
	env := testhelper.Setup(t)
	env.AcmeTelegram(t)
	before := env.Unscoped.StartToken.Query().IDsX(t.Context())

	_, err := testhelper.Module[*outboundmessages.Module](env).SendTest(t.Context(), scoped.New(env.DB, fixtures.AcmeID), outboundmessages.TestRequest{
		To: "me@example.com", Content: outboundmessages.EmailContent{Subject: "Preview", Body: startLinkBody},
	})
	require.NoError(t, err)

	msgs := env.CustomerMail.Messages()
	require.Equal(t, []string{"me@example.com"}, testhelper.MailRecipients(msgs))
	// The link is wrapped as in a send, by an inert token that redirects to the placeholder.
	_, rest, ok := strings.Cut(msgs[0].HTML, "/e/c/")
	require.True(t, ok)
	click, err := env.Tracker.ReadClick(rest[:strings.IndexByte(rest, '"')])
	require.NoError(t, err)
	assert.True(t, click.Inert)
	assert.Equal(t, outboundmessages.PreviewStartLink, click.Destination)
	issued := env.Unscoped.StartToken.Query().Where(starttoken.IDNotIn(before...)).IDsX(t.Context())
	assert.Empty(t, issued)
}
