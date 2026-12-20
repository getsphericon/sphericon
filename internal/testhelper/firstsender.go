package testhelper

import (
	"context"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
)

// FirstSenderOf is the first sender an account is saved with: an account of a sending Provider is
// saved with one, written as the generic sender it becomes. Its Connection is the account being created.
func FirstSenderOf(sender siteapi.SiteGenericConfigInput) siteapi.OptFirstSenderInput {
	return siteapi.NewOptFirstSenderInput(siteapi.FirstSenderInput{
		Config: siteapi.FirstSenderConfigInput{OneOf: siteapi.NewFirstSenderGenericConfigFirstSenderConfigInputSum(
			siteapi.FirstSenderGenericConfig{
				Kind: siteapi.FirstSenderGenericConfigKindGeneric, ProviderId: sender.ProviderId,
				Channel: sender.Channel, Values: sender.Values,
			},
		)},
	})
}

// SenderOfAccount is the one sender sending through the account, read as the Workspace's owner reads
// it: an account is saved with its first sender, and a Provider that takes one sender per account has
// no other.
func SenderOfAccount(ctx context.Context, tb testing.TB, actor *siteapi.Client, workspace, account siteapi.EntityId) *siteapi.SiteIntegrationResource {
	tb.Helper()
	rows, err := actor.SiteIntegrationsList(ctx, siteapi.SiteIntegrationsListParams{WorkspaceId: workspace})
	require.NoError(tb, err)
	senders := lo.Filter(rows, func(row siteapi.SiteIntegrationResource, _ int) bool {
		config, ok := row.Config.OneOf.GetSiteGenericConfig()
		return ok && config.ConnectionId.Or("") == account
	})
	sender, ok := lo.First(senders)
	require.True(tb, ok, "account %s has no sender", account)
	ids := lo.Map(senders, func(row siteapi.SiteIntegrationResource, _ int) siteapi.EntityId { return row.ID })
	require.Equal(tb, []siteapi.EntityId{sender.ID}, ids, "account %s sends through that one sender", account)
	return &sender
}
