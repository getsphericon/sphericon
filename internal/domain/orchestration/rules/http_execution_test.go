package rules_test

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/samber/lo"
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

func TestHTTPExecutionLeavesTemporaryFailuresPendingUntilRecovery(t *testing.T) {
	env := testhelper.Setup(t)
	f := env.Unscoped.RuleFiring.GetX(t.Context(), fixtures.RuleFiringHTTPPendingID)
	s := env.DB.Scoped(fixtures.AcmeID)

	decision := rules.NewHTTPExecution(rules.New(env.Cipher, env.Bus, testhelper.Module[*contacts.Module](env), testhelper.Module[*knownhosts.Module](env), testhelper.Module[*notifies.Module](env), executionNow), httpResponse{status: http.StatusServiceUnavailable}).ExecuteHTTP(t.Context(), s, rules.ExecuteHTTPInput{FiringID: f.ID, Index: 0, Attempt: executionAttempt()})

	require.ErrorContains(t, decision.Err, "status 503")
	assert.Zero(t, decision.Wait)
	stored := env.Unscoped.RuleFiring.GetX(t.Context(), f.ID)
	assert.Equal(t, []ruleaction.Result{{Type: ruleaction.HTTP, Status: ruleaction.Pending}}, stored.Results)
	assert.Nil(t, stored.CompletedAt)

	attempt := executionAttempt()
	attempt.Number = 2
	decision = rules.NewHTTPExecution(rules.New(env.Cipher, env.Bus, testhelper.Module[*contacts.Module](env), testhelper.Module[*knownhosts.Module](env), testhelper.Module[*notifies.Module](env), executionNow), httpResponse{status: http.StatusOK}).ExecuteHTTP(t.Context(), s, rules.ExecuteHTTPInput{FiringID: f.ID, Index: 0, Attempt: attempt})
	assert.Equal(t, jobrun.Outcome{}, decision)
	stored = env.Unscoped.RuleFiring.GetX(t.Context(), f.ID)
	assert.Equal(t, []ruleaction.Result{{Type: ruleaction.HTTP, Status: ruleaction.Succeeded}}, stored.Results)
	assert.NotNil(t, stored.CompletedAt)
}

func TestHTTPExecutionRecordsAGivenUpCallAsFailed(t *testing.T) {
	env := testhelper.Setup(t)
	f := env.Unscoped.RuleFiring.GetX(t.Context(), fixtures.RuleFiringHTTPPendingID)

	decision := rules.NewHTTPExecution(rules.New(env.Cipher, env.Bus, testhelper.Module[*contacts.Module](env), testhelper.Module[*knownhosts.Module](env), testhelper.Module[*notifies.Module](env), executionNow), httpResponse{status: http.StatusNotFound, body: "gone"}).ExecuteHTTP(t.Context(), env.DB.Scoped(fixtures.AcmeID), rules.ExecuteHTTPInput{FiringID: f.ID, Index: 0, Attempt: executionAttempt()})

	assert.Equal(t, jobrun.Outcome{}, decision)
	stored := env.Unscoped.RuleFiring.GetX(t.Context(), f.ID)
	assert.Equal(t, []ruleaction.Result{{Type: ruleaction.HTTP, Status: ruleaction.Failed, Detail: "http_status 404: gone"}}, stored.Results)
	assert.NotNil(t, stored.CompletedAt)
}

// A call a shutdown interrupts, on the last attempt too, leaves its Action Pending: the queue puts the
// job back.
func TestHTTPExecutionGivesNothingUpOnAnInterruption(t *testing.T) {
	env := testhelper.Setup(t)
	f := env.Unscoped.RuleFiring.GetX(t.Context(), fixtures.RuleFiringHTTPPendingID)
	ctx, shutDown := context.WithCancel(t.Context())
	execution := rules.NewHTTPExecution(rules.New(env.Cipher, env.Bus, testhelper.Module[*contacts.Module](env), testhelper.Module[*knownhosts.Module](env), testhelper.Module[*notifies.Module](env), executionNow), httpResponse{status: http.StatusNotFound, returned: shutDown})

	// test writes: the interrupted call is the operation under test
	decision := execution.ExecuteHTTP(ctx, env.DB.Scoped(fixtures.AcmeID), rules.ExecuteHTTPInput{FiringID: f.ID, Index: 0, Attempt: jobrun.Attempt{Number: 3, Limit: 3}})

	require.ErrorIs(t, decision.Err, context.Canceled)
	require.NoError(t, decision.Cancel)
	stored := env.Unscoped.RuleFiring.GetX(t.Context(), f.ID)
	assert.Equal(t, []ruleaction.Result{{Type: ruleaction.HTTP, Status: ruleaction.Pending}}, stored.Results)
}

func TestHTTPExecutionRecordsAMissingContactAsFailed(t *testing.T) {
	env := testhelper.Setup(t)
	f := env.Unscoped.RuleFiring.GetX(t.Context(), fixtures.RuleFiringHTTPPendingID)
	env.Unscoped.Contact.Intercept(ent.InterceptFunc(func(ent.Querier) ent.Querier {
		return ent.QuerierFunc(func(context.Context, ent.Query) (ent.Value, error) {
			return nil, &ent.NotFoundError{}
		})
	}))

	decision := rules.NewHTTPExecution(rules.New(env.Cipher, env.Bus, testhelper.Module[*contacts.Module](env), testhelper.Module[*knownhosts.Module](env), testhelper.Module[*notifies.Module](env), executionNow), httpResponse{status: http.StatusOK}).ExecuteHTTP(t.Context(), env.DB.Scoped(fixtures.AcmeID), rules.ExecuteHTTPInput{FiringID: f.ID, Index: 0, Attempt: executionAttempt()})

	assert.Equal(t, jobrun.Outcome{}, decision)
	stored := env.Unscoped.RuleFiring.GetX(t.Context(), f.ID)
	types := lo.Map(stored.Results, func(r ruleaction.Result, _ int) ruleaction.Type { return r.Type })
	require.Equal(t, []ruleaction.Type{ruleaction.HTTP}, types)
	got := stored.Results[0]
	assert.Equal(t, ruleaction.Failed, got.Status)
	assert.Equal(t, "contact not found", got.Detail)
	assert.JSONEq(t, `{"key":"errors.contact_not_found"}`, string(got.Words))
	assert.NotNil(t, stored.CompletedAt)
}

func TestHTTPExecutionDecidesOnlyTheSelectedPendingAction(t *testing.T) {
	env := testhelper.Setup(t)
	f := env.Unscoped.RuleFiring.GetX(t.Context(), fixtures.RuleFiringTwoHTTPPendingID)

	decision := rules.NewHTTPExecution(rules.New(env.Cipher, env.Bus, testhelper.Module[*contacts.Module](env), testhelper.Module[*knownhosts.Module](env), testhelper.Module[*notifies.Module](env), executionNow), httpResponse{status: http.StatusOK}).ExecuteHTTP(t.Context(), env.DB.Scoped(fixtures.AcmeID), rules.ExecuteHTTPInput{FiringID: f.ID, Index: 1, Attempt: executionAttempt()})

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

	decision := rules.NewHTTPExecution(rules.New(env.Cipher, env.Bus, testhelper.Module[*contacts.Module](env), testhelper.Module[*knownhosts.Module](env), testhelper.Module[*notifies.Module](env), func() time.Time { return now }), response).ExecuteHTTP(t.Context(), s, rules.ExecuteHTTPInput{FiringID: fixtures.RuleFiringHTTPPendingID, Index: 0, Attempt: executionAttempt()})

	assert.Equal(t, 90*time.Second, decision.Wait)
	require.ErrorContains(t, decision.Err, "status 429", "a wait keeps its cause")
	stored, err := s.RuleFiring().Get(t.Context(), fixtures.RuleFiringHTTPPendingID)
	require.NoError(t, err)
	assert.Equal(t, []ruleaction.Result{{Type: ruleaction.HTTP, Status: ruleaction.Pending}}, stored.Results)
	assert.Nil(t, stored.CompletedAt)
}
