package integrations_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/ent/integration"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// A deleted Workspace gets no managed account: the operator addresses a Workspace by its id, so the
// operation itself refuses one that is not live, before anything is stored.
func TestProvisionManagedRefusesADeletedWorkspace(t *testing.T) {
	executor, _ := testhelper.FixtureSMSHookExecutor(t, false)
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(executor))
	ctx := t.Context()
	module := testhelper.Module[*integrations.Module](env)
	const account, sender = "Operator account", "Operator sender"
	input := integrations.ManagedInput{
		Channel: channels.SMS,
		Sender:  map[string]string{"from": sender},
		Account: connections.ManagedInput{CreateInput: connections.CreateInput{
			Name: account, ProviderID: testhelper.FixtureSMSHookProviderID, Authorization: map[string]string{"apiKey": "key"},
		}},
	}
	stored := func(s *scoped.Scoped) (accounts []*ent.Connection, senders []*ent.Integration) {
		accounts, err := s.Connection().Query().Where(connection.Name(account)).All(ctx)
		require.NoError(t, err)
		senders, err = s.Integration().Query().Where(integration.Name(sender)).All(ctx)
		require.NoError(t, err)
		return accounts, senders
	}

	doomed := scoped.New(env.DB, fixtures.DoomedID)
	// test writes: the operation under test
	_, err := module.ProvisionManaged(ctx, doomed, input)
	require.ErrorIs(t, err, workspaces.ErrNotFound)
	accounts, senders := stored(doomed)
	assert.Empty(t, accounts)
	assert.Empty(t, senders)

	// The same input is stored for a live Workspace, so the refusal is of the deletion alone.
	lacuna := scoped.New(env.DB, fixtures.LacunaID)
	// test writes: the operation under test
	view, err := module.ProvisionManaged(ctx, lacuna, input)
	require.NoError(t, err)
	accounts, senders = stored(lacuna)
	accountIDs := lo.Map(accounts, func(c *ent.Connection, _ int) int64 { return c.ID })
	senderIDs := lo.Map(senders, func(i *ent.Integration, _ int) int64 { return i.ID })
	assert.Equal(t, []int64{*view.Config.Generic.ConnectionID}, accountIDs)
	assert.Equal(t, []int64{view.Row.ID}, senderIDs)
}
