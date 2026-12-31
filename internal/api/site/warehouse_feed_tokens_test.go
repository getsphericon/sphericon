package site_test

import (
	"context"
	"testing"
	"time"

	"github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	siteapi "github.com/getsphericon/sphericon/gen/site"
)

// keyedWarehouse is the server of databases for an account that has keys of its own: the token they bring opens
// the database.
type keyedWarehouse struct {
	keyedFeed

	warehouse *warehouse
	// withheld, while set, is what is answered to the keys instead of a token.
	withheld *v1.Issue
}

func (k *keyedWarehouse) Provider() integrations.Provider {
	provider := k.keyedFeed.Provider()
	provider.Manifest.Capabilities = append(provider.Manifest.Capabilities, v1.Capability_CAPABILITY_WAREHOUSE_FEED)
	provider.OAuth, provider.Connection, provider.WarehouseFeed = k, k, k
	return provider
}

func (k *keyedWarehouse) OAuth(ctx context.Context, req *v1.OAuthRequest) (*v1.OAuthResponse, error) {
	if k.withheld != nil && req.GetClientCredentials() != nil {
		return &v1.OAuthResponse{Issue: k.withheld}, nil
	}
	return k.keyedFeed.OAuth(ctx, req)
}

func (k *keyedWarehouse) CheckConnection(ctx context.Context, req *v1.CheckConnectionRequest) (*v1.CheckConnectionResponse, error) {
	response, err := k.keyedFeed.CheckConnection(ctx, req)
	if err != nil || response.GetIssue() != nil {
		return response, err
	}
	known := &v1.CheckConnectionRequest{Account: &v1.Account{Access: integrations.ByCredentials(k.credentials())}, WarehouseFeed: req.GetWarehouseFeed()}
	report, err := k.warehouse.CheckConnection(ctx, known)
	response.Features = report.GetFeatures()
	return response, err
}

func (k *keyedWarehouse) credentials() map[string]string {
	return k.warehouse.Database(feedDatabase).Connection().GetAccount().GetCredentials().GetValues()
}

// admitted is target as the database knows it, or why it is refused.
func (k *keyedWarehouse) admitted(ctx context.Context, target *v1.WarehouseTableTarget) (*v1.WarehouseTableTarget, *v1.Issue) {
	response, err := k.keyedFeed.CheckConnection(ctx, &v1.CheckConnectionRequest{Account: target.GetAccount()})
	if err != nil || response.GetIssue() != nil {
		return nil, issueOf(v1.IssueKind_ISSUE_KIND_INVALID_CREDENTIALS)
	}
	known := proto.CloneOf(target)
	known.Account.Access = integrations.ByCredentials(k.credentials())
	return known, nil
}

func (k *keyedWarehouse) LoadWarehouseTable(ctx context.Context, target *v1.WarehouseTableTarget, removals integrations.WarehouseRemovalList, rows integrations.WarehouseRowList) (*v1.LoadWarehouseTableResponse, error) {
	known, issue := k.admitted(ctx, target)
	if issue != nil {
		return &v1.LoadWarehouseTableResponse{Issue: issue}, nil
	}
	return k.warehouse.LoadWarehouseTable(ctx, known, removals, rows)
}

func (k *keyedWarehouse) SwapWarehouseTable(ctx context.Context, target *v1.WarehouseTableTarget) (*v1.SwapWarehouseTableResponse, error) {
	known, issue := k.admitted(ctx, target)
	if issue != nil {
		return &v1.SwapWarehouseTableResponse{Issue: issue}, nil
	}
	return k.warehouse.SwapWarehouseTable(ctx, known)
}

// connectedByKeys is a Connection without a feed whose account has keys of its own, with their service.
func connectedByKeys(t *testing.T) (*feedDriver, *keyedWarehouse, siteapi.EntityID) {
	t.Helper()
	keyed := &keyedWarehouse{keyedFeed: keyedFeed{&integrationstest.KeyedFeed{}}}
	d := feedDriverOver(t, func(w *warehouse) integrations.Provider {
		keyed.warehouse = w
		return keyed.Provider()
	})
	// test writes: a Connection's keys are sealed by the operation, so no fixture row has them
	account, err := d.owner.SiteConnectionsCreate(t.Context(), &siteapi.SiteCreateConnectionInput{
		ProviderID: integrationstest.KeyedFeedID, Name: "Reports",
		Authorization: siteapi.ConnectionSettings{"clientId": integrationstest.KeyedFeedClientID, "clientSecret": integrationstest.KeyedFeedClientSecret},
	}, siteapi.SiteConnectionsCreateParams{WorkspaceID: d.initech})
	require.NoError(t, err)
	return d, keyed, account.ID
}

// startedByKeys is a feed whose first load is over and whose account has keys of its own, with their service. The
// next load of the Events is due, and the token it goes with was ended at the service.
func startedByKeys(t *testing.T) (*feedDriver, *keyedWarehouse, siteapi.EntityID) {
	t.Helper()
	d, keyed, connection := connectedByKeys(t)
	_, err := turnOnFeed(t, d.owner, d.initech, connection)
	require.NoError(t, err)
	d.work()
	d.assertInStep()
	d.record(plain)
	d.settle()
	d.clock.Advance(feedInterval)
	keyed.EndTokens()
	return d, keyed, connection
}

func TestSiteWarehouseFeedLoadsWithAnotherTokenOnceItsOwnWasEnded(t *testing.T) {
	d, _, connection := startedByKeys(t)

	out := d.step(t.Context())

	require.NoError(t, out.Err)
	d.assertInStep()
	assert.True(t, d.table(connection).Error.Null)
}

func TestSiteWarehouseFeedTriesAgainWhenNoTokenIsBroughtForNow(t *testing.T) {
	d, keyed, connection := startedByKeys(t)
	keyed.withheld = issueOf(v1.IssueKind_ISSUE_KIND_TEMPORARILY_UNAVAILABLE)

	out := d.step(t.Context())

	require.NoError(t, out.Err)
	failed := d.table(connection)
	assert.Equal(t, siteapi.SyncRunErrorCodeServiceUnavailable, failed.Error.Value)
	assert.True(t, failed.StoppedAt.Null)
	assert.WithinDuration(t, d.clock.Now().Add(5*time.Minute), time.Time(failed.NextLoadAt.Value), time.Second)

	keyed.withheld = nil
	d.sweep(5 * time.Minute)
	d.assertInStep()
	d.assertFollowing(connection)
}

func TestSiteWarehouseFeedStopsWhenItsKeysBringNoTokenAnyMore(t *testing.T) {
	for kind, want := range map[v1.IssueKind]siteapi.SyncRunErrorCode{
		v1.IssueKind_ISSUE_KIND_INVALID_CREDENTIALS: siteapi.SyncRunErrorCodeAuthorizationRejected,
		v1.IssueKind_ISSUE_KIND_SETUP_REQUIRED:      siteapi.SyncRunErrorCodeSetupRequired,
	} {
		t.Run(string(want), func(t *testing.T) {
			d, keyed, connection := startedByKeys(t)
			keyed.withheld = issueOf(kind)

			out := d.step(t.Context())

			require.NoError(t, out.Err)
			stopped := d.table(connection)
			assert.Equal(t, want, stopped.Error.Value)
			assert.False(t, stopped.StoppedAt.Null)
		})
	}
}

func TestSiteWarehouseFeedBringsNothingBackAfterTheAnswerToItsOtherTokenWasLost(t *testing.T) {
	d, _, connection := startedByKeys(t)
	doomed := d.record(plain)
	d.settle()
	d.database().LoseAnswer("events")

	out := d.step(t.Context())

	require.NoError(t, out.Err)
	require.Contains(t, d.rows(), doomed.ID)
	failed := d.table(connection)
	assert.Equal(t, siteapi.SyncRunErrorCodeServiceUnavailable, failed.Error.Value)
	assert.True(t, failed.StoppedAt.Null, "the refusal of the first token says nothing of the second")
	assert.Greater(t, time.Time(failed.NextLoadAt.Value).Sub(d.clock.Now()), integrations.MaxCallDuration)

	d.deleteEvent(doomed.ID)
	d.settle()
	d.sweep(integrations.MaxCallDuration)
	require.Contains(t, d.rows(), doomed.ID, "nothing is sent while the lost call may still write")
	d.sweep(5 * time.Minute)
	d.assertInStep()
	d.assertFollowing(connection)
}
