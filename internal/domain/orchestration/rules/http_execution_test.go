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
	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/httpcall"
	"github.com/getsphericon/sphericon/internal/kernel/ruleaction"
	"github.com/getsphericon/sphericon/internal/testhelper"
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

func executionAttempt() httpcall.Attempt {
	now := executionNow()
	return httpcall.Attempt{Number: 1, Limit: 3, CreatedAt: now}
}

func TestHTTPExecutionRecordsSuccessOnItsFiring(t *testing.T) {
	env := testhelper.Setup(t)
	f := env.DB.RuleFiring.GetX(t.Context(), fixtures.RuleFiringHTTPPendingID)

	decision, err := rules.New(env.Cipher, env.Bus, testhelper.Module[*contacts.Module](env), httpResponse{status: http.StatusOK}, executionNow).ExecuteHTTP(t.Context(), env.DB.Scoped(fixtures.AcmeID), rules.ExecuteHTTPInput{FiringID: f.ID, Index: 0, Attempt: executionAttempt()})

	require.NoError(t, err)
	assert.Equal(t, httpcall.Execution{}, decision)
	stored := env.DB.RuleFiring.GetX(t.Context(), f.ID)
	results, err := rules.DecodeResults(stored.Results)
	require.NoError(t, err)
	assert.Equal(t, []rules.Result{{Type: ruleaction.HTTP, Status: rules.Succeeded}}, results)
	assert.NotNil(t, stored.CompletedAt)
}

func TestHTTPExecutionLeavesTemporaryFailuresPendingUntilRecovery(t *testing.T) {
	env := testhelper.Setup(t)
	f := env.DB.RuleFiring.GetX(t.Context(), fixtures.RuleFiringHTTPPendingID)
	s := env.DB.Scoped(fixtures.AcmeID)

	decision, err := rules.New(env.Cipher, env.Bus, testhelper.Module[*contacts.Module](env), httpResponse{status: http.StatusServiceUnavailable}, executionNow).ExecuteHTTP(t.Context(), s, rules.ExecuteHTTPInput{FiringID: f.ID, Index: 0, Attempt: executionAttempt()})

	require.NoError(t, err)
	require.Error(t, decision.Retry)
	assert.Zero(t, decision.Wait)
	stored := env.DB.RuleFiring.GetX(t.Context(), f.ID)
	results, err := rules.DecodeResults(stored.Results)
	require.NoError(t, err)
	assert.Equal(t, []rules.Result{{Type: ruleaction.HTTP, Status: rules.Pending}}, results)
	assert.Nil(t, stored.CompletedAt)

	attempt := executionAttempt()
	attempt.Number = 2
	decision, err = rules.New(env.Cipher, env.Bus, testhelper.Module[*contacts.Module](env), httpResponse{status: http.StatusOK}, executionNow).ExecuteHTTP(t.Context(), s, rules.ExecuteHTTPInput{FiringID: f.ID, Index: 0, Attempt: attempt})
	require.NoError(t, err)
	assert.Equal(t, httpcall.Execution{}, decision)
	stored = env.DB.RuleFiring.GetX(t.Context(), f.ID)
	results, err = rules.DecodeResults(stored.Results)
	require.NoError(t, err)
	assert.Equal(t, []rules.Result{{Type: ruleaction.HTTP, Status: rules.Succeeded}}, results)
	assert.NotNil(t, stored.CompletedAt)
}

func TestHTTPExecutionRecordsAGivenUpCallAsFailed(t *testing.T) {
	env := testhelper.Setup(t)
	f := env.DB.RuleFiring.GetX(t.Context(), fixtures.RuleFiringHTTPPendingID)

	decision, err := rules.New(env.Cipher, env.Bus, testhelper.Module[*contacts.Module](env), httpResponse{status: http.StatusNotFound, body: "gone"}, executionNow).ExecuteHTTP(t.Context(), env.DB.Scoped(fixtures.AcmeID), rules.ExecuteHTTPInput{FiringID: f.ID, Index: 0, Attempt: executionAttempt()})

	require.NoError(t, err)
	assert.Equal(t, httpcall.Execution{}, decision)
	stored := env.DB.RuleFiring.GetX(t.Context(), f.ID)
	results, err := rules.DecodeResults(stored.Results)
	require.NoError(t, err)
	assert.Equal(t, []rules.Result{{Type: ruleaction.HTTP, Status: rules.Failed, Detail: "http_status 404: gone"}}, results)
	assert.NotNil(t, stored.CompletedAt)
}

func TestHTTPExecutionRejectsAnInvalidRenderedBody(t *testing.T) {
	env := testhelper.Setup(t)
	f := env.DB.RuleFiring.GetX(t.Context(), fixtures.RuleFiringHTTPPendingID)
	version := env.DB.RuleVersion.GetX(t.Context(), fixtures.RuleHTTPExecutionVersionID)
	actions := version.Actions
	actions[0].Body = `{"n":{{ event.properties.n | default: 0 }}}`
	err := env.DB.RuleVersion.UpdateOneID(version.ID).SetActions(actions).Exec(t.Context())
	require.NoError(t, err)

	decision, err := rules.New(env.Cipher, env.Bus, testhelper.Module[*contacts.Module](env), httpResponse{status: http.StatusOK}, executionNow).ExecuteHTTP(t.Context(), env.DB.Scoped(fixtures.AcmeID), rules.ExecuteHTTPInput{FiringID: f.ID, Index: 0, Attempt: executionAttempt()})

	require.NoError(t, err)
	assert.Equal(t, httpcall.Execution{}, decision)
	stored := env.DB.RuleFiring.GetX(t.Context(), f.ID)
	results, err := rules.DecodeResults(stored.Results)
	require.NoError(t, err)
	assert.Equal(t, rules.Failed, results[0].Status)
	assert.Contains(t, results[0].Detail, "invalid_body: ")
	assert.NotNil(t, stored.CompletedAt)
}

func TestHTTPExecutionDoesNotRepeatADecidedAction(t *testing.T) {
	env := testhelper.Setup(t)
	f := env.DB.RuleFiring.GetX(t.Context(), fixtures.RuleFiringHTTPPendingID)
	s := env.DB.Scoped(fixtures.AcmeID)
	_, err := rules.New(env.Cipher, env.Bus, testhelper.Module[*contacts.Module](env), httpResponse{status: http.StatusOK}, executionNow).ExecuteHTTP(t.Context(), s, rules.ExecuteHTTPInput{FiringID: f.ID, Index: 0, Attempt: executionAttempt()})
	require.NoError(t, err)

	decision, err := rules.New(env.Cipher, env.Bus, testhelper.Module[*contacts.Module](env), httpResponse{status: http.StatusServiceUnavailable}, executionNow).ExecuteHTTP(t.Context(), s, rules.ExecuteHTTPInput{FiringID: f.ID, Index: 0, Attempt: executionAttempt()})

	require.NoError(t, err)
	assert.Equal(t, httpcall.Execution{}, decision)
	stored := env.DB.RuleFiring.GetX(t.Context(), f.ID)
	results, err := rules.DecodeResults(stored.Results)
	require.NoError(t, err)
	assert.Equal(t, []rules.Result{{Type: ruleaction.HTTP, Status: rules.Succeeded}}, results)
}

func TestHTTPExecutionOfAnErasedFiringDoesNothing(t *testing.T) {
	env := testhelper.Setup(t)
	f := env.DB.RuleFiring.GetX(t.Context(), fixtures.RuleFiringHTTPPendingID)
	s := env.DB.Scoped(fixtures.AcmeID)
	// The Contact's Erasure deletes its Firings by their cascading foreign key.
	env.DB.RuleFiring.DeleteOneID(f.ID).ExecX(t.Context())

	decision, err := rules.New(env.Cipher, env.Bus, testhelper.Module[*contacts.Module](env), httpResponse{status: http.StatusServiceUnavailable}, executionNow).ExecuteHTTP(t.Context(), s, rules.ExecuteHTTPInput{FiringID: f.ID, Index: 0, Attempt: executionAttempt()})

	require.NoError(t, err)
	assert.Equal(t, httpcall.Execution{}, decision)
}

func TestHTTPExecutionRecordsAMissingContactAsFailed(t *testing.T) {
	env := testhelper.Setup(t)
	f := env.DB.RuleFiring.GetX(t.Context(), fixtures.RuleFiringHTTPPendingID)
	env.DB.Contact.Intercept(ent.InterceptFunc(func(ent.Querier) ent.Querier {
		return ent.QuerierFunc(func(context.Context, ent.Query) (ent.Value, error) {
			return nil, &ent.NotFoundError{}
		})
	}))

	decision, err := rules.New(env.Cipher, env.Bus, testhelper.Module[*contacts.Module](env), httpResponse{status: http.StatusOK}, executionNow).ExecuteHTTP(t.Context(), env.DB.Scoped(fixtures.AcmeID), rules.ExecuteHTTPInput{FiringID: f.ID, Index: 0, Attempt: executionAttempt()})

	require.NoError(t, err)
	assert.Equal(t, httpcall.Execution{}, decision)
	stored := env.DB.RuleFiring.GetX(t.Context(), f.ID)
	results, err := rules.DecodeResults(stored.Results)
	require.NoError(t, err)
	assert.Equal(t, []rules.Result{{Type: ruleaction.HTTP, Status: rules.Failed, Detail: "contact not found"}}, results)
	assert.NotNil(t, stored.CompletedAt)
}

func TestHTTPExecutionDecidesOnlyTheSelectedPendingAction(t *testing.T) {
	env := testhelper.Setup(t)
	f := env.DB.RuleFiring.GetX(t.Context(), fixtures.RuleFiringTwoHTTPPendingID)

	decision, err := rules.New(env.Cipher, env.Bus, testhelper.Module[*contacts.Module](env), httpResponse{status: http.StatusOK}, executionNow).ExecuteHTTP(t.Context(), env.DB.Scoped(fixtures.AcmeID), rules.ExecuteHTTPInput{FiringID: f.ID, Index: 1, Attempt: executionAttempt()})

	require.NoError(t, err)
	assert.Equal(t, httpcall.Execution{}, decision)
	stored := env.DB.RuleFiring.GetX(t.Context(), f.ID)
	results, err := rules.DecodeResults(stored.Results)
	require.NoError(t, err)
	assert.Equal(t, []rules.Result{
		{Type: ruleaction.HTTP, Status: rules.Pending},
		{Type: ruleaction.HTTP, Status: rules.Succeeded},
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

	decision, err := rules.New(env.Cipher, env.Bus, testhelper.Module[*contacts.Module](env), response, func() time.Time { return now }).ExecuteHTTP(t.Context(), s, rules.ExecuteHTTPInput{FiringID: fixtures.RuleFiringHTTPPendingID, Index: 0, Attempt: executionAttempt()})

	require.NoError(t, err)
	assert.Equal(t, httpcall.Execution{Wait: 90 * time.Second}, decision)
	stored, err := s.RuleFiring().Get(t.Context(), fixtures.RuleFiringHTTPPendingID)
	require.NoError(t, err)
	results, err := rules.DecodeResults(stored.Results)
	require.NoError(t, err)
	assert.Equal(t, []rules.Result{{Type: ruleaction.HTTP, Status: rules.Pending}}, results)
	assert.Nil(t, stored.CompletedAt)
}
