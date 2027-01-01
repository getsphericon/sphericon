package external_test

import (
	"context"
	"net/http"
	"testing"

	integrationexecutor "github.com/getsphericon/integrations/executor"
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
type smsAccountExecutor struct{ *integrationexecutor.Registry }

func (smsAccountExecutor) CheckConnection(context.Context, *integrationv1.CheckConnectionRequest) (*integrationv1.CheckConnectionResponse, error) {
	return &integrationv1.CheckConnectionResponse{
		Access: integrationv1.CheckState_CHECK_STATE_AVAILABLE,
		Features: []*integrationv1.FeatureCheck{
			{Capability: integrationv1.Capability_CAPABILITY_SMS_SEND, Availability: integrationv1.CheckState_CHECK_STATE_AVAILABLE},
		},
	}, nil
}

// POST /connections/{connectionId}/checks answers what the saved account can do and records nothing:
// the Connection is stored as it was and no Audit entry is written.
func TestExternalConnectionCheckAnswersTheCapabilitiesAndRecordsNothing(t *testing.T) {
	registry := integrationexecutor.NewRegistry()
	require.NoError(t, registry.Register(vonage.New(&http.Client{}, "")))
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(smsAccountExecutor{registry}))
	manager := env.ExternalWithToken(t, env.ScopedBearer(t, apitokens.Scopes...))
	params := externalapi.ConnectionsCreateCheckParams{ConnectionID: entityIDString(fixtures.ConnectionAcmeVonageID)}
	before := env.Unscoped.Connection.GetX(t.Context(), fixtures.ConnectionAcmeVonageID)

	// test writes: the check is the operation under test.
	report, err := manager.ConnectionsCreateCheck(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, externalapi.ConnectionCheckStateAvailable, report.Access)
	assert.Equal(t, []externalapi.ConnectionFeatureCheck{{
		Capability: externalapi.ProviderCapabilitySMSSend, Availability: externalapi.ConnectionCheckStateAvailable,
	}, {
		Capability: externalapi.ProviderCapabilityDeliveryCallbacks, Availability: externalapi.ConnectionCheckStateUnavailable,
		Issue:     externalapi.NewOptConnectionCheckIssue(externalapi.ConnectionCheckIssueSetupRequired),
		HookState: externalapi.NewOptConnectionHookState(externalapi.ConnectionHookStateSetupRequired),
	}}, report.Features)
	after := env.Unscoped.Connection.GetX(t.Context(), fixtures.ConnectionAcmeVonageID)
	assert.Equal(t, before.Revision, after.Revision)
	assert.Equal(t, before.UpdatedAt, after.UpdatedAt)
	assert.Equal(t, before.AuthorizationEncrypted, after.AuthorizationEncrypted)
	audited := env.AuditEntries(t, fixtures.AcmeID)
	assert.Empty(t, audited)
}
