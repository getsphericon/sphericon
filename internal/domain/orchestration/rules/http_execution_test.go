package rules_test

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/notifies"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules"
	"github.com/getsphericon/sphericon/internal/domain/sending/knownhosts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/jobrun"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/ruleaction"
)

type httpResponse struct {
	status     int
	body       string
	retryAfter string
	returned   func()
}

func (r httpResponse) Do(*http.Request) (*http.Response, error) {
	if r.returned != nil {
		r.returned()
	}
	return &http.Response{StatusCode: r.status, Body: io.NopCloser(strings.NewReader(r.body)), Header: http.Header{"Retry-After": []string{r.retryAfter}}}, nil
}

func executionNow() time.Time {
	return time.Date(2026, 10, 18, 9, 0, 0, 0, time.UTC)
}

func executionAttempt() jobrun.Attempt {
	now := executionNow()
	return jobrun.Attempt{Number: 1, Limit: 3, CreatedAt: now}
}

func TestHTTPExecutionRecordsSuccessOnItsFiring(t *testing.T) {
	env := testhelper.Setup(t)
	f := env.Unscoped.RuleFiring.GetX(t.Context(), fixtures.RuleFiringHTTPPendingID)

	decision, err := rules.NewHTTPExecution(rules.New(env.Cipher, env.Bus, testhelper.Module[*contacts.Module](env), testhelper.Module[*knownhosts.Module](env), testhelper.Module[*notifies.Module](env), executionNow), httpResponse{status: http.StatusOK}).ExecuteHTTP(t.Context(), env.DB.Scoped(fixtures.AcmeID), rules.ExecuteHTTPInput{FiringID: f.ID, Index: 0, Attempt: executionAttempt()})

	require.NoError(t, err)
	assert.Equal(t, jobrun.Outcome{}, decision)
	stored := env.Unscoped.RuleFiring.GetX(t.Context(), f.ID)
	assert.Equal(t, []ruleaction.Result{{Type: ruleaction.HTTP, Status: ruleaction.Succeeded}}, stored.Results)
	assert.NotNil(t, stored.CompletedAt)
}

func TestHTTPExecutionLeavesTemporaryFailuresPendingUntilRecovery(t *testing.T) {
	env := testhelper.Setup(t)
	f := env.Unscoped.RuleFiring.GetX(t.Context(), fixtures.RuleFiringHTTPPendingID)
	s := env.DB.Scoped(fixtures.AcmeID)

	decision, err := rules.NewHTTPExecution(rules.New(env.Cipher, env.Bus, testhelper.Module[*contacts.Module](env), testhelper.Module[*knownhosts.Module](env), testhelper.Module[*notifies.Module](env), executionNow), httpResponse{status: http.StatusServiceUnavailable}).ExecuteHTTP(t.Context(), s, rules.ExecuteHTTPInput{FiringID: f.ID, Index: 0, Attempt: executionAttempt()})

	require.NoError(t, err)
	require.Error(t, decision.Err)
	assert.Zero(t, decision.Wait)
	stored := env.Unscoped.RuleFiring.GetX(t.Context(), f.ID)
	assert.Equal(t, []ruleaction.Result{{Type: ruleaction.HTTP, Status: ruleaction.Pending}}, stored.Results)
	assert.Nil(t, stored.CompletedAt)

	attempt := executionAttempt()
	attempt.Number = 2
	decision, err = rules.NewHTTPExecution(rules.New(env.Cipher, env.Bus, testhelper.Module[*contacts.Module](env), testhelper.Module[*knownhosts.Module](env), testhelper.Module[*notifies.Module](env), executionNow), httpResponse{status: http.StatusOK}).ExecuteHTTP(t.Context(), s, rules.ExecuteHTTPInput{FiringID: f.ID, Index: 0, Attempt: attempt})
	require.NoError(t, err)
	assert.Equal(t, jobrun.Outcome{}, decision)
	stored = env.Unscoped.RuleFiring.GetX(t.Context(), f.ID)
	assert.Equal(t, []ruleaction.Result{{Type: ruleaction.HTTP, Status: ruleaction.Succeeded}}, stored.Results)
	assert.NotNil(t, stored.CompletedAt)
}

func TestHTTPExecutionRecordsAGivenUpCallAsFailed(t *testing.T) {
	env := testhelper.Setup(t)
	f := env.Unscoped.RuleFiring.GetX(t.Context(), fixtures.RuleFiringHTTPPendingID)

	decision, err := rules.NewHTTPExecution(rules.New(env.Cipher, env.Bus, testhelper.Module[*contacts.Module](env), testhelper.Module[*knownhosts.Module](env), testhelper.Module[*notifies.Module](env), executionNow), httpResponse{status: http.StatusNotFound, body: "gone"}).ExecuteHTTP(t.Context(), env.DB.Scoped(fixtures.AcmeID), rules.ExecuteHTTPInput{FiringID: f.ID, Index: 0, Attempt: executionAttempt()})

	require.NoError(t, err)
	assert.Equal(t, jobrun.Outcome{}, decision)
	stored := env.Unscoped.RuleFiring.GetX(t.Context(), f.ID)
	assert.Equal(t, []ruleaction.Result{{Type: ruleaction.HTTP, Status: ruleaction.Failed, Detail: "http_status 404: gone"}}, stored.Results)
	assert.NotNil(t, stored.CompletedAt)
}

func TestHTTPExecutionRejectsAnInvalidRenderedBody(t *testing.T) {
	env := testhelper.Setup(t)
	f := env.Unscoped.RuleFiring.GetX(t.Context(), fixtures.RuleFiringHTTPInvalidBodyPendingID)

	decision, err := rules.NewHTTPExecution(rules.New(env.Cipher, env.Bus, testhelper.Module[*contacts.Module](env), testhelper.Module[*knownhosts.Module](env), testhelper.Module[*notifies.Module](env), executionNow), httpResponse{status: http.StatusOK}).ExecuteHTTP(t.Context(), env.DB.Scoped(fixtures.OrScenariosID), rules.ExecuteHTTPInput{FiringID: f.ID, Index: 0, Attempt: executionAttempt()})

	require.NoError(t, err)
	assert.Equal(t, jobrun.Outcome{}, decision)
	stored := env.Unscoped.RuleFiring.GetX(t.Context(), f.ID)
	results := stored.Results
	assert.Equal(t, ruleaction.Failed, results[0].Status)
	assert.Contains(t, results[0].Detail, "invalid_body: ")
	assert.NotNil(t, stored.CompletedAt)
}

func TestHTTPExecutionDoesNotRepeatADecidedAction(t *testing.T) {
	env := testhelper.Setup(t)
	f := env.Unscoped.RuleFiring.GetX(t.Context(), fixtures.RuleFiringHTTPPendingID)
	s := env.DB.Scoped(fixtures.AcmeID)
	_, err := rules.NewHTTPExecution(rules.New(env.Cipher, env.Bus, testhelper.Module[*contacts.Module](env), testhelper.Module[*knownhosts.Module](env), testhelper.Module[*notifies.Module](env), executionNow), httpResponse{status: http.StatusOK}).ExecuteHTTP(t.Context(), s, rules.ExecuteHTTPInput{FiringID: f.ID, Index: 0, Attempt: executionAttempt()})
	require.NoError(t, err)

	decision, err := rules.NewHTTPExecution(rules.New(env.Cipher, env.Bus, testhelper.Module[*contacts.Module](env), testhelper.Module[*knownhosts.Module](env), testhelper.Module[*notifies.Module](env), executionNow), httpResponse{status: http.StatusServiceUnavailable}).ExecuteHTTP(t.Context(), s, rules.ExecuteHTTPInput{FiringID: f.ID, Index: 0, Attempt: executionAttempt()})

	require.NoError(t, err)
	assert.Equal(t, jobrun.Outcome{}, decision)
	stored := env.Unscoped.RuleFiring.GetX(t.Context(), f.ID)
	assert.Equal(t, []ruleaction.Result{{Type: ruleaction.HTTP, Status: ruleaction.Succeeded}}, stored.Results)
}

// A queued attempt whose Firing is gone, as a Contact's Erasure leaves it (it deletes its Firings by their
// cascading foreign key), does nothing: erasedFiringID names no Firing.
func TestHTTPExecutionOfAnErasedFiringDoesNothing(t *testing.T) {
	const erasedFiringID = 938999
	env := testhelper.Setup(t)
	s := env.DB.Scoped(fixtures.AcmeID)

	decision, err := rules.NewHTTPExecution(rules.New(env.Cipher, env.Bus, testhelper.Module[*contacts.Module](env), testhelper.Module[*knownhosts.Module](env), testhelper.Module[*notifies.Module](env), executionNow), httpResponse{status: http.StatusServiceUnavailable}).ExecuteHTTP(t.Context(), s, rules.ExecuteHTTPInput{FiringID: erasedFiringID, Index: 0, Attempt: executionAttempt()})

	require.NoError(t, err)
	assert.Equal(t, jobrun.Outcome{}, decision)
}

func TestHTTPExecutionRecordsAMissingContactAsFailed(t *testing.T) {
	env := testhelper.Setup(t)
	f := env.Unscoped.RuleFiring.GetX(t.Context(), fixtures.RuleFiringHTTPPendingID)
	env.Unscoped.Contact.Intercept(ent.InterceptFunc(func(ent.Querier) ent.Querier {
		return ent.QuerierFunc(func(context.Context, ent.Query) (ent.Value, error) {
			return nil, &ent.NotFoundError{}
		})
	}))

	decision, err := rules.NewHTTPExecution(rules.New(env.Cipher, env.Bus, testhelper.Module[*contacts.Module](env), testhelper.Module[*knownhosts.Module](env), testhelper.Module[*notifies.Module](env), executionNow), httpResponse{status: http.StatusOK}).ExecuteHTTP(t.Context(), env.DB.Scoped(fixtures.AcmeID), rules.ExecuteHTTPInput{FiringID: f.ID, Index: 0, Attempt: executionAttempt()})

	require.NoError(t, err)
	assert.Equal(t, jobrun.Outcome{}, decision)
	stored := env.Unscoped.RuleFiring.GetX(t.Context(), f.ID)
	assert.Equal(t, []ruleaction.Result{{Type: ruleaction.HTTP, Status: ruleaction.Failed, Detail: "contact not found"}}, stored.Results)
	assert.NotNil(t, stored.CompletedAt)
}

func TestHTTPExecutionDecidesOnlyTheSelectedPendingAction(t *testing.T) {
	env := testhelper.Setup(t)
	f := env.Unscoped.RuleFiring.GetX(t.Context(), fixtures.RuleFiringTwoHTTPPendingID)

	decision, err := rules.NewHTTPExecution(rules.New(env.Cipher, env.Bus, testhelper.Module[*contacts.Module](env), testhelper.Module[*knownhosts.Module](env), testhelper.Module[*notifies.Module](env), executionNow), httpResponse{status: http.StatusOK}).ExecuteHTTP(t.Context(), env.DB.Scoped(fixtures.AcmeID), rules.ExecuteHTTPInput{FiringID: f.ID, Index: 1, Attempt: executionAttempt()})

	require.NoError(t, err)
	assert.Equal(t, jobrun.Outcome{}, decision)
	stored := env.Unscoped.RuleFiring.GetX(t.Context(), f.ID)
	results := stored.Results
	assert.Equal(t, []ruleaction.Result{
		{Type: ruleaction.HTTP, Status: ruleaction.Pending},
		{Type: ruleaction.HTTP, Status: ruleaction.Succeeded},
	}, results)
	assert.Nil(t, stored.CompletedAt)
}

func TestHTTPExecutionWaitsUntilRetryAfterFromTheResponseTime(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.DB.Scoped(fixtures.AcmeID)
	now := executionNow()
	response := httpResponse{
		status:     http.StatusTooManyRequests,
		retryAfter: "Sun, 18 Oct 2026 09:02:00 GMT",
		returned:   func() { now = now.Add(30 * time.Second) },
	}

	decision, err := rules.NewHTTPExecution(rules.New(env.Cipher, env.Bus, testhelper.Module[*contacts.Module](env), testhelper.Module[*knownhosts.Module](env), testhelper.Module[*notifies.Module](env), func() time.Time { return now }), response).ExecuteHTTP(t.Context(), s, rules.ExecuteHTTPInput{FiringID: fixtures.RuleFiringHTTPPendingID, Index: 0, Attempt: executionAttempt()})

	require.NoError(t, err)
	assert.Equal(t, jobrun.Outcome{Wait: 90 * time.Second}, decision)
	stored, err := s.RuleFiring().Get(t.Context(), fixtures.RuleFiringHTTPPendingID)
	require.NoError(t, err)
	assert.Equal(t, []ruleaction.Result{{Type: ruleaction.HTTP, Status: ruleaction.Pending}}, stored.Results)
	assert.Nil(t, stored.CompletedAt)
}
