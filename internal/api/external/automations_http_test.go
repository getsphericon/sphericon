package external_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestExternalHTTPStepIsMaskedOnRead(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite)
	ctx := t.Context()

	res, err := c.AutomationsCreate(ctx, &externalapi.CreateAutomationInput{
		Name: "Notify", Trigger: testhelper.ExternalTrigger("signup"),
		Steps: testhelper.ExternalPathEdit(externalapi.HTTPStepInput{
			Name:    "notify",
			Body:    `{"a":1}`,
			URL:     externalapi.NewOptString("https://hooks.example.com/SECRETPATH"),
			Headers: []externalapi.AutomationHTTPHeaderInput{{Name: "X-Key", Value: externalapi.NewOptString("hunter2")}},
			Secret:  externalapi.NewOptString(testhelper.SigningSecret("http")),
		}),
	}, externalapi.AutomationsCreateParams{})
	require.NoError(t, err)
	step := res.Response.Draft.Value.Steps.Steps[0].OneOf.HTTPStep
	assert.True(t, step.HasSecret)
	headers := lo.Map(step.Headers, func(h externalapi.AutomationHTTPHeader, _ int) string { return h.Name })
	require.Equal(t, []string{"X-Key"}, headers)
	assert.Empty(t, step.Headers[0].Value, "a header value reads blank")
	read := testhelper.JSONOf(t, &res.Response.Draft.Value.Steps)
	assert.NotContains(t, read, "SECRETPATH", "the URL is never returned")
	assert.NotContains(t, read, "hunter2", "a header value is never returned")
	assertStoredAutomation(t, env, &res.Response, "Notify")
}

// A dry run of an HTTP step renders a Contact's values, so it needs contacts:read beside
// automations:write.
func TestExternalHTTPStepDryRunNeedsContactsRead(t *testing.T) {
	env := testhelper.Setup(t)
	author := env.ExternalScoped(t, apitokens.ScopeAutomationsWrite)
	form := &externalapi.DryRunHTTPStepInput{Body: `{"name":"{{ first_name }}"}`, ContactID: entityIDString(fixtures.ContactAliceID)}

	_, err := author.HTTPStepPreviewsCreate(t.Context(), form)

	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
}

func TestExternalHTTPStepDryRunRendersTheContact(t *testing.T) {
	env := testhelper.Setup(t)
	author := env.ExternalScoped(t, apitokens.ScopeAutomationsWrite, apitokens.ScopeContactsRead)
	form := &externalapi.DryRunHTTPStepInput{Body: `{"name":"{{ first_name }}"}`, ContactID: entityIDString(fixtures.ContactAliceID)}

	res, err := author.HTTPStepPreviewsCreate(t.Context(), form)

	require.NoError(t, err)
	assert.JSONEq(t, `{"name":"Alice"}`, res.Body.Or(""))
}
