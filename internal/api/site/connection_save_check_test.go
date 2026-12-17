package site_test

import (
	"context"
	"errors"
	"net/http"
	"sync/atomic"
	"testing"

	providerexec "github.com/getsphericon/integrations"
	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/vonage"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// verdictExecutor is a Provider registry whose connection check answers by the secret it is given:
// "wrong-secret" is refused, and any other secret gets the verdict the test sets.
type verdictExecutor struct {
	providerexec.Executor

	calls   atomic.Int32
	verdict func() (*integrationv1.CheckConnectionResponse, error)
}

func (e *verdictExecutor) CheckConnection(_ context.Context, req *integrationv1.CheckConnectionRequest) (*integrationv1.CheckConnectionResponse, error) {
	e.calls.Add(1)
	if req.GetCredentials()["apiSecret"] == "wrong-secret" {
		return &integrationv1.CheckConnectionResponse{
			Access: integrationv1.CheckState_CHECK_STATE_UNAVAILABLE, Issue: integrationv1.CheckIssue_CHECK_ISSUE_INVALID_CREDENTIALS,
		}, nil
	}
	if e.verdict == nil {
		return &integrationv1.CheckConnectionResponse{Access: integrationv1.CheckState_CHECK_STATE_AVAILABLE}, nil
	}
	return e.verdict()
}

func newVerdictExecutor(t *testing.T) *verdictExecutor {
	t.Helper()
	registry := providerexec.NewRegistry()
	require.NoError(t, registry.Register(vonage.New(&http.Client{}, "")))
	return &verdictExecutor{Executor: registry}
}

func answer(access integrationv1.CheckState, issue integrationv1.CheckIssue) func() (*integrationv1.CheckConnectionResponse, error) {
	return func() (*integrationv1.CheckConnectionResponse, error) {
		return &integrationv1.CheckConnectionResponse{Access: access, Issue: issue}, nil
	}
}

func TestSiteConnectionRefusesCredentialsTheProviderRejectsAtCreation(t *testing.T) {
	executor := newVerdictExecutor(t)
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(executor))
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	acme := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)
	ctx := t.Context()
	before, err := owner.SiteConnectionsList(ctx, siteapi.SiteConnectionsListParams{WorkspaceId: acme})
	require.NoError(t, err)

	_, err = owner.SiteConnectionsCreate(ctx, &siteapi.CreateConnectionInput{
		Name:          "Refused account",
		Authorization: siteapi.ConnectionSettings{"apiKey": "fixture-key", "apiSecret": "wrong-secret"},
	}, siteapi.SiteConnectionsCreateParams{WorkspaceId: acme})
	problem := testhelper.SiteRefusal(t, err, http.StatusBadRequest)

	assert.Contains(t, testhelper.FieldDetails(problem.Errors), "/authorization")
	assert.NotContains(t, problem.Detail.Value, "wrong-secret")
	after, err := owner.SiteConnectionsList(ctx, siteapi.SiteConnectionsListParams{WorkspaceId: acme})
	require.NoError(t, err)
	assert.Equal(t, before, after)
}

func TestSiteConnectionIsSavedWhenTheCheckIsNotAnAnswerAboutTheCredentials(t *testing.T) {
	for name, verdict := range map[string]func() (*integrationv1.CheckConnectionResponse, error){
		"unsupported": answer(integrationv1.CheckState_CHECK_STATE_UNKNOWN, integrationv1.CheckIssue_CHECK_ISSUE_UNSUPPORTED),
		"unknown":     answer(integrationv1.CheckState_CHECK_STATE_UNKNOWN, integrationv1.CheckIssue_CHECK_ISSUE_UNSPECIFIED),
		"unreachable": func() (*integrationv1.CheckConnectionResponse, error) { return nil, errors.New("provider down") },
		"temporarily unavailable": answer(integrationv1.CheckState_CHECK_STATE_UNKNOWN,
			integrationv1.CheckIssue_CHECK_ISSUE_TEMPORARILY_UNAVAILABLE),
		"permission denied": answer(integrationv1.CheckState_CHECK_STATE_UNAVAILABLE, integrationv1.CheckIssue_CHECK_ISSUE_PERMISSION_DENIED),
		"setup required":    answer(integrationv1.CheckState_CHECK_STATE_UNAVAILABLE, integrationv1.CheckIssue_CHECK_ISSUE_SETUP_REQUIRED),
	} {
		t.Run(name, func(t *testing.T) {
			executor := newVerdictExecutor(t)
			executor.verdict = verdict
			env := testhelper.Setup(t, testhelper.WithProviderExecutor(executor))
			owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
			acme := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)

			// test writes: the account is saved although the check could not confirm it.
			created, err := owner.SiteConnectionsCreate(t.Context(), &siteapi.CreateConnectionInput{
				Name:          "Unconfirmed account",
				Authorization: siteapi.ConnectionSettings{"apiKey": "fixture-key", "apiSecret": "fixture-secret"},
			}, siteapi.SiteConnectionsCreateParams{WorkspaceId: acme})
			require.NoError(t, err)
			assert.Equal(t, "vonage", created.ProviderId)
			assert.EqualValues(t, 1, executor.calls.Load())
		})
	}
}

func TestSiteConnectionKeepsItsCredentialsWhenNewOnesAreRejected(t *testing.T) {
	executor := newVerdictExecutor(t)
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(executor))
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	acme := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)
	ctx := t.Context()
	// test writes: an account to change the credentials of.
	account, err := owner.SiteConnectionsCreate(ctx, &siteapi.CreateConnectionInput{
		Name:          "Rotated account",
		Authorization: siteapi.ConnectionSettings{"apiKey": "fixture-key", "apiSecret": "fixture-secret"},
	}, siteapi.SiteConnectionsCreateParams{WorkspaceId: acme})
	require.NoError(t, err)
	update := siteapi.SiteConnectionsUpdateParams{WorkspaceId: acme, ID: account.ID}

	_, err = owner.SiteConnectionsUpdate(ctx, &siteapi.UpdateConnectionInput{
		Name:          account.Name,
		Authorization: siteapi.NewOptConnectionSettings(siteapi.ConnectionSettings{"apiSecret": "wrong-secret"}),
	}, update)
	problem := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.FieldDetails(problem.Errors), "/authorization")

	// The stored credentials are still the ones the check is run on.
	var checked string
	executor.verdict = nil
	executor.calls.Store(0)
	report, err := owner.SiteConnectionsCheck(ctx, siteapi.SiteConnectionsCheckParams{WorkspaceId: acme, ID: account.ID})
	require.NoError(t, err)
	assert.Equal(t, "available", report.Access, checked)
	assert.EqualValues(t, 1, executor.calls.Load())
}

func TestSiteConnectionIsUpdatedWhenTheCheckOfNewCredentialsDoesNotAnswer(t *testing.T) {
	executor := newVerdictExecutor(t)
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(executor))
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	acme := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)
	ctx := t.Context()
	// test writes: an account to change the credentials of while the Provider is down.
	account, err := owner.SiteConnectionsCreate(ctx, &siteapi.CreateConnectionInput{
		Name:          "Rotated account",
		Authorization: siteapi.ConnectionSettings{"apiKey": "fixture-key", "apiSecret": "fixture-secret"},
	}, siteapi.SiteConnectionsCreateParams{WorkspaceId: acme})
	require.NoError(t, err)
	executor.verdict = func() (*integrationv1.CheckConnectionResponse, error) { return nil, errors.New("provider down") }

	updated, err := owner.SiteConnectionsUpdate(ctx, &siteapi.UpdateConnectionInput{
		Name:          "Renamed account",
		Authorization: siteapi.NewOptConnectionSettings(siteapi.ConnectionSettings{"apiSecret": "rotated-secret"}),
	}, siteapi.SiteConnectionsUpdateParams{WorkspaceId: acme, ID: account.ID})
	require.NoError(t, err)
	assert.Equal(t, siteapi.Name("Renamed account"), updated.Name)
}

func TestSiteConnectionRenameCallsNoProvider(t *testing.T) {
	executor := newVerdictExecutor(t)
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(executor))
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	acme := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)
	ctx := t.Context()
	// test writes: an account to rename.
	account, err := owner.SiteConnectionsCreate(ctx, &siteapi.CreateConnectionInput{
		Name:          "First name",
		Authorization: siteapi.ConnectionSettings{"apiKey": "fixture-key", "apiSecret": "fixture-secret"},
	}, siteapi.SiteConnectionsCreateParams{WorkspaceId: acme})
	require.NoError(t, err)
	executor.calls.Store(0)

	_, err = owner.SiteConnectionsUpdate(ctx, &siteapi.UpdateConnectionInput{Name: "Second name"},
		siteapi.SiteConnectionsUpdateParams{WorkspaceId: acme, ID: account.ID})
	require.NoError(t, err)
	assert.Zero(t, executor.calls.Load())
}
