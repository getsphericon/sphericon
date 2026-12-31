package site_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	integrationexecutor "github.com/getsphericon/integrations/executor"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/go-faster/jx"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestNativeFormAnswerMakesADataSourceContactEligibleForABroadcast(t *testing.T) {
	t.Run("embedded", func(t *testing.T) {
		registry := integrationexecutor.NewRegistry()
		require.NoError(t, registry.Register(integrationstest.SupportDesk{}.Provider()))
		nativeConsentJourney(t, testhelper.Setup(t, testhelper.WithProviderExecutor(registry)))
	})
	t.Run("grpc", func(t *testing.T) {
		nativeConsentJourney(t, testhelper.Setup(t, testhelper.ConfiguredProviderExecution(t, integrationstest.SupportDesk{}.Provider())))
	})
}

func nativeConsentJourney(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	ctx := t.Context()
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	workspace := acme()
	const secret = "desk-fixture-secret"
	const email = "new-lead@example.com"
	const subject = "new-lead"
	// test writes: configure a signed Connection to accept native form submissions.
	row, err := owner.SiteConnectionsCreate(ctx, &siteapi.SiteCreateConnectionInput{
		Name: "Ticket forms", ProviderID: integrationstest.SupportDeskProviderID, Authorization: siteapi.ConnectionSettings{},
	}, siteapi.SiteConnectionsCreateParams{WorkspaceID: workspace})
	require.NoError(t, err)
	params := siteapi.SiteConnectionsPutReceptionParams{WorkspaceID: workspace, ConnectionID: row.ID}
	configure := func(question string) *siteapi.SiteReception {
		t.Helper()
		// test writes: select the native question the Workspace recognizes as marketing consent.
		reception, err := owner.SiteConnectionsPutReception(ctx, &siteapi.SiteReceptionInput{
			Settings:         siteapi.ConnectionSettings{"secret": secret},
			ConsentQuestions: siteapi.ConnectionSettings{"ticket-form": question},
		}, params)
		require.NoError(t, err)
		assert.Equal(t, question, reception.ConsentQuestions["ticket-form"])
		return reception
	}
	reception := configure("required")
	deliver := func(input *v1.VerifyCallbackRequest) {
		t.Helper()
		req := httptest.NewRequestWithContext(t.Context(), input.GetMethod(), reception.Address.Value, bytes.NewReader(input.GetBody()))
		for _, header := range input.GetHeaders() {
			for _, value := range header.GetValues() {
				req.Header.Add(header.GetName(), string(value))
			}
		}
		// test writes: send the provider's signed callback and process the accepted delivery.
		reply := env.Serve(req)
		require.Equal(t, http.StatusNoContent, reply.Code, reply.Body.String())
		env.PerformEnqueuedJobs(t, jobs.ProcessBusinessEventDeliveryArgs{})
	}
	preview := func() int32 {
		t.Helper()
		// test writes: measure broadcast eligibility after each form submission.
		match, err := owner.SiteSegmentsPreview(ctx, &siteapi.SitePreviewSegmentInput{
			Condition: siteapi.NewOptSegmentConditionInput(testhelper.ConditionInput[siteapi.SegmentConditionInput](t,
				`{"kind":"group","combinator":"and","entries":[{"kind":"attribute","attribute":"email","test":{"kind":"text","operator":"eq","value":"new-lead@example.com"}}]}`)),
			Channel: siteapi.NewOptBroadcastChannel(siteapi.BroadcastChannelEmail),
		}, siteapi.SiteSegmentsPreviewParams{WorkspaceID: workspace})
		require.NoError(t, err)
		require.EqualValues(t, 1, match.Count)
		require.True(t, match.Recipients.Set)
		return match.Recipients.Value
	}
	deliver(integrationstest.SupportDeskClosureWithEmail(secret, "closure", subject, "42", email))
	verifyEmail(t, env, email)
	assert.Zero(t, preview())
	assert.Empty(t, env.CustomerMail.Messages())

	// test writes: the same Contact can receive an explicitly transactional message.
	_, err = env.ExternalScoped(t, apitokens.ScopeEmailsSend).EmailsSend(ctx, &externalapi.SendTransactionalEmailInput{
		TemplateID:  testhelper.EID[externalapi.EntityID](fixtures.TemplateReviewHostsID),
		Destination: email,
		Variables:   externalapi.NewOptJSONObject(externalapi.JSONObject{"name": jx.Raw(`"Ada"`), "code": jx.Raw(`1`)}),
	}, externalapi.EmailsSendParams{})
	require.NoError(t, err)
	assert.Equal(t, []string{email}, testhelper.MailRecipients(env.CustomerMail.Messages()))

	deliver(integrationstest.SupportDeskConsentSubmission(secret, "required-answer", subject, email, "required", true))
	assert.Zero(t, preview())
	reception = configure("news")
	deliver(integrationstest.SupportDeskConsentSubmission(secret, "other-answer", subject, email, "offers", true))
	deliver(integrationstest.SupportDeskConsentSubmission(secret, "unticked-answer", subject, email, "news", false))
	assert.Zero(t, preview())
	assert.Equal(t, []string{email}, testhelper.MailRecipients(env.CustomerMail.Messages()))

	answer := integrationstest.SupportDeskConsentSubmission(secret, "ticked-answer", subject, email, "news", true)
	deliver(answer)
	deliver(answer)
	assert.EqualValues(t, 1, preview())
	env.QueuedOne(t, "email.confirmed", map[string]any{
		"email": email, "source": "Ticket form (ticket-form)", "wording": "Send me product news", "provenance": "imported",
	})
}
