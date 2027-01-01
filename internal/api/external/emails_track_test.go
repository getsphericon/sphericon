package external_test

import (
	"net/http"
	"net/http/httptest"
	"path"
	"regexp"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// A Transactional send may opt into tracking (ADR 0053): the open pixel and the rewritten links,
// and nothing else: it stays Transactional, with no unsubscribe link.

const orderLink = "https://shop.test/order"

var (
	clickHref = regexp.MustCompile(`/e/c/[A-Za-z0-9._-]+`)
	openSrc   = regexp.MustCompile(`/e/o/[A-Za-z0-9._-]+`)
)

func sendLinked(t *testing.T, env *testhelper.TestEnv, dest string, track externalapi.OptBool) *externalapi.MessageResource {
	t.Helper()
	// test writes: the tracked transactional send through /api is the operation under test: every caller asserts the tracking it records or the send it refuses
	res, err := env.ExternalScoped(t, apitokens.ScopeEmailsSend).EmailsSend(t.Context(), &externalapi.SendTransactionalEmailInput{
		TemplateID:  entityIDString(fixtures.TemplateWithLinkID),
		Destination: externalapi.EmailAddress(dest),
		Track:       track,
	}, externalapi.EmailsSendParams{})
	require.NoError(t, err)
	return res
}

func get(t *testing.T, env *testhelper.TestEnv, address string) *httptest.ResponseRecorder {
	t.Helper()
	rec := env.Serve(httptest.NewRequestWithContext(t.Context(), http.MethodGet, address, nil))
	return rec
}

func TestTransactionalSendWithoutTrackIsNotRewritten(t *testing.T) {
	env := testhelper.Setup(t)

	sendLinked(t, env, fixtures.ContactLiamEmail, externalapi.OptBool{})

	msgs := env.CustomerMail.Messages()
	recipients := lo.Map(msgs, func(m messaging.EmailMessage, _ int) string { return m.To })
	require.Equal(t, []string{fixtures.ContactLiamEmail}, recipients)
	assert.Contains(t, msgs[0].HTML, orderLink)
	assert.NotContains(t, msgs[0].HTML, "/e/c/")
	assert.NotContains(t, msgs[0].HTML, "/e/o/")
}

// A tracked Transactional send carries an open pixel and a tracked link that name its own message,
// which is what an open and a click are recorded on (internal/api/tracking), and no unsubscribe.
func TestTrackedTransactionalSendNamesItsMessageAndStaysTransactional(t *testing.T) {
	env := testhelper.Setup(t)

	res := sendLinked(t, env, fixtures.ContactLiamEmail, externalapi.NewOptBool(true))

	msgs := env.CustomerMail.Messages()
	recipients := lo.Map(msgs, func(m messaging.EmailMessage, _ int) string { return m.To })
	require.Equal(t, []string{fixtures.ContactLiamEmail}, recipients)
	html := msgs[0].HTML
	assert.NotContains(t, html, "/e/u/", "a tracked Transactional send carries no unsubscribe link")
	assert.NotContains(t, strings.ToLower(html), "unsubscribe")
	assert.Empty(t, msgs[0].ListUnsubscribeURL)
	sent := messagetoken.Message{WorkspaceID: fixtures.AcmeID, ID: testhelper.Key(res.ID)}
	opens, err := env.Tracker.ReadOpen(path.Base(openSrc.FindString(html)))
	require.NoError(t, err)
	assert.Equal(t, sent, opens.Message)
	clicked, link, err := env.Tracker.DecodeClick(path.Base(clickHref.FindString(html)))
	require.NoError(t, err)
	assert.Equal(t, sent, clicked)
	assert.Equal(t, orderLink, link)
}

// The open of a tracked Transactional email to an address that is no Contact's is recorded by the
// address.
func TestTheOpenOfATransactionalEmailWithNoContactIsRecordedByItsAddress(t *testing.T) {
	env := testhelper.Setup(t)
	token, err := env.Tracker.Token(messagetoken.Message{WorkspaceID: fixtures.RebuyID, ID: fixtures.OutboundMessageRebuyNoContactTrackedID})
	require.NoError(t, err)

	rec := get(t, env, paths.OpenEndpoint.Link(token).String())

	assert.Equal(t, http.StatusOK, rec.Code)
	opened := testhelper.Queued[*sendingevents.EmailEngagement](t, env, systemevent.EmailOpened)
	openedEmails := lo.Map(opened, func(e *sendingevents.EmailEngagement, _ int) string { return e.Email })
	require.Equal(t, []string{"nobody@rebuy.test"}, openedEmails)
	assert.Zero(t, opened[0].ContactID)
}

func TestTrackedTransactionalSendToASuppressedAddressIsRefused(t *testing.T) {
	env := testhelper.Setup(t)

	res := sendLinked(t, env, fixtures.SuppressionGhostBounceDestination, externalapi.NewOptBool(true))
	assert.Equal(t, externalapi.MessageDeliveryStateSkipped, res.DeliveryState)
	assert.Empty(t, env.CustomerMail.Messages())
}

// A Transactional send that asks to be tracked yields to its Destination's consent (ADR 0120): to
// an address that refused tracking, as untracked@acme.example has, it goes out untracked.
func TestATrackedTransactionalSendToADestinationThatRefusedTrackingGoesOutUntracked(t *testing.T) {
	env := testhelper.Setup(t)
	const refuser = "untracked@acme.example"

	sendLinked(t, env, refuser, externalapi.NewOptBool(true))

	msgs := env.CustomerMail.Messages()
	recipients := lo.Map(msgs, func(m messaging.EmailMessage, _ int) string { return m.To })
	require.Equal(t, []string{refuser}, recipients)
	assert.Contains(t, msgs[0].HTML, orderLink, "the link as written")
	assert.NotContains(t, msgs[0].HTML, "/e/c/")
	assert.NotContains(t, msgs[0].HTML, "/e/o/")
	assert.Empty(t, msgs[0].ListUnsubscribeURL, "still Transactional: no unsubscribe")
}
