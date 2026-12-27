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
	"github.com/riverqueue/river"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	"github.com/getsphericon/sphericon/config"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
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

func TestLinkedOrderStreamsResumeTheirOwnOpaqueCheckpoints(t *testing.T) {
	for _, mode := range []string{"embedded", "grpc"} {
		t.Run(mode, func(t *testing.T) {
			const provider = "fixture-reconciliation"
			clock := testhelper.NewClock(time.Now())
			upstream := &orderImportFixture{}
			adapter := reconciliationStore{
				id: provider, shopify: shopify.New(&http.Client{
					Transport: connectionCheckTransport(func(req *http.Request) (*http.Response, error) {
						return upstream.reply(t, req)
					}),
				}),
				occurredAt: clock.Now().Add(time.Minute),
			}
			env := testhelper.Setup(t, reconciliationExecutor(t, adapter, mode), testhelper.WithClock(clock.Now), testhelper.WithConfig(func(cfg *config.Config) {
				cfg.AppURL = origin.HTTPS("app.example.com")
				cfg.ProviderOAuthApps = config.ProviderOAuthApps{providers.ID(provider): {
					ClientID: "fixture-app", ClientSecret: shopifyFixtureSecret,
				}}
			}))
			ctx := t.Context()
			owner := env.SiteActor(t, fixtures.CappedOwnerEmail)
			workspace := testhelper.EID[siteapi.EntityID](fixtures.CappedID)
			account := connectShopifyImport(t, owner, workspace, provider, shopifyFixtureShop, siteapi.OptEntityID{})
			// test writes: activate the topic these two streams reconcile and configure each reader.
			_, err := owner.SiteConnectionsPutTopicSubscription(ctx, &siteapi.SiteTopicSubscriptionChange{
				Active: true, Parameters: siteapi.ConnectionSettings{},
			}, siteapi.SiteConnectionsPutTopicSubscriptionParams{WorkspaceID: workspace, ConnectionID: account.ID, TopicID: "orders"})
			require.NoError(t, err)
			for _, stream := range []string{"orders", "other-orders"} {
				run := streamImportAt{WorkspaceID: workspace, ConnectionID: account.ID, StreamID: stream}
				// test writes: the stream declares a required parameter for its custom sync mode.
				_, err = owner.SiteStreamImportsUpdate(ctx, &siteapi.SetStreamImportInput{
					SyncMode: "window", Parameters: siteapi.ImportStreamParameters{},
				}, siteapi.SiteStreamImportsUpdateParams(run))
				testhelper.SiteRefusal(t, err, http.StatusBadRequest)
				// test writes: finish the empty historical run with the configuration used to reconcile.
				saveStreamImport(t, owner, run, &siteapi.SetStreamImportInput{
					SyncMode: "window", Parameters: siteapi.ImportStreamParameters{"region": "west"},
				})
				saved := runStreamImport(t, env, owner, run)
				assert.Equal(t, siteapi.StreamImportStateComplete, saved.State)
				assert.Equal(t, "window", saved.SyncMode)
				assert.Equal(t, siteapi.ImportStreamParameters{"region": "west"}, saved.Parameters)
			}
			clock.Advance(4 * time.Minute)
			query := siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange7d)
			initial := revenueOf(t, owner, workspace, query)
			for _, want := range []int64{4, 4} {
				reconcileStreams(t, env, jobs.OrderEventArgs{})
				revenue := revenueOf(t, owner, workspace, query)
				// weak assert: the first reconciliation reads both pages of both streams, the next nothing new.
				require.EqualValues(t, want, revenue.Current.Orders-initial.Current.Orders)
				// weak assert: the recovered orders count once each.
				assert.Equal(t, "36.00", moneyBetween(initial.Current.Total, revenue.Current.Total))
			}
			runs := syncRuns(t, owner, streamImportAt{WorkspaceID: workspace, ConnectionID: account.ID, StreamID: "orders"})
			assert.Equal(t, []ran{
				reconciliationRun(siteapi.SyncRunStateSucceeded, siteapi.StreamImportProgress{Processed: 2, Skipped: 2}),
				importRun(siteapi.SyncRunStateSucceeded, siteapi.StreamImportProgress{}),
			}, ranOf(runs), "the two pages of the window are one run")
			assert.Equal(t, siteapi.NewOptSyncRunSkippedRecord(siteapi.SyncRunSkippedRecord{
				ID: "orders-second-without-currency", Reason: siteapi.SyncRunSkipReasonDataInvalid,
			}), runs[0].LastSkipped)
		})
	}
}

func reconciliationExecutor(t *testing.T, adapter reconciliationStore, mode string) testhelper.Option {
	t.Helper()
	if mode == "grpc" {
		return configuredProviderExecution(t, adapter.Provider())
	}
	return testhelper.WithEmbeddedProvider(adapter.Provider())
}

// reconcileStreams is the periodic sweep and every reconciliation it finds due, with the jobs of
// after their records queue.
func reconcileStreams(t *testing.T, env *testhelper.TestEnv, after ...river.JobArgs) {
	t.Helper()
	only := append([]river.JobArgs{jobs.QueueStreamReconciliationArgs{}, connections.StreamReadArgs{}}, after...)
	env.EnqueueJob(t, jobs.SweepStreamReconciliationsArgs{})
	env.PerformEnqueuedJobs(t, jobs.SweepStreamReconciliationsArgs{})
	env.PerformEnqueuedJobs(t, only...)
	env.RunScheduledJobs(t, jobs.QueueStreamReconciliationArgs{})
	env.PerformEnqueuedJobs(t, only...)
}
