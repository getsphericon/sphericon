package messagetoken_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

func TestDestinationLinksSurviveRotationUntilTheirKeyIsRetired(t *testing.T) {
	start := time.Date(2026, time.January, 1, 12, 0, 0, 0, time.UTC)
	now := start
	tracker := func(keyset string) *messagetoken.Tracker {
		t.Helper()
		cipher, err := secrets.NewCipher(keyset)
		require.NoError(t, err)
		return messagetoken.New(cipher, "secret", "https://app.test", func() time.Time { return now })
	}
	keyset, err := secrets.GenerateKeysetBase64()
	require.NoError(t, err)
	rotated, err := secrets.Rotate(keyset)
	require.NoError(t, err)
	retired, err := secrets.Retire(rotated)
	require.NoError(t, err)

	unsubscribe := linktarget.Unsubscribe{
		Channel: channels.Email, Source: sendingsource.Broadcasts(), Destination: fixtures.ContactAliceEmail,
		WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactAliceID,
	}
	confirmation := linktarget.Confirmation{
		Destination: unsubscribe.Destination, WorkspaceID: unsubscribe.WorkspaceID, ContactID: unsubscribe.ContactID,
	}
	old, withBoth, primaryOnly := tracker(keyset), tracker(rotated), tracker(retired)
	oldUnsubURL, err := old.UnsubscribeURL(unsubscribe)
	require.NoError(t, err)
	oldConfirmURL, err := old.ConfirmURL(confirmation)
	require.NoError(t, err)
	oldUnsub := tokenOf(t, oldUnsubURL, "/e/u/")
	oldConfirm := tokenOf(t, oldConfirmURL, "/e/confirm/")

	gotConfirm, err := withBoth.DecodeConfirm(oldConfirm)
	require.NoError(t, err)
	assert.Equal(t, confirmation, gotConfirm)
	_, err = primaryOnly.DecodeConfirm(oldConfirm)
	require.ErrorIs(t, err, messagetoken.ErrLinkInvalid)

	now = start.AddDate(10, 0, 0)
	gotUnsub, err := withBoth.DecodeUnsub(oldUnsub)
	require.NoError(t, err)
	assert.Equal(t, unsubscribe, gotUnsub)
	_, err = primaryOnly.DecodeUnsub(oldUnsub)
	require.ErrorIs(t, err, messagetoken.ErrLinkInvalid)

	freshURL, err := withBoth.UnsubscribeURL(unsubscribe)
	require.NoError(t, err)
	fresh := tokenOf(t, freshURL, "/e/u/")
	gotUnsub, err = primaryOnly.DecodeUnsub(fresh)
	require.NoError(t, err)
	assert.Equal(t, unsubscribe, gotUnsub)
	_, err = old.DecodeUnsub(fresh)
	require.ErrorIs(t, err, messagetoken.ErrLinkInvalid)
}

func TestSealedUnsubscribeRequiresItsChannelSourceAndWorkspace(t *testing.T) {
	tr := newTracker(t)
	for name, target := range map[string]linktarget.Unsubscribe{
		"unknown channel": {
			Channel: "unknown", Source: sendingsource.Broadcasts(), Destination: fixtures.ContactAliceEmail,
			WorkspaceID: fixtures.AcmeID,
		},
		"missing source": {
			Channel: channels.Email, Destination: fixtures.ContactAliceEmail, WorkspaceID: fixtures.AcmeID,
		},
		"missing workspace": {
			Channel: channels.Email, Source: sendingsource.Broadcasts(), Destination: fixtures.ContactAliceEmail,
		},
	} {
		t.Run(name, func(t *testing.T) {
			link, err := tr.UnsubscribeURL(target)
			require.NoError(t, err)
			_, err = tr.DecodeUnsub(tokenOf(t, link, "/e/u/"))
			assert.ErrorIs(t, err, messagetoken.ErrLinkInvalid)
		})
	}
}

func TestSealedConfirmationRequiresItsDestinationAndWorkspace(t *testing.T) {
	tr := newTracker(t)
	for name, target := range map[string]linktarget.Confirmation{
		"missing destination": {WorkspaceID: fixtures.AcmeID},
		"missing workspace":   {Destination: fixtures.ContactAliceEmail},
	} {
		t.Run(name, func(t *testing.T) {
			link, err := tr.ConfirmURL(target)
			require.NoError(t, err)
			_, _, err = tr.DecodeConfirmLink(tokenOf(t, link, "/e/confirm/"))
			assert.ErrorIs(t, err, messagetoken.ErrLinkInvalid)
		})
	}
}

func FuzzDecodeDestinationLinks(f *testing.F) {
	keyset, err := secrets.GenerateKeysetBase64()
	require.NoError(f, err)
	cipher, err := secrets.NewCipher(keyset)
	require.NoError(f, err)
	tr := messagetoken.New(cipher, "secret", "https://app.test", func() time.Time {
		return time.Date(2026, time.January, 1, 12, 0, 0, 0, time.UTC)
	})
	unsub := linktarget.Unsubscribe{
		Channel: channels.Email, Source: sendingsource.Broadcasts(), Destination: fixtures.ContactAliceEmail,
		WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactAliceID,
	}
	confirm := linktarget.Confirmation{Destination: unsub.Destination, WorkspaceID: unsub.WorkspaceID, ContactID: unsub.ContactID}
	unsubURL, err := tr.UnsubscribeURL(unsub)
	require.NoError(f, err)
	confirmURL, err := tr.ConfirmURL(confirm)
	require.NoError(f, err)
	unsubToken := tokenOf(f, unsubURL, "/e/u/")
	confirmToken := tokenOf(f, confirmURL, "/e/confirm/")
	f.Add(unsubToken)
	f.Add(confirmToken)
	f.Add("")

	f.Fuzz(func(t *testing.T, token string) {
		_, err := tr.DecodeUnsub(token)
		assert.Equal(t, token == unsubToken, err == nil)
		_, err = tr.DecodeConfirm(token)
		assert.Equal(t, token == confirmToken, err == nil)
	})
}
