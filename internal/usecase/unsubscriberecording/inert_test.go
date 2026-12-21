package unsubscriberecording_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/unsubscriberecording"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

// A link of a Test send or a Preview (ADR 0256) unsubscribes no one, by the page's button or by a
// mailbox's one-click request, while the same target on a live link opts out.
func TestAnInertUnsubscribeLinkRecordsNothingAndALiveOneRecords(t *testing.T) {
	target := linktarget.Unsubscribe{
		Channel: channels.Email, Source: sendingsource.Everything(), Destination: fixtures.ContactErasableEmail,
		WorkspaceID: fixtures.InitechID, ContactID: fixtures.ContactErasableID,
	}
	env := testhelper.Setup(t)
	u := testhelper.Module[*unsubscriberecording.Link](env)
	page := testhelper.Module[*unsubscriberecording.PreferencePage](env)
	s := env.DB.Scoped(fixtures.InitechID)
	optOuts := func() int {
		return s.Unsubscribe().Query().Where(unsubscribes.FromSource(target.Source)).CountX(t.Context())
	}
	before := optOuts()

	inertURL, err := env.Tracker.InertUnsubscribeURL(target.WorkspaceID)
	require.NoError(t, err)
	_, inertToken, found := strings.Cut(inertURL, "/e/u/")
	require.True(t, found)
	inert, err := env.Tracker.ReadUnsub(inertToken)
	require.NoError(t, err)
	result, err := page.ApplyPreference(t.Context(), s, inert, unsubscriberecording.PreferenceChange{Action: unsubscriberecording.PreferenceOptOut, Source: target.Source})
	require.NoError(t, err)
	assert.True(t, result.Test)
	require.NoError(t, u.RecordUnsubOneClick(t.Context(), s, inert))
	assert.Equal(t, before, optOuts(), "an inert link opts no one out")

	liveURL, err := env.Tracker.UnsubscribeURL(target)
	require.NoError(t, err)
	_, liveToken, found := strings.Cut(liveURL, "/e/u/")
	require.True(t, found)
	live, err := env.Tracker.ReadUnsub(liveToken)
	require.NoError(t, err)
	result, err = page.ApplyPreference(t.Context(), s, live, unsubscriberecording.PreferenceChange{Action: unsubscriberecording.PreferenceOptOut, Source: target.Source})
	require.NoError(t, err)
	assert.False(t, result.Test)
	assert.Equal(t, before+1, optOuts(), "a live link opts the destination out")
}
