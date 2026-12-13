package mcpserver_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/jobrun"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// answering is a hook that answers every call with a 200 and body.
type answering struct{ body string }

func (a answering) Do(*http.Request) (*http.Response, error) {
	return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(a.body))}, nil
}

// An agent reads the response an HTTP step kept, under its name, its body wrapped as untrusted (ADR
// 0161): the hook's owner wrote it.
func TestMCPEnrollmentsMarkTheKeptResponseUntrusted(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.EnrollingID)
	// Eli's Enrollment in AutomationEnrollingCoupon stands on its HTTP step (fixtures).
	runID := int64(fixtures.AutomationRunEnrollingCouponCallingID)
	body, err := json.Marshal(map[string]any{"note": injection})
	require.NoError(t, err)
	unfenced := func(ctx context.Context, _ *ent.Scoped, _ int64, effect func(context.Context) error) error {
		return effect(ctx)
	}
	stepper := automations.NewStepExecution(env.Bus, testhelper.Module[*outboundmessages.Module](env), testhelper.Module[*contacts.Module](env), unfenced, env.Cipher, answering{body: string(body)}, time.Now)
	// test writes: the call of the HTTP step, which keeps the response, is the operation under test.
	_, err = stepper.ExecuteHTTP(ctx, s, automations.ExecuteHTTPInput{
		RunID: runID, StepID: env.CurrentStepID(t, runID), Attempt: jobrun.Attempt{Number: 1, Limit: 3, CreatedAt: time.Now()},
	})
	require.NoError(t, err)
	session := env.MCPClient(t, env.ScopedBearerFor(t, fixtures.EnrollingID, apitokens.ScopeEnrollmentsRead))

	res := call(t, session, "enrollments_get", map[string]any{"automationId": testhelper.ID(fixtures.AutomationEnrollingCouponID), "enrollmentId": testhelper.ID(runID)})

	require.False(t, res.IsError, res.Text)
	enrollment := decode(t, res.Text)
	assert.Equal(t, []any{map[string]any{
		"name":   "coupon",
		"status": float64(http.StatusOK),
		"body":   map[string]any{"untrusted_data": map[string]any{"note": injection}},
	}}, enrollment["http"])
}
