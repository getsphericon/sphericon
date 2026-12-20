package jobs_test

import (
	"context"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
)

// firstSenderOf is the first sender an account of a sending Provider is saved with: such an account
// is never saved alone.
func firstSenderOf(provider string, channel siteapi.IntegrationChannel, values siteapi.SiteSenderValues) siteapi.OptFirstSenderInput {
	return siteapi.NewOptFirstSenderInput(siteapi.FirstSenderInput{
		Config: siteapi.FirstSenderConfigInput{OneOf: siteapi.NewFirstSenderGenericConfigFirstSenderConfigInputSum(
			siteapi.FirstSenderGenericConfig{Kind: siteapi.FirstSenderGenericConfigKindGeneric, ProviderId: provider, Channel: channel, Values: values},
		)},
	})
}

// smsFirstSender is the first sender of an SMS account, sending from from.
func smsFirstSender(provider, from string) siteapi.OptFirstSenderInput {
	return firstSenderOf(provider, siteapi.IntegrationChannelSMS, siteapi.SiteSenderValues{"from": from})
}

// senderOfAccount is the sender the account was saved with.
func senderOfAccount(t *testing.T, ctx context.Context, c *siteapi.Client, workspace, account siteapi.EntityId) *siteapi.SiteIntegrationResource {
	t.Helper()
	rows, err := c.SiteIntegrationsList(ctx, siteapi.SiteIntegrationsListParams{WorkspaceId: workspace})
	require.NoError(t, err)
	row, ok := lo.Find(rows, func(r siteapi.SiteIntegrationResource) bool {
		cfg, isGeneric := r.Config.OneOf.GetSiteGenericConfig()
		return isGeneric && cfg.ConnectionId.Or("") == account
	})
	require.True(t, ok)
	return &row
}
