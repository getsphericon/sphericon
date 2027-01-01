package hooks_test

import (
	"cmp"
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// stopRecorded is what an accepted STOP queues.
var stopRecorded = []string{sendingevents.NameSmsStopObserved, contactevents.NameSmsOptOutRecorded}

// A Provider may sign the URL it posts to, which is the Integration's hook URL on the public
// address: the adapter checks the signature against that URL with the query the request came with,
// however the request reached the server.
func TestAnSMSCallbackIsCheckedAgainstTheHookURLItWasPostedTo(t *testing.T) {
	for name, c := range map[string]struct {
		postedQuery, signedQuery, signedHost string
		status                               int
		recorded                             []string
	}{
		"the hook URL":              {status: http.StatusOK, recorded: stopRecorded},
		"the hook URL with a query": {postedQuery: "?region=ie1", signedQuery: "?region=ie1", status: http.StatusOK, recorded: stopRecorded},
		"a changed query":           {postedQuery: "?region=us1", signedQuery: "?region=ie1", status: http.StatusForbidden},
		"a dropped query":           {signedQuery: "?region=ie1", status: http.StatusForbidden},
		"another host":              {signedHost: "https://attacker.example", status: http.StatusForbidden},
	} {
		t.Run(name, func(t *testing.T) {
			env := setupHooks(t)
			hookURL := env.SMSSender(fixtures.IntegrationAcmeSmsID, fixtures.IntegrationAcmeSmsIngestKey).HookURL
			callback := testhelper.InboundText("text-1", "+14155552671", "STOP")
			callback.SignedFor = cmp.Or(c.signedHost, env.AppURL) + hookURL[len(env.AppURL):] + c.signedQuery

			posted := env.PostSMSCallback(t, hookURL+c.postedQuery, callback)

			assert.Equal(t, c.status, posted.Code)
			queued := queuedNames(t, env)
			assert.ElementsMatch(t, c.recorded, queued)
		})
	}
}

// With an ingest origin of its own the hook's address is on it, and an address given to the provider
// before that, on the app's origin, is still checked against the URL the provider posts to.
func TestAnSMSCallbackIsTakenOnTheIngestAndOnTheAppOrigin(t *testing.T) {
	const ingest = "https://ingest.example"
	for name, c := range map[string]struct {
		postedToIngest, signedForApp bool
		status                       int
		recorded                     []string
	}{
		"posted to the ingest origin":                 {postedToIngest: true, status: http.StatusOK, recorded: stopRecorded},
		"posted to the app origin":                    {status: http.StatusOK, recorded: stopRecorded},
		"posted to the ingest and signed for the app": {postedToIngest: true, signedForApp: true, status: http.StatusForbidden},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return hookClock }), testhelper.WithConfig(func(c *config.Config) { c.IngestURL = ingest }))
			onApp := env.SMSSender(fixtures.IntegrationAcmeSmsID, fixtures.IntegrationAcmeSmsIngestKey).HookURL
			onIngest := ingest + onApp[len(env.AppURL):]
			target := lo.Ternary(c.postedToIngest, onIngest, onApp)
			callback := testhelper.InboundText("text-1", "+14155552671", "STOP")
			callback.SignedFor = lo.Ternary(c.signedForApp, onApp, target)

			posted := env.PostSMSCallback(t, target, callback)

			assert.Equal(t, c.status, posted.Code)
			queued := queuedNames(t, env)
			assert.ElementsMatch(t, c.recorded, queued)
		})
	}
}

// A callback is checked with the credentials the Integration's Connection signs callbacks with: the
// hook takes one so signed and refuses one signed with anything else, so nobody can forge a STOP, a
// delivery report or a reply.
func TestAnSMSCallbackOfAConnectedAccountIsTakenAndAForgedOneRefused(t *testing.T) {
	for name, c := range map[string]struct {
		secret   string
		status   int
		recorded []string
	}{
		"the account's secret": {"fixtureacmetwilioauthtoken000001", http.StatusOK, stopRecorded}, // of its fixtures/connections.yml row
		"another secret":       {"not-the-account-secret", http.StatusForbidden, nil},
	} {
		t.Run(name, func(t *testing.T) {
			env := setupHooks(t)
			hookURL := env.SMSSender(fixtures.IntegrationAcmeSmsID, fixtures.IntegrationAcmeSmsIngestKey).HookURL
			callback := testhelper.InboundText("text-1", "+14155552671", "STOP")
			callback.Secret = c.secret

			posted := env.PostSMSCallback(t, hookURL, callback)

			assert.Equal(t, c.status, posted.Code, posted.Body.String())
			queued := queuedNames(t, env)
			assert.ElementsMatch(t, c.recorded, queued)
		})
	}
}

// An SMS sender keeps when its last Delivery notice arrived, though its callbacks are read by no
// Inbound adapter.
func TestAnSMSSenderKeepsTheReceiptOfItsLatestDeliveryNotice(t *testing.T) {
	env := setupHooks(t)
	hookURL := env.SMSSender(fixtures.IntegrationAcmeSmsID, fixtures.IntegrationAcmeSmsIngestKey).HookURL
	callback := testhelper.SMSReply(&integrationv1.SMSEvents{Notices: []*integrationv1.DeliveryNotice{{
		EventId: "text-1/delivered", MessageId: "text-1", Destination: "+14155552671",
		Status: integrationv1.DeliveryStatus_DELIVERY_STATUS_DELIVERED,
	}}})

	posted := env.PostSMSCallback(t, hookURL, callback)

	require.Equal(t, http.StatusOK, posted.Code, posted.Body.String())
	received := lastNoticeOf(t, env, fixtures.IntegrationAcmeSmsID)
	require.NotNil(t, received)
	assert.True(t, hookClock.Equal(*received))
}
