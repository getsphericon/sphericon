package external_test

import (
	"net/http"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/ent/integration"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// fixtureAccount is an account of the fixture sending Provider saved with sender.
func fixtureAccount(sender externalapi.OptFirstSenderInput) *externalapi.CreateConnectionInput {
	return &externalapi.CreateConnectionInput{
		Name: "Fixture account", ProviderID: testhelper.FixtureSendingProviderID,
		Authorization: testhelper.ExternalAccess(nil, map[string]string{"apiKey": "fixture-key"}), Sender: sender,
	}
}

// fixtureAccountSetup is the Instance with the fixture sending Provider and a token that writes
// Integrations of Acme.
func fixtureAccountSetup(t *testing.T) (*testhelper.TestEnv, *externalapi.Client) {
	t.Helper()
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(testhelper.FixtureSendingExecutor(t)))
	c := env.ExternalScoped(t, integrationAuditScopes...)
	return env, c
}

// An account of a Provider the app has never heard of is saved with its first sender in one request
// (ADR 0319), and the sender sends through it. Both are audited under the token (#3410).
func TestExternalConnectionCreatesWithItsFirstSender(t *testing.T) {
	env, manager := fixtureAccountSetup(t)
	form := fixtureAccount(firstSenderOf(testhelper.FixtureSendingProviderID, externalapi.IntegrationChannelEmail, externalapi.SenderValues{"from": gofakeit.New(1).Email()}))

	created, err := manager.ConnectionsCreate(t.Context(), form, externalapi.ConnectionsCreateParams{})

	require.NoError(t, err)
	sender := env.Unscoped.Integration.Query().Where(integration.ConnectionID(testhelper.Key(created.Response.ID))).OnlyX(t.Context())
	assert.Equal(t, string(form.Sender.Value.Name), sender.Name)
	queued := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	actions := lo.Map(queued, func(e *events.AuditEntry, _ int) auditaction.Action { return e.Action })
	require.Equal(t, []auditaction.Action{"connection.create", "integration.create"}, actions)
	actor := tokenActor(t, env, integrationAuditScopes...)
	actors := lo.Map(queued, func(e *events.AuditEntry, _ int) events.Actor { return e.Actor })
	assert.Equal(t, []events.Actor{actor, actor}, actors)
}

// A refusal of the sender takes the account with it, and an account of a sending Provider needs one.
func TestExternalConnectionIsNotSavedWithoutAnAcceptedSender(t *testing.T) {
	for name, tc := range map[string]struct {
		sender externalapi.OptFirstSenderInput
		field  string
	}{
		"a refused sender is reported under the sender": {
			firstSenderOf(testhelper.FixtureSendingProviderID, externalapi.IntegrationChannelEmail, externalapi.SenderValues{"from": ""}),
			"/sender/config/values/from",
		},
		"no sender is refused at the sender": {externalapi.OptFirstSenderInput{}, "/sender"},
	} {
		t.Run(name, func(t *testing.T) {
			env, manager := fixtureAccountSetup(t)
			accountsBefore := env.Unscoped.Connection.Query().Where(connection.WorkspaceID(fixtures.AcmeID)).IDsX(t.Context())
			sendersBefore := env.Unscoped.Integration.Query().Where(integration.WorkspaceID(fixtures.AcmeID)).IDsX(t.Context())

			_, err := manager.ConnectionsCreate(t.Context(), fixtureAccount(tc.sender), externalapi.ConnectionsCreateParams{})

			problem := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
			assert.Contains(t, testhelper.FieldDetails(problem.Errors), tc.field)
			accounts := env.Unscoped.Connection.Query().Where(connection.WorkspaceID(fixtures.AcmeID)).IDsX(t.Context())
			senders := env.Unscoped.Integration.Query().Where(integration.WorkspaceID(fixtures.AcmeID)).IDsX(t.Context())
			assert.ElementsMatch(t, accountsBefore, accounts, "no half-saved account")
			assert.ElementsMatch(t, sendersBefore, senders)
		})
	}
}
