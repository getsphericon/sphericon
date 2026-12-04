package site_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	ht "github.com/ogen-go/ogen/http"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestSiteRuleHTTPActionIsMaskedOnReadAndKeptOnEdit(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspaceID := siteapi.EntityId(fixtures.AcmeID)

	created, err := c.SiteRulesCreate(ctx, &siteapi.CreateRuleInput{
		Name: "Call Slack", TriggerEvents: []string{"signup"},
		Actions: []siteapi.RuleActionInput{{
			Type: siteapi.RuleActionTypeHTTP, Body: siteapi.NewOptString(`{"text":"{{ first_name }}"}`),
			URL:     siteapi.NewOptString("https://hooks.slack.com/services/T0/SECRETPATH"),
			Headers: []siteapi.AutomationHttpHeaderInput{{Name: "Authorization", Value: siteapi.NewOptString("Bearer hunter2")}},
			Secret:  siteapi.NewOptSigningSecret(siteapi.SigningSecret(httpSecret)),
		}},
	}, siteapi.SiteRulesCreateParams{WorkspaceId: workspaceID})
	require.NoError(t, err)
	res := created

	action := res.Draft.Value.Actions[0]
	assert.NotEmpty(t, action.ID.Or(""))
	assert.True(t, action.HasSecret.Or(false))
	assert.False(t, action.URL.Set, "the url is never returned")
	assert.False(t, action.Secret.Set)
	headerNames := lo.Map(action.Headers, func(h siteapi.AutomationHttpHeader, _ int) string { return h.Name })
	require.Equal(t, []string{"Authorization"}, headerNames)
	assert.False(t, action.Headers[0].Value.Set, "header values are never returned")

	// Resending only the action id keeps the stored secrets.
	action.Body = siteapi.NewOptString(`{"text":"edited"}`)
	updated, err := c.SiteRulesUpdate(ctx, &siteapi.SiteUpdateRuleInput{Revision: siteapi.NewOptRevision(siteapi.Revision(env.RuleRevision(ctx, t, int64(res.ID)))), Actions: []siteapi.RuleActionInput{testhelper.Resend[siteapi.RuleActionInput](t, &action)}},
		siteapi.SiteRulesUpdateParams{WorkspaceId: workspaceID, ID: res.ID})
	require.NoError(t, err)
	upd := updated
	assert.True(t, upd.Draft.Value.Actions[0].HasSecret.Or(false))
	assert.Equal(t, action.ID, upd.Draft.Value.Actions[0].ID)
}

// The contract holds an http Action to five request headers, so a sixth is refused before the
// Rule is read.
func TestSiteRuleHTTPActionRefusesASixthHeader(t *testing.T) {
	env := testhelper.Setup(t)
	headers := make([]string, 6)
	for i := range headers {
		headers[i] = fmt.Sprintf(`{"name":"X-H%d","value":"v"}`, i)
	}
	body := `{"name":"Call","triggerEvents":["signup"],"actions":[{"type":"http","url":"https://hooks.example.com/x",` +
		`"body":"{}","headers":[` + strings.Join(headers, ",") + `]}]}`
	raw := env.SiteActorVia(t, fixtures.OwnerJohnEmail, func(inner ht.Client) ht.Client {
		return rawBody{inner: inner, body: body}
	})

	_, err := raw.SiteRulesCreate(t.Context(), &siteapi.CreateRuleInput{},
		siteapi.SiteRulesCreateParams{WorkspaceId: fixtures.AcmeID})
	bad := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, siteapi.NewOptInt32(http.StatusBadRequest), bad.Status)
}
