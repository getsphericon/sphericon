package site_test

import (
	"context"
	"net/http"
	"path/filepath"
	"slices"
	"testing"

	providerexec "github.com/getsphericon/integrations"
	integrationexecutor "github.com/getsphericon/integrations/executor"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connectiontopicsubscription"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/jobrun"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/businesseventprocessing"
	"github.com/getsphericon/sphericon/internal/vocabulary/importstream"
	"github.com/getsphericon/sphericon/internal/vocabulary/syncrun"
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

// deskRelease is the Workspace Tidewater under one release of its desk's adapter.
type deskRelease struct {
	*tideEnv

	desk    *hookedDesk
	mail    *integrationstest.Email
	windows *[]string
}

func newDeskRelease(t *testing.T, execution string, change func(*v1.DataSourceDefinition)) *deskRelease {
	t.Helper()
	r := &deskRelease{
		desk: &hookedDesk{LifecycleSupportDesk: &integrationstest.LifecycleSupportDesk{PersonEmail: fixtures.ContactTidewaterReaderEmail}},
		mail: integrationstest.NewEmail(integrationstest.SupportDeskProviderID,
			`{"type":"object","required":["mailbox"],"x-identity":["mailbox"],"x-sender-name":"byline","properties":{"mailbox":{"type":"string"},"byline":{"type":"string"}}}`, false),
		windows: &[]string{},
	}
	registry := integrationexecutor.NewRegistry()
	require.NoError(t, registry.Register(releasedDesk{hookedDesk: r.desk, mail: r.mail, change: change, windows: r.windows}.Provider()))
	router := releasedRouter(t, registry, execution, integrationstest.SupportDeskProviderID, filepath.Join(t.TempDir(), "catalog.json"))
	r.tideEnv = newTideEnv(t, testhelper.WithProviderExecutor(router), testhelper.WorkspaceMailThroughExecutor())
	return r
}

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

// stoppedOf are the items about the Connection.
func stoppedOf(items []siteapi.SiteAttentionItem, connectionID int64) []stoppedFunction {
	return lo.FilterMap(items, func(i siteapi.SiteAttentionItem, _ int) (stoppedFunction, bool) {
		subject, ok := i.Subject.Value.OneOf.GetSiteAttentionConnectionSubject()
		return stoppedFunction{i.Kind, i.Severity, subject.ID, i.StreamID.Or(""), i.StreamName.Or(""), i.TopicID.Or(""), i.TopicName.Or("")}, ok && subject.ID == eid(connectionID)
	})
}

func inBothExecutions(t *testing.T, test func(t *testing.T, execution string)) {
	t.Helper()
	for _, execution := range []string{providerexecutor.Embedded, "remote"} {
		t.Run(execution, func(t *testing.T) { test(t, execution) })
	}
}

// droppingDesk is the account whose closures and closed tickets the releases of these tests drop.
const droppingDesk = fixtures.ConnectionTidewaterDroppingDeskID

// backfillless is a release whose closures have another sync mode.
func backfillless(source *v1.DataSourceDefinition) {
	for _, stream := range source.GetImportStreams() {
		if stream.GetId() == "closures" {
			stream.SyncModes = []string{"all"}
		}
	}
}

// Of what a release no longer offers each stops alone and needs attention under the name the last manifest
// that offered it gave (ADR 0349).
func TestSiteAttentionNamesWhatAReleaseDropped(t *testing.T) {
	stream := stoppedFunction{
		Kind: siteapi.AttentionKindConnectionImportStreamNotOffered, Severity: siteapi.AttentionSeverityNotice,
		Connection: eid(droppingDesk), Stream: "closures", StreamName: "Ticket closures",
	}
	topic := stoppedFunction{
		Kind: siteapi.AttentionKindConnectionTopicNotOffered, Severity: siteapi.AttentionSeverityNotice,
		Connection: eid(droppingDesk), Topic: "ticket-closed", TopicName: "Ticket closed",
	}
	for name, tc := range map[string]struct {
		change func(*v1.DataSourceDefinition)
		want   []stoppedFunction
	}{
		"a stream and a topic":                   {drops("closures", "ticket-closed"), []stoppedFunction{stream, topic}},
		"the sync mode of a stream":              {backfillless, []stoppedFunction{stream}},
		"parameters a topic no longer accepts":   {narrowQueue, []stoppedFunction{}},
		"nothing, as it offers everything again": {nil, []stoppedFunction{}},
	} {
		t.Run(name, func(t *testing.T) {
			inBothExecutions(t, func(t *testing.T, execution string) {
				t.Helper()
				env := newDeskRelease(t, execution, tc.change)
				owner := env.SiteActor(t, fixtures.TidewaterOwnerEmail)

				report, err := owner.SiteAttentionGet(t.Context(), siteapi.SiteAttentionGetParams{WorkspaceID: eid(fixtures.TidewaterID)})

				require.NoError(t, err)
				items := stoppedOf(report.Items, droppingDesk)
				assert.ElementsMatch(t, tc.want, items)
			})
		})
	}
}

func TestTheExternalAttentionReportNamesWhatAReleaseDropped(t *testing.T) {
	env := newDeskRelease(t, providerexecutor.Embedded, drops("closures", "ticket-closed"))
	token := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.TidewaterID, apitokens.ScopeAttentionRead))

	report, err := token.AttentionGet(t.Context())

	require.NoError(t, err)
	named := lo.FilterMap(report.Items, func(i externalapi.AttentionItem, _ int) (string, bool) {
		object, ok := i.Object.Value.OneOf.GetAttentionConnectionObject()
		return i.StreamID.Or("") + i.TopicID.Or("") + ": " + i.StreamName.Or("") + i.TopicName.Or(""), ok && string(object.ID) == string(eid(droppingDesk))
	})
	assert.ElementsMatch(t, []string{"closures: Ticket closures", "ticket-closed: Ticket closed"}, named)
}

func TestSiteAProviderStaysInTheCatalogWhenItsReleaseDropsAFunction(t *testing.T) {
	inBothExecutions(t, func(t *testing.T, execution string) {
		t.Helper()
		env := newDeskRelease(t, execution, drops("closures", "ticket-closed"))
		owner := env.SiteActor(t, fixtures.TidewaterOwnerEmail)

		catalog, err := owner.SiteConnectionsCatalog(t.Context(), siteapi.SiteConnectionsCatalogParams{WorkspaceID: eid(fixtures.TidewaterID)})

		require.NoError(t, err)
		setups := lo.SliceToMap(catalog, func(e siteapi.SiteProviderCatalogEntry) (string, siteapi.ProviderSetup) { return e.ProviderID, e.Setup })
		assert.Equal(t, siteapi.ProviderSetupAccountSchema, setups[integrationstest.SupportDeskProviderID])
	})
}

// The desk goes on sending while functions of it are dropped or judge their parameters anew.
func TestADeskSendsWhenAReleaseDropsAFunction(t *testing.T) {
	for name, change := range map[string]func(*v1.DataSourceDefinition){
		"a stream and a topic": drops("closures", "ticket-closed"),
		"parameters":           narrowQueue,
	} {
		t.Run(name, func(t *testing.T) {
			inBothExecutions(t, func(t *testing.T, execution string) {
				t.Helper()
				env := newDeskRelease(t, execution, change)
				token := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.TidewaterID, apitokens.ScopeEmailsSend))
				form := &externalapi.SendTransactionalEmailInput{
					TemplateID: testhelper.EID[externalapi.EntityID](fixtures.TemplateTidewaterReceiptID), Destination: "reader@example.com",
				}

				// test writes: the write is the operation under test
				sent, err := token.EmailsSend(t.Context(), form, externalapi.EmailsSendParams{})

				require.NoError(t, err)
				assert.Equal(t, externalapi.MessageDeliveryStateSent, sent.DeliveryState)
				assertDeliveryAttempt(t, env.mail.Sends(), "reader@example.com", "Your receipt", "Tidewater", "mail.tidewater.test")
			})
		})
	}
}

// The desk goes on receiving: what it offers still, and what it was registered for with parameters it would
// not take today.
func TestADeskReceivesWhenAReleaseDropsAnotherFunction(t *testing.T) {
	for name, tc := range map[string]struct {
		change func(*v1.DataSourceDefinition)
		topic  string
	}{
		"a topic beside a dropped one":               {drops("closures", "ticket-closed"), "ticket-resolved"},
		"a topic with parameters no longer accepted": {narrowQueue, "ticket-closed"},
		"a topic offered again":                      {nil, "ticket-closed"},
	} {
		t.Run(name, func(t *testing.T) {
			inBothExecutions(t, func(t *testing.T, execution string) {
				t.Helper()
				env := newDeskRelease(t, execution, tc.change)
				request := topicDeskRequest(t.Context(), paths.ConnectionHookEndpoint.Link("tidewater-dropping-"+tc.topic).On("https://app.example.com"),
					integrationstest.SupportDeskClosure("tidewater-topic-secret", "delivery-1", "user:export-subject", "7"))

				answer := env.Serve(request)

				assert.Equal(t, http.StatusNoContent, answer.Code)
				kept := lo.Map(env.deliveriesOf(t, droppingDesk), func(row *ent.BusinessEventDelivery, _ int) businesseventprocessing.State { return row.ProcessingState })
				assert.Equal(t, []businesseventprocessing.State{businesseventprocessing.Pending}, kept)
			})
		})
	}
}

// A running import of a dropped stream ends its run at once and keeps what it read. Of a sync mode no longer
// offered a Member can change the setting, so its run says so.
func TestAnImportEndsItsRunWhenAReleaseDropsItsStream(t *testing.T) {
	for name, tc := range map[string]struct {
		change func(*v1.DataSourceDefinition)
		code   syncrun.ErrorCode
	}{
		"the stream":    {drops("closures", "ticket-closed"), syncrun.StreamUnsupported},
		"its sync mode": {backfillless, syncrun.SettingsRejected},
	} {
		t.Run(name, func(t *testing.T) {
			inBothExecutions(t, func(t *testing.T, execution string) {
				t.Helper()
				env := newDeskRelease(t, execution, tc.change)

				outcome := env.work(t.Context(), droppingDesk, "closures")

				assert.Equal(t, jobrun.Outcome{}, outcome)
				row := env.streamRow(t, droppingDesk, "closures")
				assert.Equal(t, importstream.InProgress, row.ImportState)
				assert.Equal(t, int64(1), row.Progress.Created)
				assert.Equal(t, secondPage, string(row.Checkpoint))
				runs := lo.Map(env.runsOf(t, droppingDesk, "closures"), func(run *ent.ConnectionSyncRun, _ int) stoppedRun {
					return stoppedRun{run.RunState, lo.FromPtr(run.ErrorCode)}
				})
				assert.Equal(t, []stoppedRun{{syncrun.Failed, tc.code}}, runs)
				account := quotaRead(t, env.TestEnv, droppingDesk)
				assert.Nil(t, account.SettingsStoppedAt, "the account goes on")
			})
		})
	}
}

// stoppedRun is how a Sync run ended.
type stoppedRun struct {
	state syncrun.State
	code  syncrun.ErrorCode
}

func TestAnImportBesideADroppedOneRunsToItsEnd(t *testing.T) {
	inBothExecutions(t, func(t *testing.T, execution string) {
		t.Helper()
		env := newDeskRelease(t, execution, backfillless)

		outcome := env.work(t.Context(), droppingDesk, "replies")

		assert.Equal(t, jobrun.Outcome{}, outcome)
		row := env.streamRow(t, droppingDesk, "replies")
		assert.Equal(t, importstream.Complete, row.ImportState)
	})
}

// The schedule reads nothing of a stream whose run a release has ended, and its run goes on once a release
// offers the stream again.
func TestAStoppedImportGoesOnOnceItsStreamIsOfferedAgain(t *testing.T) {
	const droppedDesk = fixtures.ConnectionTidewaterDroppedDeskID
	for name, tc := range map[string]struct {
		change func(*v1.DataSourceDefinition)
		state  importstream.Phase
		run    stoppedRun
	}{
		"still dropped": {drops("closures", "ticket-closed"), importstream.InProgress, stoppedRun{syncrun.Failed, syncrun.StreamUnsupported}},
		"offered again": {nil, importstream.Complete, stoppedRun{syncrun.Succeeded, ""}},
	} {
		t.Run(name, func(t *testing.T) {
			inBothExecutions(t, func(t *testing.T, execution string) {
				t.Helper()
				env := newDeskRelease(t, execution, tc.change)

				outcome := env.work(t.Context(), droppedDesk, "closures")

				assert.Equal(t, jobrun.Outcome{}, outcome)
				row := env.streamRow(t, droppedDesk, "closures")
				assert.Equal(t, tc.state, row.ImportState)
				runs := lo.Map(env.runsOf(t, droppedDesk, "closures"), func(run *ent.ConnectionSyncRun, _ int) stoppedRun {
					return stoppedRun{run.RunState, lo.FromPtr(run.ErrorCode)}
				})
				assert.Equal(t, []stoppedRun{tc.run}, runs)
			})
		})
	}
}

// A Member sees the run of a dropped stream stand still.
func TestSiteStreamImportsGetReadsADroppedStreamAsPaused(t *testing.T) {
	inBothExecutions(t, func(t *testing.T, execution string) {
		t.Helper()
		env := newDeskRelease(t, execution, drops("closures", "ticket-closed"))
		member := env.SiteActor(t, fixtures.TidewaterMemberEmail)

		stopped, err := member.SiteStreamImportsGet(t.Context(), closuresOf(fixtures.ConnectionTidewaterDroppedDeskID))

		require.NoError(t, err)
		assert.Equal(t, siteapi.StreamImportStatePaused, stopped.State)
		assert.Equal(t, siteapi.StreamImportProgress{Created: 1}, stopped.Progress)
	})
}

// droppingState is what a refused change of droppingDesk could have moved: its stream, its subscription and
// the reads that wait.
type droppingState struct {
	phase      importstream.Phase
	checkpoint string
	revision   int64
	runs       []syncrun.State
	desired    bool
	active     bool
	parameters map[string]string
	operation  string
	queued     []int64
}

func (r *deskRelease) droppingState(t *testing.T) droppingState {
	t.Helper()
	stream := r.streamRow(t, droppingDesk, "closures")
	topic := storedTopic(t, r.TestEnv, droppingDesk, "ticket-closed")
	runs := lo.Map(r.runsOf(t, droppingDesk, "closures"), func(run *ent.ConnectionSyncRun, _ int) syncrun.State { return run.RunState })
	return droppingState{
		stream.ImportState, string(stream.Checkpoint), stream.Revision, runs,
		topic.DesiredActive, topic.Active, topic.Parameters, topic.Operation, r.queuedReads(t),
	}
}

func TestSiteAChangeOfADroppedFunctionIsRefused(t *testing.T) {
	for name, change := range map[string]func(ctx context.Context, owner *siteapi.Client) error{
		"start": func(ctx context.Context, owner *siteapi.Client) error {
			_, err := owner.SiteStreamImportsStart(ctx, siteapi.SiteStreamImportsStartParams(closuresOf(droppingDesk)))
			return err
		},
		"resume": func(ctx context.Context, owner *siteapi.Client) error {
			_, err := owner.SiteStreamImportsResume(ctx, siteapi.SiteStreamImportsResumeParams(closuresOf(droppingDesk)))
			return err
		},
		"subscribe": func(ctx context.Context, owner *siteapi.Client) error {
			form := &siteapi.SiteTopicSubscriptionChange{Active: true, Parameters: siteapi.ConnectionSettings{"queue": "priority"}}
			_, err := owner.SiteConnectionsPutTopicSubscription(ctx, form, droppingTopic)
			return err
		},
	} {
		t.Run(name, func(t *testing.T) {
			inBothExecutions(t, func(t *testing.T, execution string) {
				t.Helper()
				env := newDeskRelease(t, execution, drops("closures", "ticket-closed"))
				owner := env.SiteActor(t, fixtures.TidewaterOwnerEmail)
				before := env.droppingState(t)

				err := change(t.Context(), owner)

				refusal := testhelper.SiteMessage(testhelper.SiteRefusal(t, err, http.StatusConflict))
				assert.Contains(t, refusal, "no longer offers")
				after := env.droppingState(t)
				assert.Equal(t, before, after)
			})
		})
	}
}

// droppingTopic is the subscription of droppingDesk to the closed tickets.
var droppingTopic = siteapi.SiteConnectionsPutTopicSubscriptionParams{WorkspaceID: eid(fixtures.TidewaterID), ConnectionID: eid(droppingDesk), TopicID: "ticket-closed"}

func TestTheExternalStartOfADroppedStreamIsRefused(t *testing.T) {
	env := newDeskRelease(t, providerexecutor.Embedded, drops("closures", "ticket-closed"))
	token := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.TidewaterID, apitokens.ScopeIntegrationsWrite, apitokens.ScopeContactsImport, apitokens.ScopeEventsWrite))
	before := env.droppingState(t)

	// test writes: the write is the operation under test
	_, err := token.StreamImportsStart(t.Context(), externalapi.StreamImportsStartParams{
		ConnectionID: testhelper.EID[externalapi.EntityID](droppingDesk), StreamID: "closures",
	})

	refusal := testhelper.ExternalRefusal(t, err, http.StatusConflict).Detail.Or("")
	assert.Contains(t, refusal, "no longer offers")
	after := env.droppingState(t)
	assert.Equal(t, before, after)
}

func TestSiteADroppedTopicIsListedWhileSubscribed(t *testing.T) {
	inBothExecutions(t, func(t *testing.T, execution string) {
		t.Helper()
		env := newDeskRelease(t, execution, drops("closures", "ticket-closed"))
		owner := env.SiteActor(t, fixtures.TidewaterOwnerEmail)

		listed, err := owner.SiteConnectionsListTopicSubscriptions(t.Context(),
			siteapi.SiteConnectionsListTopicSubscriptionsParams{WorkspaceID: eid(fixtures.TidewaterID), ConnectionID: eid(droppingDesk)})

		require.NoError(t, err)
		offered := lo.SliceToMap(listed, func(s siteapi.SiteTopicSubscription) (string, bool) { return s.ID, s.Offered })
		assert.Equal(t, map[string]bool{"ticket-closed": false, "ticket-private": true, "ticket-resolved": true}, offered)
		names := lo.SliceToMap(listed, func(s siteapi.SiteTopicSubscription) (string, string) { return s.ID, s.DisplayName })
		assert.Equal(t, "Ticket closed", names["ticket-closed"], "the name the manifest last gave")
	})
}

// The subscription of a dropped topic can be removed, though no adapter can end it at the service.
func TestSiteTheSubscriptionOfADroppedTopicCanBeRemoved(t *testing.T) {
	inBothExecutions(t, func(t *testing.T, execution string) {
		t.Helper()
		env := newDeskRelease(t, execution, drops("closures", "ticket-closed"))
		owner := env.SiteActor(t, fixtures.TidewaterOwnerEmail)
		form := &siteapi.SiteTopicSubscriptionChange{Parameters: siteapi.ConnectionSettings{}}

		removed, err := owner.SiteConnectionsPutTopicSubscription(t.Context(), form, droppingTopic)

		require.NoError(t, err)
		assert.Equal(t, siteapi.TopicSubscriptionStateInactive, removed.State)
		assert.Equal(t, "Ticket closed", removed.DisplayName)
		left, err := env.Unscoped.ConnectionTopicSubscription.Query().
			Where(connectiontopicsubscription.ConnectionID(droppingDesk)).Select(connectiontopicsubscription.FieldTopicID).Strings(t.Context())
		require.NoError(t, err)
		assert.Equal(t, []string{"ticket-resolved"}, left)
	})
}

// narrowQueue is a release whose closed tickets no longer take the general queue.
func narrowQueue(source *v1.DataSourceDefinition) {
	for _, topic := range source.GetSubscriptionTopics() {
		if topic.GetId() == "ticket-closed" {
			topic.ParametersSchemaJson = `{"type":"object","additionalProperties":false,"properties":{"queue":{"type":"string","enum":["priority"]}},"required":["queue"]}`
		}
	}
}

// What a release drops stops alone, and the account goes on (ADR 0349). Parameters a topic no longer accepts
// stop nothing: the service holds the registration it made, and only the next change asks for values the topic
// takes.
func TestAReleaseThatDropsAFunctionStopsNoConnection(t *testing.T) {
	for name, change := range map[string]func(*v1.DataSourceDefinition){
		"a stream and a topic":      drops("closures", "ticket-closed"),
		"the sync mode of a stream": backfillless,
		"parameters of a topic":     narrowQueue,
	} {
		t.Run(name, func(t *testing.T) {
			inBothExecutions(t, func(t *testing.T, execution string) {
				t.Helper()
				env := newDeskRelease(t, execution, change)
				env.EnqueueJob(t, jobs.SweepConnectionSettingsArgs{})

				// test writes: the job that judges the stored settings is the operation under test
				env.PerformEnqueuedJobs(t, jobs.SweepConnectionSettingsArgs{})

				state := quotaRead(t, env.TestEnv, droppingDesk)
				assert.Nil(t, state.SettingsStoppedAt)
				row := storedTopic(t, env.TestEnv, droppingDesk, "ticket-closed")
				assert.True(t, row.Active)
			})
		})
	}
}

func TestSiteParametersATopicNoLongerAcceptsAreRefused(t *testing.T) {
	inBothExecutions(t, func(t *testing.T, execution string) {
		t.Helper()
		env := newDeskRelease(t, execution, narrowQueue)
		owner := env.SiteActor(t, fixtures.TidewaterOwnerEmail)
		form := &siteapi.SiteTopicSubscriptionChange{Active: true, Parameters: siteapi.ConnectionSettings{"queue": "general"}}
		before := env.droppingState(t)

		_, err := owner.SiteConnectionsPutTopicSubscription(t.Context(), form, droppingTopic)

		testhelper.SiteRefusal(t, err, http.StatusBadRequest)
		after := env.droppingState(t)
		assert.Equal(t, before, after)
	})
}

// renames is a release that names its streams and topics anew.
func renames(source *v1.DataSourceDefinition) {
	for _, stream := range source.GetImportStreams() {
		stream.DisplayName, stream.SyncModes = "Renamed "+stream.GetId(), []string{"backfill", "all"}
	}
	for _, topic := range source.GetSubscriptionTopics() {
		topic.DisplayName = "Renamed " + topic.GetId()
	}
}

// A write of the stream or of the subscription keeps the name its release gives, which is what the item
// names it by once a later release drops it.
func TestSiteAChangedStreamKeepsTheNameOfItsRelease(t *testing.T) {
	inBothExecutions(t, func(t *testing.T, execution string) {
		t.Helper()
		env := newDeskRelease(t, execution, renames)
		owner := env.SiteActor(t, fixtures.TidewaterOwnerEmail)
		form := &siteapi.SetStreamImportInput{SyncMode: "all", Parameters: siteapi.ImportStreamParameters{}}
		at := closuresOf(fixtures.ConnectionTidewaterIdleDeskID)

		_, err := owner.SiteStreamImportsUpdate(t.Context(), form, siteapi.SiteStreamImportsUpdateParams(at))

		require.NoError(t, err)
		row := env.streamRow(t, fixtures.ConnectionTidewaterIdleDeskID, "closures")
		assert.Equal(t, "Renamed closures", row.DisplayName)
	})
}

func TestSiteAChangedSubscriptionKeepsTheNameOfItsRelease(t *testing.T) {
	inBothExecutions(t, func(t *testing.T, execution string) {
		t.Helper()
		env := newDeskRelease(t, execution, renames)
		owner := env.SiteActor(t, fixtures.TidewaterOwnerEmail)
		form := &siteapi.SiteTopicSubscriptionChange{Active: true, Parameters: siteapi.ConnectionSettings{"queue": "priority"}}

		_, err := owner.SiteConnectionsPutTopicSubscription(t.Context(), form, droppingTopic)

		require.NoError(t, err)
		row := storedTopic(t, env.TestEnv, droppingDesk, "ticket-closed")
		assert.Equal(t, "Renamed ticket-closed", row.DisplayName)
	})
}

// The schedule reads nothing of a dropped stream and keeps its window, which is read from where it stood
// once the stream is offered again.
func TestADroppedStreamsReconciliationWaitsWithItsWindow(t *testing.T) {
	const desk = fixtures.ConnectionTidewaterReconciledDeskID
	changes := func(source *v1.DataSourceDefinition) {
		for _, stream := range source.GetImportStreams() {
			stream.ReadsChanges = stream.GetId() == "closures"
		}
	}
	t.Run("dropped", func(t *testing.T) {
		inBothExecutions(t, func(t *testing.T, execution string) {
			t.Helper()
			env := newDeskRelease(t, execution, drops("closures", ""))
			before := env.streamRow(t, desk, "closures")
			env.clock.Set(*before.ReconcileAt)

			outcome := env.work(t.Context(), desk, "closures")

			assert.Equal(t, jobrun.Outcome{}, outcome)
			assert.Empty(t, *env.windows)
			env.assertStillDue(t, before)
		})
	})
	t.Run("offered again", func(t *testing.T) {
		inBothExecutions(t, func(t *testing.T, execution string) {
			t.Helper()
			env := newDeskRelease(t, execution, changes)
			env.clock.Set(*env.streamRow(t, desk, "closures").ReconcileAt)

			outcome := env.work(t.Context(), desk, "closures")

			assert.Equal(t, jobrun.Outcome{}, outcome)
			starts := lo.Uniq(*env.windows)
			assert.Equal(t, []string{"2026-01-01T00:00:00Z"}, starts)
		})
	})
}
