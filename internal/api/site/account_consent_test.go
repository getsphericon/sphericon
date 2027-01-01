package site_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	integrationexecutor "github.com/getsphericon/integrations/executor"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestAccountFormAnswerMakesADataSourceContactEligibleForABroadcast(t *testing.T) {
	t.Run("embedded", func(t *testing.T) {
		desk := &testhelper.AccountFormsDesk{}
		registry := integrationexecutor.NewRegistry()
		require.NoError(t, registry.Register(desk.Provider()))
		accountConsentJourney(t, testhelper.Setup(t, testhelper.WithProviderExecutor(registry)), desk)
	})
	t.Run("grpc", func(t *testing.T) {
		desk := &testhelper.AccountFormsDesk{}
		accountConsentJourney(t, testhelper.Setup(t, testhelper.ConfiguredProviderExecution(t, desk.Provider())), desk)
	})
}

func accountConsentJourney(t *testing.T, env *testhelper.TestEnv, desk *testhelper.AccountFormsDesk) {
	t.Helper()
	ctx := t.Context()
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	workspace := acme()
	const secret = "desk-fixture-secret"
	const email = "new-lead@example.com"
	const subject = "new-lead"
	// test writes: connect the account whose forms ask for consent.
	row, err := owner.SiteConnectionsCreate(ctx, &siteapi.SiteCreateConnectionInput{
		Name: "Lead forms", ProviderID: integrationstest.SupportDeskProviderID, Authorization: siteapi.ConnectionSettings{"apiKey": "desk-key"},
	}, siteapi.SiteConnectionsCreateParams{WorkspaceID: workspace})
	require.NoError(t, err)
	params := siteapi.SiteConnectionsPutReceptionParams{WorkspaceID: workspace, ConnectionID: row.ID}
	save := func(settings, questions siteapi.ConnectionSettings) (*siteapi.SiteReception, error) {
		t.Helper()
		// test writes: save the verification settings and the picked consent question.
		return owner.SiteConnectionsPutReception(ctx, &siteapi.SiteReceptionInput{Settings: settings, ConsentQuestions: questions}, params)
	}
	pick := func(question string) siteapi.ConnectionSettings {
		return siteapi.ConnectionSettings{testhelper.AccountFormID: question}
	}
	reception, err := save(siteapi.ConnectionSettings{"secret": secret}, siteapi.ConnectionSettings{})
	require.NoError(t, err)

	forms, err := owner.SiteConnectionsListConsentForms(ctx, siteapi.SiteConnectionsListConsentFormsParams{WorkspaceID: workspace, ConnectionID: row.ID})
	require.NoError(t, err)
	assert.True(t, forms.Incomplete)
	assert.Equal(t, []siteapi.SiteConsentForm{{ID: testhelper.AccountFormID, DisplayName: testhelper.AccountFormName, Questions: []siteapi.SiteConsentQuestion{
		{ID: "news", Wording: "Send me product news"},
		{ID: "offers", Wording: "Send me offers"},
		{ID: "required", Wording: "I agree to receive updates", Required: true},
	}}}, forms.Forms)

	// A question missing from a list cut short may exist still.
	_, err = save(siteapi.ConnectionSettings{}, pick("unknown"))
	testhelper.SiteRefusal(t, err, http.StatusServiceUnavailable)
	desk.Complete.Store(true)
	_, err = save(siteapi.ConnectionSettings{}, pick("unknown"))
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)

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
		require.True(t, match.Recipients.Set)
		return match.Recipients.Value
	}
	submit := func(delivery, question string, ticked bool) {
		t.Helper()
		deliver(integrationstest.SupportDeskConsentSubmission(secret, delivery, subject, email, question, ticked))
	}

	_, err = save(siteapi.ConnectionSettings{}, pick("required"))
	require.NoError(t, err)
	submit("required-answer", "required", true)
	verifyEmail(t, env, email)
	assert.Zero(t, preview())

	// The secret is left blank and stays as saved.
	_, err = save(siteapi.ConnectionSettings{}, pick("news"))
	require.NoError(t, err)
	submit("other-answer", "offers", true)
	submit("unticked-answer", "news", false)
	assert.Zero(t, preview())

	// A saved pick is kept through an outage of the service, and a new one waits for it.
	desk.Unavailable.Store(true)
	kept, err := save(siteapi.ConnectionSettings{}, pick("news"))
	require.NoError(t, err)
	assert.Equal(t, pick("news"), kept.ConsentQuestions)
	_, err = save(siteapi.ConnectionSettings{}, pick("offers"))
	testhelper.SiteRefusal(t, err, http.StatusServiceUnavailable)

	submit("ticked-answer", "news", true)
	assert.EqualValues(t, 1, preview())
	env.QueuedOne(t, "email.confirmed", map[string]any{
		"email": email, "source": "Spring webinar (account-form)", "wording": "Send me product news", "provenance": "imported",
	})
}

// verifyEmail is the customer's server saying the address is verified, which marketing email needs (ADR
// 0428): what is left to ask of the Contact is the consent.
func verifyEmail(t *testing.T, env *testhelper.TestEnv, email string) {
	t.Helper()
	// test writes: the Contact the Data source made is known by its address, and each caller asserts who may be mailed
	_, err := env.ExternalScoped(t, apitokens.ScopeContactsWrite).ContactsBatchUpsert(t.Context(), &externalapi.UpsertContactsInput{Contacts: []externalapi.UpsertContactInput{
		{Email: externalapi.NewOptNilEmailAddress(externalapi.EmailAddress(email)), EmailVerified: externalapi.NewOptBool(true)},
	}}, externalapi.ContactsBatchUpsertParams{})
	require.NoError(t, err)
}
