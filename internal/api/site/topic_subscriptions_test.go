package site_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	providerexec "github.com/getsphericon/integrations"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestSiteManagesNonCommerceTopicSubscriptions(t *testing.T) {
	for _, mode := range []string{"embedded", "remote"} {
		t.Run(mode, func(t *testing.T) {
			provider := &integrationstest.ManagedSupportDesk{}
			env := testhelper.Setup(t, managedSupportDeskExecution(t, provider, mode))
			ctx := t.Context()
			owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
			member := env.SiteActor(t, fixtures.MemberMaryEmail)
			row, err := owner.SiteConnectionsCreate(ctx, &siteapi.SiteCreateConnectionInput{
				Name: "Ticket notifications", ProviderID: integrationstest.SupportDeskProviderID,
				Authorization: siteapi.ConnectionSettings{"apiKey": "desk-key"},
			}, siteapi.SiteConnectionsCreateParams{WorkspaceID: acme()})
			require.NoError(t, err)
			list := siteapi.SiteConnectionsListTopicSubscriptionsParams{WorkspaceID: acme(), ConnectionID: row.ID}
			topics, err := owner.SiteConnectionsListTopicSubscriptions(ctx, list)
			require.NoError(t, err)
			var topicIDs []string
			for _, topic := range topics {
				topicIDs = append(topicIDs, topic.ID)
			}
			require.Equal(t, []string{"ticket-closed", "ticket-resolved", "ticket-private"}, topicIDs)
			assert.False(t, topics[2].CanActivate)

			_, err = owner.SiteConnectionsPutReception(ctx, &siteapi.SiteReceptionInput{Settings: siteapi.ConnectionSettings{"secret": "desk-secret"}, ConsentQuestions: siteapi.ConnectionSettings{}},
				siteapi.SiteConnectionsPutReceptionParams{WorkspaceID: acme(), ConnectionID: row.ID})
			require.NoError(t, err)
			topics, err = owner.SiteConnectionsListTopicSubscriptions(ctx, list)
			require.NoError(t, err)
			assert.True(t, topics[0].CanActivate)
			assert.False(t, topics[2].CanActivate)
			input := siteapi.SiteTopicSubscriptionChange{Active: true, Parameters: siteapi.ConnectionSettings{"queue": "general"}}
			params := siteapi.SiteConnectionsPutTopicSubscriptionParams{WorkspaceID: acme(), ConnectionID: row.ID, TopicID: "ticket-closed"}
			_, err = member.SiteConnectionsPutTopicSubscription(ctx, &input, params)
			testhelper.SiteRefusal(t, err, http.StatusForbidden)
			invalid := input
			invalid.Parameters = siteapi.ConnectionSettings{"queue": "unknown"}
			_, err = owner.SiteConnectionsPutTopicSubscription(ctx, &invalid, params)
			testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			unknown := params
			unknown.TopicID = "unknown"
			_, err = owner.SiteConnectionsPutTopicSubscription(ctx, &input, unknown)
			testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			denied := params
			denied.TopicID = "ticket-private"
			_, err = owner.SiteConnectionsPutTopicSubscription(ctx, &siteapi.SiteTopicSubscriptionChange{Active: true, Parameters: siteapi.ConnectionSettings{}}, denied)
			testhelper.SiteRefusal(t, err, http.StatusBadRequest)

			result, err := owner.SiteConnectionsPutTopicSubscription(ctx, &input, params)
			require.NoError(t, err)
			require.Equal(t, siteapi.TopicSubscriptionStateActive, result.State)
			otherTopic := params
			otherTopic.TopicID = "ticket-resolved"
			_, err = owner.SiteConnectionsPutTopicSubscription(ctx, &siteapi.SiteTopicSubscriptionChange{Active: true, Parameters: siteapi.ConnectionSettings{}}, otherTopic)
			require.NoError(t, err)

			target, closure := provider.Registration("ticket-closed", "ticket-7", "user:export-subject", "7")
			require.NotEmpty(t, target)
			delivery := func() int {
				t.Helper()
				request := httptest.NewRequestWithContext(ctx, closure.GetMethod(), target, bytes.NewReader(closure.GetBody()))
				for _, header := range closure.GetHeaders() {
					for _, value := range header.GetValues() {
						request.Header.Add(header.GetName(), string(value))
					}
				}
				return env.Serve(request).Code
			}
			require.Equal(t, http.StatusNoContent, delivery())
			env.PerformEnqueuedJobs(t, jobs.ProcessBusinessEventDeliveryArgs{})
			history, err := owner.SiteConnectionsListBusinessEventDeliveries(ctx, siteapi.SiteConnectionsListBusinessEventDeliveriesParams{WorkspaceID: acme(), ConnectionID: row.ID})
			require.NoError(t, err)
			assert.Equal(t, []siteapi.BusinessEventDeliveryOutcome{siteapi.BusinessEventDeliveryOutcomeApplied}, deliveryOutcomes(history))

			provider.LoseNextSubscriptionResponse()
			input.Parameters["queue"] = "priority"
			result, err = owner.SiteConnectionsPutTopicSubscription(ctx, &input, params)
			require.NoError(t, err)
			require.Equal(t, siteapi.TopicSubscriptionStateFailed, result.State)
			assert.True(t, result.Active)
			assert.Equal(t, siteapi.ConnectionCheckIssueTemporarilyUnavailable, result.Issue.Value)
			topics, err = owner.SiteConnectionsListTopicSubscriptions(ctx, list)
			require.NoError(t, err)
			assert.Equal(t, siteapi.TopicSubscriptionStateFailed, topics[0].State)
			assert.Equal(t, siteapi.TopicSubscriptionStateActive, topics[1].State)
			result, err = owner.SiteConnectionsPutTopicSubscription(ctx, &input, params)
			require.NoError(t, err)
			require.Equal(t, siteapi.TopicSubscriptionStateActive, result.State)
			assert.Equal(t, "priority", result.Parameters["queue"])
			retriedTarget, _ := provider.Registration("ticket-closed", "ticket-8", "user:export-subject", "8")
			assert.Equal(t, target, retriedTarget)

			result, err = owner.SiteConnectionsPutTopicSubscription(ctx, &siteapi.SiteTopicSubscriptionChange{Parameters: siteapi.ConnectionSettings{}}, params)
			require.NoError(t, err)
			assert.Equal(t, siteapi.TopicSubscriptionStateInactive, result.State)
			assert.Equal(t, http.StatusNotFound, delivery())
			topics, err = owner.SiteConnectionsListTopicSubscriptions(ctx, list)
			require.NoError(t, err)
			assert.Equal(t, siteapi.TopicSubscriptionStateActive, topics[1].State)
		})
	}
}

// The service signs with the secret its subscription was made with, so a new secret reaches it at once.
func TestSiteANewReceptionSecretReachesTheActiveSubscriptions(t *testing.T) {
	provider := &integrationstest.ManagedSupportDesk{}
	env := testhelper.Setup(t, managedSupportDeskExecution(t, provider, "embedded"))
	ctx := t.Context()
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	row, err := owner.SiteConnectionsCreate(ctx, &siteapi.SiteCreateConnectionInput{
		Name: "Ticket notifications", ProviderID: integrationstest.SupportDeskProviderID,
		Authorization: siteapi.ConnectionSettings{"apiKey": "desk-key"},
	}, siteapi.SiteConnectionsCreateParams{WorkspaceID: acme()})
	require.NoError(t, err)
	configure := func(secret string) {
		t.Helper()
		_, err := owner.SiteConnectionsPutReception(ctx, &siteapi.SiteReceptionInput{Settings: siteapi.ConnectionSettings{"secret": secret}, ConsentQuestions: siteapi.ConnectionSettings{}},
			siteapi.SiteConnectionsPutReceptionParams{WorkspaceID: acme(), ConnectionID: row.ID})
		require.NoError(t, err)
	}
	deliver := func(delivery string) int {
		t.Helper()
		target, closure := provider.Registration("ticket-closed", delivery, "user:export-subject", "7")
		request := httptest.NewRequestWithContext(ctx, closure.GetMethod(), target, bytes.NewReader(closure.GetBody()))
		for _, header := range closure.GetHeaders() {
			for _, value := range header.GetValues() {
				request.Header.Add(header.GetName(), string(value))
			}
		}
		return env.Serve(request).Code
	}
	state := func() siteapi.TopicSubscriptionState {
		t.Helper()
		topics, err := owner.SiteConnectionsListTopicSubscriptions(ctx, siteapi.SiteConnectionsListTopicSubscriptionsParams{WorkspaceID: acme(), ConnectionID: row.ID})
		require.NoError(t, err)
		return topics[0].State
	}
	configure("first-secret")
	_, err = owner.SiteConnectionsPutTopicSubscription(ctx, &siteapi.SiteTopicSubscriptionChange{Active: true, Parameters: siteapi.ConnectionSettings{"queue": "general"}},
		siteapi.SiteConnectionsPutTopicSubscriptionParams{WorkspaceID: acme(), ConnectionID: row.ID, TopicID: "ticket-closed"})
	require.NoError(t, err)
	require.Equal(t, http.StatusNoContent, deliver("ticket-1"))

	configure("second-secret")
	assert.Equal(t, siteapi.TopicSubscriptionStateActive, state())
	assert.Equal(t, http.StatusNoContent, deliver("ticket-2"))

	provider.LoseNextSubscriptionResponse()
	configure("third-secret")
	assert.Equal(t, siteapi.TopicSubscriptionStateFailed, state())
}

func managedSupportDeskExecution(t *testing.T, provider *integrationstest.ManagedSupportDesk, mode string) testhelper.Option {
	t.Helper()
	if mode == "remote" {
		return configuredProviderExecution(t, provider)
	}
	registry := providerexec.NewRegistry()
	require.NoError(t, registry.Register(provider))
	return testhelper.WithProviderExecutor(registry)
}
