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
	"github.com/getsphericon/sphericon/internal/domain/sending/knownhosts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/jobrun"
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

func executionAttempt() jobrun.Attempt {
	now := executionNow()
	return jobrun.Attempt{Number: 1, Limit: 3, CreatedAt: now}
}

func TestHTTPExecutionRecordsSuccessOnItsFiring(t *testing.T) {
	env := testhelper.Setup(t)
	f := env.Unscoped.RuleFiring.GetX(t.Context(), fixtures.RuleFiringHTTPPendingID)

	decision, err := rules.New(env.Cipher, env.Bus, testhelper.Module[*contacts.Module](env), testhelper.Module[*knownhosts.Module](env), httpResponse{status: http.StatusOK}, executionNow).ExecuteHTTP(t.Context(), env.DB.Scoped(fixtures.AcmeID), rules.ExecuteHTTPInput{FiringID: f.ID, Index: 0, Attempt: executionAttempt()})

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

	decision, err := rules.New(env.Cipher, env.Bus, testhelper.Module[*contacts.Module](env), testhelper.Module[*knownhosts.Module](env), httpResponse{status: http.StatusServiceUnavailable}, executionNow).ExecuteHTTP(t.Context(), s, rules.ExecuteHTTPInput{FiringID: f.ID, Index: 0, Attempt: executionAttempt()})

	require.NoError(t, err)
	require.Error(t, decision.Err)
	assert.Zero(t, decision.Wait)
	stored := env.Unscoped.RuleFiring.GetX(t.Context(), f.ID)
	assert.Equal(t, []ruleaction.Result{{Type: ruleaction.HTTP, Status: ruleaction.Pending}}, stored.Results)
	assert.Nil(t, stored.CompletedAt)

	attempt := executionAttempt()
	attempt.Number = 2
	decision, err = rules.New(env.Cipher, env.Bus, testhelper.Module[*contacts.Module](env), testhelper.Module[*knownhosts.Module](env), httpResponse{status: http.StatusOK}, executionNow).ExecuteHTTP(t.Context(), s, rules.ExecuteHTTPInput{FiringID: f.ID, Index: 0, Attempt: attempt})
	require.NoError(t, err)
	assert.Equal(t, jobrun.Outcome{}, decision)
	stored = env.Unscoped.RuleFiring.GetX(t.Context(), f.ID)
	assert.Equal(t, []ruleaction.Result{{Type: ruleaction.HTTP, Status: ruleaction.Succeeded}}, stored.Results)
	assert.NotNil(t, stored.CompletedAt)
}

func TestHTTPExecutionRecordsAGivenUpCallAsFailed(t *testing.T) {
	env := testhelper.Setup(t)
	f := env.Unscoped.RuleFiring.GetX(t.Context(), fixtures.RuleFiringHTTPPendingID)

	decision, err := rules.New(env.Cipher, env.Bus, testhelper.Module[*contacts.Module](env), testhelper.Module[*knownhosts.Module](env), httpResponse{status: http.StatusNotFound, body: "gone"}, executionNow).ExecuteHTTP(t.Context(), env.DB.Scoped(fixtures.AcmeID), rules.ExecuteHTTPInput{FiringID: f.ID, Index: 0, Attempt: executionAttempt()})

	require.NoError(t, err)
	assert.Equal(t, jobrun.Outcome{}, decision)
	stored := env.Unscoped.RuleFiring.GetX(t.Context(), f.ID)
	assert.Equal(t, []ruleaction.Result{{Type: ruleaction.HTTP, Status: ruleaction.Failed, Detail: "http_status 404: gone"}}, stored.Results)
	assert.NotNil(t, stored.CompletedAt)
}

func TestHTTPExecutionRejectsAnInvalidRenderedBody(t *testing.T) {
	env := testhelper.Setup(t)
	f := env.Unscoped.RuleFiring.GetX(t.Context(), fixtures.RuleFiringHTTPPendingID)
	version := env.Unscoped.RuleVersion.GetX(t.Context(), fixtures.RuleHTTPExecutionVersionID)
	actions := version.Actions
	actions[0].Body = `{"n":{{ event.properties.n | default: 0 }}}`
	err := env.Unscoped.RuleVersion.UpdateOneID(version.ID).SetActions(actions).Exec(t.Context())
	require.NoError(t, err)

	decision, err := rules.New(env.Cipher, env.Bus, testhelper.Module[*contacts.Module](env), testhelper.Module[*knownhosts.Module](env), httpResponse{status: http.StatusOK}, executionNow).ExecuteHTTP(t.Context(), env.DB.Scoped(fixtures.AcmeID), rules.ExecuteHTTPInput{FiringID: f.ID, Index: 0, Attempt: executionAttempt()})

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
	_, err := rules.New(env.Cipher, env.Bus, testhelper.Module[*contacts.Module](env), testhelper.Module[*knownhosts.Module](env), httpResponse{status: http.StatusOK}, executionNow).ExecuteHTTP(t.Context(), s, rules.ExecuteHTTPInput{FiringID: f.ID, Index: 0, Attempt: executionAttempt()})
	require.NoError(t, err)

	decision, err := rules.New(env.Cipher, env.Bus, testhelper.Module[*contacts.Module](env), testhelper.Module[*knownhosts.Module](env), httpResponse{status: http.StatusServiceUnavailable}, executionNow).ExecuteHTTP(t.Context(), s, rules.ExecuteHTTPInput{FiringID: f.ID, Index: 0, Attempt: executionAttempt()})

	require.NoError(t, err)
	assert.Equal(t, jobrun.Outcome{}, decision)
	stored := env.Unscoped.RuleFiring.GetX(t.Context(), f.ID)
	assert.Equal(t, []ruleaction.Result{{Type: ruleaction.HTTP, Status: ruleaction.Succeeded}}, stored.Results)
}

func TestHTTPExecutionOfAnErasedFiringDoesNothing(t *testing.T) {
	env := testhelper.Setup(t)
	f := env.Unscoped.RuleFiring.GetX(t.Context(), fixtures.RuleFiringHTTPPendingID)
	s := env.DB.Scoped(fixtures.AcmeID)
	// The Contact's Erasure deletes its Firings by their cascading foreign key.
	env.Unscoped.RuleFiring.DeleteOneID(f.ID).ExecX(t.Context())

	decision, err := rules.New(env.Cipher, env.Bus, testhelper.Module[*contacts.Module](env), testhelper.Module[*knownhosts.Module](env), httpResponse{status: http.StatusServiceUnavailable}, executionNow).ExecuteHTTP(t.Context(), s, rules.ExecuteHTTPInput{FiringID: f.ID, Index: 0, Attempt: executionAttempt()})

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

	decision, err := rules.New(env.Cipher, env.Bus, testhelper.Module[*contacts.Module](env), testhelper.Module[*knownhosts.Module](env), httpResponse{status: http.StatusOK}, executionNow).ExecuteHTTP(t.Context(), env.DB.Scoped(fixtures.AcmeID), rules.ExecuteHTTPInput{FiringID: f.ID, Index: 0, Attempt: executionAttempt()})

	require.NoError(t, err)
	assert.Equal(t, jobrun.Outcome{}, decision)
	stored := env.Unscoped.RuleFiring.GetX(t.Context(), f.ID)
	assert.Equal(t, []ruleaction.Result{{Type: ruleaction.HTTP, Status: ruleaction.Failed, Detail: "contact not found"}}, stored.Results)
	assert.NotNil(t, stored.CompletedAt)
}

func TestHTTPExecutionDecidesOnlyTheSelectedPendingAction(t *testing.T) {
	env := testhelper.Setup(t)
	f := env.Unscoped.RuleFiring.GetX(t.Context(), fixtures.RuleFiringTwoHTTPPendingID)

	decision, err := rules.New(env.Cipher, env.Bus, testhelper.Module[*contacts.Module](env), testhelper.Module[*knownhosts.Module](env), httpResponse{status: http.StatusOK}, executionNow).ExecuteHTTP(t.Context(), env.DB.Scoped(fixtures.AcmeID), rules.ExecuteHTTPInput{FiringID: f.ID, Index: 1, Attempt: executionAttempt()})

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

	decision, err := rules.New(env.Cipher, env.Bus, testhelper.Module[*contacts.Module](env), testhelper.Module[*knownhosts.Module](env), response, func() time.Time { return now }).ExecuteHTTP(t.Context(), s, rules.ExecuteHTTPInput{FiringID: fixtures.RuleFiringHTTPPendingID, Index: 0, Attempt: executionAttempt()})

	require.NoError(t, err)
	assert.Equal(t, jobrun.Outcome{Wait: 90 * time.Second}, decision)
	stored, err := s.RuleFiring().Get(t.Context(), fixtures.RuleFiringHTTPPendingID)
	require.NoError(t, err)
	assert.Equal(t, []ruleaction.Result{{Type: ruleaction.HTTP, Status: ruleaction.Pending}}, stored.Results)
	assert.Nil(t, stored.CompletedAt)
}
