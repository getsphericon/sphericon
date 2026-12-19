package unsubscriberecording_test

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"
	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/unsubscriberecording"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

func tokenAfter(t *testing.T, url, marker string) string {
	t.Helper()
	_, token, found := strings.Cut(url, marker)
	require.True(t, found)
	return token
}

// A tracked link acts only on its Workspace's Tracking host, or on the Instance's own host (ADR
// 0038): the preference, unsubscribe and confirm operations refuse a foreign host as not found.
func TestALinkIsRefusedOnAnotherWorkspacesHostAndServedOnItsOwn(t *testing.T) {
	env := testhelper.Setup(t)
	u := testhelper.Module[*unsubscriberecording.UseCase](env)
	const foreign = fixtures.InitechID + 1
	target := linktarget.Unsubscribe{
		Channel: channels.Email, Source: sendingsource.Everything(), Destination: fixtures.ContactErasableEmail,
		WorkspaceID: fixtures.InitechID, ContactID: fixtures.ContactErasableID,
	}

	unsubURL, err := env.Tracker.UnsubscribeURL(target)
	require.NoError(t, err)
	unsubToken := tokenAfter(t, unsubURL, "/e/u/")
	prefURL, err := env.Tracker.PreferenceURL(linktarget.Preference{WorkspaceID: fixtures.InitechID, Channel: channels.Email, Destination: fixtures.ContactErasableEmail})
	require.NoError(t, err)
	prefToken := tokenAfter(t, prefURL, "/e/u/")
	confirmURL, err := env.Tracker.ConfirmURL(linktarget.Confirmation{Destination: fixtures.ContactErasableEmail, WorkspaceID: fixtures.InitechID, ContactID: fixtures.ContactErasableID})
	require.NoError(t, err)
	confirmToken := tokenAfter(t, confirmURL, "/e/confirm/")

	for _, host := range []int64{0, fixtures.InitechID} {
		require.NoError(t, u.OpenPreference(prefToken, host))
		require.NoError(t, u.OpenConfirmation(confirmToken, host))
	}
	require.ErrorIs(t, u.OpenPreference(prefToken, foreign), unsubscriberecording.ErrLinkNotFound)
	require.ErrorIs(t, u.OpenConfirmation(confirmToken, foreign), unsubscriberecording.ErrLinkNotFound)
	require.ErrorIs(t, u.OpenPreference("garbage", foreign), unsubscriberecording.ErrLinkInvalid)
	require.ErrorIs(t, u.OpenConfirmation("garbage", foreign), unsubscriberecording.ErrLinkInvalid)

	s := env.DB.Scoped(fixtures.InitechID)
	optOuts := func() int {
		return s.Unsubscribe().Query().Where(unsubscribes.FromSource(target.Source)).CountX(t.Context())
	}
	before := optOuts()
	require.ErrorIs(t, u.UnsubscribeOneClick(t.Context(), unsubToken, foreign), unsubscriberecording.ErrLinkNotFound)
	require.ErrorIs(t, u.UnsubscribeOneClick(t.Context(), "garbage", 0), unsubscriberecording.ErrLinkInvalid)
	assert.Equal(t, before, optOuts(), "a refused one-click records nothing")
	require.NoError(t, u.UnsubscribeOneClick(t.Context(), unsubToken, fixtures.InitechID))
	assert.Equal(t, before+1, optOuts())
}

// An expired preference link still names its Workspace: on another host it is not found, on its own
// it is expired.
func TestAnExpiredPreferenceLinkOnAForeignHostIsNotFound(t *testing.T) {
	now := time.Now()
	env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return now }))
	u := testhelper.Module[*unsubscriberecording.UseCase](env)
	url, err := env.Tracker.PreferenceURL(linktarget.Preference{WorkspaceID: fixtures.InitechID, Channel: channels.Email, Destination: fixtures.ContactErasableEmail})
	require.NoError(t, err)
	token := tokenAfter(t, url, "/e/u/")
	now = now.Add(30 * 24 * time.Hour)

	require.ErrorIs(t, u.OpenPreference(token, fixtures.InitechID+1), unsubscriberecording.ErrLinkNotFound)
	require.ErrorIs(t, u.OpenPreference(token, 0), messagetoken.ErrLinkExpired)
}
