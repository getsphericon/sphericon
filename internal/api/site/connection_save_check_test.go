package site_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	integrationexecutor "github.com/getsphericon/integrations/executor"
	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/providers/vonage"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// verdictExecutor is a Provider registry whose connection check answers by the secret it is given:
// "wrong-secret" is refused, and any other secret gets the verdict the test sets.
type verdictExecutor struct {
	*integrationexecutor.Registry

	verdict func() (*integrationv1.CheckConnectionResponse, error)
	checked []string
}

func (e *verdictExecutor) CheckConnection(_ context.Context, req *integrationv1.CheckConnectionRequest) (*integrationv1.CheckConnectionResponse, error) {
	secret := req.GetAccount().GetCredentials().GetValues()["apiSecret"]
	e.checked = append(e.checked, secret)
	if secret == "wrong-secret" {
		return &integrationv1.CheckConnectionResponse{
			Access: integrationv1.CheckState_CHECK_STATE_UNAVAILABLE, Issue: &integrationv1.Issue{Kind: integrationv1.IssueKind_ISSUE_KIND_INVALID_CREDENTIALS},
		}, nil
	}
	if e.verdict == nil {
		return &integrationv1.CheckConnectionResponse{Access: integrationv1.CheckState_CHECK_STATE_AVAILABLE}, nil
	}
	return e.verdict()
}

func newVerdictExecutor(t *testing.T) *verdictExecutor {
	t.Helper()
	registry := integrationexecutor.NewRegistry()
	require.NoError(t, registry.Register(vonage.New(&http.Client{}, "")))
	return &verdictExecutor{Registry: registry}
}

func answer(access integrationv1.CheckState, issue integrationv1.IssueKind) func() (*integrationv1.CheckConnectionResponse, error) {
	return func() (*integrationv1.CheckConnectionResponse, error) {
		return &integrationv1.CheckConnectionResponse{Access: access, Issue: &integrationv1.Issue{Kind: issue}}, nil
	}
}

func TestSiteConnectionRefusesCredentialsTheProviderRejectsAtCreation(t *testing.T) {
	executor := newVerdictExecutor(t)
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(executor))
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	acme := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	ctx := t.Context()
	before, err := owner.SiteConnectionsList(ctx, siteapi.SiteConnectionsListParams{WorkspaceID: acme})
	require.NoError(t, err)

	_, err = owner.SiteConnectionsCreate(ctx, &siteapi.SiteCreateConnectionInput{
		ProviderID:    "vonage",
		Name:          "Refused account",
		Authorization: siteapi.ConnectionSettings{"apiKey": "fixture-key", "apiSecret": "wrong-secret"},
		Sender:        smsFirstSender("vonage"),
	}, siteapi.SiteConnectionsCreateParams{WorkspaceID: acme})
	problem := testhelper.SiteRefusal(t, err, http.StatusBadRequest)

	assert.Contains(t, map[string]string(problem.Fields), "authorization")
	assert.NotContains(t, testhelper.SiteMessage(problem), "wrong-secret")
	after, err := owner.SiteConnectionsList(ctx, siteapi.SiteConnectionsListParams{WorkspaceID: acme})
	require.NoError(t, err)
	assert.Equal(t, before, after)
}

func TestSiteConnectionIsSavedWhenTheCheckIsNotAnAnswerAboutTheCredentials(t *testing.T) {
	for name, verdict := range map[string]func() (*integrationv1.CheckConnectionResponse, error){
		"unsupported": answer(integrationv1.CheckState_CHECK_STATE_UNKNOWN, integrationv1.IssueKind_ISSUE_KIND_UNSUPPORTED),
		"unknown":     answer(integrationv1.CheckState_CHECK_STATE_UNKNOWN, integrationv1.IssueKind_ISSUE_KIND_UNSPECIFIED),
		"unreachable": func() (*integrationv1.CheckConnectionResponse, error) { return nil, errors.New("provider down") },
		"temporarily unavailable": answer(integrationv1.CheckState_CHECK_STATE_UNKNOWN,
			integrationv1.IssueKind_ISSUE_KIND_TEMPORARILY_UNAVAILABLE),
	} {
		t.Run(name, func(t *testing.T) {
			executor := newVerdictExecutor(t)
			executor.verdict = verdict
			env := testhelper.Setup(t, testhelper.WithProviderExecutor(executor))
			owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
			acme := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)

			// test writes: the account is saved although the check could not confirm it.
			created, err := owner.SiteConnectionsCreate(t.Context(), &siteapi.SiteCreateConnectionInput{
				ProviderID:    "vonage",
				Name:          "Unconfirmed account",
				Authorization: siteapi.ConnectionSettings{"apiKey": "fixture-key", "apiSecret": "fixture-secret"},
				Sender:        smsFirstSender("vonage"),
			}, siteapi.SiteConnectionsCreateParams{WorkspaceID: acme})
			require.NoError(t, err)
			assert.Equal(t, "vonage", created.ProviderID)
		})
	}
}

func TestSiteDeniedCapabilityCanBeSavedOnlyWithADisabledSender(t *testing.T) {
	for name, verdict := range map[string]func() (*integrationv1.CheckConnectionResponse, error){
		"permission denied": answer(integrationv1.CheckState_CHECK_STATE_UNAVAILABLE, integrationv1.IssueKind_ISSUE_KIND_PERMISSION_DENIED),
		"setup required":    answer(integrationv1.CheckState_CHECK_STATE_UNAVAILABLE, integrationv1.IssueKind_ISSUE_KIND_SETUP_REQUIRED),
	} {
		t.Run(name, func(t *testing.T) {
			executor := newVerdictExecutor(t)
			executor.verdict = verdict
			env := testhelper.Setup(t, testhelper.WithProviderExecutor(executor))
			owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteConnectionsCreateParams{WorkspaceID: acme()}
			input := &siteapi.SiteCreateConnectionInput{
				ProviderID: "vonage", Name: "Restricted account",
				Authorization: siteapi.ConnectionSettings{"apiKey": "fixture-key", "apiSecret": "fixture-secret"},
				Sender:        smsFirstSender("vonage"),
			}
			_, err := owner.SiteConnectionsCreate(t.Context(), input, params)
			problem := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Contains(t, map[string]string(problem.Fields), "sender.config.connectionId")

			// test writes: the same credentials may be saved without activating a denied capability.
			input.Sender.Value.Enabled = siteapi.NewOptBool(false)
			created, err := owner.SiteConnectionsCreate(t.Context(), input, params)
			require.NoError(t, err)
			sender := senderOfAccount(t.Context(), t, owner, params.WorkspaceID, created.ID)
			assert.False(t, sender.Enabled)
		})
	}
}

func TestSiteConnectionReplacesAuthorizationOnlyWhenTheProviderAcceptsIt(t *testing.T) {
	executor := newVerdictExecutor(t)
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(executor))
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	acme := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	ctx := t.Context()
	account := testhelper.EID[siteapi.EntityID](fixtures.ConnectionAcmeVonageID)
	update := siteapi.SiteConnectionsUpdateParams{WorkspaceID: acme, ConnectionID: account}

	updated, err := owner.SiteConnectionsUpdate(ctx, &siteapi.SiteUpdateConnectionInput{
		Name:          fixtures.ConnectionAcmeVonageName,
		Authorization: siteapi.NewOptConnectionSettings(siteapi.ConnectionSettings{"apiKey": "", "apiSecret": "rotated-secret"}),
	}, update)
	require.NoError(t, err)
	assert.Equal(t, account, updated.ID)
	require.Equal(t, []string{"rotated-secret"}, executor.checked)

	_, err = owner.SiteConnectionsUpdate(ctx, &siteapi.SiteUpdateConnectionInput{
		Name:          "Refused name",
		Authorization: siteapi.NewOptConnectionSettings(siteapi.ConnectionSettings{"apiSecret": "wrong-secret"}),
	}, update)
	problem := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, map[string]string(problem.Fields), "authorization")

	// The stored credentials are still the ones the check is run on.
	stored, err := owner.SiteConnectionsGet(ctx, siteapi.SiteConnectionsGetParams(update))
	require.NoError(t, err)
	assert.Equal(t, siteapi.Name(fixtures.ConnectionAcmeVonageName), stored.Name)
	report, err := owner.SiteConnectionsCheck(ctx, siteapi.SiteConnectionsCheckParams{WorkspaceID: acme, ConnectionID: account})
	require.NoError(t, err)
	assert.Equal(t, siteapi.ConnectionCheckStateAvailable, report.Access)
	assert.Equal(t, []string{"rotated-secret", "wrong-secret", "rotated-secret"}, executor.checked)

	_, err = owner.SiteConnectionsUpdate(ctx, &siteapi.SiteUpdateConnectionInput{
		Name:          "Other account",
		Authorization: siteapi.NewOptConnectionSettings(siteapi.ConnectionSettings{"apiKey": "another-account", "apiSecret": "another-secret"}),
	}, update)
	testhelper.SiteRefusal(t, err, http.StatusConflict)
	kept, err := owner.SiteConnectionsGet(ctx, siteapi.SiteConnectionsGetParams(update))
	require.NoError(t, err)
	assert.Equal(t, updated.Name, kept.Name)
	assert.Equal(t, updated.SettingsVersion, kept.SettingsVersion)
}

func TestSiteConnectionIsUpdatedWhenTheCheckOfNewCredentialsDoesNotAnswer(t *testing.T) {
	executor := newVerdictExecutor(t)
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(executor))
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	acme := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	ctx := t.Context()
	account := testhelper.EID[siteapi.EntityID](fixtures.ConnectionAcmeVonageID)
	executor.verdict = func() (*integrationv1.CheckConnectionResponse, error) { return nil, errors.New("provider down") }

	updated, err := owner.SiteConnectionsUpdate(ctx, &siteapi.SiteUpdateConnectionInput{
		Name:          "Renamed account",
		Authorization: siteapi.NewOptConnectionSettings(siteapi.ConnectionSettings{"apiSecret": "rotated-secret"}),
	}, siteapi.SiteConnectionsUpdateParams{WorkspaceID: acme, ConnectionID: account})
	require.NoError(t, err)
	assert.Equal(t, siteapi.Name("Renamed account"), updated.Name)
}

func TestSiteConnectionIsRenamedWhileEveryCheckIsRefused(t *testing.T) {
	executor := newVerdictExecutor(t)
	// A rename sends no credentials, so a check that refuses everything has nothing to refuse.
	executor.verdict = answer(integrationv1.CheckState_CHECK_STATE_UNAVAILABLE, integrationv1.IssueKind_ISSUE_KIND_INVALID_CREDENTIALS)
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(executor))
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	acme := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)

	renamed, err := owner.SiteConnectionsUpdate(t.Context(), &siteapi.SiteUpdateConnectionInput{Name: "Second name"},
		siteapi.SiteConnectionsUpdateParams{WorkspaceID: acme, ConnectionID: testhelper.EID[siteapi.EntityID](fixtures.ConnectionAcmeVonageID)})
	require.NoError(t, err)
	assert.Equal(t, siteapi.Name("Second name"), renamed.Name)

	renamed, err = owner.SiteConnectionsUpdate(t.Context(), &siteapi.SiteUpdateConnectionInput{
		Name:          "Third name",
		Authorization: siteapi.NewOptConnectionSettings(siteapi.ConnectionSettings{"apiKey": "", "apiSecret": ""}),
	}, siteapi.SiteConnectionsUpdateParams{WorkspaceID: acme, ConnectionID: renamed.ID})
	require.NoError(t, err)
	assert.Equal(t, siteapi.Name("Third name"), renamed.Name)
	assert.Empty(t, executor.checked)
}
