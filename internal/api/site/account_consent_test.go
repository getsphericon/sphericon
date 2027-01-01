package site_test

import (
	"net/http"
	"testing"

	"github.com/getsphericon/integrations/integrationstest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/scoped"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/businesseventprocessing"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// The forms of the desks of Deskside belong to the account: a Member picks the question that asks for the
// consent from a list read there.

// newLead is the person who answers a form.
const newLead = "new-lead@example.com"

// pickedQuestion is the consent question picked on the account's form.
func pickedQuestion(question string) siteapi.ConsentQuestionSelection {
	return siteapi.ConsentQuestionSelection{testhelper.AccountFormID: question}
}

func TestTheConsentFormsOfAnAccountAreListed(t *testing.T) {
	for mode, execution := range desksideModes {
		t.Run(mode, func(t *testing.T) {
			desk := &testhelper.AccountFormsDesk{}
			env := testhelper.Setup(t, execution(t, desk.Provider()))
			fern := env.SiteActor(t, fixtures.ForktonOwnerFernEmail)
			params := siteapi.SiteConnectionsListConsentFormsParams{WorkspaceID: eid(fixtures.DesksideID), ConnectionID: eid(fixtures.ConnectionDesksideUnsetID)}

			forms, err := fern.SiteConnectionsListConsentForms(t.Context(), params)

			require.NoError(t, err)
			assert.True(t, forms.Incomplete)
			assert.Equal(t, []siteapi.SiteConsentForm{{ID: testhelper.AccountFormID, DisplayName: testhelper.AccountFormName, Questions: []siteapi.SiteConsentQuestion{
				{ID: "news", Wording: "Send me product news"},
				{ID: "offers", Wording: "Send me offers"},
				{ID: "required", Wording: "I agree to receive updates", Required: true},
			}}}, forms.Forms)
		})
	}
}

// storedVerification is the sealed verification settings and consent questions of the desk.
func storedVerification(t *testing.T, env *testhelper.TestEnv, connectionID int64) string {
	t.Helper()
	row, err := env.Unscoped.Connection.Get(t.Context(), connectionID)
	require.NoError(t, err)
	return row.ReceptionVerificationEncrypted
}

// A question missing from a list cut short may exist still, and a new pick waits for an outage of the service to
// end: both are refused for now. One missing from the whole list is refused for good.
func TestAPickOfAConsentQuestionIsRefused(t *testing.T) {
	for mode, execution := range desksideModes {
		for name, tc := range map[string]struct {
			question              string
			complete, unavailable bool
			status                int
		}{
			"missing from a list cut short": {question: "unknown", status: http.StatusServiceUnavailable},
			"missing from the whole list":   {question: "unknown", complete: true, status: http.StatusBadRequest},
			"new in an outage":              {question: "offers", complete: true, unavailable: true, status: http.StatusServiceUnavailable},
		} {
			t.Run(mode+"/"+name, func(t *testing.T) {
				desk := &testhelper.AccountFormsDesk{}
				desk.Complete.Store(tc.complete)
				desk.Unavailable.Store(tc.unavailable)
				env := testhelper.Setup(t, execution(t, desk.Provider()))
				fern := env.SiteActor(t, fixtures.ForktonOwnerFernEmail)
				saved := storedVerification(t, env, fixtures.ConnectionDesksideNewsID)
				params := siteapi.SiteConnectionsPutReceptionParams{WorkspaceID: eid(fixtures.DesksideID), ConnectionID: eid(fixtures.ConnectionDesksideNewsID)}
				form := &siteapi.SiteReceptionInput{Values: siteapi.ConnectionSettings{}, ConsentQuestions: pickedQuestion(tc.question)}

				_, err := fern.SiteConnectionsPutReception(t.Context(), form, params)

				testhelper.SiteRefusal(t, err, tc.status)
				stored := storedVerification(t, env, fixtures.ConnectionDesksideNewsID)
				assert.Equal(t, saved, stored)
			})
		}
	}
}

// A saved pick is kept through an outage of the service.
func TestASavedPickOfAConsentQuestionIsKeptInAnOutage(t *testing.T) {
	for mode, execution := range desksideModes {
		t.Run(mode, func(t *testing.T) {
			desk := &testhelper.AccountFormsDesk{}
			desk.Unavailable.Store(true)
			env := testhelper.Setup(t, execution(t, desk.Provider()))
			fern := env.SiteActor(t, fixtures.ForktonOwnerFernEmail)
			params := siteapi.SiteConnectionsPutReceptionParams{WorkspaceID: eid(fixtures.DesksideID), ConnectionID: eid(fixtures.ConnectionDesksideNewsID)}
			form := &siteapi.SiteReceptionInput{Values: siteapi.ConnectionSettings{}, ConsentQuestions: pickedQuestion("news")}

			reception, err := fern.SiteConnectionsPutReception(t.Context(), form, params)

			require.NoError(t, err)
			assert.True(t, reception.Configured)
			assert.Equal(t, pickedQuestion("news"), reception.ConsentQuestions)
			sealed := storedVerification(t, env, fixtures.ConnectionDesksideNewsID)
			opened, err := env.Cipher.Decrypt(sealed)
			require.NoError(t, err)
			assert.JSONEq(t, `{"verification":{"secret":"desk-fixture-secret"},"consentQuestions":{"account-form":"news"}}`, string(opened))
		})
	}
}

// The first pick is saved beside the secret, which is left blank and stays as saved.
func TestAPickOfAConsentQuestionKeepsTheSecret(t *testing.T) {
	for mode, execution := range desksideModes {
		t.Run(mode, func(t *testing.T) {
			env := testhelper.Setup(t, execution(t, (&testhelper.AccountFormsDesk{}).Provider()))
			fern := env.SiteActor(t, fixtures.ForktonOwnerFernEmail)
			params := siteapi.SiteConnectionsPutReceptionParams{WorkspaceID: eid(fixtures.DesksideID), ConnectionID: eid(fixtures.ConnectionDesksideUnsetID)}
			form := &siteapi.SiteReceptionInput{Values: siteapi.ConnectionSettings{}, ConsentQuestions: pickedQuestion("news")}

			_, err := fern.SiteConnectionsPutReception(t.Context(), form, params)

			require.NoError(t, err)
			sealed := storedVerification(t, env, fixtures.ConnectionDesksideUnsetID)
			opened, err := env.Cipher.Decrypt(sealed)
			require.NoError(t, err)
			assert.JSONEq(t, `{"verification":{"secret":"desk-fixture-secret"},"consentQuestions":{"account-form":"news"}}`, string(opened))
		})
	}
}

// Only the ticked answer to the picked question, which the form does not require, makes the Contact the desk
// reported eligible for a Broadcast.
func TestAnAnswerOfAnAccountsFormIsTheConsentOnlyWhereItIsPickedAndTicked(t *testing.T) {
	for mode, execution := range desksideModes {
		for name, tc := range map[string]struct {
			connection int64
			question   string
			ticked     bool
			next       eligibility.Decision
			confirmed  []any
		}{
			"a required question": {fixtures.ConnectionDesksideRequiredID, "required", true, eligibility.Decision{Reason: skipreason.NoConfirmation}, []any{}},
			"another question":    {fixtures.ConnectionDesksideNewsID, "offers", true, eligibility.Decision{Reason: skipreason.NoConfirmation}, []any{}},
			"an unticked box":     {fixtures.ConnectionDesksideNewsID, "news", false, eligibility.Decision{Reason: skipreason.NoConfirmation}, []any{}},
			"a ticked box":        {fixtures.ConnectionDesksideNewsID, "news", true, eligibility.Decision{Eligible: true}, []any{newLead}},
		} {
			t.Run(mode+"/"+name, func(t *testing.T) {
				env := testhelper.Setup(t, execution(t, (&testhelper.AccountFormsDesk{}).Provider()))
				callback := deskCallback(t, desksideAddress(t, env, tc.connection),
					integrationstest.SupportDeskConsentSubmission(deskSecret, "answer-1", "new-lead", newLead, tc.question, tc.ticked))

				reply := env.Serve(callback)

				require.Equal(t, http.StatusNoContent, reply.Code, reply.Body.String())
				env.PerformEnqueuedJobs(t, jobs.ProcessBusinessEventDeliveryArgs{})
				rows := keptDeliveries(t, env, tc.connection)
				states := processingStates(rows)
				assert.Equal(t, []businesseventprocessing.State{businesseventprocessing.Applied}, states)
				known, err := env.Unscoped.Contact.Query().Where(contact.WorkspaceID(fixtures.DesksideID), contact.Email(newLead)).Exist(t.Context())
				require.NoError(t, err)
				assert.True(t, known)
				next, err := eligibility.New().Check(t.Context(), scoped.New(env.DB, fixtures.DesksideID), eligibility.CheckInput{
					Channel: channels.Email, Destination: newLead, Mode: eligibility.Marketing(sendingsource.Broadcasts()),
				})
				require.NoError(t, err)
				assert.Equal(t, tc.next, next)
				confirmed := queuedEmails(env.QueuedMessages(t, systemevent.EmailConfirmed))
				assert.Equal(t, tc.confirmed, confirmed)
			})
		}
	}
}

// The Confirmation names the form of the account and the question as it was worded.
func TestAnAnswerOfAnAccountsFormConfirmsWithItsFormAndWording(t *testing.T) {
	for mode, execution := range desksideModes {
		t.Run(mode, func(t *testing.T) {
			env := testhelper.Setup(t, execution(t, (&testhelper.AccountFormsDesk{}).Provider()))
			callback := deskCallback(t, desksideAddress(t, env, fixtures.ConnectionDesksideNewsID),
				integrationstest.SupportDeskConsentSubmission(deskSecret, "ticked-answer", "new-lead", newLead, "news", true))

			reply := env.Serve(callback)

			require.Equal(t, http.StatusNoContent, reply.Code, reply.Body.String())
			env.PerformEnqueuedJobs(t, jobs.ProcessBusinessEventDeliveryArgs{})
			env.QueuedOne(t, systemevent.EmailConfirmed, map[string]any{
				"email": newLead, "source": "Spring webinar (account-form)", "wording": "Send me product news", "provenance": "imported",
			})
		})
	}
}
