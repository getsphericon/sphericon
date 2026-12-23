package messagetoken_test

import (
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

func narrowingTracker(t *testing.T, now *time.Time) *messagetoken.Tracker {
	t.Helper()
	return messagetoken.New(testCipher(t), forgeSecret, "https://app.test", func() time.Time { return *now })
}

// The link of the external API names the Workspace, the Channel and the Destination, lasts 24 hours
// and is never fresh proof (ADR 0278).
func TestNarrowingLinkNamesOnlyItsDestinationAndLapsesAfterADay(t *testing.T) {
	now := time.Date(2026, time.January, 1, 12, 0, 0, 0, time.UTC)
	tr := narrowingTracker(t, &now)
	made, err := tr.NarrowingURL(linktarget.Preference{WorkspaceID: fixtures.AcmeID, Destination: fixtures.ContactAliceEmail})
	require.NoError(t, err)
	expiresAt := made.ExpiresAt
	assert.True(t, now.Add(24*time.Hour).Equal(expiresAt))
	token := tokenOf(t, made.URL, "/e/u/")

	read, err := tr.ReadPreference(token)
	require.NoError(t, err)
	assert.Equal(t, linktarget.Unsubscribe{WorkspaceID: fixtures.AcmeID, Channel: channels.Email, Destination: fixtures.ContactAliceEmail}, read.Target())
	assert.True(t, read.Narrowing())
	assert.False(t, read.Fresh())
	assert.False(t, read.Inert)

	now = expiresAt.Add(-time.Second)
	_, err = tr.ReadPreference(token)
	require.NoError(t, err)
	now = expiresAt
	_, err = tr.ReadPreference(token)
	require.ErrorIs(t, err, messagetoken.ErrLinkInvalid, "an expired link is the invalid-link page")
}

// Every other place that takes a token refuses this one: its audience is its own.
func TestEveryOtherReaderRefusesTheNarrowingLink(t *testing.T) {
	now := time.Now()
	tr := narrowingTracker(t, &now)
	made, err := tr.NarrowingURL(linktarget.Preference{WorkspaceID: fixtures.AcmeID, Destination: fixtures.ContactAliceEmail})
	require.NoError(t, err)
	token := tokenOf(t, made.URL, "/e/u/")

	_, err = tr.ReadUnsub(token)
	require.ErrorIs(t, err, messagetoken.ErrLinkInvalid, "the one-click POST")
	_, err = tr.DecodeUnsub(token)
	require.ErrorIs(t, err, messagetoken.ErrLinkInvalid)
	_, err = tr.DecodeConfirm(token)
	require.ErrorIs(t, err, messagetoken.ErrLinkInvalid)
	_, _, err = tr.DecodeConfirmLink(token)
	require.ErrorIs(t, err, messagetoken.ErrLinkInvalid)
	_, _, err = tr.VerifyConfirmation(token)
	require.ErrorIs(t, err, messagetoken.ErrLinkInvalid)
	_, err = tr.DecodeLinkIdentity(token)
	require.ErrorIs(t, err, messagetoken.ErrLinkInvalid)
	_, err = tr.ReadOpen(token)
	require.ErrorIs(t, err, jwt.ErrTokenMalformed)
	_, err = tr.ReadClick(token)
	require.ErrorIs(t, err, jwt.ErrTokenMalformed)
}

// No other kind of Destination token opens as the link of the external API.
func TestNoOtherTokenReadsAsTheNarrowingLink(t *testing.T) {
	now := time.Now()
	tr := narrowingTracker(t, &now)
	unsub, err := tr.UnsubscribeURL(linktarget.Unsubscribe{
		Channel: channels.Email, Destination: fixtures.ContactAliceEmail, WorkspaceID: fixtures.AcmeID, Source: sendingsource.Broadcasts(),
	})
	require.NoError(t, err)
	fresh, err := tr.PreferenceURL(linktarget.Preference{WorkspaceID: fixtures.AcmeID, Channel: channels.Email, Destination: fixtures.ContactAliceEmail})
	require.NoError(t, err)
	for name, link := range map[string]string{"unsubscribe": unsub, "fresh": fresh} {
		read, err := tr.ReadPreference(tokenOf(t, link, "/e/u/"))
		require.NoError(t, err, name)
		assert.False(t, read.Narrowing(), name)
	}
}
