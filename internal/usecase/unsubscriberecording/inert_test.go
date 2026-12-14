package unsubscriberecording_test

import (
	"testing"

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

// A link of a Test send or a Preview (ADR 0256) unsubscribes no one, by the page's button or by a
// mailbox's one-click request, while the same target on a live link opts out.
func TestAnInertUnsubscribeLinkRecordsNothingAndALiveOneRecords(t *testing.T) {
	target := linktarget.Unsubscribe{
		Channel: channels.Email, Source: sendingsource.Everything(), Destination: fixtures.ContactErasableEmail,
		WorkspaceID: fixtures.InitechID, ContactID: fixtures.ContactErasableID,
	}
	env := testhelper.Setup(t)
	u := testhelper.Module[*unsubscriberecording.UseCase](env)
	s := env.DB.Scoped(fixtures.InitechID)
	optOuts := func() int {
		return s.Unsubscribe().Query().Where(unsubscribes.FromSource(target.Source)).CountX(t.Context())
	}
	before := optOuts()

	require.NoError(t, u.RecordUnsubLink(t.Context(), s, messagetoken.UnsubLink{Inert: true, WorkspaceID: target.WorkspaceID, Target: target}))
	require.NoError(t, u.RecordUnsubOneClick(t.Context(), s, messagetoken.UnsubLink{Inert: true, WorkspaceID: target.WorkspaceID, Target: target}))
	assert.Equal(t, before, optOuts(), "an inert link opts no one out")

	require.NoError(t, u.RecordUnsubLink(t.Context(), s, messagetoken.UnsubLink{WorkspaceID: target.WorkspaceID, Target: target}))
	assert.Equal(t, before+1, optOuts(), "a live link opts the destination out")
}
