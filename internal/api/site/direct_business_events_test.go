package site_test

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/businesseventdelivery"
	"github.com/getsphericon/sphericon/ent/confirmation"
	"github.com/getsphericon/sphericon/ent/event"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/businesseventprocessing"
	"github.com/getsphericon/sphericon/internal/vocabulary/createdvia"
)

const (
	tideFormsSecret = "desk-fixture-secret"
	// The addresses of the account-free desks of Tidewater: one verifies what it is sent, the other has no
	// settings to verify with yet.
	tideFormsAddress      = topicDeskAddress + "tidewater-forms"
	tideUnverifiedAddress = topicDeskAddress + "tidewater-unverified"
)

// accountFreeDeskEnv is Tidewater with the support desk that needs no account.
func accountFreeDeskEnv(t *testing.T, mode string) *tideEnv {
	t.Helper()
	return newTideEnv(t, adapterExecution(t, integrationstest.SupportDesk{}.Provider(), mode))
}

// deliveriesOf are the deliveries stored of the Connection.
func (e *tideEnv) deliveriesOf(t *testing.T, connectionID int64) []*ent.BusinessEventDelivery {
	t.Helper()
	rows, err := e.Unscoped.BusinessEventDelivery.Query().Where(businesseventdelivery.ConnectionID(connectionID)).All(t.Context())
	require.NoError(t, err)
	return rows
}

// The service asks for the address before it shows its secret, so a Connection has one before its settings.
func TestSiteConnectionsGetReceptionShowsTheAddressBeforeItsSettings(t *testing.T) {
	env := accountFreeDeskEnv(t, "embedded")
	owner := env.SiteActor(t, fixtures.TidewaterOwnerEmail)
	params := siteapi.SiteConnectionsGetReceptionParams{WorkspaceID: eid(fixtures.TidewaterID), ConnectionID: eid(fixtures.ConnectionTidewaterUnverifiedFormsID)}

	reception, err := owner.SiteConnectionsGetReception(t.Context(), params)

	require.NoError(t, err)
	assert.Contains(t, reception.Address.Value, "tidewater-unverified")
	assert.False(t, reception.Configured)
}

// The saved verification secret is never shown: a read says only that the settings are there.
func TestSiteConnectionsGetReceptionDoesNotShowTheSecret(t *testing.T) {
	env := accountFreeDeskEnv(t, "embedded")
	owner := env.SiteActor(t, fixtures.TidewaterOwnerEmail)
	params := siteapi.SiteConnectionsGetReceptionParams{WorkspaceID: eid(fixtures.TidewaterID), ConnectionID: eid(fixtures.ConnectionTidewaterFormsID)}

	reception, err := owner.SiteConnectionsGetReception(t.Context(), params)

	require.NoError(t, err)
	assert.True(t, reception.Configured)
	answer := testhelper.JSONOf(t, reception)
	assert.NotContains(t, answer, "desk-fixture-secret")
}

func TestSiteConnectionsGetReceptionDoesNotFindAnotherWorkspacesConnection(t *testing.T) {
	env := accountFreeDeskEnv(t, "embedded")
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	params := siteapi.SiteConnectionsGetReceptionParams{WorkspaceID: eid(fixtures.GlobexID), ConnectionID: eid(fixtures.ConnectionTidewaterFormsID)}

	_, err := jane.SiteConnectionsGetReception(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

func TestSiteConnectionsPutReceptionKeepsTheAddress(t *testing.T) {
	env := accountFreeDeskEnv(t, "embedded")
	owner := env.SiteActor(t, fixtures.TidewaterOwnerEmail)
	form := fakeReceptionForm(gofakeit.New(1))
	params := siteapi.SiteConnectionsPutReceptionParams{WorkspaceID: eid(fixtures.TidewaterID), ConnectionID: eid(fixtures.ConnectionTidewaterUnverifiedFormsID)}

	reception, err := owner.SiteConnectionsPutReception(t.Context(), form, params)

	require.NoError(t, err)
	assert.True(t, reception.Configured)
	assert.Contains(t, reception.Address.Value, "tidewater-unverified")
	connection, err := env.Unscoped.Connection.Get(t.Context(), fixtures.ConnectionTidewaterUnverifiedFormsID)
	require.NoError(t, err)
	saved, err := secrets.OpenJSON[storedReception](env.Cipher, connection.ReceptionVerificationEncrypted)
	require.NoError(t, err)
	assert.Equal(t, storedReception{Verification: map[string]string{"secret": string(form.Secrets.Value["secret"])}, ConsentQuestions: form.ConsentQuestions}, saved)
}

// storedReception is what the app keeps sealed of a Connection's own address.
type storedReception struct {
	Verification     map[string]string `json:"verification"`
	ConsentQuestions map[string]string `json:"consentQuestions"`
}

func TestSiteConnectionsPutReceptionRefusesASecretAmongTheValues(t *testing.T) {
	env := accountFreeDeskEnv(t, "embedded")
	owner := env.SiteActor(t, fixtures.TidewaterOwnerEmail)
	form := fakeReceptionForm(gofakeit.New(1))
	form.Values, form.Secrets = siteapi.ConnectionSettings{"secret": "misplaced"}, siteapi.OptProviderSecrets{}
	params := siteapi.SiteConnectionsPutReceptionParams{WorkspaceID: eid(fixtures.TidewaterID), ConnectionID: eid(fixtures.ConnectionTidewaterUnverifiedFormsID)}

	_, err := owner.SiteConnectionsPutReception(t.Context(), form, params)

	refusal := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, []string{"values.secret"}, webhookRefusalFields(refusal.Fields))
	connection, err := env.Unscoped.Connection.Get(t.Context(), fixtures.ConnectionTidewaterUnverifiedFormsID)
	require.NoError(t, err)
	assert.Empty(t, connection.ReceptionVerificationEncrypted)
}

func TestSiteConnectionsPutReceptionIsRefusedToAMember(t *testing.T) {
	env := accountFreeDeskEnv(t, "embedded")
	member := env.SiteActor(t, fixtures.TidewaterMemberEmail)
	form := fakeReceptionForm(gofakeit.New(1))
	params := siteapi.SiteConnectionsPutReceptionParams{WorkspaceID: eid(fixtures.TidewaterID), ConnectionID: eid(fixtures.ConnectionTidewaterUnverifiedFormsID)}

	_, err := member.SiteConnectionsPutReception(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	connection, err := env.Unscoped.Connection.Get(t.Context(), fixtures.ConnectionTidewaterUnverifiedFormsID)
	require.NoError(t, err)
	assert.Empty(t, connection.ReceptionVerificationEncrypted)
}

func TestSiteConnectionsGetTellsThatADeskWithoutReceptionSettingsNeedsSetup(t *testing.T) {
	for name, tt := range map[string]struct {
		connectionID int64
		want         siteapi.ConnectionStatus
	}{
		"verified by its secret": {fixtures.ConnectionTidewaterFormsID, siteapi.ConnectionStatusWorking},
		"without settings":       {fixtures.ConnectionTidewaterUnverifiedFormsID, siteapi.ConnectionStatusNeedsSetup},
	} {
		t.Run(name, func(t *testing.T) {
			env := accountFreeDeskEnv(t, "embedded")
			owner := env.SiteActor(t, fixtures.TidewaterOwnerEmail)

			connection, err := owner.SiteConnectionsGet(t.Context(), siteapi.SiteConnectionsGetParams{WorkspaceID: eid(fixtures.TidewaterID), ConnectionID: eid(tt.connectionID)})

			require.NoError(t, err)
			assert.Equal(t, tt.want, connection.Status)
		})
	}
}

// The address takes only what the secret of its Connection signed, and answers the proof the service asks for.
func TestACallbackIsTakenOnlyWithTheSecretOfItsConnection(t *testing.T) {
	type answer struct {
		status int
		body   string
		states []businesseventprocessing.State
	}
	for name, tt := range map[string]struct {
		address      string
		connectionID int64
		callback     *v1.VerifyCallbackRequest
		want         answer
	}{
		"a closure": {
			tideFormsAddress, fixtures.ConnectionTidewaterFormsID, integrationstest.SupportDeskClosure(tideFormsSecret, "closed-1", "user:reader", "7"),
			answer{http.StatusNoContent, "", []businesseventprocessing.State{businesseventprocessing.Pending}},
		},
		"the proof of the address": {
			tideFormsAddress, fixtures.ConnectionTidewaterFormsID, integrationstest.SupportDeskChallenge(tideFormsSecret, "prove-address"),
			answer{http.StatusOK, "prove-address", []businesseventprocessing.State{}},
		},
		"another secret": {
			tideFormsAddress, fixtures.ConnectionTidewaterFormsID, integrationstest.SupportDeskClosure("wrong-secret", "closed-1", "user:reader", "7"),
			answer{http.StatusForbidden, "", []businesseventprocessing.State{}},
		},
		"before the settings are saved": {
			tideUnverifiedAddress, fixtures.ConnectionTidewaterUnverifiedFormsID, integrationstest.SupportDeskClosure(tideFormsSecret, "closed-1", "user:reader", "7"),
			answer{http.StatusForbidden, "", []businesseventprocessing.State{}},
		},
	} {
		for _, mode := range executionModes {
			t.Run(name+" "+mode, func(t *testing.T) {
				env := accountFreeDeskEnv(t, mode)
				signed, err := url.Parse(tt.callback.GetUrl())
				require.NoError(t, err)

				// test writes: the callback is the operation under test
				reply := env.Serve(topicDeskRequest(t.Context(), tt.address+"?"+signed.RawQuery, tt.callback))

				deliveries := env.deliveriesOf(t, tt.connectionID)
				states := lo.Map(deliveries, func(row *ent.BusinessEventDelivery, _ int) businesseventprocessing.State { return row.ProcessingState })
				assert.Equal(t, tt.want.status, reply.Code)
				assert.Equal(t, tt.want.states, states)
				body := lo.Ternary(reply.Code == http.StatusOK, reply.Body.String(), "")
				assert.Equal(t, tt.want.body, body)
			})
		}
	}
}

// A delivery is stored with its job or not at all: the service sends again what gets a server error.
func TestACallbackThatCannotBeQueuedIsNotStored(t *testing.T) {
	env := accountFreeDeskEnv(t, "embedded")
	env.Bus.UseJobs(nil)
	closure := integrationstest.SupportDeskClosure(tideFormsSecret, "closed-1", "user:reader", "7")

	// test writes: the callback is the operation under test
	reply := env.Serve(topicDeskRequest(t.Context(), tideFormsAddress, closure))

	assert.Equal(t, http.StatusInternalServerError, reply.Code)
	stored := env.deliveriesOf(t, fixtures.ConnectionTidewaterFormsID)
	assert.Empty(t, stored)
}

// The operations of one delivery are applied in their order, each with its own outcome: one the app does not
// take does not stop the next. An Identify makes its person known to what follows.
func TestTheOperationsOfADeliveryAreAppliedInTheirOrder(t *testing.T) {
	type record struct {
		action, ticket string
		contactID      int64
	}
	for _, mode := range executionModes {
		t.Run(mode, func(t *testing.T) {
			env := accountFreeDeskEnv(t, mode)
			batch := integrationstest.SupportDeskBatch(tideFormsSecret, "batch-1", "user:reader", "7")

			// test writes: the callback is the operation under test
			reply := env.Serve(topicDeskRequest(t.Context(), tideFormsAddress, batch))
			env.PerformEnqueuedJobs(t, jobs.ProcessBusinessEventDeliveryArgs{})

			require.Equal(t, http.StatusNoContent, reply.Code)
			deliveries := env.deliveriesOf(t, fixtures.ConnectionTidewaterFormsID)
			states := lo.Map(deliveries, func(delivery *ent.BusinessEventDelivery, _ int) businesseventprocessing.State {
				return delivery.ProcessingState
			})
			require.Equal(t, []businesseventprocessing.State{businesseventprocessing.Invalid}, states)
			outcomes := lo.Map(deliveries[0].Operations, func(operation businesseventprocessing.Operation, _ int) businesseventprocessing.Operation {
				return businesseventprocessing.Operation{Kind: operation.Kind, Outcome: operation.Outcome, Reason: operation.Reason}
			})
			assert.Equal(t, []businesseventprocessing.Operation{
				{Kind: businesseventprocessing.Identify, Outcome: businesseventprocessing.OperationAccepted},
				{Kind: businesseventprocessing.Track, Outcome: businesseventprocessing.OperationAccepted},
				{Kind: businesseventprocessing.Other, Outcome: businesseventprocessing.OperationIgnored, Reason: new("unsupported change")},
				{Kind: businesseventprocessing.Other, Outcome: businesseventprocessing.OperationRefused},
				{Kind: businesseventprocessing.Track, Outcome: businesseventprocessing.OperationRefused},
				{Kind: businesseventprocessing.Track, Outcome: businesseventprocessing.OperationAccepted},
				{Kind: businesseventprocessing.Order, Outcome: businesseventprocessing.OperationRefused},
			}, outcomes)
			recorded, err := env.Unscoped.Event.Query().Where(event.WorkspaceID(fixtures.TidewaterID), event.ActionHasPrefix("Ticket ")).All(t.Context())
			require.NoError(t, err)
			tickets := lo.Map(recorded, func(row *ent.Event, _ int) record {
				return record{row.Action, row.Properties["ticket"].(string), lo.FromPtr(row.ContactID)}
			})
			assert.ElementsMatch(t, []record{
				{"Ticket Closed", "7", fixtures.ContactTidewaterReaderID}, {"Ticket Reopened", "7", fixtures.ContactTidewaterReaderID},
			}, tickets)
			consents, err := env.Unscoped.Confirmation.Query().Where(confirmation.WorkspaceID(fixtures.TidewaterID)).IDs(t.Context())
			require.NoError(t, err)
			assert.Empty(t, consents, "what a service reports of a person is no consent")
		})
	}
}

// A delivery whose processing fails keeps what was done, and what follows the failure waits for the retry.
func TestAFailedDeliveryKeepsTheOperationsThatWereApplied(t *testing.T) {
	env := accountFreeDeskEnv(t, "embedded")
	batch := integrationstest.SupportDeskBatch(tideFormsSecret, "batch-1", "user:reader", "7")

	// test writes: the callback is the operation under test
	reply := env.Serve(topicDeskRequest(t.Context(), tideFormsAddress, batch))
	exhaustDeliveryProcessing(t, env.TestEnv)

	require.Equal(t, http.StatusNoContent, reply.Code)
	deliveries := env.deliveriesOf(t, fixtures.ConnectionTidewaterFormsID)
	states := lo.Map(deliveries, func(delivery *ent.BusinessEventDelivery, _ int) businesseventprocessing.State {
		return delivery.ProcessingState
	})
	require.Equal(t, []businesseventprocessing.State{businesseventprocessing.Failed}, states)
	outcomes := lo.Map(deliveries[0].Operations, func(operation businesseventprocessing.Operation, _ int) businesseventprocessing.OperationOutcome {
		return operation.Outcome
	})
	assert.Equal(t, []businesseventprocessing.OperationOutcome{
		businesseventprocessing.OperationAccepted, businesseventprocessing.OperationFailed, businesseventprocessing.OperationPending,
		businesseventprocessing.OperationPending, businesseventprocessing.OperationPending, businesseventprocessing.OperationPending,
		businesseventprocessing.OperationRefused,
	}, outcomes)
}

func TestSiteConnectionsRetryBusinessEventDeliveryIsRefusedToAMember(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	params := siteapi.SiteConnectionsRetryBusinessEventDeliveryParams{WorkspaceID: eid(fixtures.AcmeID), BusinessEventDeliveryID: eid(fixtures.BusinessEventDeliveryAcmeFailedID)}

	err := mary.SiteConnectionsRetryBusinessEventDelivery(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	delivery, err := env.Unscoped.BusinessEventDelivery.Get(t.Context(), fixtures.BusinessEventDeliveryAcmeFailedID)
	require.NoError(t, err)
	assert.Equal(t, businesseventprocessing.Failed, delivery.ProcessingState)
	queued := env.JobsOf(t, jobs.ProcessBusinessEventDeliveryArgs{}.Kind())
	assert.Empty(t, queued)
}

// A live action can introduce a person, with an Identify before it or without.
func TestADeliveryIntroducesThePersonItNames(t *testing.T) {
	for name, callback := range map[string]*v1.VerifyCallbackRequest{
		"by an action alone":             integrationstest.SupportDeskClosure(tideFormsSecret, "closed-1", "desk-new-person", "8"),
		"by an Identify and its actions": integrationstest.SupportDeskBatch(tideFormsSecret, "batch-1", "desk-new-person", "8"),
	} {
		t.Run(name, func(t *testing.T) {
			env := accountFreeDeskEnv(t, "embedded")

			// test writes: the callback is the operation under test
			reply := env.Serve(topicDeskRequest(t.Context(), tideFormsAddress, callback))
			env.PerformEnqueuedJobs(t, jobs.ProcessBusinessEventDeliveryArgs{})

			require.Equal(t, http.StatusNoContent, reply.Code)
			recorded, err := env.Unscoped.Event.Query().
				Where(event.WorkspaceID(fixtures.TidewaterID), event.Action("Ticket Closed")).WithContact().Only(t.Context())
			require.NoError(t, err)
			require.NotNil(t, recorded.Edges.Contact)
			assert.Equal(t, new("desk-new-person"), recorded.Edges.Contact.SubjectID)
			assert.Equal(t, createdvia.DataSource, recorded.Edges.Contact.CreatedVia)
		})
	}
}
