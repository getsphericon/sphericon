package site_test

import (
	"context"
	"errors"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	providerexec "github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/getsphericon/integrations/providers/shopify"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// changingFeed is the adapter whose streams read changes, with an outage a test turns on.
type changingFeed struct {
	*integrationstest.ChangingFeed

	// outage, while set, fails every read of a window with a text only the Provider knows.
	outage atomic.Bool
	// down answers every account check as an outage.
	down  atomic.Bool
	reads atomic.Int32

	mu      sync.Mutex
	windows []windowRead
}

// windowRead is what a read asked for: the period of its window, and the position it went on from.
type windowRead struct{ From, Until, Checkpoint string }

// windowsRead are the reads of the feed, in the order they came.
func (f *changingFeed) windowsRead() []windowRead {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.windows)
}

func (f *changingFeed) Provider() providerexec.Provider {
	provider := f.ChangingFeed.Provider()
	provider.ImportStreams, provider.Connection = f, f
	return provider
}

func (f *changingFeed) CheckConnection(ctx context.Context, req *v1.CheckConnectionRequest) (*v1.CheckConnectionResponse, error) {
	if f.down.Load() {
		return &v1.CheckConnectionResponse{Issue: &v1.Issue{Kind: v1.IssueKind_ISSUE_KIND_TEMPORARILY_UNAVAILABLE}}, nil
	}
	return f.ChangingFeed.CheckConnection(ctx, req)
}

func (f *changingFeed) ReadImportPage(ctx context.Context, req *v1.ReadImportPageRequest) (*v1.ReadImportPageResponse, error) {
	f.reads.Add(1)
	f.mu.Lock()
	f.windows = append(f.windows, windowRead{req.GetWindow().GetUpdatedFrom(), req.GetWindow().GetUpdatedUntil(), string(req.GetCheckpoint())})
	f.mu.Unlock()
	if f.outage.Load() && req.GetWindow().GetUpdatedFrom() != "" {
		return nil, errors.New(providerText)
	}
	return f.ChangingFeed.ReadImportPage(ctx, req)
}

func TestTheCatalogSaysHowAStreamGetsLaterChanges(t *testing.T) {
	feed := &integrationstest.ChangingFeed{Interval: time.Second}
	env := testhelper.Setup(t, testhelper.WithEmbeddedProvider(feed.Provider()))
	owner := env.SiteActor(t, fixtures.TidewaterOwnerEmail)

	catalog, err := owner.SiteConnectionsCatalog(t.Context(), siteapi.SiteConnectionsCatalogParams{WorkspaceID: eid(fixtures.TidewaterID)})

	require.NoError(t, err)
	reconciled := map[string]siteapi.OptSiteStreamReconciliation{}
	for _, entry := range catalog {
		for _, stream := range entry.DataSource.Value.ImportStreams {
			reconciled[entry.ProviderID+" "+stream.ID] = stream.Reconciliation
		}
	}
	every := func(minutes int32, whileSubscribed bool) siteapi.OptSiteStreamReconciliation {
		return siteapi.NewOptSiteStreamReconciliation(siteapi.SiteStreamReconciliation{EveryMinutes: minutes, WhileSubscribed: whileSubscribed})
	}
	assert.Equal(t, every(5, false), reconciled[integrationstest.ChangingFeedID+" "+integrationstest.ChangingFeedPeople], "the shortest interval in force")
	assert.Equal(t, every(60, false), reconciled[shopify.ID+" customers"])
	assert.Equal(t, every(5, true), reconciled[shopify.ID+" orders"])
}
