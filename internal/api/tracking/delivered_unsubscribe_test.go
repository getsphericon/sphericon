package tracking_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/outboundmessage"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

// A delivered Broadcast carries the one-click link its recipient's mail client uses
// (List-Unsubscribe) and the link of its footer. What a hit on such a link does is each its own
// test: tracking_test.go and the Preference page's.
func TestADeliveredBroadcastCarriesTheRecipientsUnsubscribeLinks(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	revision := env.BroadcastRevision(t.Context(), t, fixtures.BroadcastDraftID)

	// test writes: the send is the operation under test: its messages carry the links
	_, err := owner.SiteBroadcastsSend(t.Context(), &siteapi.RevisionInput{Revision: siteapi.Revision(revision)},
		siteapi.SiteBroadcastsSendParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), BroadcastID: testhelper.EID[siteapi.EntityID](int64(fixtures.BroadcastDraftID))})

	require.NoError(t, err)
	env.DeliverQueuedBroadcasts(t)
	mail := lo.KeyBy(env.CustomerMail.Messages(), func(m messaging.EmailMessage) string { return m.To })
	require.Contains(t, mail, fixtures.ContactAliceEmail)
	message := mail[fixtures.ContactAliceEmail]
	oneClick, err := url.Parse(message.ListUnsubscribeURL)
	require.NoError(t, err)
	footer := testhelper.LinkTo(t, message.HTML, paths.UnsubscribeEndpoint.Link(""))
	prefix := paths.UnsubscribeEndpoint.Link("").String()
	require.Contains(t, oneClick.Path, prefix)
	require.Contains(t, footer.Path, prefix)
	oneClickTarget, err := env.Tracker.DecodeUnsub(strings.TrimPrefix(oneClick.Path, prefix))
	require.NoError(t, err)
	footerTarget, err := env.Tracker.DecodeUnsub(strings.TrimPrefix(footer.Path, prefix))
	require.NoError(t, err)
	row, err := env.Unscoped.OutboundMessage.Query().Where(
		outboundmessage.BroadcastID(fixtures.BroadcastDraftID), outboundmessage.Destination(fixtures.ContactAliceEmail),
	).Only(t.Context())
	require.NoError(t, err)
	want := linktarget.Unsubscribe{
		Channel: channels.Email, Source: sendingsource.Broadcasts(), Destination: fixtures.ContactAliceEmail,
		WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactAliceID,
		BroadcastID: fixtures.BroadcastDraftID, OutboundMessageID: row.ID,
	}
	assert.Equal(t, want, oneClickTarget)
	assert.Equal(t, want, footerTarget)
}

// A HEAD of an unsubscribe link, as a scanner sends it, opts nobody out.
func TestAHeadOfAnUnsubscribeLinkRecordsNothing(t *testing.T) {
	env := testhelper.Setup(t)
	path := aliceUnsubscribePath(t, env)

	resp := env.Serve(httptest.NewRequestWithContext(t.Context(), http.MethodHead, path, http.NoBody))

	assert.Equal(t, http.StatusSeeOther, resp.Code)
	optedOut := aliceOptedOut(t, env)
	assert.False(t, optedOut)
}
