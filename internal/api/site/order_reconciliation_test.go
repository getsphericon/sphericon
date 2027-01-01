package site_test

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	providerexec "github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/providers/shopify"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent/connectionimportstream"
	"github.com/getsphericon/sphericon/ent/scoped"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

type reconciliationStore struct {
	remoteStore

	occurredAt time.Time
}

func (s reconciliationStore) Provider() providerexec.Provider {
	provider := s.remoteStore.Provider()
	provider.Manifest = s.Manifest()
	provider.ImportStreams = s
	return provider
}

func (s reconciliationStore) Manifest() *v1.ProviderManifest {
	manifest := s.remoteStore.Manifest()
	for _, stream := range manifest.GetDataSource().GetImportStreams() {
		if stream.GetReader() != v1.ImportReader_IMPORT_READER_ORDERS {
			continue
		}
		stream.SyncModes = []string{"window"}
		stream.ParametersSchemaJson = `{"type":"object","additionalProperties":false,"required":["region"],"properties":{"region":{"type":"string","title":"Region"}}}`
		second := proto.CloneOf(stream)
		second.Id, second.DisplayName = "other-orders", "Other orders"
		manifest.DataSource.ImportStreams = append(manifest.DataSource.ImportStreams, second)
	}
	return manifest
}

func (s reconciliationStore) ReadImportPage(_ context.Context, req *v1.ReadImportPageRequest) (*v1.ReadImportPageResponse, error) {
	if req.GetSyncMode() != "window" || req.GetParameters()["region"] != "west" {
		return &v1.ReadImportPageResponse{Issue: &v1.Issue{Kind: v1.IssueKind_ISSUE_KIND_SETUP_REQUIRED}}, nil
	}
	if req.GetWindow().GetUpdatedFrom() == "" {
		return &v1.ReadImportPageResponse{Complete: true}, nil
	}
	streamID := req.GetStreamId()
	if streamID == "" {
		return nil, errors.New("fixture: empty stream ID")
	}
	checkpoint := append([]byte{0, 255}, streamID...)
	page := &v1.ReadImportPageResponse{Checkpoint: checkpoint}
	suffix := "-first"
	if len(req.GetCheckpoint()) != 0 {
		if !bytes.Equal(req.GetCheckpoint(), checkpoint) {
			return &v1.ReadImportPageResponse{Issue: &v1.Issue{Kind: v1.IssueKind_ISSUE_KIND_SETUP_REQUIRED}}, nil
		}
		page.Checkpoint, page.Complete, suffix = nil, true, "-second"
	}
	fact := &v1.Order{
		ExternalId: req.GetStreamId() + suffix, Email: fixtures.ContactCappedDanEmail,
		OccurredAt: s.occurredAt.UTC().Format(time.RFC3339), UpdatedAt: s.occurredAt.UTC().Format(time.RFC3339), Currency: "USD", Total: "9.00",
	}
	// The app refuses an order without a currency and takes the one after it.
	refused := proto.CloneOf(fact)
	refused.ExternalId, refused.Currency = fact.GetExternalId()+"-without-currency", ""
	for _, order := range []*v1.Order{refused, fact} {
		page.Operations = append(page.Operations, &v1.ImportOperation{Effect: &v1.ImportOperation_Event{Event: &v1.EventSourceResult{
			Operation: &v1.EventSourceResult_Order{Order: order},
		}}})
	}
	return page, nil
}

// linkedStore is the app with Takings Linked's store, whose two streams of orders its one subscription keeps reconciled:
// each stream has a window of two pages, resumed by its own opaque checkpoint, with an order the app takes on each.
func linkedStore(t *testing.T, mode string) (*testhelper.TestEnv, *testhelper.Clock) {
	t.Helper()
	const provider = "fixture-reconciliation"
	clock := testhelper.NewClock(time.Now())
	upstream := &orderImportFixture{}
	adapter := reconciliationStore{
		id: provider, shopify: shopify.New(&http.Client{
			Transport: connectionCheckTransport(func(req *http.Request) (*http.Response, error) { return upstream.reply(t, req) }),
		}),
		occurredAt: clock.Now(),
	}
	env := testhelper.Setup(t, reconciliationExecutor(t, adapter, mode), testhelper.WithClock(clock.Now), testhelper.WithConfig(func(cfg *config.Config) {
		cfg.AppURL = origin.HTTPS("app.example.com")
		cfg.ProviderOAuthApps = config.ProviderOAuthApps{providers.ID(provider): {ClientID: "fixture-app", ClientSecret: shopifyFixtureSecret}}
	}))
	return env, clock
}

// reconcileAfterAnHour runs the reconciliations that are due an hour later.
func reconcileAfterAnHour(t *testing.T, env *testhelper.TestEnv, clock *testhelper.Clock) {
	t.Helper()
	clock.Advance(time.Hour + time.Minute)
	env.ReconcileStreams(t, jobs.OrderEventArgs{})
}

// The first reconciliation reads both pages of both streams, and the next finds nothing new.
func TestLinkedOrderStreamsResumeTheirOwnOpaqueCheckpoints(t *testing.T) {
	for name, tc := range map[string]struct {
		mode string
		runs int
	}{
		"once":                         {"embedded", 1},
		"twice":                        {"embedded", 2},
		"twice by the remote executor": {"grpc", 2},
	} {
		t.Run(name, func(t *testing.T) {
			env, clock := linkedStore(t, tc.mode)
			for range tc.runs {
				reconcileAfterAnHour(t, env, clock)
			}
			wanda := env.SiteActor(t, fixtures.TakingsOwnerWandaEmail)
			params := siteapi.SiteAnalyticsRevenueParams{WorkspaceID: eid(fixtures.TakingsLinkedID), Range: siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange7d)}

			revenue, err := wanda.SiteAnalyticsRevenue(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, siteapi.MoneyAmount("36.00"), revenue.Current.Total)
			assert.Equal(t, int32(4), revenue.Current.Orders)
		})
	}
}

// The two pages of the window are one run. Each has an order without a currency, which the app refuses.
func TestTheReconciliationOfALinkedStreamIsOneRun(t *testing.T) {
	env, clock := linkedStore(t, "embedded")
	reconcileAfterAnHour(t, env, clock)
	wanda := env.SiteActor(t, fixtures.TakingsOwnerWandaEmail)
	params := siteapi.SiteStreamImportsListSyncRunsParams{WorkspaceID: eid(fixtures.TakingsLinkedID), ConnectionID: eid(fixtures.ConnectionTakingsLinkedID), StreamID: "orders"}

	runs, err := wanda.SiteStreamImportsListSyncRuns(t.Context(), params)

	require.NoError(t, err)
	listed := listedRuns(runs.Items)
	assert.Equal(t, []listedRun{{
		Kind: siteapi.SyncRunKindReconciliation, RunState: siteapi.SyncRunStateSucceeded, Ended: true,
		Counts:  siteapi.StreamImportProgress{Processed: 2, Skipped: 2},
		Skipped: siteapi.NewOptSyncRunSkippedRecord(siteapi.SyncRunSkippedRecord{ID: "orders-second-without-currency", Reason: siteapi.SyncRunSkipReasonDataInvalid}),
	}}, listed)
}

// The sync mode of the linked streams reads one region, which its import has to name.
func TestAnImportIsRefusedWithoutAParameterItsSyncModeRequires(t *testing.T) {
	env, _ := linkedStore(t, "embedded")
	before := scoped.New(env.DB, fixtures.TakingsLinkedID).ConnectionImportStream().Query().Where(connectionimportstream.StreamID("orders")).OnlyX(t.Context())
	wanda := env.SiteActor(t, fixtures.TakingsOwnerWandaEmail)
	params := siteapi.SiteStreamImportsUpdateParams{WorkspaceID: eid(fixtures.TakingsLinkedID), ConnectionID: eid(fixtures.ConnectionTakingsLinkedID), StreamID: "orders"}
	form := &siteapi.SetStreamImportInput{SyncMode: "window", Parameters: siteapi.ImportStreamParameters{}}

	_, err := wanda.SiteStreamImportsUpdate(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	after := env.Unscoped.ConnectionImportStream.GetX(t.Context(), before.ID)
	assert.Equal(t, before.Settings, after.Settings)
	assert.Equal(t, before.Revision, after.Revision)
}

// The settings that a stream's sync mode asks for are the ones it answers with.
func TestAnImportKeepsTheParametersOfItsSyncMode(t *testing.T) {
	env, _ := linkedStore(t, "embedded")
	wanda := env.SiteActor(t, fixtures.TakingsOwnerWandaEmail)
	params := siteapi.SiteStreamImportsUpdateParams{WorkspaceID: eid(fixtures.TakingsLinkedID), ConnectionID: eid(fixtures.ConnectionTakingsLinkedID), StreamID: "orders"}
	form := &siteapi.SetStreamImportInput{SyncMode: "window", Parameters: siteapi.ImportStreamParameters{"region": "east"}}

	saved, err := wanda.SiteStreamImportsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, "window", saved.SyncMode)
	assert.Equal(t, siteapi.ImportStreamParameters{"region": "east"}, saved.Parameters)
	stored, err := env.Unscoped.ConnectionImportStream.Query().
		Where(connectionimportstream.ConnectionID(fixtures.ConnectionTakingsLinkedID), connectionimportstream.StreamID("orders")).Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, map[string]string{"region": "east"}, stored.Settings.Parameters)
}

func reconciliationExecutor(t *testing.T, adapter reconciliationStore, mode string) testhelper.Option {
	t.Helper()
	if mode == "grpc" {
		return testhelper.ConfiguredProviderExecution(t, adapter.Provider())
	}
	return testhelper.WithEmbeddedProvider(adapter.Provider())
}
