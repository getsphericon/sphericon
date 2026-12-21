package site_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestWorkspaceSupportDeskLifecycle(t *testing.T) {
	for _, mode := range []string{"embedded", "grpc"} {
		t.Run(mode, func(t *testing.T) {
			desk := &integrationstest.LifecycleSupportDesk{PersonEmail: fixtures.ContactAliceEmail}
			execution := supportDeskExecutor(t, desk, mode)
			var received atomic.Int32
			receiver := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				received.Add(1)
				w.WriteHeader(http.StatusNoContent)
			}))
			t.Cleanup(receiver.Close)
			env := testhelper.Setup(t, execution, testhelper.WithWebhookReceiver(receiver.URL), supportDeskJourneyFixtures(t))
			owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
			workspace := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
			person := testhelper.EID[siteapi.EntityID](fixtures.ContactExportSubjectID)
			historyPerson := testhelper.EID[siteapi.EntityID](fixtures.ContactAliceID)
			ctx := t.Context()

			assertSupportDeskCatalog(t, owner, workspace)

			// test writes: authorize the unfamiliar Data source through its declared account schema.
			connection, err := owner.SiteConnectionsCreate(ctx, &siteapi.SiteCreateConnectionInput{
				ProviderID: integrationstest.SupportDeskProviderID, Name: "Support desk",
				Authorization: siteapi.ConnectionSettings{"apiKey": "desk-key"},
			}, siteapi.SiteConnectionsCreateParams{WorkspaceID: workspace})
			require.NoError(t, err)
			const secret = "desk-fixture-secret"
			// test writes: configure the signing secret and manage a topic using the source's declared parameters.
			reception, err := owner.SiteConnectionsPutReception(ctx, &siteapi.SiteReceptionInput{
				Settings: siteapi.ConnectionSettings{"secret": secret}, ConsentQuestions: siteapi.ConnectionSettings{},
			}, siteapi.SiteConnectionsPutReceptionParams{WorkspaceID: workspace, ConnectionID: connection.ID})
			require.NoError(t, err)
			topic := siteapi.SiteConnectionsPutTopicSubscriptionParams{WorkspaceID: workspace, ConnectionID: connection.ID, TopicID: "ticket-closed"}
			subscribe := &siteapi.SiteTopicSubscriptionChange{Active: true, Parameters: siteapi.ConnectionSettings{"queue": "general"}}
			member := env.SiteActor(t, fixtures.MemberMaryEmail)
			// test writes: verify a restricted Member cannot activate the topic.
			_, err = member.SiteConnectionsPutTopicSubscription(ctx, subscribe, topic)
			testhelper.SiteRefusal(t, err, http.StatusForbidden)
			// test writes: activate the declared support desk topic.
			subscription, err := owner.SiteConnectionsPutTopicSubscription(ctx, subscribe, topic)
			require.NoError(t, err)
			require.Equal(t, siteapi.TopicSubscriptionStateActive, subscription.State)

			path := siteapi.SiteConnectionsGetEventImportParams{WorkspaceID: workspace, ConnectionID: connection.ID}
			for _, stream := range []string{"closures", "replies"} {
				path.StreamID = stream
				// test writes: configure each stream before running it independently.
				_, err := owner.SiteConnectionsUpdateEventImport(ctx, &siteapi.SetEventImportInput{
					SyncMode: "backfill", Parameters: siteapi.ImportStreamParameters{},
				}, siteapi.SiteConnectionsUpdateEventImportParams(path))
				require.NoError(t, err)
			}
			run := func(stream string, restart bool) *siteapi.EventImportProgress {
				t.Helper()
				path := path
				path.StreamID = stream
				// test writes: apply or resume the selected historical page.
				page, err := owner.SiteConnectionsRunEventImport(ctx, &siteapi.RunEventImportInput{
					Restart: siteapi.NewOptBool(restart),
				}, siteapi.SiteConnectionsRunEventImportParams(path))
				require.NoError(t, err)
				return page
			}
			closures := func(contact siteapi.OptEntityID) []siteapi.SiteEventResource {
				t.Helper()
				history, err := owner.SiteEventsList(ctx, siteapi.SiteEventsListParams{
					WorkspaceID: workspace, ContactID: contact, Action: siteapi.NewOptString("Ticket Closed"),
				})
				require.NoError(t, err)
				return history.Items
			}

			consents := siteapi.SiteContactConsentsGetParams{WorkspaceID: workspace, ContactID: person}
			before, err := owner.SiteContactConsentsGet(ctx, consents)
			require.NoError(t, err)
			automationID := testhelper.EID[siteapi.EntityID](fixtures.AutomationTicketClosedID)

			selection := testhelper.ConditionInput[siteapi.SegmentConditionInput](t, `{"kind":"group","combinator":"and","entries":[{"kind":"event","selection":{"kind":"customer","action":"Ticket Closed"},"operator":"atLeast","times":1}]}`)
			segmentCount := func() int32 {
				t.Helper()
				preview, err := owner.SiteSegmentsPreview(ctx, &siteapi.SitePreviewSegmentInput{
					Condition: siteapi.NewOptSegmentConditionInput(selection),
				}, siteapi.SiteSegmentsPreviewParams{WorkspaceID: workspace})
				require.NoError(t, err)
				return preview.Count
			}
			assert.Zero(t, segmentCount())

			target, live := desk.Registration("ticket-closed", "live-closure", "user:export-subject", "live")
			require.NotEmpty(t, target)
			require.NotNil(t, live)
			deliver := supportDeskDelivery(t, env)
			deliver(target, integrationstest.SupportDeskClosure("invalid", "live-closure", "user:export-subject", "live"), http.StatusForbidden)
			require.Empty(t, closures(siteapi.NewOptEntityID(person)))

			deliver(target, live, http.StatusNoContent)
			env.PerformEnqueuedJobs(t, jobs.ProcessStoreOrderArgs{}, jobs.EvaluateTriggerArgs{}, jobs.WebhookEventArgs{}, jobs.DeliverWebhookArgs{})
			require.Equal(t, []string{`"live"`}, closureTickets(closures(siteapi.NewOptEntityID(person))))
			desk.SetCallbackAvailable(false)
			deliver(target, live, http.StatusBadGateway)
			require.Equal(t, []string{`"live"`}, closureTickets(closures(siteapi.NewOptEntityID(person))))
			desk.SetCallbackAvailable(true)
			deliver(target, live, http.StatusNoContent)
			env.PerformEnqueuedJobs(t, jobs.ProcessStoreOrderArgs{}, jobs.EvaluateTriggerArgs{}, jobs.WebhookEventArgs{}, jobs.DeliverWebhookArgs{})
			require.Equal(t, []string{`"live"`}, closureTickets(closures(siteapi.NewOptEntityID(person))))
			require.EqualValues(t, 1, received.Load())
			assert.EqualValues(t, 1, segmentCount())

			assert.Equal(t, &siteapi.EventImportProgress{Started: true, Recorded: 1}, run("closures", false))
			assert.Equal(t, []string{`"old-a"`}, closureTickets(closures(siteapi.NewOptEntityID(historyPerson))))
			assert.Equal(t, &siteapi.EventImportProgress{Started: true, Complete: true, Recorded: 1}, run("replies", false))
			path.StreamID = "closures"
			saved, err := owner.SiteConnectionsGetEventImport(ctx, path)
			require.NoError(t, err)
			assert.Equal(t, siteapi.EventImportProgress{Started: true, Recorded: 1}, saved.Progress)
			desk.InterruptNextHistoryRead()
			assert.Equal(t, &siteapi.EventImportProgress{Started: true, Failed: true, Recorded: 1}, run("closures", false))
			assert.Equal(t, &siteapi.EventImportProgress{Started: true, Complete: true, Recorded: 2, Skipped: 2}, run("closures", false))
			replies, err := owner.SiteConnectionsGetEventImport(ctx, siteapi.SiteConnectionsGetEventImportParams{
				WorkspaceID: workspace, ConnectionID: connection.ID, StreamID: "replies",
			})
			require.NoError(t, err)
			assert.Equal(t, siteapi.EventImportProgress{Started: true, Complete: true, Recorded: 1}, replies.Progress)

			history := closures(siteapi.NewOptEntityID(historyPerson))
			require.ElementsMatch(t, []string{`"old-a"`, `"old-b"`}, closureTickets(history))
			assert.ElementsMatch(t, []string{`"live"`, `"old-a"`, `"old-b"`}, closureTickets(closures(siteapi.OptEntityID{})), "unknown people are omitted")
			assert.Equal(t, history[0].OccurredAt, history[1].OccurredAt)
			currentReception, err := owner.SiteConnectionsGetReception(ctx, siteapi.SiteConnectionsGetReceptionParams{WorkspaceID: workspace, ConnectionID: connection.ID})
			require.NoError(t, err)
			assert.Equal(t, reception.Address, currentReception.Address)
			assert.Equal(t, &siteapi.EventImportProgress{Started: true, Skipped: 1}, run("closures", true))
			assert.Equal(t, &siteapi.EventImportProgress{Started: true, Complete: true, Skipped: 4}, run("closures", false))
			assert.Equal(t, history, closures(siteapi.NewOptEntityID(historyPerson)))
			assert.EqualValues(t, 2, segmentCount())
			env.PerformEnqueuedJobs(t, jobs.EvaluateTriggerArgs{}, jobs.WebhookEventArgs{}, jobs.DeliverWebhookArgs{})
			enrolled, err := owner.SiteEnrollmentsList(ctx, siteapi.SiteEnrollmentsListParams{WorkspaceID: workspace, AutomationID: automationID})
			require.NoError(t, err)
			assert.Equal(t, []siteapi.EntityID{person}, lo.Map(enrolled.Items, func(item siteapi.EnrollmentResource, _ int) siteapi.EntityID {
				return item.ContactID
			}))
			assert.EqualValues(t, 1, received.Load())
			// test writes: the managed receiving address stops accepting deliveries after unsubscribe.
			unsubscribed, err := owner.SiteConnectionsPutTopicSubscription(ctx, &siteapi.SiteTopicSubscriptionChange{Parameters: siteapi.ConnectionSettings{}}, topic)
			require.NoError(t, err)
			assert.Equal(t, siteapi.TopicSubscriptionStateInactive, unsubscribed.State)
			deliver(target, live, http.StatusNotFound)
			after, err := owner.SiteContactConsentsGet(ctx, consents)
			require.NoError(t, err)
			assert.Equal(t, before, after)
		})
	}
}

func supportDeskExecutor(t *testing.T, desk *integrationstest.LifecycleSupportDesk, mode string) testhelper.Option {
	t.Helper()
	if mode == "grpc" {
		return configuredProviderExecution(t, desk)
	}
	return testhelper.WithEmbeddedProvider(desk)
}

func closureTickets(history []siteapi.SiteEventResource) []string {
	return lo.Map(history, func(event siteapi.SiteEventResource, _ int) string {
		return string(event.Properties.Value["ticket"])
	})
}

func assertSupportDeskCatalog(t *testing.T, owner *siteapi.Client, workspace siteapi.EntityID) {
	t.Helper()
	ctx := t.Context()
	catalog, err := owner.SiteConnectionsCatalog(ctx, siteapi.SiteConnectionsCatalogParams{WorkspaceID: workspace})
	require.NoError(t, err)
	source, found := lo.Find(catalog, func(entry siteapi.SiteProviderCatalogEntry) bool {
		return entry.ProviderID == integrationstest.SupportDeskProviderID
	})
	require.True(t, found)
	assert.Equal(t, "Example Support Desk", source.DisplayName)
	assert.Equal(t, siteapi.ProviderSetupAccountSchema, source.Setup)
	assert.Contains(t, source.AccountSchema, `"apiKey"`)
	assert.NotEmpty(t, source.SetupSections)
	require.True(t, source.DataSource.Value.ReceiveEvents.IsSet())
	assert.Contains(t, source.DataSource.Value.ReceiveEvents.Value.SettingsSchema, `"secret"`)
	assert.Equal(t, []string{"ticket-closed", "ticket-resolved", "ticket-private"}, lo.Map(
		source.DataSource.Value.SubscriptionTopics, func(topic siteapi.SiteSubscriptionTopic, _ int) string { return topic.ID },
	))
	assert.ElementsMatch(t, []siteapi.SiteImportStream{
		{ID: "closures", DisplayName: "Ticket closures", SyncModes: []string{"backfill"}, Reader: siteapi.SiteImportStreamReaderEvents},
		{ID: "replies", DisplayName: "Ticket replies", SyncModes: []string{"backfill"}, Reader: siteapi.SiteImportStreamReaderEvents},
	}, source.DataSource.Value.ImportStreams)
}

func supportDeskDelivery(t *testing.T, env *testhelper.TestEnv) func(string, *v1.VerifyCallbackRequest, int) {
	t.Helper()
	ctx := t.Context()
	return func(address string, material *v1.VerifyCallbackRequest, expected int) {
		t.Helper()
		request := httptest.NewRequestWithContext(ctx, material.GetMethod(), address, bytes.NewReader(material.GetBody()))
		for _, header := range material.GetHeaders() {
			for _, value := range header.GetValues() {
				request.Header.Add(header.GetName(), string(value))
			}
		}
		// test writes: drive the public callback with the fixture's signed request.
		require.Equal(t, expected, env.Serve(request).Code)
	}
}
