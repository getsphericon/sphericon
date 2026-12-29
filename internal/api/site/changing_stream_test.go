package site_test

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	providerexec "github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/getsphericon/integrations/providers/shopify"
	"github.com/samber/lo"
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
}

func (f *changingFeed) Provider() providerexec.Provider {
	provider := f.ChangingFeed.Provider()
	provider.ImportStreams = f
	return provider
}

func (f *changingFeed) ReadImportPage(ctx context.Context, req *v1.ReadImportPageRequest) (*v1.ReadImportPageResponse, error) {
	if f.outage.Load() && req.GetWindow().GetUpdatedFrom() != "" {
		return nil, errors.New(providerText)
	}
	return f.ChangingFeed.ReadImportPage(ctx, req)
}

type feedImport struct {
	env        *testhelper.TestEnv
	feed       *changingFeed
	clock      *testhelper.Clock
	owner      *siteapi.Client
	workspace  siteapi.EntityID
	connection siteapi.EntityID
}

const feedCustomer = "feed-customer@example.com"

// setupFeed connects an account of the changing feed, whose streams declare interval.
func setupFeed(t *testing.T, mode string, interval time.Duration) *feedImport {
	t.Helper()
	feed := &changingFeed{ChangingFeed: &integrationstest.ChangingFeed{Interval: interval}}
	execution := testhelper.WithEmbeddedProvider(feed.Provider())
	if mode == "grpc" {
		execution = testhelper.ConfiguredProviderExecution(t, feed.Provider())
	}
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, execution, testhelper.WithClock(clock.Now))
	f := &feedImport{env: env, feed: feed, clock: clock, owner: env.SiteActor(t, fixtures.OwnerJohnEmail), workspace: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)}
	// test writes: authorize the account the test imports from.
	account, err := f.owner.SiteConnectionsCreate(t.Context(), &siteapi.SiteCreateConnectionInput{
		ProviderID: integrationstest.ChangingFeedID, Name: "Feed",
		Authorization: siteapi.ConnectionSettings{"team": "example-team", "apiKey": "fixture-key"},
	}, siteapi.SiteConnectionsCreateParams{WorkspaceID: f.workspace})
	require.NoError(t, err)
	f.connection = account.ID
	return f
}

func (f *feedImport) stream(id string) streamImportAt {
	return streamImportAt{WorkspaceID: f.workspace, ConnectionID: f.connection, StreamID: id}
}

// changed stores the customer as it was changed ago before now, which no webhook reports.
func (f *feedImport) changed(customer *v1.Customer, ago time.Duration) {
	f.feed.ChangeCustomer(customer, f.clock.Now().Add(-ago).Truncate(time.Second))
}

// importAll saves and runs the import of the stream to its end.
func (f *feedImport) importAll(t *testing.T, streamID string) {
	t.Helper()
	input := &siteapi.SetStreamImportInput{SyncMode: "all", Parameters: siteapi.ImportStreamParameters{}}
	if streamID == integrationstest.ChangingFeedPeople {
		input.Mode = siteapi.NewOptCustomerImportMode(siteapi.CustomerImportModeAll)
	}
	saveStreamImport(t, f.owner, f.stream(streamID), input)
	done := runStreamImport(t, f.env, f.owner, f.stream(streamID))
	require.Equal(t, siteapi.StreamImportStateComplete, done.State)
}

// later is wait passing and the reconciliations then due.
func (f *feedImport) later(t *testing.T, wait time.Duration) {
	t.Helper()
	f.clock.Advance(wait)
	f.env.ReconcileStreams(t)
}

func (f *feedImport) contacts(t *testing.T, email string) []siteapi.SiteContactResource {
	t.Helper()
	list, err := f.owner.SiteContactsList(t.Context(), siteapi.SiteContactsListParams{WorkspaceID: f.workspace, Search: siteapi.NewOptString(email)})
	require.NoError(t, err)
	return lo.Map(list.Items, func(item siteapi.SiteContactListItem, _ int) siteapi.SiteContactResource {
		contact, err := f.owner.SiteContactsGet(t.Context(), siteapi.SiteContactsGetParams{WorkspaceID: f.workspace, ContactID: item.ID})
		require.NoError(t, err)
		return *contact
	})
}

// assertContact fails unless the address finds its one Contact.
func (f *feedImport) assertContact(t *testing.T, email string) {
	t.Helper()
	found := f.contacts(t, email)
	emails := lo.Map(found, func(contact siteapi.SiteContactResource, _ int) string { return contact.Email })
	require.ElementsMatch(t, []string{email}, emails)
}

func inBothFeedModes(t *testing.T, test func(t *testing.T, mode string)) {
	t.Helper()
	for _, mode := range []string{"embedded", "grpc"} {
		t.Run(mode, func(t *testing.T) { test(t, mode) })
	}
}

func TestTheCatalogSaysHowAStreamGetsLaterChanges(t *testing.T) {
	f := setupFeed(t, "embedded", time.Second)
	catalog, err := f.owner.SiteConnectionsCatalog(t.Context(), siteapi.SiteConnectionsCatalogParams{WorkspaceID: f.workspace})
	require.NoError(t, err)
	streams := func(provider string) map[string]siteapi.OptSiteStreamReconciliation {
		entry, found := lo.Find(catalog, func(entry siteapi.SiteProviderCatalogEntry) bool { return entry.ProviderID == provider })
		require.True(t, found, provider)
		return lo.SliceToMap(entry.DataSource.Value.ImportStreams, func(stream siteapi.SiteImportStream) (string, siteapi.OptSiteStreamReconciliation) {
			return stream.ID, stream.Reconciliation
		})
	}
	every := func(minutes int32, whileSubscribed bool) siteapi.OptSiteStreamReconciliation {
		return siteapi.NewOptSiteStreamReconciliation(siteapi.SiteStreamReconciliation{EveryMinutes: minutes, WhileSubscribed: whileSubscribed})
	}
	assert.Equal(t, every(5, false), streams(integrationstest.ChangingFeedID)[integrationstest.ChangingFeedPeople], "the interval in force")
	shop := streams(shopify.ID)
	assert.Equal(t, every(60, false), shop["customers"])
	assert.Equal(t, every(5, true), shop["orders"])
}
