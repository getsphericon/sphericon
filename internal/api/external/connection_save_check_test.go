package external_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/internal/fixtures"

	integrationexecutor "github.com/getsphericon/integrations/executor"
	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/providers/vonage"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// rejectingExecutor is a Provider registry whose connection check refuses the secret "wrong-secret".
type rejectingExecutor struct{ *integrationexecutor.Registry }

func (e rejectingExecutor) CheckConnection(_ context.Context, req *integrationv1.CheckConnectionRequest) (*integrationv1.CheckConnectionResponse, error) {
	if req.GetAccount().GetCredentials().GetValues()["apiSecret"] == "wrong-secret" {
		return &integrationv1.CheckConnectionResponse{
			Access: integrationv1.CheckState_CHECK_STATE_UNAVAILABLE, Issue: &integrationv1.Issue{Kind: integrationv1.IssueKind_ISSUE_KIND_INVALID_CREDENTIALS},
		}, nil
	}
	return &integrationv1.CheckConnectionResponse{Access: integrationv1.CheckState_CHECK_STATE_AVAILABLE}, nil
}

func TestExternalConnectionRefusesCredentialsTheProviderRejects(t *testing.T) {
	registry := integrationexecutor.NewRegistry()
	require.NoError(t, registry.Register(vonage.New(&http.Client{}, "")))
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(rejectingExecutor{registry}))
	manager := env.ExternalWithToken(t, env.ScopedBearer(t, apitokens.Scopes...))
	form := &externalapi.CreateConnectionInput{
		Name:          "Refused account",
		ProviderID:    "vonage",
		Authorization: testhelper.ExternalAccess(nil, map[string]string{"apiKey": "fixture-key", "apiSecret": "wrong-secret"}),
		Sender:        firstSenderOf("vonage", externalapi.IntegrationChannelSMS, externalapi.SenderValues{"from": "Acme"}),
	}
	before := env.Unscoped.Connection.Query().Where(connection.WorkspaceID(fixtures.AcmeID)).IDsX(t.Context())

	_, err := manager.ConnectionsCreate(t.Context(), form, externalapi.ConnectionsCreateParams{})

	problem := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.FieldDetails(problem.Errors), "/authorization")
	after := env.Unscoped.Connection.Query().Where(connection.WorkspaceID(fixtures.AcmeID)).IDsX(t.Context())
	assert.ElementsMatch(t, before, after)
}
