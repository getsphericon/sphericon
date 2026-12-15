package external_test

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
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
		TemplateId:  entityIDString(fixtures.TemplateWithLinkID),
		Destination: externalapi.EmailAddress(dest),
		Track:       track,
	}, externalapi.EmailsSendParams{})
	require.NoError(t, err)
	return res
}

func get(t *testing.T, env *testhelper.TestEnv, path string) *httptest.ResponseRecorder {
	t.Helper()
	rec := env.Serve(httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil))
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

func TestTrackedTransactionalSendRecordsOpenAndClickAndStaysTransactional(t *testing.T) {
	env := testhelper.Setup(t)

	sendLinked(t, env, fixtures.ContactLiamEmail, externalapi.NewOptBool(true))

	msgs := env.CustomerMail.Messages()
	recipients := lo.Map(msgs, func(m messaging.EmailMessage, _ int) string { return m.To })
	require.Equal(t, []string{fixtures.ContactLiamEmail}, recipients)
	html := msgs[0].HTML
	assert.NotContains(t, html, "/e/u/", "a tracked Transactional send carries no unsubscribe link")
	assert.NotContains(t, strings.ToLower(html), "unsubscribe")
	assert.Empty(t, msgs[0].ListUnsubscribeURL)

	click := clickHref.FindString(html)
	pixel := openSrc.FindString(html)
	require.NotEmpty(t, click)
	require.NotEmpty(t, pixel)

	opening := get(t, env, pixel)
	assert.Equal(t, http.StatusOK, opening.Code)
	redirect := get(t, env, click)
	assert.Equal(t, http.StatusFound, redirect.Code)
	assert.Equal(t, orderLink, redirect.Header().Get("Location"))

	opened := testhelper.Queued[*sendingevents.EmailEngagement](t, env, systemevent.EmailOpened)
	openers := lo.Map(opened, func(e *sendingevents.EmailEngagement, _ int) int64 { return e.ContactID })
	require.Equal(t, []int64{fixtures.ContactLiamID}, openers)
	clicked := testhelper.Queued[*sendingevents.EmailEngagement](t, env, systemevent.EmailClicked)
	clickedURLs := lo.Map(clicked, func(e *sendingevents.EmailEngagement, _ int) string { return e.URL })
	require.Equal(t, []string{orderLink}, clickedURLs)
}

func TestTrackedTransactionalSendToAnAddressWithNoContactRecordsByAddress(t *testing.T) {
	env := testhelper.Setup(t)
	dest := fixtures.UnsubscribeEverythingNoContactDestination

	sendLinked(t, env, dest, externalapi.NewOptBool(true))
	pixel := openSrc.FindString(env.CustomerMail.Messages()[0].HTML)
	require.NotEmpty(t, pixel)
	opening := get(t, env, pixel)
	assert.Equal(t, http.StatusOK, opening.Code)

	opened := testhelper.Queued[*sendingevents.EmailEngagement](t, env, systemevent.EmailOpened)
	openedEmails := lo.Map(opened, func(e *sendingevents.EmailEngagement, _ int) string { return e.Email })
	require.Equal(t, []string{dest}, openedEmails)
	got := opened[0]
	assert.Zero(t, got.ContactID)
	assert.Equal(t, dest, got.Email)
}

func TestTrackedTransactionalSendToASuppressedAddressIsRefused(t *testing.T) {
	env := testhelper.Setup(t)

	res := sendLinked(t, env, fixtures.SuppressionGhostBounceDestination, externalapi.NewOptBool(true))
	assert.Equal(t, externalapi.MessageDeliveryStateSkipped, res.DeliveryState)
	assert.Empty(t, env.CustomerMail.Messages())
}

// A Transactional send that asks to be tracked yields to its Destination's consent (ADR 0120): to
// an address that refused tracking it goes out untracked.
func TestATrackedTransactionalSendToADestinationThatRefusedTrackingGoesOutUntracked(t *testing.T) {
	env := testhelper.Setup(t)
	_, err := env.ExternalScoped(t, apitokens.ScopeContactsWrite).EngagementTrackingCreate(t.Context(),
		trackingOf(fixtures.ContactLiamEmail, externalapi.EngagementTrackingStateDenied, time.Time{}), externalapi.EngagementTrackingCreateParams{})
	require.NoError(t, err)

	sendLinked(t, env, fixtures.ContactLiamEmail, externalapi.NewOptBool(true))

	msgs := env.CustomerMail.Messages()
	recipients := lo.Map(msgs, func(m messaging.EmailMessage, _ int) string { return m.To })
	require.Equal(t, []string{fixtures.ContactLiamEmail}, recipients)
	assert.Contains(t, msgs[0].HTML, orderLink, "the link as written")
	assert.NotContains(t, msgs[0].HTML, "/e/c/")
	assert.NotContains(t, msgs[0].HTML, "/e/o/")
	assert.Empty(t, msgs[0].ListUnsubscribeURL, "still Transactional: no unsubscribe")
}
