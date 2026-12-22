package external_test

import (
	"context"
	"net/http"
	"testing"

	providerexec "github.com/getsphericon/integrations"
	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/providers/vonage"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// smsAccountExecutor is a Provider registry whose connection check finds an account able to send SMS.
type smsAccountExecutor struct{ *providerexec.Registry }

func (smsAccountExecutor) CheckConnection(context.Context, *integrationv1.CheckConnectionRequest) (*integrationv1.CheckConnectionResponse, error) {
	return &integrationv1.CheckConnectionResponse{
		Access: integrationv1.CheckState_CHECK_STATE_AVAILABLE,
		Features: []*integrationv1.FeatureCheck{
			{Capability: integrationv1.Capability_CAPABILITY_SMS_SEND, Availability: integrationv1.CheckState_CHECK_STATE_AVAILABLE},
		},
	}, nil
}

// POST /connections/{connectionId}/checks answers what the saved account can do and records nothing:
// the Connection and its audit entries read the same afterwards.
func TestExternalConnectionCheckAnswersTheCapabilitiesAndRecordsNothing(t *testing.T) {
	registry := providerexec.NewRegistry()
	require.NoError(t, registry.Register(vonage.New(&http.Client{}, "")))
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(smsAccountExecutor{registry}))
	id := entityIDString(fixtures.ConnectionAcmeVonageID)
	manager := env.ExternalWithToken(t, env.ScopedBearer(t, apitokens.Scopes...))
	connection := externalapi.ConnectionsGetParams{ConnectionID: id}
	audit := externalapi.AuditEntriesListParams{TargetType: externalapi.NewOptString("connection"), TargetID: externalapi.NewOptString(string(id))}
	connectionBefore, err := manager.ConnectionsGet(t.Context(), connection)
	require.NoError(t, err)
	auditBefore, err := manager.AuditEntriesList(t.Context(), audit)
	require.NoError(t, err)

	// test writes: the check is the operation under test.
	report, err := manager.ConnectionsCreateCheck(t.Context(), externalapi.ConnectionsCreateCheckParams{ConnectionID: id})

	require.NoError(t, err)
	assert.Equal(t, externalapi.ConnectionCheckStateAvailable, report.Access)
	assert.Contains(t, report.Features, externalapi.ConnectionFeatureCheck{
		Capability: externalapi.ProviderCapabilitySMSSend, Availability: externalapi.ConnectionCheckStateAvailable,
	})
	connectionAfter, err := manager.ConnectionsGet(t.Context(), connection)
	require.NoError(t, err)
	assert.Equal(t, connectionBefore, connectionAfter)
	auditAfter, err := manager.AuditEntriesList(t.Context(), audit)
	require.NoError(t, err)
	assert.Equal(t, auditBefore.Items, auditAfter.Items)
}

// The check needs the write scope: reading Integrations is not enough.
func TestExternalConnectionCheckNeedsTheWriteScope(t *testing.T) {
	env := testhelper.Setup(t)
	reader := env.ExternalScoped(t, apitokens.ScopeIntegrationsRead)

	_, err := reader.ConnectionsCreateCheck(t.Context(), externalapi.ConnectionsCreateCheckParams{ConnectionID: entityIDString(fixtures.ConnectionAcmeVonageID)})

	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
}
