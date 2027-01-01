package unsubscriberecording_test

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/unsubscribe"
	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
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
	u := testhelper.Module[*unsubscriberecording.Link](env)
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
	foreignPreference := u.OpenPreference(prefToken, foreign)
	foreignConfirmation := u.OpenConfirmation(confirmToken, foreign)
	garbagePreference := u.OpenPreference("garbage", foreign)
	garbageConfirmation := u.OpenConfirmation("garbage", foreign)
	require.ErrorIs(t, foreignPreference, unsubscriberecording.ErrLinkNotFound)
	require.ErrorIs(t, foreignConfirmation, unsubscriberecording.ErrLinkNotFound)
	require.ErrorIs(t, garbagePreference, unsubscriberecording.ErrLinkInvalid)
	require.ErrorIs(t, garbageConfirmation, unsubscriberecording.ErrLinkInvalid)

	s := scoped.New(env.DB, fixtures.InitechID)
	scopeFor := testhelper.Module[*workspaces.Module](env).LinkScope
	foreignOneClick := u.UnsubscribeOneClick(t.Context(), unsubscriberecording.HostedLink{Token: unsubToken, HostWorkspaceID: foreign}, scopeFor)
	garbageOneClick := u.UnsubscribeOneClick(t.Context(), unsubscriberecording.HostedLink{Token: "garbage"}, scopeFor)
	require.ErrorIs(t, foreignOneClick, unsubscriberecording.ErrLinkNotFound)
	require.ErrorIs(t, garbageOneClick, unsubscriberecording.ErrLinkInvalid)
	refused, err := s.Unsubscribe().Query().Where(unsubscribes.FromSource(target.Source), unsubscribe.Destination(fixtures.ContactErasableEmail)).Exist(t.Context())
	require.NoError(t, err)
	assert.False(t, refused, "a refused one-click records nothing")

	own := u.UnsubscribeOneClick(t.Context(), unsubscriberecording.HostedLink{Token: unsubToken, HostWorkspaceID: fixtures.InitechID}, scopeFor)
	require.NoError(t, own)
	recorded, err := s.Unsubscribe().Query().Where(unsubscribes.FromSource(target.Source), unsubscribe.Destination(fixtures.ContactErasableEmail)).Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, fixtures.ContactErasableEmail, recorded.Destination)
}

// An expired preference link still names its Workspace: on another host it is not found, on its own
// it is expired.
func TestAnExpiredPreferenceLinkOnAForeignHostIsNotFound(t *testing.T) {
	now := time.Now()
	env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return now }))
	u := testhelper.Module[*unsubscriberecording.Link](env)
	url, err := env.Tracker.PreferenceURL(linktarget.Preference{WorkspaceID: fixtures.InitechID, Channel: channels.Email, Destination: fixtures.ContactErasableEmail})
	require.NoError(t, err)
	token := tokenAfter(t, url, "/e/u/")
	now = now.Add(30 * 24 * time.Hour)

	foreign := u.OpenPreference(token, fixtures.InitechID+1)
	own := u.OpenPreference(token, 0)

	require.ErrorIs(t, foreign, unsubscriberecording.ErrLinkNotFound)
	assert.ErrorIs(t, own, messagetoken.ErrLinkExpired)
}
