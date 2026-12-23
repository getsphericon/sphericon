package messagetoken_test

import (
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

// msg7 is the message the tests' links name.
var msg7 = messagetoken.Message{WorkspaceID: fixtures.AcmeID, ID: 7}

func TestTokenRoundTrip(t *testing.T) {
	tr := messagetoken.New(testCipher(t), "secret", "https://app.test", time.Now)
	tok, err := tr.Token(messagetoken.Message{WorkspaceID: fixtures.AcmeID, ID: 42})
	require.NoError(t, err)

	m, err := tr.Decode(tok)
	require.NoError(t, err)
	assert.Equal(t, messagetoken.Message{WorkspaceID: fixtures.AcmeID, ID: 42}, m)
}

func TestDecodeRejectsWrongSecret(t *testing.T) {
	tok, err := messagetoken.New(testCipher(t), "secret", "https://app.test", time.Now).Token(msg7)
	require.NoError(t, err)

	_, err = messagetoken.New(testCipher(t), "other-secret", "https://app.test", time.Now).Decode(tok)
	assert.ErrorIs(t, err, jwt.ErrTokenSignatureInvalid)
}

// unsubToken↔DecodeUnsub round-trips every field, including a large int64 id that
// would lose precision if stored as a JSON number (float64) instead of a string.
func TestUnsubTokenRoundTrip(t *testing.T) {
	tr := messagetoken.New(testCipher(t), "secret", "https://app.test", time.Now)
	target := linktarget.Unsubscribe{
		Channel:     channels.Email,
		Source:      sendingsource.Automation(7),
		Destination: "person@example.com",
		WorkspaceID: fixtures.AcmeID,
		ContactID:   9007199254740993, // 2^53 + 1: not representable as float64
		BroadcastID: 0,
	}
	urlStr, err := tr.UnsubscribeURL(target)
	require.NoError(t, err)
	assert.Contains(t, urlStr, "https://app.test/e/u/")

	token := strings.TrimPrefix(urlStr, "https://app.test/e/u/")
	got, err := tr.DecodeUnsub(token)
	require.NoError(t, err)
	assert.Equal(t, target, got)
}

// confirmToken↔DecodeConfirm round-trips every field, including a large int64 id
// that would lose precision as a JSON number (float64) instead of a string.
func TestConfirmTokenRoundTrip(t *testing.T) {
	tr := messagetoken.New(testCipher(t), "secret", "https://app.test", time.Now)
	target := linktarget.Confirmation{
		Destination: "person@example.com",
		WorkspaceID: fixtures.AcmeID,
		ContactID:   9007199254740993, // 2^53 + 1: not representable as float64
	}
	urlStr, err := tr.ConfirmURL(target)
	require.NoError(t, err)
	assert.Contains(t, urlStr, "https://app.test/e/confirm/")

	token := strings.TrimPrefix(urlStr, "https://app.test/e/confirm/")
	got, err := tr.DecodeConfirm(token)
	require.NoError(t, err)
	assert.Equal(t, target, got)
}

// A confirmation link expires (ADR 0013): DecodeConfirm rejects a token whose exp
// has passed, so a stale link cannot confirm.
func TestDecodeConfirmRejectsExpired(t *testing.T) {
	now := time.Date(2026, time.January, 1, 12, 0, 0, 0, time.UTC)
	tr := messagetoken.New(testCipher(t), "secret", "https://app.test", func() time.Time { return now })
	target := linktarget.Confirmation{Destination: "person@example.com", WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactAliceID}
	link, err := tr.ConfirmURL(target)
	require.NoError(t, err)
	token := tokenOf(t, link, "/e/confirm/")

	now = now.Add(7*24*time.Hour - time.Nanosecond)
	got, err := tr.DecodeConfirm(token)
	require.NoError(t, err)
	assert.Equal(t, target, got)

	now = now.Add(time.Nanosecond)
	_, err = tr.DecodeConfirm(token)
	require.ErrorIs(t, err, messagetoken.ErrLinkExpired)
	got, expired, err := tr.DecodeConfirmLink(token)
	require.NoError(t, err)
	assert.True(t, expired)
	assert.Equal(t, target, got)
}

func TestInstrumentWrapsLinksAndAddsPixel(t *testing.T) {
	tr := messagetoken.New(testCipher(t), "secret", "https://app.test", time.Now)
	body := `<p>Hello <a href="https://dest.test/path?x=1">click</a> or <a href="mailto:a@b.test">mail</a></p>`

	out, err := tr.Instrument(body, msg7)
	require.NoError(t, err)

	// http link routed through the click tracker, with the destination signed into the token.
	_, rest, found := strings.Cut(out, "https://app.test/e/c/")
	require.True(t, found, out)
	clickToken, _, _ := strings.Cut(rest, `"`)
	assert.NotContains(t, clickToken, "?", "the destination is not a bare parameter")
	m, dest, err := tr.DecodeClick(clickToken)
	require.NoError(t, err)
	assert.Equal(t, msg7, m)
	assert.Equal(t, "https://dest.test/path?x=1", dest)
	// mailto links are left untouched.
	assert.Contains(t, out, `href="mailto:a@b.test"`)
	assert.Contains(t, out, "https://app.test/e/o/", "the open pixel")
}

// A link to a URL the caller keeps is not click-wrapped.
func TestInstrumentLeavesAKeptLinkAlone(t *testing.T) {
	tr := messagetoken.New(testCipher(t), "secret", "https://app.test", time.Now)
	kept := "https://app.test/e/u/abc"

	out, err := tr.Instrument(`<a href="`+kept+`">leave</a><a href="https://dest.test/">go</a>`, msg7, kept)
	require.NoError(t, err)

	assert.Contains(t, out, `href="`+kept+`"`)
	assert.Equal(t, 1, strings.Count(out, "/e/c/"), "only the other link is wrapped")
}

// The click tracker changes the href of a tracked link and nothing else: every other byte of the
// body goes out as it was written (ADR 0118). Re-serializing the markup would escape the raw text
// of <style> and <script> ('Arial' to &#39;Arial&#39;, a>b to a&gt;b) and turn entities into
// characters.
func TestInstrumentKeepsTheBodyAsWrittenAroundATrackedLink(t *testing.T) {
	tr := messagetoken.New(testCipher(t), "secret", "https://app.test", time.Now)
	before := `<!DOCTYPE html><HTML><head><style>body{font-family:'Arial',sans-serif} td>p{margin:0}</style>` +
		`<script>if (a<b && c) {}</script></head><body><!--[if mso]><table><tr><td><![endif]-->` +
		`<p class='x'>Hi&nbsp;there &amp; &#169; &#39;q&#39;<br/></p>`
	link := `<A HREF="https://dest.test/p?a=1&amp;b=2" style="color:red">click</A>`
	after := `<a href="mailto:a@b.test">mail</a><!--[if mso]></td></tr></table><![endif]--></body></HTML>`

	out, err := tr.Instrument(before+link+after, msg7)
	require.NoError(t, err)

	require.True(t, strings.HasPrefix(out, before), out)
	rest := strings.TrimPrefix(out, before)
	tag, rest, found := strings.Cut(rest, ">")
	require.True(t, found, out)
	assert.True(t, strings.HasPrefix(rest, `click</A>`+after+`<img src="https://app.test/e/o/`), out)
	assert.Contains(t, tag, `style="color:red"`)
	_, clickToken, found := strings.Cut(tag, "https://app.test/e/c/")
	require.True(t, found, tag)
	clickToken, _, _ = strings.Cut(clickToken, `"`)
	_, dest, err := tr.DecodeClick(clickToken)
	require.NoError(t, err)
	assert.Equal(t, "https://dest.test/p?a=1&b=2", dest)
}

func TestDecodeClickRefusesTokensWithoutASignedDestination(t *testing.T) {
	tr := messagetoken.New(testCipher(t), "secret", "https://app.test", time.Now)

	recipient, err := tr.Token(msg7)
	require.NoError(t, err)
	_, _, err = tr.DecodeClick(recipient)
	require.ErrorContains(t, err, "missing or invalid dest claim", "the open-pixel token carries no destination")

	confirmURL, err := tr.ConfirmURL(linktarget.Confirmation{Destination: "https://x.test", WorkspaceID: fixtures.AcmeID, ContactID: 2})
	require.NoError(t, err)
	_, confirm, _ := strings.Cut(confirmURL, "/e/confirm/")
	_, _, err = tr.DecodeClick(confirm)
	require.ErrorIs(t, err, jwt.ErrTokenMalformed, "a confirmation token is refused for click tracking")

	link, err := tr.ClickURL(msg7, "javascript:alert(1)")
	require.NoError(t, err)
	_, js, _ := strings.Cut(link, "/e/c/")
	_, _, err = tr.DecodeClick(js)
	require.ErrorContains(t, err, "missing or invalid dest claim", "only http(s) destinations redirect")

	link, err = tr.ClickURL(msg7, "https://dest.test/")
	require.NoError(t, err)
	_, good, _ := strings.Cut(link, "/e/c/")
	_, _, err = messagetoken.New(testCipher(t), "other", "https://app.test", time.Now).DecodeClick(good)
	require.ErrorIs(t, err, jwt.ErrTokenSignatureInvalid, "a token signed with another secret is refused")

	_, err = tr.Decode(good)
	require.ErrorContains(t, err, "a click token is not an open token", "a click token does not record an open")
}

// A JWT secret rotation: a link mailed before it still verifies while the old secret is the
// secondary one, and new links are signed with the primary.
func TestDecodeAcceptsTheSecondarySecretButSignsWithThePrimary(t *testing.T) {
	old := messagetoken.New(testCipher(t), "old-secret", "https://app.test", time.Now)
	mailed, err := old.Token(messagetoken.Message{WorkspaceID: 2, ID: 5})
	require.NoError(t, err)

	rotated := messagetoken.New(testCipher(t), "new-secret", "https://app.test", time.Now, "old-secret")
	m, err := rotated.Decode(mailed)
	require.NoError(t, err)
	assert.EqualValues(t, 5, m.ID)

	fresh, err := rotated.Token(messagetoken.Message{WorkspaceID: 2, ID: 6})
	require.NoError(t, err)
	_, err = messagetoken.New(testCipher(t), "new-secret", "https://app.test", time.Now).Decode(fresh)
	require.NoError(t, err, "a new link verifies without the secondary secret")
	_, err = old.Decode(fresh)
	require.ErrorIs(t, err, jwt.ErrTokenSignatureInvalid)

	_, err = messagetoken.New(testCipher(t), "new-secret", "https://app.test", time.Now).Decode(mailed)
	assert.ErrorIs(t, err, jwt.ErrTokenSignatureInvalid, "once the secondary secret is removed, the old link no longer verifies")
}
