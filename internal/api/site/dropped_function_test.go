package site_test

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"testing"
	"time"

	providerexec "github.com/getsphericon/integrations"
	integrationexecutor "github.com/getsphericon/integrations/executor"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/go-faster/jx"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// releasedDesk is the support desk that also sends email, as one release of its adapter declares it:
// change is what that release does to the manifest.
type releasedDesk struct {
	*hookedDesk

	mail   *integrationstest.Email
	change func(*v1.DataSourceDefinition)
	// windows are where each read of a period's changes started, across releases.
	windows *[]string
}

func (d releasedDesk) Provider() providerexec.Provider {
	provider := d.hookedDesk.Provider()
	provider.Manifest = d.Manifest()
	provider.Connection, provider.Email, provider.ImportStreams = d, d, d
	return provider
}

func (d releasedDesk) ReadImportPage(ctx context.Context, req *v1.ReadImportPageRequest) (*v1.ReadImportPageResponse, error) {
	if window := req.GetWindow(); window.GetUpdatedFrom() != "" {
		*d.windows = append(*d.windows, window.GetUpdatedFrom())
	}
	return d.hookedDesk.ReadImportPage(ctx, req)
}

func (d releasedDesk) Manifest() *v1.ProviderManifest {
	manifest := d.hookedDesk.Manifest()
	mail := d.mail.Manifest()
	manifest.Capabilities, manifest.UseSchemasJson = mail.GetCapabilities(), mail.GetUseSchemasJson()
	if d.change != nil {
		d.change(manifest.GetDataSource())
	}
	return manifest
}

func (d releasedDesk) CheckConnection(ctx context.Context, req *v1.CheckConnectionRequest) (*v1.CheckConnectionResponse, error) {
	report, err := d.hookedDesk.CheckConnection(ctx, req)
	if err == nil && report.GetAccess() == v1.CheckState_CHECK_STATE_AVAILABLE {
		report.Features = []*v1.FeatureCheck{{Capability: v1.Capability_CAPABILITY_EMAIL_SEND, Availability: v1.CheckState_CHECK_STATE_AVAILABLE}}
	}
	return report, err
}

func (d releasedDesk) SendEmail(ctx context.Context, req *v1.SendEmailRequest) (*v1.SendEmailResponse, error) {
	return d.mail.SendEmail(ctx, req)
}

// drops is a release that offers neither the stream nor the topic.
func drops(stream, topic string) func(*v1.DataSourceDefinition) {
	return func(source *v1.DataSourceDefinition) {
		source.ImportStreams = slices.DeleteFunc(source.GetImportStreams(), func(s *v1.ImportStream) bool { return s.GetId() == stream })
		source.SubscriptionTopics = slices.DeleteFunc(source.GetSubscriptionTopics(), func(s *v1.SubscriptionTopic) bool { return s.GetId() == topic })
	}
}

// deskReleases is one account of the desk, with a default sender, two subscriptions and two
// configured streams, over an Instance whose adapter a test replaces.
type deskReleases struct {
	*deskImport

	release func(change func(*v1.DataSourceDefinition))
	mail    *integrationstest.Email
	windows *[]string
}

func setupDeskReleases(t *testing.T, execution string, first func(*v1.DataSourceDefinition), opts ...testhelper.Option) *deskReleases {
	t.Helper()
	desk := &hookedDesk{LifecycleSupportDesk: &integrationstest.LifecycleSupportDesk{PersonEmail: fixtures.ContactAliceEmail}}
	mail := integrationstest.NewEmail(integrationstest.SupportDeskProviderID,
		`{"type":"object","required":["mailbox"],"x-identity":["mailbox"],"x-sender-name":"byline","properties":{"mailbox":{"type":"string"},"byline":{"type":"string"}}}`, false)
	cache := filepath.Join(t.TempDir(), "catalog.json")
	windows := &[]string{}
	start := func(change func(*v1.DataSourceDefinition)) *providerexecutor.Router {
		t.Helper()
		registry := integrationexecutor.NewRegistry()
		require.NoError(t, registry.Register(releasedDesk{hookedDesk: desk, mail: mail, change: change, windows: windows}.Provider()))
		return releasedRouter(t, registry, execution, integrationstest.SupportDeskProviderID, cache)
	}
	active := &switchingRouter{start(first)}
	env := testhelper.Setup(t, append([]testhelper.Option{
		testhelper.WithProviderExecutor(active), testhelper.WorkspaceMailThroughExecutor(), supportDeskJourneyFixtures(),
	}, opts...)...)
	d := &deskReleases{
		deskImport: &deskImport{env: env, desk: desk, owner: env.SiteActor(t, fixtures.OwnerJohnEmail), workspace: acme()},
		mail:       mail,
		windows:    windows,
		release:    func(change func(*v1.DataSourceDefinition)) { active.Router = start(change) },
	}
	input := firstSenderOf(integrationstest.SupportDeskProviderID, siteapi.IntegrationChannelEmail,
		siteapi.SiteSenderValues{"mailbox": "news@mail.acme.com", "byline": "Acme Gazette"})
	input.Value.IsDefault = siteapi.NewOptBool(true)
	// test writes: authorize the desk whose functions a release drops.
	account, err := d.owner.SiteConnectionsCreate(t.Context(), &siteapi.SiteCreateConnectionInput{
		ProviderID: integrationstest.SupportDeskProviderID, Name: "Support desk", Authorization: siteapi.ConnectionSettings{"apiKey": "desk-key"},
		Sender: input,
	}, siteapi.SiteConnectionsCreateParams{WorkspaceID: d.workspace})
	require.NoError(t, err)
	d.connection = account.ID
	// test writes: subscribing asks for the reception's verification settings.
	_, err = d.owner.SiteConnectionsPutReception(t.Context(),
		&siteapi.SiteReceptionInput{Settings: siteapi.ConnectionSettings{"secret": subscriptionReceptionSecret}, ConsentQuestions: siteapi.ConnectionSettings{}},
		siteapi.SiteConnectionsPutReceptionParams{WorkspaceID: d.workspace, ConnectionID: d.connection})
	require.NoError(t, err)
	for topic, parameters := range map[string]siteapi.ConnectionSettings{"ticket-closed": {"queue": "general"}, "ticket-resolved": {}} {
		// test writes: the subscriptions of which a release drops one.
		set, err := d.subscribe(t.Context(), topic, parameters)
		require.NoError(t, err)
		require.Equal(t, siteapi.TopicSubscriptionStateActive, set.State)
	}
	for _, stream := range []string{"closures", "replies"} {
		// test writes: the streams of which a release drops one.
		saveStreamImport(t, d.owner, d.streamAt(stream), &siteapi.SetStreamImportInput{SyncMode: "backfill", Parameters: siteapi.ImportStreamParameters{}})
	}
	return d
}

func (d *deskReleases) streamAt(stream string) streamImportAt {
	return streamImportAt{WorkspaceID: d.workspace, ConnectionID: d.connection, StreamID: stream}
}

func (d *deskReleases) subscribe(ctx context.Context, topic string, parameters siteapi.ConnectionSettings) (*siteapi.SiteTopicSubscription, error) {
	// test writes: subscribing is the operation under test: callers assert its refusal or the deliveries it takes
	return d.owner.SiteConnectionsPutTopicSubscription(ctx, &siteapi.SiteTopicSubscriptionChange{Active: true, Parameters: parameters},
		siteapi.SiteConnectionsPutTopicSubscriptionParams{WorkspaceID: d.workspace, ConnectionID: d.connection, TopicID: topic})
}

// deliver is a signed delivery of the topic to the address the desk registered for it.
func (d *deskReleases) deliver(t *testing.T, topic, id string) int {
	t.Helper()
	target, signed := d.desk.Registration(topic, id, "user:export-subject", "7")
	require.NotEmpty(t, target, "the desk holds a registration of %s", topic)
	request := httptest.NewRequestWithContext(t.Context(), signed.GetMethod(), target, bytes.NewReader(signed.GetBody()))
	for _, header := range signed.GetHeaders() {
		for _, value := range header.GetValues() {
			request.Header.Add(header.GetName(), string(value))
		}
	}
	return d.env.Serve(request).Code
}

// send is a transactional email through the desk's sender, the Workspace's default.
func (d *deskReleases) send(t *testing.T) {
	t.Helper()
	// test writes: observe what goes out of the account.
	sent, err := d.env.ExternalScoped(t, apitokens.ScopeEmailsSend).EmailsSend(t.Context(), &externalapi.SendTransactionalEmailInput{
		TemplateID: testhelper.EID[externalapi.EntityID](fixtures.TemplateWithVariablesID), Destination: "reader@example.com",
		Variables: externalapi.NewOptJSONObject(externalapi.JSONObject{"name": jx.Raw(`"Ada"`)}),
	}, externalapi.EmailsSendParams{})
	require.NoError(t, err)
	assert.Equal(t, externalapi.MessageDeliveryStateSent, sent.DeliveryState)
	assertJourneyMessage(t, d.mail.Sends(), "reader@example.com", "Hello Ada")
}

// sweep is the periodic sweep of the running imports and the work it queues.
func (d *deskReleases) sweep(t *testing.T) {
	t.Helper()
	d.env.EnqueueJob(t, jobs.SweepStreamImportsArgs{})
	d.env.PerformEnqueuedJobs(t, jobs.SweepStreamImportsArgs{}, connections.StreamReadArgs{})
}

// deskNames are the names the desk's manifest gives what a test drops.
var deskNames = map[string]string{"closures": "Ticket closures", "replies": "Ticket replies", "ticket-closed": "Ticket closed"}

// stoppedFunction is what of a Needs attention item a test compares.
type stoppedFunction struct {
	Kind       siteapi.AttentionKind
	Severity   siteapi.AttentionSeverity
	Connection siteapi.EntityID
	Stream     string
	StreamName string
	Topic      string
	TopicName  string
}

// items are the items about the account.
func (d *deskReleases) items(t *testing.T) []stoppedFunction {
	t.Helper()
	return lo.FilterMap(attentionOf(t, d.owner, d.workspace), func(i siteapi.SiteAttentionItem, _ int) (stoppedFunction, bool) {
		subject, ok := i.Subject.Value.OneOf.GetSiteAttentionConnectionSubject()
		return stoppedFunction{i.Kind, i.Severity, subject.ID, i.StreamID.Or(""), i.StreamName.Or(""), i.TopicID.Or(""), i.TopicName.Or("")}, ok && subject.ID == d.connection
	})
}

func (d *deskReleases) stoppedStream(stream string) stoppedFunction {
	return stoppedFunction{Kind: siteapi.AttentionKindConnectionImportStreamNotOffered, Severity: siteapi.AttentionSeverityNotice, Connection: d.connection, Stream: stream, StreamName: deskNames[stream]}
}

func (d *deskReleases) stoppedTopic(topic string) stoppedFunction {
	return stoppedFunction{Kind: siteapi.AttentionKindConnectionTopicNotOffered, Severity: siteapi.AttentionSeverityNotice, Connection: d.connection, Topic: topic, TopicName: deskNames[topic]}
}

// assertAccountKeptItsStanding holds the account to no standing of its own and its Provider to
// available.
func (d *deskReleases) assertAccountKeptItsStanding(t *testing.T) {
	t.Helper()
	account, err := d.owner.SiteConnectionsGet(t.Context(), siteapi.SiteConnectionsGetParams{WorkspaceID: d.workspace, ConnectionID: d.connection})
	require.NoError(t, err)
	assertSettingsFault(t, "", account.Standing)
	catalog, err := d.owner.SiteConnectionsCatalog(t.Context(), siteapi.SiteConnectionsCatalogParams{WorkspaceID: d.workspace})
	require.NoError(t, err)
	entry, found := lo.Find(catalog, func(e siteapi.SiteProviderCatalogEntry) bool {
		return e.ProviderID == integrationstest.SupportDeskProviderID
	})
	require.True(t, found)
	assert.Equal(t, siteapi.ProviderSetupAccountSchema, entry.Setup)
}

func inBothExecutions(t *testing.T, test func(t *testing.T, execution string)) {
	t.Helper()
	for _, execution := range []string{providerexecutor.Embedded, "remote"} {
		t.Run(execution, func(t *testing.T) { test(t, execution) })
	}
}

// A release that drops a stream and a topic stops each alone: a running import ends its run at once,
// the account keeps sending and receiving, and both go on when a release offers them again (ADR 0349).
func TestADroppedStreamAndTopicStopAlone(t *testing.T) {
	inBothExecutions(t, func(t *testing.T, execution string) {
		t.Helper()
		d := setupDeskReleases(t, execution, nil)
		ctx := t.Context()
		d.desk.betweenPages = func() error { return errors.New("support desk history is temporarily unavailable") }
		_, err := d.start(ctx, d.owner)
		require.NoError(t, err)
		d.work(t)
		oneRead := readStreamImport(t, d.owner, d.streamAt("closures")).Progress
		require.EqualValues(t, 1, oneRead.Created)
		before := d.items(t)
		require.Empty(t, before)

		d.desk.betweenPages = nil
		d.release(drops("closures", "ticket-closed"))
		d.env.RunScheduledJobs(t, connections.StreamReadArgs{})
		d.work(t)

		items := d.items(t)
		assert.ElementsMatch(t, []stoppedFunction{d.stoppedStream("closures"), d.stoppedTopic("ticket-closed")}, items)
		report, err := d.env.ExternalScoped(t, apitokens.ScopeAttentionRead).AttentionGet(ctx)
		require.NoError(t, err)
		named := lo.FilterMap(report.Items, func(i externalapi.AttentionItem, _ int) (string, bool) {
			return i.StreamID.Or("") + i.TopicID.Or("") + ": " + i.StreamName.Or("") + i.TopicName.Or(""), i.StreamID.Set || i.TopicID.Set
		})
		assert.ElementsMatch(t, []string{"closures: Ticket closures", "ticket-closed: Ticket closed"}, named)
		d.assertAccountKeptItsStanding(t)
		d.send(t)
		taken := d.deliver(t, "ticket-resolved", "resolved-1")
		assert.Equal(t, http.StatusNoContent, taken)

		ended := importRun(siteapi.SyncRunStateFailed, oneRead).because(siteapi.SyncRunErrorCodeStreamUnsupported, siteapi.SyncRunActionWait)
		stoppedRuns := syncRuns(t, d.owner, d.streamAt("closures"))
		assert.Equal(t, []ran{ended}, ranOf(stoppedRuns))
		stopped := readStreamImport(t, d.owner, d.streamAt("closures"))
		assert.Equal(t, siteapi.StreamImportStatePaused, stopped.State)
		assert.Equal(t, oneRead, stopped.Progress)

		_, err = d.start(ctx, d.owner)
		refused := testhelper.SiteMessage(testhelper.SiteRefusal(t, err, http.StatusConflict))
		assert.Contains(t, refused, "no longer offers")
		_, err = d.resume(ctx, d.owner)
		resumed := testhelper.SiteMessage(testhelper.SiteRefusal(t, err, http.StatusConflict))
		assert.Contains(t, resumed, "no longer offers")
		// test writes: the external API's refusal of the start is the operation under test
		_, err = d.env.ExternalScoped(t, apitokens.Scopes...).StreamImportsStart(ctx,
			externalapi.StreamImportsStartParams{ConnectionID: externalapi.EntityID(d.connection), StreamID: "closures"})
		started := testhelper.ExternalRefusal(t, err, http.StatusConflict).Detail.Or("")
		assert.Contains(t, started, "no longer offers")
		_, err = d.subscribe(ctx, "ticket-closed", siteapi.ConnectionSettings{"queue": "general"})
		subscribed := testhelper.SiteMessage(testhelper.SiteRefusal(t, err, http.StatusConflict))
		assert.Contains(t, subscribed, "no longer offers")
		d.sweep(t)
		swept := syncRuns(t, d.owner, d.streamAt("closures"))
		assert.Equal(t, []ran{ended}, ranOf(swept), "the schedule reads nothing of it")

		d.release(nil)
		offered := d.items(t)
		assert.Empty(t, offered)
		d.sweep(t)

		done := readStreamImport(t, d.owner, d.streamAt("closures"))
		assert.Equal(t, siteapi.StreamImportStateComplete, done.State)
		finished := syncRuns(t, d.owner, d.streamAt("closures"))
		assert.Equal(t, []ran{importRun(siteapi.SyncRunStateSucceeded, done.Progress)}, ranOf(finished))
		d.assertRecordedOnce(t)
		kept := d.deliver(t, "ticket-closed", "closed-1")
		assert.Equal(t, http.StatusNoContent, kept, "the registration the desk kept")
	})
}

// A sync mode a release no longer has stops that stream alone, and it goes on once offered again.
func TestASyncModeNoLongerOfferedStopsItsStreamAlone(t *testing.T) {
	inBothExecutions(t, func(t *testing.T, execution string) {
		t.Helper()
		d := setupDeskReleases(t, execution, nil)
		ctx := t.Context()
		_, err := d.start(ctx, d.owner)
		require.NoError(t, err)

		d.release(func(source *v1.DataSourceDefinition) {
			for _, stream := range source.GetImportStreams() {
				if stream.GetId() == "closures" {
					stream.SyncModes = []string{"all"}
				}
			}
		})
		d.work(t)

		items := d.items(t)
		assert.Equal(t, []stoppedFunction{d.stoppedStream("closures")}, items)
		d.assertAccountKeptItsStanding(t)
		rejected := importRun(siteapi.SyncRunStateFailed, siteapi.StreamImportProgress{}).because(siteapi.SyncRunErrorCodeSettingsRejected, siteapi.SyncRunActionRetry)
		runs := syncRuns(t, d.owner, d.streamAt("closures"))
		assert.Equal(t, []ran{rejected}, ranOf(runs))
		other := runStreamImport(t, d.env, d.owner, d.streamAt("replies"))
		assert.Equal(t, siteapi.StreamImportStateComplete, other.State)

		d.release(nil)
		d.sweep(t)

		offered := d.items(t)
		assert.Empty(t, offered)
		done := readStreamImport(t, d.owner, d.streamAt("closures"))
		assert.Equal(t, siteapi.StreamImportStateComplete, done.State)
	})
}

// The subscription of a dropped topic can be removed, though no adapter can end it at the service:
// what still arrives for it is refused, and it no longer keeps the account from being deleted.
func TestTheSubscriptionOfADroppedTopicCanBeRemoved(t *testing.T) {
	inBothExecutions(t, func(t *testing.T, execution string) {
		t.Helper()
		d := setupDeskReleases(t, execution, nil)
		ctx := t.Context()
		at := siteapi.SiteConnectionsListTopicSubscriptionsParams{WorkspaceID: d.workspace, ConnectionID: d.connection}
		target, signed := d.desk.Registration("ticket-closed", "closed-1", "user:export-subject", "7")
		require.NotEmpty(t, target)
		d.release(drops("closures", "ticket-closed"))

		listed, err := d.owner.SiteConnectionsListTopicSubscriptions(ctx, at)
		require.NoError(t, err)
		offered := lo.SliceToMap(listed, func(s siteapi.SiteTopicSubscription) (string, bool) { return s.ID, s.Offered })
		assert.Equal(t, map[string]bool{"ticket-closed": false, "ticket-private": true, "ticket-resolved": true}, offered)
		names := lo.SliceToMap(listed, func(s siteapi.SiteTopicSubscription) (string, string) { return s.ID, s.DisplayName })
		assert.Equal(t, "Ticket closed", names["ticket-closed"], "the name the manifest last gave")

		removed, err := d.owner.SiteConnectionsPutTopicSubscription(ctx, &siteapi.SiteTopicSubscriptionChange{Parameters: siteapi.ConnectionSettings{}},
			siteapi.SiteConnectionsPutTopicSubscriptionParams{WorkspaceID: d.workspace, ConnectionID: d.connection, TopicID: "ticket-closed"})
		require.NoError(t, err)
		assert.Equal(t, siteapi.TopicSubscriptionStateInactive, removed.State)
		assert.Equal(t, "Ticket closed", removed.DisplayName)

		left, err := d.owner.SiteConnectionsListTopicSubscriptions(ctx, at)
		require.NoError(t, err)
		ids := lo.Map(left, func(s siteapi.SiteTopicSubscription, _ int) string { return s.ID })
		assert.ElementsMatch(t, []string{"ticket-private", "ticket-resolved"}, ids)
		items := d.items(t)
		assert.Equal(t, []stoppedFunction{d.stoppedStream("closures")}, items)
		request := httptest.NewRequestWithContext(ctx, signed.GetMethod(), target, bytes.NewReader(signed.GetBody()))
		for _, header := range signed.GetHeaders() {
			for _, value := range header.GetValues() {
				request.Header.Add(header.GetName(), string(value))
			}
		}
		refused := d.env.Serve(request).Code
		assert.Equal(t, http.StatusNotFound, refused)
	})
}

// Parameters a topic no longer accepts stop nothing: the service holds the registration it made, and
// only the next change asks for values the topic takes.
func TestParametersATopicNoLongerAcceptsStopNothing(t *testing.T) {
	inBothExecutions(t, func(t *testing.T, execution string) {
		t.Helper()
		d := setupDeskReleases(t, execution, nil)

		d.release(func(source *v1.DataSourceDefinition) {
			for _, topic := range source.GetSubscriptionTopics() {
				if topic.GetId() == "ticket-closed" {
					topic.ParametersSchemaJson = `{"type":"object","additionalProperties":false,"properties":{"queue":{"type":"string","enum":["priority"]}},"required":["queue"]}`
				}
			}
		})
		// test writes: the background job that judges the stored settings under the new release.
		env := d.env
		env.EnqueueJob(t, jobs.SweepConnectionSettingsArgs{})
		env.PerformEnqueuedJobs(t, jobs.SweepConnectionSettingsArgs{})

		items := d.items(t)
		assert.Empty(t, items)
		d.assertAccountKeptItsStanding(t)
		d.send(t)
		taken := d.deliver(t, "ticket-closed", "closed-1")
		assert.Equal(t, http.StatusNoContent, taken)
		_, err := d.subscribe(t.Context(), "ticket-closed", siteapi.ConnectionSettings{"queue": "general"})
		testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	})
}

// What a release drops is named as the last manifest that offered it did, and a write of the stream
// or the subscription keeps a new name.
func TestADroppedStreamAndTopicKeepTheNameLastGiven(t *testing.T) {
	inBothExecutions(t, func(t *testing.T, execution string) {
		t.Helper()
		d := setupDeskReleases(t, execution, nil)

		d.release(func(source *v1.DataSourceDefinition) {
			for _, stream := range source.GetImportStreams() {
				stream.DisplayName, stream.SyncModes = "Renamed "+stream.GetId(), []string{"backfill", "all"}
			}
			for _, topic := range source.GetSubscriptionTopics() {
				topic.DisplayName = "Renamed " + topic.GetId()
			}
		})
		// test writes: a change of the settings and of the subscription, which keep the new names.
		saveStreamImport(t, d.owner, d.streamAt("closures"), &siteapi.SetStreamImportInput{SyncMode: "all", Parameters: siteapi.ImportStreamParameters{}})
		// test writes: as above.
		_, err := d.subscribe(t.Context(), "ticket-closed", siteapi.ConnectionSettings{"queue": "priority"})
		require.NoError(t, err)
		d.release(drops("closures", "ticket-closed"))

		items := d.items(t)

		stream, topic := d.stoppedStream("closures"), d.stoppedTopic("ticket-closed")
		stream.StreamName, topic.TopicName = "Renamed closures", "Renamed ticket-closed"
		assert.ElementsMatch(t, []stoppedFunction{stream, topic}, items)
	})
}

// The schedule reads nothing of a dropped stream and keeps its window, which is read from where it
// stood once the stream is offered again.
func TestADroppedStreamsReconciliationWaitsWithItsWindow(t *testing.T) {
	inBothExecutions(t, func(t *testing.T, execution string) {
		t.Helper()
		changes := func(source *v1.DataSourceDefinition) {
			for _, stream := range source.GetImportStreams() {
				stream.ReadsChanges = stream.GetId() == "closures"
			}
		}
		clock := testhelper.NewClock(time.Now())
		d := setupDeskReleases(t, execution, changes, testhelper.WithClock(clock.Now))
		complete := runStreamImport(t, d.env, d.owner, d.streamAt("closures"))
		require.Equal(t, siteapi.StreamImportStateComplete, complete.State)
		tick := func() {
			clock.Advance(2 * time.Hour)
			d.env.EnqueueJob(t, jobs.SweepStreamReconciliationsArgs{})
			d.env.PerformEnqueuedJobs(t, jobs.SweepStreamReconciliationsArgs{}, jobs.QueueStreamReconciliationArgs{}, connections.StreamReadArgs{})
			d.env.RunScheduledJobs(t, jobs.QueueStreamReconciliationArgs{})
			d.env.PerformEnqueuedJobs(t, jobs.QueueStreamReconciliationArgs{}, connections.StreamReadArgs{})
		}

		d.release(func(source *v1.DataSourceDefinition) {
			changes(source)
			drops("closures", "")(source)
		})
		tick()

		assert.Empty(t, *d.windows)
		items := d.items(t)
		assert.Equal(t, []stoppedFunction{d.stoppedStream("closures")}, items)

		d.release(changes)
		tick()

		offered := d.items(t)
		assert.Empty(t, offered)
		runs := syncRuns(t, d.owner, d.streamAt("closures"))
		imported, found := lo.Find(runs, func(run siteapi.SyncRun) bool { return run.Kind == siteapi.SyncRunKindImport })
		require.True(t, found)
		assert.Contains(t, *d.windows, time.Time(imported.StartedAt).Add(-2*time.Minute).UTC().Truncate(time.Second).Format(time.RFC3339Nano))
	})
}
