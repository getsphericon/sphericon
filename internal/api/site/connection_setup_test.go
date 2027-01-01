package site_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// senderOf is a sender of the Provider on the Channel with the values.
func senderOf(provider providers.ID, channel channels.Channel, values map[string]string) *integrations.CreateInput {
	return &integrations.CreateInput{Config: integrations.ConfigInput{
		Generic: &integrations.GenericConfig{ProviderID: provider, Channel: channel, Values: values},
	}}
}

// streamOf names an Import stream of the account for a caller who may take everything it brings.
func streamOf(account int64, stream string) connections.StreamImportCommand {
	allowed := func() error { return nil }
	return connections.StreamImportCommand{
		Target:    connections.ImportTarget{ConnectionID: account, StreamID: stream},
		Authority: connections.ImportAuthority{Contacts: allowed, Events: allowed},
	}
}

// accountSenders are the senders saved on the account, which no response about the account shows.
func accountSenders(t *testing.T, env *testhelper.TestEnv, workspace, account int64) []integrations.View {
	t.Helper()
	senders, err := testhelper.Module[*integrations.Module](env).All(t.Context(), scoped.New(env.DB, workspace))
	require.NoError(t, err)
	return lo.Filter(senders, func(sender integrations.View, _ int) bool {
		return lo.FromPtr(sender.Row.ConnectionID) == account
	})
}

// senderAddresses are the addresses the senders send from.
func senderAddresses(senders []integrations.View) []string {
	return lo.Map(senders, func(sender integrations.View, _ int) string { return sender.Config.Generic.Address })
}

// accountsNamed are the accounts of the Workspace saved under the name.
func accountsNamed(t *testing.T, env *testhelper.TestEnv, workspace int64, name string) []int64 {
	t.Helper()
	ids, err := scoped.New(env.DB, workspace).Connection().Query().Where(connection.Name(name)).IDs(t.Context())
	require.NoError(t, err)
	return ids
}

// storedAccount is a Connection as its row holds it, the authorization opened.
type storedAccount struct {
	Name, ProviderID string
	Authorization    map[string]string
}

func storedAccountOf(t *testing.T, env *testhelper.TestEnv, id int64) storedAccount {
	t.Helper()
	row, err := env.Unscoped.Connection.Get(t.Context(), id)
	require.NoError(t, err)
	authorization, err := secrets.OpenJSON[map[string]string](env.Cipher, row.AuthorizationEncrypted)
	require.NoError(t, err)
	return storedAccount{row.Name, string(row.ProviderID), authorization}
}

// storedSender is a sender as its row holds it, the values of its config opened.
type storedSender struct {
	Connection int64
	Channel    channels.Channel
	Enabled    bool
	Values     map[string]string
}

func storedSenderOf(t *testing.T, env *testhelper.TestEnv, id int64) storedSender {
	t.Helper()
	row, err := env.Unscoped.Integration.Get(t.Context(), id)
	require.NoError(t, err)
	config, err := secrets.OpenJSON[messaging.GenericSenderConfig](env.Cipher, row.ConfigEncrypted)
	require.NoError(t, err)
	return storedSender{lo.FromPtr(row.ConnectionID), row.Channel, row.Enabled, config.Values}
}

// storedSenderConfigOf is the sender's stored config, opened.
func storedSenderConfigOf(t *testing.T, env *testhelper.TestEnv, id int64) messaging.GenericSenderConfig {
	t.Helper()
	row, err := env.Unscoped.Integration.Get(t.Context(), id)
	require.NoError(t, err)
	config, err := secrets.OpenJSON[messaging.GenericSenderConfig](env.Cipher, row.ConfigEncrypted)
	require.NoError(t, err)
	return config
}

// storedSenders are the account's senders as their rows hold them.
func storedSenders(t *testing.T, env *testhelper.TestEnv, workspace, account int64) []string {
	t.Helper()
	return lo.Map(accountSenders(t, env, workspace, account), func(sender integrations.View, _ int) string {
		return sender.Row.String() + sender.Row.ConfigEncrypted
	})
}
