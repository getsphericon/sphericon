package site_test

import (
	"context"
	"testing"
	"time"

	"github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"google.golang.org/protobuf/proto"

	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/jobrun"
	"github.com/getsphericon/sphericon/internal/vocabulary/syncrun"
	"github.com/getsphericon/sphericon/internal/vocabulary/warehousefeedstate"
)

// keyedWarehouse is the server of databases for an account that has keys of its own: the token they bring opens
// the database, which is named after the account.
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
	return k.warehouse.Database(integrationstest.KeyedFeedClientID).Connection().GetAccount().GetCredentials().GetValues()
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

// newKeyedFeedEnv is a feed of Feedlab whose account has keys of its own, with their service. The next load of its
// Events is due, and the service ended the token it goes with.
func newKeyedFeedEnv(t *testing.T) (*feedEnv, *keyedWarehouse) {
	t.Helper()
	keyed := &keyedWarehouse{keyedFeed: keyedFeed{&integrationstest.KeyedFeed{}}}
	env := newFeedEnvOver(t, func(w *warehouse) integrations.Provider {
		keyed.warehouse = w
		return keyed.Provider()
	})
	env.gives(t, fixtures.ConnectionFeedlabKeyedID, warehousefeedstate.Events)
	return env, keyed
}

func TestWarehouseFeedLoadGoesWithAnotherTokenOnceItsOwnWasEnded(t *testing.T) {
	env, _ := newKeyedFeedEnv(t)

	out := env.load(t.Context(), fixtures.WarehouseFeedTableFeedlabKeyedEventsID)

	assert.Equal(t, jobrun.Outcome{}, out)
	sent := lo.Keys(fedRows(env.database(t, fixtures.ConnectionFeedlabKeyedID), "events"))
	assert.Equal(t, []int64{fixtures.EventFeedlabNewID}, sent)
	code := env.feedTable(t, fixtures.WarehouseFeedTableFeedlabKeyedEventsID).ErrorCode
	assert.Nil(t, code)
}

func TestWarehouseFeedLoadIsTriedAgainWhenNoTokenIsBroughtForNow(t *testing.T) {
	env, keyed := newKeyedFeedEnv(t)
	keyed.withheld = issueOf(v1.IssueKind_ISSUE_KIND_TEMPORARILY_UNAVAILABLE)

	out := env.load(t.Context(), fixtures.WarehouseFeedTableFeedlabKeyedEventsID)

	assert.Equal(t, jobrun.Outcome{}, out)
	table := env.feedTable(t, fixtures.WarehouseFeedTableFeedlabKeyedEventsID)
	assert.Equal(t, syncrun.ServiceUnavailable, lo.FromPtr(table.ErrorCode))
	assert.Nil(t, table.StoppedAt)
	assert.WithinDuration(t, env.clock.Now().Add(5*time.Minute), table.NextLoadAt, time.Second)
}

func TestWarehouseFeedLoadStopsWhenItsKeysBringNoTokenAnyMore(t *testing.T) {
	for name, tc := range map[string]struct {
		kind v1.IssueKind
		want syncrun.ErrorCode
	}{
		"refused keys":               {v1.IssueKind_ISSUE_KIND_INVALID_CREDENTIALS, syncrun.AuthorizationRejected},
		"an account to be completed": {v1.IssueKind_ISSUE_KIND_SETUP_REQUIRED, syncrun.SetupRequired},
	} {
		t.Run(name, func(t *testing.T) {
			env, keyed := newKeyedFeedEnv(t)
			keyed.withheld = issueOf(tc.kind)

			out := env.load(t.Context(), fixtures.WarehouseFeedTableFeedlabKeyedEventsID)

			assert.Equal(t, jobrun.Outcome{}, out)
			table := env.feedTable(t, fixtures.WarehouseFeedTableFeedlabKeyedEventsID)
			assert.Equal(t, tc.want, lo.FromPtr(table.ErrorCode))
			assert.WithinDuration(t, env.clock.Now(), lo.FromPtr(table.StoppedAt), time.Second)
		})
	}
}

// The refusal of the first token says nothing of the second, whose call may still write, so nothing is sent before it
// has to be over.
func TestWarehouseFeedLoadWaitsForTheCallWithItsOtherTokenWhoseAnswerWasLost(t *testing.T) {
	env, _ := newKeyedFeedEnv(t)
	env.database(t, fixtures.ConnectionFeedlabKeyedID).LoseAnswer("events")

	out := env.load(t.Context(), fixtures.WarehouseFeedTableFeedlabKeyedEventsID)

	assert.Equal(t, jobrun.Outcome{}, out)
	table := env.feedTable(t, fixtures.WarehouseFeedTableFeedlabKeyedEventsID)
	assert.Equal(t, syncrun.ServiceUnavailable, lo.FromPtr(table.ErrorCode))
	assert.Nil(t, table.StoppedAt)
	assert.True(t, lo.FromPtr(table.LeaseEndsAt).After(env.clock.Now().Add(integrations.MaxCallDuration)))
	assert.False(t, table.NextLoadAt.Before(lo.FromPtr(table.LeaseEndsAt)))
}
