package hooks_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/config"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A Provider may sign the URL it posts to, which is the Integration's hook URL on the public
// address: the adapter checks the signature against that URL with the query the request came with,
// however the request reached the server.
func TestAnSMSCallbackIsCheckedAgainstTheHookURLItWasPostedTo(t *testing.T) {
	env := setupHooks(t)
	hookURL := env.SMSSender(fixtures.IntegrationAcmeSmsID, fixtures.IntegrationAcmeSmsIngestKey).HookURL
	path := hookURL[len(env.AppURL):]
	for name, c := range map[string]struct {
		postedTo, signedFor string
		status              int
	}{
		"the hook URL":              {hookURL, hookURL, http.StatusOK},
		"the hook URL with a query": {hookURL + "?region=ie1", hookURL + "?region=ie1", http.StatusOK},
		"a changed query":           {hookURL + "?region=us1", hookURL + "?region=ie1", http.StatusForbidden},
		"a dropped query":           {hookURL, hookURL + "?region=ie1", http.StatusForbidden},
		"another host":              {hookURL, "https://attacker.example" + path, http.StatusForbidden},
	} {
		callback := testhelper.InboundText("text-1", "+14155552671", "hello")
		callback.SignedFor = c.signedFor

		posted := env.PostSMSCallback(t, c.postedTo, callback)

		assert.Equal(t, c.status, posted.Code, name)
	}
}

// With an ingest origin of its own the hook's address is on it, and an address given to the provider
// before that, on the app's origin, is still checked against the URL the provider posts to.
func TestAnSMSCallbackIsTakenOnTheIngestAndOnTheAppOrigin(t *testing.T) {
	const ingest = "https://ingest.example"
	env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return hookClock }), testhelper.WithConfig(func(c *config.Config) { c.IngestURL = ingest }))
	onApp := env.SMSSender(fixtures.IntegrationAcmeSmsID, fixtures.IntegrationAcmeSmsIngestKey).HookURL
	onIngest := ingest + onApp[len(env.AppURL):]
	callback := testhelper.InboundText("text-1", "+14155552671", "hello")

	newAddress := env.PostSMSCallback(t, onIngest, callback)
	earlierAddress := env.PostSMSCallback(t, onApp, callback)
	callback.SignedFor = onApp
	signedForTheOther := env.PostSMSCallback(t, onIngest, callback)

	assert.Equal(t, http.StatusOK, newAddress.Code)
	assert.Equal(t, http.StatusOK, earlierAddress.Code)
	assert.Equal(t, http.StatusForbidden, signedForTheOther.Code)
}

// A callback is checked with the credentials the Integration's Connection signs callbacks with: the
// hook takes one so signed and refuses one signed with anything else, so nobody can forge a STOP, a
// delivery report or a reply.
func TestAnSMSCallbackOfAConnectedAccountIsTakenAndAForgedOneRefused(t *testing.T) {
	env := setupHooks(t)
	hookURL := env.SMSSender(fixtures.IntegrationAcmeSmsID, fixtures.IntegrationAcmeSmsIngestKey).HookURL
	callback := testhelper.InboundText("text-1", "+14155552671", "hello")

	callback.Secret = "fixtureacmetwilioauthtoken000001" // of its fixtures/connections.yml row
	signed := env.PostSMSCallback(t, hookURL, callback)
	callback.Secret = "not-the-account-secret"
	forged := env.PostSMSCallback(t, hookURL, callback)

	require.Equal(t, http.StatusOK, signed.Code, signed.Body.String())
	assert.Equal(t, http.StatusForbidden, forged.Code)
}

// The delivery notifications of an SMS sender show when its last Delivery notice arrived, though its
// callbacks are read by no Inbound adapter.
func TestAnSMSSenderShowsTheReceiptOfItsLatestDeliveryNotice(t *testing.T) {
	env := setupHooks(t)
	actor := env.SiteActor(t, fixtures.OwnerJohnEmail)
	hookURL := env.SMSSender(fixtures.IntegrationAcmeSmsID, fixtures.IntegrationAcmeSmsIngestKey).HookURL

	posted := env.PostSMSCallback(t, hookURL, testhelper.SMSCallback{Reply: &integrationv1.VerifyCallbackResponse{
		Result: &integrationv1.VerifyCallbackResponse_Notices{Notices: &integrationv1.DeliveryNotices{Notices: []*integrationv1.DeliveryNotice{{
			EventId: "text-1/delivered", MessageId: "text-1", Destination: "+14155552671",
			Status: integrationv1.DeliveryStatus_DELIVERY_STATUS_DELIVERED,
		}}}},
	}})

	require.Equal(t, http.StatusOK, posted.Code, posted.Body.String())
	sender, err := actor.SiteIntegrationsGet(t.Context(), siteapi.SiteIntegrationsGetParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), IntegrationID: testhelper.EID[siteapi.EntityID](fixtures.IntegrationAcmeSmsID),
	})
	require.NoError(t, err)
	require.False(t, sender.LastDeliveryNoticeAt.Null)
	assert.WithinDuration(t, hookClock, time.Time(sender.LastDeliveryNoticeAt.Value), 0)
}
