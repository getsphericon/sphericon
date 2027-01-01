package site_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"path"
	"testing"

	integrationexecutor "github.com/getsphericon/integrations/executor"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/segments"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/inboundfacts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/connectioncallback"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

const (
	ticketSecret = "desk-fixture-secret"
	leadEmail    = "new-lead@example.com"
	lead         = "new-lead"
)

// deskEnvs are the two ways an Instance runs a Provider, each with the support desk.
var deskEnvs = map[string]func(t *testing.T) *testhelper.TestEnv{
	"embedded": func(t *testing.T) *testhelper.TestEnv {
		t.Helper()
		registry := integrationexecutor.NewRegistry()
		err := registry.Register(integrationstest.SupportDesk{}.Provider())
		require.NoError(t, err)
		return testhelper.Setup(t, testhelper.WithProviderExecutor(registry))
	},
	"grpc": func(t *testing.T) *testhelper.TestEnv {
		t.Helper()
		return testhelper.Setup(t, testhelper.ConfiguredProviderExecution(t, integrationstest.SupportDesk{}.Provider()))
	},
}

// deskAddress is the address that takes the callbacks of the support desk Connection.
func deskAddress(t *testing.T, env *testhelper.TestEnv, connectionID int64) string {
	t.Helper()
	address, err := testhelper.Module[*connections.Module](env).DirectAddress(t.Context(), scoped.New(env.DB, fixtures.ContactRecordsID), connectionID, "")
	require.NoError(t, err)
	return address
}

func deskHeader(callback *v1.VerifyCallbackRequest) http.Header {
	header := http.Header{}
	for _, h := range callback.GetHeaders() {
		for _, value := range h.GetValues() {
			header.Add(h.GetName(), string(value))
		}
	}
	return header
}

// received processes a callback the desk sent before the test.
func received(t *testing.T, env *testhelper.TestEnv, address string, callback *v1.VerifyCallbackRequest) {
	t.Helper()
	// test writes: a sequence under test: the first delivery is what the second one must not repeat
	_, err := testhelper.Module[*connectioncallback.UseCase](env).Receive(t.Context(), inboundfacts.Callback{
		Key: path.Base(address), URL: address, Method: callback.GetMethod(), Header: deskHeader(callback), Body: callback.GetBody(),
	})
	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, jobs.ProcessBusinessEventDeliveryArgs{})
}

// deliver sends the desk's signed callback and processes what it reported.
func deliver(t *testing.T, env *testhelper.TestEnv, address string, callback *v1.VerifyCallbackRequest) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), callback.GetMethod(), address, bytes.NewReader(callback.GetBody()))
	req.Header = deskHeader(callback)
	// test writes: the callback is the operation under test: every caller asserts its answer and whom a Broadcast reaches after it
	answer := env.Serve(req)
	env.PerformEnqueuedJobs(t, jobs.ProcessBusinessEventDeliveryArgs{})
	return answer
}

// leadReach is how many Contacts have the lead's address and how many of them an email Broadcast would reach.
func leadReach(t *testing.T, env *testhelper.TestEnv) []int {
	t.Helper()
	condition := testhelper.SegmentCondition(t,
		`{"kind":"group","combinator":"and","entries":[{"kind":"attribute","attribute":"email","test":{"kind":"text","operator":"eq","value":"new-lead@example.com"}}]}`)
	counts, err := testhelper.Module[*segments.Module](env).Preview(t.Context(), scoped.New(env.DB, fixtures.ContactRecordsID),
		segments.PreviewInput{Condition: &condition, Channel: new(channels.Email)})
	require.NoError(t, err)
	return []int{counts.Count, *counts.Recipients}
}

func TestSiteConnectionsPutReceptionKeepsTheConsentQuestion(t *testing.T) {
	for name, setup := range deskEnvs {
		t.Run(name, func(t *testing.T) {
			env := setup(t)
			rhea := env.SiteActor(t, fixtures.ContactRecordsOwnerRheaEmail)
			params := siteapi.SiteConnectionsPutReceptionParams{WorkspaceID: eid(fixtures.ContactRecordsID), ConnectionID: eid(fixtures.ConnectionContactRecordsDeskRequiredID)}
			form := &siteapi.SiteReceptionInput{
				Values: siteapi.ConnectionSettings{}, Secrets: testhelper.SiteSecrets(map[string]string{"secret": ticketSecret}),
				ConsentQuestions: siteapi.ConsentQuestionSelection{"ticket-form": "news"},
			}

			reception, err := rhea.SiteConnectionsPutReception(t.Context(), form, params)

			require.NoError(t, err)
			assert.Equal(t, siteapi.ConsentQuestionSelection{"ticket-form": "news"}, reception.ConsentQuestions)
		})
	}
}

// Only the ticked answer to the question the Workspace recognizes makes the Data source's Contact
// eligible for a Broadcast; nothing the desk reports mails anybody by itself.
func TestADeskCallbackMakesAContactThatOnlyAnAnswerOfConsentLetsABroadcastReach(t *testing.T) {
	for transport, setup := range deskEnvs {
		for name, tc := range map[string]struct {
			desk     int64
			callback *v1.VerifyCallbackRequest
			reach    []int
		}{
			"a closed ticket": {
				desk: fixtures.ConnectionContactRecordsDeskID, callback: integrationstest.SupportDeskClosureWithEmail(ticketSecret, "closure", lead, "42", leadEmail), reach: []int{1, 0},
			},
			"a required question": {
				desk: fixtures.ConnectionContactRecordsDeskRequiredID, callback: integrationstest.SupportDeskConsentSubmission(ticketSecret, "required-answer", lead, leadEmail, "required", true), reach: []int{1, 0},
			},
			"another question": {
				desk: fixtures.ConnectionContactRecordsDeskID, callback: integrationstest.SupportDeskConsentSubmission(ticketSecret, "other-answer", lead, leadEmail, "offers", true), reach: []int{1, 0},
			},
			"an unticked box": {
				desk: fixtures.ConnectionContactRecordsDeskID, callback: integrationstest.SupportDeskConsentSubmission(ticketSecret, "unticked-answer", lead, leadEmail, "news", false), reach: []int{1, 0},
			},
			"a ticked box": {
				desk: fixtures.ConnectionContactRecordsDeskID, callback: integrationstest.SupportDeskConsentSubmission(ticketSecret, "ticked-answer", lead, leadEmail, "news", true), reach: []int{1, 1},
			},
		} {
			t.Run(transport+"/"+name, func(t *testing.T) {
				env := setup(t)
				address := deskAddress(t, env, tc.desk)

				answer := deliver(t, env, address, tc.callback)

				require.Equal(t, http.StatusNoContent, answer.Code, answer.Body.String())
				reach := leadReach(t, env)
				assert.Equal(t, tc.reach, reach)
				mailed := env.CustomerMail.Messages()
				assert.Empty(t, mailed)
			})
		}
	}
}

// A submission the desk delivers twice is one Confirmation, with the form it came from and its wording.
func TestADeskSubmissionDeliveredAgainConfirmsOnce(t *testing.T) {
	for name, setup := range deskEnvs {
		t.Run(name, func(t *testing.T) {
			env := setup(t)
			address := deskAddress(t, env, fixtures.ConnectionContactRecordsDeskID)
			ticked := integrationstest.SupportDeskConsentSubmission(ticketSecret, "ticked-answer", lead, leadEmail, "news", true)
			received(t, env, address, ticked)

			answer := deliver(t, env, address, ticked)

			require.Equal(t, http.StatusNoContent, answer.Code, answer.Body.String())
			env.QueuedOne(t, "email.confirmed", map[string]any{
				"email": leadEmail, "source": "Ticket form (ticket-form)", "wording": "Send me product news", "provenance": "imported",
			})
		})
	}
}
