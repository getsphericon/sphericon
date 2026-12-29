package jobs_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/samber/lo"
	standardwebhooks "github.com/standard-webhooks/standard-webhooks/libraries/go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/webhookendpoints"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestSuppressionWebhookPairsAContactlessAdditionAndLift(t *testing.T) {
	type delivery struct {
		body   []byte
		header http.Header
	}
	received := make(chan delivery, 20)
	receiver := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		body, err := io.ReadAll(req.Body)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		received <- delivery{body, req.Header.Clone()}
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(receiver.Close)
	env := testhelper.Setup(t, testhelper.WithWebhookReceiver(receiver.URL))
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ws := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	ctx := t.Context()
	create := siteapi.SiteWebhooksCreateParams{WorkspaceID: ws}

	// test writes: one subscriber and one endpoint with the ordinary catch-all filter.
	hook, err := owner.SiteWebhooksCreate(ctx, &siteapi.CreateWebhookInput{
		URL: "https://example.com/suppression",
		EventTypes: []siteapi.WebhookEventSelectionInput{
			testhelper.SiteOperationalWebhook("suppression.added"),
			testhelper.SiteOperationalWebhook("suppression.lifted"),
		},
	}, create)
	require.NoError(t, err)
	// test writes: the unfiltered endpoint must receive no operational notifications.
	_, err = owner.SiteWebhooksCreate(ctx, &siteapi.CreateWebhookInput{URL: "https://example.com/ordinary"}, create)
	require.NoError(t, err)
	signer, err := standardwebhooks.NewWebhook(hook.Secret)
	require.NoError(t, err)

	address := "suppression-without-contact@example.com"
	add := &siteapi.SiteCreateSuppressionInput{Destination: address}
	params := siteapi.SiteSuppressionsCreateParams{WorkspaceID: ws}
	// test writes: two adds before the lift are the same registry entry.
	first, err := owner.SiteSuppressionsCreate(ctx, add, params)
	require.NoError(t, err)
	// test writes: the repeated addition must not publish another notification.
	repeated, err := owner.SiteSuppressionsCreate(ctx, add, params)
	require.NoError(t, err)
	require.Equal(t, first.ID, repeated.ID)

	lookup := externalapi.SuppressionsGetParams{SuppressionID: externalapi.EntityID(first.ID)}
	_, err = env.ExternalScoped(t, apitokens.ScopeWebhooksRead).SuppressionsGet(ctx, lookup)
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	reader := env.ExternalScoped(t, apitokens.ScopeContactsRead)
	active, err := reader.SuppressionsGet(ctx, lookup)
	require.NoError(t, err)
	assert.Equal(t, address, active.Destination)

	// test writes: lifting this Suppression must notify only its explicit subscribers.
	require.NoError(t, owner.SiteSuppressionsDelete(ctx, siteapi.SiteSuppressionsDeleteParams{WorkspaceID: ws, SuppressionID: first.ID}))
	_, err = reader.SuppressionsGet(ctx, lookup)
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
	// test writes: adding after a lift must publish a new Suppression identity.
	second, err := owner.SiteSuppressionsCreate(ctx, add, params)
	require.NoError(t, err)
	require.NotEqual(t, first.ID, second.ID)

	activeList, err := reader.SuppressionsList(ctx, externalapi.SuppressionsListParams{})
	require.NoError(t, err)
	activeIDs := lo.Map(activeList.Items, func(row externalapi.SuppressionResource, _ int) externalapi.EntityID { return row.ID })
	assert.Contains(t, activeIDs, externalapi.EntityID(second.ID))
	assert.NotContains(t, activeIDs, externalapi.EntityID(first.ID))

	env.PerformEnqueuedJobs(t, jobs.WebhookEventArgs{})
	env.PerformEnqueuedJobsNewestFirst(t, webhookendpoints.DeliverArgs{})
	var pairs []string
	for len(received) > 0 {
		call := <-received
		require.NoError(t, signer.Verify(call.body, call.header))
		assert.NotContains(t, string(call.body), address)
		var message struct {
			Type      string            `json:"type"`
			Subject   *string           `json:"subject"`
			ContactID *string           `json:"contactId"`
			Data      map[string]string `json:"data"`
		}
		require.NoError(t, json.Unmarshal(call.body, &message))
		assert.Nil(t, message.Subject)
		assert.Nil(t, message.ContactID)
		assert.ElementsMatch(t, []string{"suppressionId", "channel", "reason", "origin"}, lo.Keys(message.Data))
		assert.Equal(t, "email", message.Data["channel"])
		assert.Equal(t, "manual", message.Data["reason"])
		assert.Equal(t, "manual", message.Data["origin"])
		pairs = append(pairs, message.Type+":"+message.Data["suppressionId"])
	}
	assert.Equal(t, []string{
		"suppression.added:" + string(second.ID), "suppression.lifted:" + string(first.ID),
		"suppression.added:" + string(first.ID),
	}, pairs)

	// A sample goes to the named endpoint without reading the still-active real entry.
	// test writes: exercise the signed sample for the selected operational subscription.
	sample, err := owner.SiteWebhooksTest(ctx, &siteapi.TestWebhookInput{
		EventType: testhelper.SiteOperationalWebhook("suppression.lifted"),
	}, siteapi.SiteWebhooksTestParams{WorkspaceID: ws, WebhookID: hook.ID})
	require.NoError(t, err)
	require.True(t, sample.Delivered)
	require.NotEmpty(t, received)
	sampleDelivery := <-received
	assert.Empty(t, received)
	require.NoError(t, signer.Verify(sampleDelivery.body, sampleDelivery.header))
	var payload struct {
		ID   string            `json:"id"`
		Type string            `json:"type"`
		Data map[string]string `json:"data"`
	}
	require.NoError(t, json.Unmarshal(sampleDelivery.body, &payload))
	assert.Contains(t, payload.ID, "evt_test_")
	assert.Equal(t, "suppression.lifted", payload.Type)
	assert.NotEqual(t, string(second.ID), payload.Data["suppressionId"])
	assert.NotContains(t, string(sampleDelivery.body), address)
}
