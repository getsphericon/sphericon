package site_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	integrationexecutor "github.com/getsphericon/integrations/executor"
	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/providers/vonage"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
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

func TestSiteConnectionsCreateRefusesCredentialsTheProviderRejects(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(newVerdictExecutor(t)))
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteConnectionsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeNewConnectionForm(gofakeit.New(1))
	form.Authorization = testhelper.SiteAccess(nil, map[string]string{"apiKey": "fixture-key", "apiSecret": "wrong-secret"})

	_, err := john.SiteConnectionsCreate(t.Context(), form, params)

	refusal := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, refusal.Fields, "authorization")
	assert.NotContains(t, testhelper.SiteMessage(refusal), "wrong-secret")
	saved := accountsNamed(t, env, fixtures.AcmeID, string(form.Name))
	assert.Empty(t, saved)
}

// The account is saved although the check could not confirm it.
func TestSiteConnectionsCreateSavesWhenTheCheckIsNotAnAnswerAboutTheCredentials(t *testing.T) {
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
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteConnectionsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
			form := fakeNewConnectionForm(gofakeit.New(1))

			created, err := john.SiteConnectionsCreate(t.Context(), form, params)

			require.NoError(t, err)
			assert.Equal(t, form.Name, created.Name)
			stored := storedAccountOf(t, env, testhelper.Key(created.ID))
			assert.Equal(t, storedAccount{string(form.Name), "vonage", map[string]string{"apiKey": "fixture-key", "apiSecret": "fixture-secret"}}, stored)
		})
	}
}

// deniedVerdicts are the answers of a Provider that knows the credentials and does not let them send.
var deniedVerdicts = map[string]func() (*integrationv1.CheckConnectionResponse, error){
	"permission denied": answer(integrationv1.CheckState_CHECK_STATE_UNAVAILABLE, integrationv1.IssueKind_ISSUE_KIND_PERMISSION_DENIED),
	"setup required":    answer(integrationv1.CheckState_CHECK_STATE_UNAVAILABLE, integrationv1.IssueKind_ISSUE_KIND_SETUP_REQUIRED),
}

func TestSiteConnectionsCreateRefusesAnActiveSenderOfADeniedCapability(t *testing.T) {
	for name, verdict := range deniedVerdicts {
		t.Run(name, func(t *testing.T) {
			executor := newVerdictExecutor(t)
			executor.verdict = verdict
			env := testhelper.Setup(t, testhelper.WithProviderExecutor(executor))
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteConnectionsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
			form := fakeNewConnectionForm(gofakeit.New(1))

			_, err := john.SiteConnectionsCreate(t.Context(), form, params)

			refusal := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Contains(t, refusal.Fields, "sender.config.connectionId")
		})
	}
}

// The same credentials may be saved without activating a denied capability.
func TestSiteConnectionsCreateSavesADisabledSenderOfADeniedCapability(t *testing.T) {
	for name, verdict := range deniedVerdicts {
		t.Run(name, func(t *testing.T) {
			executor := newVerdictExecutor(t)
			executor.verdict = verdict
			env := testhelper.Setup(t, testhelper.WithProviderExecutor(executor))
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteConnectionsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
			form := fakeNewConnectionForm(gofakeit.New(1))
			form.Sender.Value.Enabled = siteapi.NewOptBool(false)

			created, err := john.SiteConnectionsCreate(t.Context(), form, params)

			require.NoError(t, err)
			enabled := lo.Map(accountSenders(t, env, fixtures.AcmeID, testhelper.Key(created.ID)), func(s integrations.View, _ int) bool { return s.Row.Enabled })
			assert.Equal(t, []bool{false}, enabled)
		})
	}
}

// A blank setting keeps the stored one, so the check gets the account's own key with the new secret.
func TestSiteConnectionsUpdateReplacesTheAuthorizationTheProviderAccepts(t *testing.T) {
	executor := newVerdictExecutor(t)
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(executor))
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteConnectionsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), ConnectionID: eid(fixtures.ConnectionAcmeVonageID)}
	form := fakeConnectionForm(gofakeit.New(1))
	form.Authorization = siteapi.NewOptConnectionAuthorizationInput(testhelper.SiteAccess(nil, map[string]string{"apiKey": "", "apiSecret": "rotated-secret"}))

	updated, err := john.SiteConnectionsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, params.ConnectionID, updated.ID)
	assert.Equal(t, form.Name, updated.Name)
	assert.Equal(t, []string{"rotated-secret"}, executor.checked)
	stored := storedAccountOf(t, env, fixtures.ConnectionAcmeVonageID)
	assert.Equal(t, storedAccount{string(form.Name), "vonage", map[string]string{"apiKey": "fixture-account-acme", "apiSecret": "rotated-secret"}}, stored)
}

// Rejected credentials and those of another account replace nothing, the name included.
func TestSiteConnectionsUpdateRefusedKeepsTheAccount(t *testing.T) {
	for name, tc := range map[string]struct {
		authorization siteapi.ConnectionAuthorizationInput
		status        int
	}{
		"rejected credentials": {testhelper.SiteAccess(nil, map[string]string{"apiSecret": "wrong-secret"}), http.StatusBadRequest},
		"another account":      {testhelper.SiteAccess(nil, map[string]string{"apiKey": "another-account", "apiSecret": "another-secret"}), http.StatusConflict},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t, testhelper.WithProviderExecutor(newVerdictExecutor(t)))
			before := env.Unscoped.Connection.GetX(t.Context(), fixtures.ConnectionAcmeVonageID)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteConnectionsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), ConnectionID: eid(fixtures.ConnectionAcmeVonageID)}
			form := fakeConnectionForm(gofakeit.New(1))
			form.Authorization = siteapi.NewOptConnectionAuthorizationInput(tc.authorization)

			_, err := john.SiteConnectionsUpdate(t.Context(), form, params)

			testhelper.SiteRefusal(t, err, tc.status)
			after := env.Unscoped.Connection.GetX(t.Context(), fixtures.ConnectionAcmeVonageID)
			assert.Equal(t, fixtures.ConnectionAcmeVonageName, after.Name)
			assert.Equal(t, before.AuthorizationEncrypted, after.AuthorizationEncrypted)
		})
	}
}

func TestSiteConnectionsUpdateSavesWhenTheCheckOfNewCredentialsDoesNotAnswer(t *testing.T) {
	executor := newVerdictExecutor(t)
	executor.verdict = func() (*integrationv1.CheckConnectionResponse, error) { return nil, errors.New("provider down") }
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(executor))
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteConnectionsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), ConnectionID: eid(fixtures.ConnectionAcmeVonageID)}
	form := fakeConnectionForm(gofakeit.New(1))
	form.Authorization = siteapi.NewOptConnectionAuthorizationInput(testhelper.SiteAccess(nil, map[string]string{"apiSecret": "rotated-secret"}))

	updated, err := john.SiteConnectionsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, form.Name, updated.Name)
	stored := storedAccountOf(t, env, fixtures.ConnectionAcmeVonageID)
	assert.Equal(t, storedAccount{string(form.Name), "vonage", map[string]string{"apiKey": "fixture-account-acme", "apiSecret": "rotated-secret"}}, stored)
}

// A rename sends no credentials, so a check that refuses everything has nothing to refuse.
func TestSiteConnectionsUpdateRenamesWhileEveryCheckIsRefused(t *testing.T) {
	for name, authorization := range map[string]siteapi.OptConnectionAuthorizationInput{
		"no credentials":    {},
		"blank credentials": siteapi.NewOptConnectionAuthorizationInput(testhelper.SiteAccess(nil, map[string]string{"apiKey": "", "apiSecret": ""})),
	} {
		t.Run(name, func(t *testing.T) {
			executor := newVerdictExecutor(t)
			executor.verdict = answer(integrationv1.CheckState_CHECK_STATE_UNAVAILABLE, integrationv1.IssueKind_ISSUE_KIND_INVALID_CREDENTIALS)
			env := testhelper.Setup(t, testhelper.WithProviderExecutor(executor))
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteConnectionsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), ConnectionID: eid(fixtures.ConnectionAcmeVonageID)}
			form := fakeConnectionForm(gofakeit.New(1))
			form.Authorization = authorization

			renamed, err := john.SiteConnectionsUpdate(t.Context(), form, params)

			require.NoError(t, err)
			assert.Equal(t, form.Name, renamed.Name)
			assert.Empty(t, executor.checked)
			stored := storedAccountOf(t, env, fixtures.ConnectionAcmeVonageID)
			assert.Equal(t, storedAccount{string(form.Name), "vonage", map[string]string{"apiKey": "fixture-account-acme", "apiSecret": "fixture-secret-acme"}}, stored)
		})
	}
}
