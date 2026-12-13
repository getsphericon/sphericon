package external_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// outsiderAddress is no User's: a Test send to it reaches someone the Agent connection does not act for.
const outsiderAddress = "outsider@example.com"

// A Test send through an Agent connection without mcp:send goes only to the User the Agent connection acts for
// (ADR 0132); with mcp:send, and through the Workspace's API token, it goes to any address.
func TestExternalTestSendGoesToTheAddressAskedFor(t *testing.T) {
	cases := []struct {
		name   string
		bearer func(env *testhelper.TestEnv) string
		to     string
	}{
		{"an agent connection to its user", func(env *testhelper.TestEnv) string {
			return env.AgentConnectionBearer(t, fixtures.OwnerJohnEmail, authorScopes...)
		}, "INFO@getsphericon.com"},
		{"an agent connection with mcp:send to another address", func(env *testhelper.TestEnv) string {
			return env.AgentConnectionBearer(t, fixtures.OwnerJohnEmail, append(authorScopes, apitokens.ScopeMcpSend)...)
		}, outsiderAddress},
		{"the workspace's api token to another address", func(env *testhelper.TestEnv) string {
			return env.ScopedBearer(t, authorScopes...)
		}, outsiderAddress},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.ExternalWithToken(t, tc.bearer(env))

			// test writes: the test send over /api is the operation under test: the Agent connection may or may not do it
			_, err := testhelper.TestSendEmailBroadcast(t.Context(), c, &externalapi.TestSendEmailBroadcastInput{Email: externalapi.EmailAddress(tc.to)},
				externalapi.BroadcastsTestSendParams{ID: draftBroadcast})

			require.NoError(t, err)
			messages := env.CustomerMail.Messages()
			recipients := lo.Map(messages, func(m messaging.EmailMessage, _ int) string { return m.To })
			assert.Equal(t, []string{strings.ToLower(tc.to)}, recipients)
		})
	}
}

// An Agent connection without mcp:send cannot Test send to an address other than its User's: a 400 that
// says why, and nothing is sent (ADR 0132).
func TestExternalAgentConnectionWithoutTheSendScopeTestSendsOnlyToItsUser(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.AgentConnectionBearer(t, fixtures.OwnerJohnEmail, authorScopes...))

	// test writes: the test send over /api is the operation under test: the Agent connection may or may not do it
	_, err := testhelper.TestSendEmailBroadcast(t.Context(), c, &externalapi.TestSendEmailBroadcastInput{Email: outsiderAddress},
		externalapi.BroadcastsTestSendParams{ID: draftBroadcast})

	refused := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, refused.Detail.Value, "only to your own email address")
	assert.Empty(t, env.CustomerMail.Messages(), "nothing is sent")
}

// An SMS Broadcast has no Test send through an Agent connection without mcp:send: its User has no number
// the Agent connection may text (ADR 0132).
func TestExternalAgentConnectionWithoutTheSendScopeHasNoSMSTestSend(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	account := env.AcmeTwilio(t)
	author := env.ExternalScoped(t, apitokens.ScopeBroadcastsWrite)
	// test writes: the author's Agent connection creating the SMS Broadcast is a step of the scenario whose test send is checked
	made, err := testhelper.CreateSMSBroadcast(ctx, author, &externalapi.CreateSmsBroadcastInput{
		Name: "Flash sale", Content: testhelper.ExternalSMSContent("Hi {{ first_name }}"),
		IntegrationId: externalapi.NewOptNilEntityId(entityIDString(testhelper.Key(account.Integration.ID))),
		SegmentId:     externalapi.NewOptEntityId(entityIDString(fixtures.SegmentAllContactsAcmeID)),
	})
	require.NoError(t, err)
	c := env.ExternalWithToken(t, env.AgentConnectionBearer(t, fixtures.OwnerJohnEmail, authorScopes...))

	// test writes: the test send over /api is the operation under test: the Agent connection may or may not do it
	err = testhelper.TestSendSMSBroadcast(ctx, c, &externalapi.TestSendSmsBroadcastInput{Phone: "+14155550199"},
		externalapi.BroadcastsTestSendParams{ID: made.Response.ID})

	refused := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, refused.Detail.Value, "not to a phone")
	assert.Empty(t, env.Twilio.Messages(), "nothing is texted")
}
