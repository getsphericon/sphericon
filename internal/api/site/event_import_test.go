package site_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
	"testing"
	"time"

	providerexec "github.com/getsphericon/integrations"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/ent/businesseventdelivery"
	"github.com/getsphericon/sphericon/ent/connectionimportstream"
	"github.com/getsphericon/sphericon/ent/event"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/app"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/webhookendpoints"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/segmentpreview"
	"github.com/getsphericon/sphericon/internal/vocabulary/businesseventprocessing"
	"github.com/getsphericon/sphericon/internal/vocabulary/importstream"
)

// ticketDesk is the support desk with ticket history of TopicDesk's Nia, under topicDeskProvider.
func ticketDesk() (*integrationstest.LifecycleSupportDesk, providerexec.Provider) {
	desk := &integrationstest.LifecycleSupportDesk{PersonEmail: fixtures.ContactTopicDeskNiaEmail}
	provider := desk.Provider()
	provider.Manifest = topicDeskManifest(provider.Manifest)
	return desk, provider
}

// ticketDeskModes are the ways the app reaches the desk's adapter.
func ticketDeskModes(t *testing.T) map[string]func(provider providerexec.Provider) testhelper.Option {
	t.Helper()
	return map[string]func(provider providerexec.Provider) testhelper.Option{
		"embedded": testhelper.WithEmbeddedProvider,
		"remote": func(provider providerexec.Provider) testhelper.Option {
			return testhelper.ConfiguredProviderExecution(t, provider)
		},
	}
}

// sentWebhook is one request TopicDesk's Webhook endpoint got: its path and what its payload says.
type sentWebhook struct {
	Path string `json:"-"`
	Type string `json:"type"`
	Data struct {
		ContactID  string         `json:"contactId"`
		Properties map[string]any `json:"properties"`
	} `json:"data"`
}

// closureReceiver answers TopicDesk's Webhook endpoint and keeps what it is sent.
func closureReceiver(t *testing.T) (option testhelper.Option, sent func() []sentWebhook) {
	t.Helper()
	var mu sync.Mutex
	var received []sentWebhook
	receiver := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sent := sentWebhook{Path: r.URL.Path}
		assert.NoError(t, json.NewDecoder(r.Body).Decode(&sent))
		mu.Lock()
		received = append(received, sent)
		mu.Unlock()
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(receiver.Close)
	return testhelper.WithWebhookReceiver(receiver.URL), func() []sentWebhook {
		mu.Lock()
		defer mu.Unlock()
		return slices.Clone(received)
	}
}

// workClosures works all that follows from a ticket closure: its processing, the Automation it starts and
// the Webhooks it is told by.
func workClosures(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	env.PerformEnqueuedJobs(t, connections.StreamReadArgs{}, jobs.ProcessBusinessEventDeliveryArgs{},
		jobs.EvaluateTriggerArgs{}, jobs.WebhookEventArgs{}, webhookendpoints.DeliverArgs{})
}

// recordedClosures are the tickets of the closures recorded in TopicDesk, by the Contact they are of.
func recordedClosures(t *testing.T, env *testhelper.TestEnv) map[any][]int64 {
	t.Helper()
	recorded, err := env.Unscoped.Event.Query().Where(event.WorkspaceID(fixtures.TopicDeskID), event.Action("Ticket Closed")).All(t.Context())
	require.NoError(t, err)
	return lo.MapValues(lo.GroupBy(recorded, func(row *ent.Event) any { return row.Properties["ticket"] }),
		func(rows []*ent.Event, _ any) []int64 {
			return lo.Map(rows, func(row *ent.Event, _ int) int64 { return lo.FromPtr(row.ContactID) })
		})
}

func closureTickets(history []siteapi.SiteEventResource) []string {
	return lo.Map(history, func(event siteapi.SiteEventResource, _ int) string {
		return string(event.Properties.Value["ticket"])
	})
}

func TestTicketClosureDeliveriesAreVerifiedByTheSecretOfTheirAddress(t *testing.T) {
	const pending = businesseventprocessing.Pending
	for name, tt := range map[string]struct {
		key, secret string
		status      int
		recorded    []businesseventprocessing.State
	}{
		"the secret the service made":                {"topic-desk-confirmed-closed", topicDeskSecret, http.StatusNoContent, []businesseventprocessing.State{pending}},
		"the secret of the other topic's address":    {"topic-desk-confirmed-resolved", "madeSecretOfTheService02", http.StatusNoContent, []businesseventprocessing.State{pending}},
		"the secret a Member entered":                {"topic-desk-entered-closed", "entered-secret", http.StatusNoContent, []businesseventprocessing.State{pending}},
		"a subscription whose last change failed":    {"topic-desk-failed-closed", topicDeskSecret, http.StatusNoContent, []businesseventprocessing.State{pending}},
		"a removal that got no answer":               {"topic-desk-leaving-closed", topicDeskSecret, http.StatusNoContent, []businesseventprocessing.State{pending}},
		"another secret":                             {"topic-desk-confirmed-closed", "another-secret", http.StatusForbidden, []businesseventprocessing.State{}},
		"an address of a subscription no longer had": {"topic-desk-removed-closed", topicDeskSecret, http.StatusNotFound, []businesseventprocessing.State{}},
	} {
		t.Run(name, func(t *testing.T) {
			env := setupTopicDesk(t, newTopicDesk())
			closure := integrationstest.SupportDeskClosure(tt.secret, "closure-1", "user:desk-nia", "7")

			// test writes: the delivery is the operation under test.
			reply := env.Serve(topicDeskRequest(t.Context(), topicDeskAddress+tt.key, closure))

			assert.Equal(t, tt.status, reply.Code)
			deliveries, err := env.Unscoped.BusinessEventDelivery.Query().Where(businesseventdelivery.WorkspaceID(fixtures.TopicDeskID)).All(t.Context())
			require.NoError(t, err)
			states := lo.Map(deliveries, func(row *ent.BusinessEventDelivery, _ int) businesseventprocessing.State { return row.ProcessingState })
			assert.Equal(t, tt.recorded, states)
		})
	}
}

// A closure delivered now starts the Automation and is told to the Webhook endpoint.
func TestADeliveredTicketClosureStartsItsAutomationAndWebhook(t *testing.T) {
	for name, execution := range ticketDeskModes(t) {
		t.Run(name, func(t *testing.T) {
			_, provider := ticketDesk()
			receiver, received := closureReceiver(t)
			env := testhelper.SetupAtFixturesNow(t, execution(provider), receiver)
			closure := integrationstest.SupportDeskClosure(topicDeskSecret, "closure-1", "user:desk-nia", "7")

			// test writes: the delivery is the operation under test.
			reply := env.Serve(topicDeskRequest(t.Context(), topicDeskAddress+"topic-desk-confirmed-closed", closure))
			workClosures(t, env)

			assert.Equal(t, http.StatusNoContent, reply.Code)
			recorded := recordedClosures(t, env)
			assert.Equal(t, map[any][]int64{"7": {fixtures.ContactTopicDeskNiaID}}, recorded)
			delivery, err := env.Unscoped.BusinessEventDelivery.Query().Where(businesseventdelivery.WorkspaceID(fixtures.TopicDeskID)).Only(t.Context())
			require.NoError(t, err)
			assert.Equal(t, businesseventprocessing.Applied, delivery.ProcessingState)
			run, err := env.Unscoped.AutomationRun.Query().Where(automationrun.AutomationID(fixtures.AutomationTopicDeskClosureID)).Only(t.Context())
			require.NoError(t, err)
			assert.Equal(t, int64(fixtures.ContactTopicDeskNiaID), run.ContactID)
			sent := received()
			closed := sentWebhook{Path: "/ticket-closures", Type: "Ticket Closed"}
			closed.Data.ContactID, closed.Data.Properties = testhelper.ID(fixtures.ContactTopicDeskNiaID), map[string]any{"ticket": "7"}
			assert.Equal(t, []sentWebhook{closed}, sent)
		})
	}
}

// The service sends again what gets a server error, so a delivery the adapter could not verify is not lost.
func TestATicketClosureTheAdapterCannotVerifyIsAskedForAgain(t *testing.T) {
	for name, execution := range ticketDeskModes(t) {
		t.Run(name, func(t *testing.T) {
			desk, provider := ticketDesk()
			desk.SetCallbackAvailable(false)
			env := testhelper.SetupAtFixturesNow(t, execution(provider))
			closure := integrationstest.SupportDeskClosure(topicDeskSecret, "closure-1", "user:desk-nia", "7")

			// test writes: the delivery is the operation under test.
			reply := env.Serve(topicDeskRequest(t.Context(), topicDeskAddress+"topic-desk-confirmed-closed", closure))

			assert.Equal(t, http.StatusBadGateway, reply.Code)
			deliveries, err := env.Unscoped.BusinessEventDelivery.Query().Where(businesseventdelivery.WorkspaceID(fixtures.TopicDeskID)).All(t.Context())
			require.NoError(t, err)
			assert.Empty(t, deliveries)
		})
	}
}

// Imported history is recorded with its own time and starts nothing: no Automation, no Webhook. People the
// Workspace does not know are left out.
func TestSiteImportedTicketHistoryStartsNothing(t *testing.T) {
	for name, execution := range ticketDeskModes(t) {
		t.Run(name, func(t *testing.T) {
			_, provider := ticketDesk()
			receiver, received := closureReceiver(t)
			env := testhelper.SetupAtFixturesNow(t, execution(provider), receiver)
			ivy := env.SiteActor(t, fixtures.TopicDeskOwnerEmail)
			params := siteapi.SiteStreamImportsStartParams{
				WorkspaceID: eid(fixtures.TopicDeskID), ConnectionID: eid(fixtures.ConnectionTopicDeskFreshID), StreamID: "closures",
			}

			// test writes: the import is the operation under test.
			started, err := ivy.SiteStreamImportsStart(t.Context(), params)
			workClosures(t, env)

			require.NoError(t, err)
			assert.Equal(t, siteapi.StreamImportStateRunning, started.State)
			stream, err := env.Unscoped.ConnectionImportStream.Query().Where(connectionimportstream.ConnectionID(fixtures.ConnectionTopicDeskFreshID)).Only(t.Context())
			require.NoError(t, err)
			assert.Equal(t, importstream.Complete, stream.ImportState)
			assert.Equal(t, int64(2), stream.Progress.Created)
			assert.Equal(t, int64(2), stream.Progress.Skipped)
			recorded := recordedClosures(t, env)
			assert.Equal(t, map[any][]int64{"old-a": {fixtures.ContactTopicDeskNiaID}, "old-b": {fixtures.ContactTopicDeskNiaID}}, recorded)
			runs, err := env.Unscoped.AutomationRun.Query().Where(automationrun.AutomationID(fixtures.AutomationTopicDeskClosureID)).All(t.Context())
			require.NoError(t, err)
			assert.Empty(t, runs)
			sent := received()
			assert.Empty(t, sent)
		})
	}
}

// A stream is imported on its own: the replies are recorded, no closure is, and the address the service delivers
// to stays the one it was given.
func TestSiteImportOfTheRepliesRecordsThemAndKeepsTheReceptionAddress(t *testing.T) {
	for name, execution := range ticketDeskModes(t) {
		t.Run(name, func(t *testing.T) {
			_, provider := ticketDesk()
			env := testhelper.SetupAtFixturesNow(t, execution(provider))
			ivy := env.SiteActor(t, fixtures.TopicDeskOwnerEmail)
			params := siteapi.SiteStreamImportsStartParams{
				WorkspaceID: eid(fixtures.TopicDeskID), ConnectionID: eid(fixtures.ConnectionTopicDeskSignedID), StreamID: "replies",
			}

			// test writes: the import is the operation under test.
			_, err := ivy.SiteStreamImportsStart(t.Context(), params)
			workClosures(t, env)

			require.NoError(t, err)
			stream, err := env.Unscoped.ConnectionImportStream.Query().Where(connectionimportstream.ConnectionID(fixtures.ConnectionTopicDeskSignedID)).Only(t.Context())
			require.NoError(t, err)
			assert.Equal(t, importstream.Complete, stream.ImportState)
			assert.Equal(t, int64(1), stream.Progress.Created)
			assert.Equal(t, int64(0), stream.Progress.Skipped)
			reply, err := env.Unscoped.Event.Query().Where(event.WorkspaceID(fixtures.TopicDeskID), event.Action("Ticket Replied")).Only(t.Context())
			require.NoError(t, err)
			assert.Equal(t, "reply-a", reply.Properties["ticket"])
			assert.Equal(t, int64(fixtures.ContactTopicDeskNiaID), lo.FromPtr(reply.ContactID))
			assert.Equal(t, time.Date(2024, time.December, 1, 12, 34, 56, 0, time.UTC), reply.OccurredAt.UTC())
			closures := recordedClosures(t, env)
			assert.Empty(t, closures)
			connection, err := env.Unscoped.Connection.Get(t.Context(), fixtures.ConnectionTopicDeskSignedID)
			require.NoError(t, err)
			assert.Equal(t, "topic-desk-signed", connection.ReceptionKey)
		})
	}
}

// A Segment over an Event counts the Contacts whose Events were imported, as it does those delivered.
func TestSiteImportedTicketClosuresCountInASegment(t *testing.T) {
	_, provider := ticketDesk()
	env := testhelper.SetupAtFixturesNow(t, testhelper.WithEmbeddedProvider(provider))
	ivy := env.SiteActor(t, fixtures.TopicDeskOwnerEmail)
	params := siteapi.SiteStreamImportsStartParams{
		WorkspaceID: eid(fixtures.TopicDeskID), ConnectionID: eid(fixtures.ConnectionTopicDeskFreshID), StreamID: "closures",
	}
	closedATicket := testhelper.SegmentCondition(t, `{"kind":"group","combinator":"and","entries":[
		{"kind":"event","selection":{"kind":"customer","action":"Ticket Closed"},"operator":"atLeast","times":1}
	]}`)

	// test writes: the import is the operation under test.
	_, err := ivy.SiteStreamImportsStart(t.Context(), params)
	workClosures(t, env)

	require.NoError(t, err)
	preview := testhelper.Module[*segmentpreview.UseCase](env)
	counts, err := preview.Run(t.Context(), env.DB.Scoped(fixtures.TopicDeskID), segmentpreview.Input{Condition: &closedATicket, Sample: 10})
	require.NoError(t, err)
	matched := lo.Map(counts.Contacts, func(contact *ent.Contact, _ int) int64 { return contact.ID })
	assert.Equal(t, []int64{fixtures.ContactTopicDeskNiaID}, matched)
}

func TestSiteCatalogDescribesTheTopicsAndStreamsOfADataSource(t *testing.T) {
	_, provider := ticketDesk()
	env := testhelper.Setup(t, testhelper.WithEmbeddedProvider(provider))
	ivy := env.SiteActor(t, fixtures.TopicDeskOwnerEmail)
	params := siteapi.SiteConnectionsCatalogParams{WorkspaceID: eid(fixtures.TopicDeskID)}

	catalog, err := ivy.SiteConnectionsCatalog(t.Context(), params)

	require.NoError(t, err)
	desk, found := lo.Find(catalog, func(entry siteapi.SiteProviderCatalogEntry) bool { return entry.ProviderID == topicDeskProvider })
	require.True(t, found)
	assert.Equal(t, "Example Support Desk", desk.DisplayName)
	assert.Equal(t, siteapi.ProviderSetupAccountSchema, desk.Setup)
	assert.Contains(t, desk.AccountSchema, `"apiKey"`)
	sections := lo.Map(desk.SetupSections, func(section siteapi.SiteProviderSetupSection, _ int) string { return section.Title })
	assert.Equal(t, []string{"Ticket notifications"}, sections)
	assert.Contains(t, desk.DataSource.Value.ReceiveEvents.Value.SettingsSchema, `"secret"`)
	topics := lo.Map(desk.DataSource.Value.SubscriptionTopics, func(topic siteapi.SiteSubscriptionTopic, _ int) string { return topic.ID })
	assert.Equal(t, []string{"closed", "resolved", "private"}, topics)
	assert.Equal(t, []siteapi.SiteImportStream{
		{ID: "closures", DisplayName: "Ticket closures", SyncModes: []string{"backfill"}, Reader: siteapi.SiteImportStreamReaderEvents},
		{ID: "replies", DisplayName: "Ticket replies", SyncModes: []string{"backfill"}, Reader: siteapi.SiteImportStreamReaderEvents},
	}, desk.DataSource.Value.ImportStreams)
}

// The operator's rotation: re-encrypt under the rotated keyset, retire the old key, restart. Deliveries are
// still verified, by the secret the service made and by the one a Member entered.
func TestTicketClosuresAreVerifiedAfterAKeyRotation(t *testing.T) {
	for name, tt := range map[string]struct{ key, secret string }{
		"the secret the service made": {"topic-desk-confirmed-closed", topicDeskSecret},
		"the secret a Member entered": {"topic-desk-entered-closed", "entered-secret"},
	} {
		t.Run(name, func(t *testing.T) {
			database := testhelper.RealDBURL(t)
			provider := testhelper.WithEmbeddedProvider(newTopicDesk().Provider())
			retired := rotateEncryptionKey(t, testhelper.Setup(t, provider, testhelper.CommittedOn(database)))
			env := testhelper.Setup(t, provider, testhelper.CommittedOn(database),
				testhelper.WithConfig(func(cfg *config.Config) { cfg.EncryptionKey = retired }))
			closure := integrationstest.SupportDeskClosure(tt.secret, "closure-1", "user:desk-nia", "7")

			// test writes: the delivery is the operation under test.
			reply := env.Serve(topicDeskRequest(t.Context(), topicDeskAddress+tt.key, closure))

			assert.Equal(t, http.StatusNoContent, reply.Code)
		})
	}
}

// rotateEncryptionKey re-encrypts the stored secrets under a new key and returns the keyset with the old one
// retired.
func rotateEncryptionKey(t *testing.T, env *testhelper.TestEnv) string {
	t.Helper()
	cfg, err := config.Load(config.EnvTest)
	require.NoError(t, err)
	rotated, err := secrets.Rotate(cfg.EncryptionKey)
	require.NoError(t, err)
	cipher, err := secrets.NewCipher(rotated)
	require.NoError(t, err)
	// test writes: a sequence under test: the rotation comes before the delivery it must not break.
	_, err = cipher.Reencrypt(t.Context(), app.SecretSweeps(env.DB, env.Unscoped)...)
	require.NoError(t, err)
	retired, err := secrets.Retire(rotated)
	require.NoError(t, err)
	return retired
}
