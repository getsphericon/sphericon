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

func tokenOf(tb testing.TB, link, after string) string {
	tb.Helper()
	_, token, ok := strings.Cut(link, after)
	require.True(tb, ok, "%q lacks %q", link, after)
	return token
}

// An inert token (ADR 0256) is read as inert, names its Workspace and, for a click, its signed
// destination, and no message.
func TestInertTokensSayTheyAreInert(t *testing.T) {
	tr := newTracker(t)

	open, err := tr.ReadOpen(tokenOf(t, mustString(t)(tr.InertOpenURL(fixtures.AcmeID)), "/e/o/"))
	require.NoError(t, err)
	assert.Equal(t, messagetoken.Open{Inert: true, Message: messagetoken.Message{WorkspaceID: fixtures.AcmeID}}, open)

	click, err := tr.ReadClick(tokenOf(t, mustString(t)(tr.InertClickURL(fixtures.AcmeID, "https://dest.test/x")), "/e/c/"))
	require.NoError(t, err)
	assert.Equal(t, messagetoken.Click{Inert: true, Message: messagetoken.Message{WorkspaceID: fixtures.AcmeID}, Destination: "https://dest.test/x"}, click)

	unsub, err := tr.ReadUnsub(tokenOf(t, mustString(t)(tr.InertUnsubscribeURL(fixtures.AcmeID)), "/e/u/"))
	require.NoError(t, err)
	assert.Equal(t, messagetoken.UnsubLink{Inert: true, WorkspaceID: fixtures.AcmeID}, unsub)
}

// A live token is read as live, so the same readers tell the two apart.
func TestLiveTokensAreReadAsLive(t *testing.T) {
	tr := newTracker(t)
	open, err := tr.Token(msg7)
	require.NoError(t, err)
	got, err := tr.ReadOpen(open)
	require.NoError(t, err)
	assert.Equal(t, messagetoken.Open{Message: msg7}, got)

	link, err := tr.ClickURL(msg7, "https://dest.test/x")
	require.NoError(t, err)
	click, err := tr.ReadClick(tokenOf(t, link, "/e/c/"))
	require.NoError(t, err)
	assert.False(t, click.Inert)

	target := linktarget.Unsubscribe{Channel: channels.Email, Source: sendingsource.Broadcasts(), Destination: "a@b.test", WorkspaceID: fixtures.AcmeID, ContactID: 3}
	u, err := tr.UnsubscribeURL(target)
	require.NoError(t, err)
	unsub, err := tr.ReadUnsub(tokenOf(t, u, "/e/u/"))
	require.NoError(t, err)
	assert.False(t, unsub.Inert)
	assert.Equal(t, int64(fixtures.AcmeID), unsub.WorkspaceID)
	assert.Equal(t, target, unsub.Target())
}

// An inert token of one kind is refused where another kind is read, and where a live token is
// required; a tampered one is refused.
func TestInertTokensAreRefusedElsewhere(t *testing.T) {
	tr := newTracker(t)
	open := tokenOf(t, mustString(t)(tr.InertOpenURL(fixtures.AcmeID)), "/e/o/")
	click := tokenOf(t, mustString(t)(tr.InertClickURL(fixtures.AcmeID, "https://dest.test/x")), "/e/c/")
	unsub := tokenOf(t, mustString(t)(tr.InertUnsubscribeURL(fixtures.AcmeID)), "/e/u/")

	_, err := tr.ReadClick(open)
	require.ErrorContains(t, err, "missing mid or ws claim")
	_, err = tr.ReadUnsub(open)
	require.ErrorIs(t, err, messagetoken.ErrLinkInvalid)
	_, err = tr.ReadOpen(click)
	require.ErrorContains(t, err, "missing mid or ws claim")
	_, err = tr.ReadUnsub(click)
	require.ErrorIs(t, err, messagetoken.ErrLinkInvalid)
	_, err = tr.ReadOpen(unsub)
	require.ErrorContains(t, err, "missing mid or ws claim")
	_, err = tr.ReadClick(unsub)
	require.ErrorContains(t, err, "missing mid or ws claim")

	// The live readers refuse every inert token.
	_, err = tr.Decode(open)
	require.ErrorContains(t, err, "missing mid or ws claim")
	_, _, err = tr.DecodeClick(click)
	require.ErrorContains(t, err, "missing mid or ws claim")
	_, err = tr.DecodeUnsub(unsub)
	require.ErrorIs(t, err, messagetoken.ErrLinkInvalid)

	// And a live token is no inert one: the inert readers do not take it for one.
	live, err := tr.Token(msg7)
	require.NoError(t, err)
	_, err = tr.ReadUnsub(live)
	require.ErrorIs(t, err, messagetoken.ErrLinkInvalid)

	_, err = tr.ReadClick(click + "x")
	require.ErrorIs(t, err, jwt.ErrTokenSignatureInvalid)
	_, err = messagetoken.New(testCipher(t), "other", "https://app.test", time.Now).ReadClick(click)
	require.ErrorIs(t, err, jwt.ErrTokenSignatureInvalid)
}

func mustString(t *testing.T) func(string, error) string {
	t.Helper()
	return func(s string, err error) string {
		t.Helper()
		require.NoError(t, err)
		return s
	}
}
