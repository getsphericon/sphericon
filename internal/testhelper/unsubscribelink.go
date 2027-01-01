package testhelper

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/usecase/unsubscriberecording"
)

// OptOutByLink opts out as a person does: it opens the Preference page of target's unsubscribe link
// and leaves the link's Sending source there.
func (env *TestEnv) OptOutByLink(t *testing.T, target linktarget.Unsubscribe) {
	t.Helper()
	err := env.TryOptOutByLink(t, target)
	require.NoError(t, err)
}

// TryOptOutByLink is OptOutByLink for a test of an opt-out that may fail.
func (env *TestEnv) TryOptOutByLink(t *testing.T, target linktarget.Unsubscribe) error {
	t.Helper()
	link, err := env.Tracker.ReadPreference(env.UnsubscribeToken(t, target))
	require.NoError(t, err)
	// test writes: the opt-out a person makes on the Preference page, which the calling test checks.
	_, err = Module[*unsubscriberecording.PreferencePage](env).ApplyPreference(t.Context(), scoped.New(env.DB, target.WorkspaceID), link,
		unsubscriberecording.PreferenceChange{Action: unsubscriberecording.PreferenceOptOut, Source: target.Source})
	return err
}

// OptOutByOneClick opts out as a mailbox provider does: by the POST to target's unsubscribe link
// (RFC 8058).
func (env *TestEnv) OptOutByOneClick(t *testing.T, target linktarget.Unsubscribe) {
	t.Helper()
	// test writes: the one-click opt-out, which the calling test checks.
	err := Module[*unsubscriberecording.Link](env).UnsubscribeOneClick(t.Context(),
		unsubscriberecording.HostedLink{Token: env.UnsubscribeToken(t, target)}, func(ws int64) *scoped.Scoped { return scoped.New(env.DB, ws) })
	require.NoError(t, err)
}

// UnsubscribeToken is the token of target's unsubscribe link.
func (env *TestEnv) UnsubscribeToken(t *testing.T, target linktarget.Unsubscribe) string {
	t.Helper()
	link, err := env.Tracker.UnsubscribeURL(target)
	require.NoError(t, err)
	_, token, found := strings.Cut(link, paths.LinkUnsubscribe)
	require.True(t, found, "no token in %s", link)
	return token
}
