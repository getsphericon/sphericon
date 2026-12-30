package site_test

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	integrationexecutor "github.com/getsphericon/integrations/executor"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestDirectBusinessEventJourney(t *testing.T) {
	t.Run("embedded", func(t *testing.T) {
		registry := integrationexecutor.NewRegistry()
		require.NoError(t, registry.Register(integrationstest.SupportDesk{}.Provider()))
		directBusinessEventJourney(t, testhelper.Setup(t, testhelper.WithProviderExecutor(registry), supportDeskJourneyFixtures()))
	})
	t.Run("remote", func(t *testing.T) {
		directBusinessEventJourney(t, testhelper.Setup(t, testhelper.ConfiguredProviderExecution(t, integrationstest.SupportDesk{}.Provider()), supportDeskJourneyFixtures()))
	})
}

func supportDeskJourneyFixtures() testhelper.Option {
	return testhelper.WithFixtureDataset("support-desk-journey")
}

func directBusinessEventJourney(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	ctx := t.Context()
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	member := env.SiteActor(t, fixtures.MemberMaryEmail)
	assertAccountFreeSupportDesk(t, owner)

	// test writes: create the account-free Connection whose callbacks will record a live Event.
	row, err := owner.SiteConnectionsCreate(ctx, &siteapi.SiteCreateConnectionInput{
		Name: "Ticket notifications", ProviderID: integrationstest.SupportDeskProviderID, Authorization: siteapi.ConnectionSettings{},
	}, siteapi.SiteConnectionsCreateParams{WorkspaceID: acme()})
	require.NoError(t, err)
	topics, err := owner.SiteConnectionsListTopicSubscriptions(ctx, siteapi.SiteConnectionsListTopicSubscriptionsParams{
		WorkspaceID: acme(), ConnectionID: row.ID,
	})
	require.NoError(t, err)
	require.Empty(t, topics)
	const action = "Ticket Closed"
	person := testhelper.EID[siteapi.EntityID](fixtures.ContactExportSubjectID)
	consentParams := siteapi.SiteContactConsentsGetParams{WorkspaceID: acme(), ContactID: person}
	beforeConsent, err := owner.SiteContactConsentsGet(ctx, consentParams)
	require.NoError(t, err)
	automationID := testhelper.EID[siteapi.EntityID](fixtures.AutomationTicketClosedID)

	selection := testhelper.ConditionInput[siteapi.SegmentConditionInput](t, `{"kind":"group","combinator":"and","entries":[{"kind":"event","selection":{"kind":"customer","action":"Ticket Closed"},"operator":"atLeast","times":1}]}`)
	segmentCount := func() int32 {
		t.Helper()
		// test writes: check that only accepted deliveries change segment membership.
		preview, err := owner.SiteSegmentsPreview(ctx, &siteapi.SitePreviewSegmentInput{
			Condition: siteapi.NewOptSegmentConditionInput(selection),
		}, siteapi.SiteSegmentsPreviewParams{WorkspaceID: acme()})
		require.NoError(t, err)
		return preview.Count
	}
	require.Zero(t, segmentCount())

	const secret = "desk-fixture-secret"
	unsaved := assertAddressBeforeSettings(t, env, row.ID, secret)
	settings := &siteapi.SiteReceptionInput{Settings: siteapi.ConnectionSettings{"secret": secret}, ConsentQuestions: siteapi.ConnectionSettings{}}
	// test writes: exercise the Member authorization check before saving the verification material.
	_, err = member.SiteConnectionsPutReception(ctx, settings, siteapi.SiteConnectionsPutReceptionParams{WorkspaceID: acme(), ConnectionID: row.ID})
	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	// test writes: enable the verified callback and get its address.
	reception, err := owner.SiteConnectionsPutReception(ctx, settings, siteapi.SiteConnectionsPutReceptionParams{WorkspaceID: acme(), ConnectionID: row.ID})
	require.NoError(t, err)
	assert.Equal(t, unsaved, reception.Address)
	assert.True(t, reception.Configured)
	saved := supportDeskStanding(t, owner, row.ID)
	assert.Equal(t, supportDeskReading{status: siteapi.ConnectionStatusWorking}, saved)
	other := env.SiteActor(t, fixtures.OwnerJaneEmail)
	_, err = other.SiteConnectionsGetReception(ctx, siteapi.SiteConnectionsGetReceptionParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.GlobexID), ConnectionID: row.ID,
	})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	deliver := func(input *v1.VerifyCallbackRequest, status int, body string) {
		t.Helper()
		address, parseErr := url.Parse(reception.Address.Value)
		require.NoError(t, parseErr)
		fixtureURL, parseErr := url.Parse(input.GetUrl())
		require.NoError(t, parseErr)
		address.RawQuery = fixtureURL.RawQuery
		// test writes: drive the public callback with the original signed material.
		reply := env.Serve(callbackRequest(ctx, input, address.String()))
		require.Equal(t, status, reply.Code, reply.Body.String())
		if body != "" {
			require.Equal(t, body, reply.Body.String())
		}
	}
	deliver(integrationstest.SupportDeskChallenge(secret, "prove-address"), http.StatusOK, "prove-address")

	readHistory := func() *siteapi.SiteConnectionsListBusinessEventDeliveriesOK {
		t.Helper()
		page, err := owner.SiteConnectionsListBusinessEventDeliveries(ctx,
			siteapi.SiteConnectionsListBusinessEventDeliveriesParams{WorkspaceID: acme(), ConnectionID: row.ID})
		require.NoError(t, err)
		return page
	}

	deliver(integrationstest.SupportDeskClosure("wrong-secret", "ticket-closed-1", "user:export-subject", "7"), http.StatusForbidden, "")
	require.Empty(t, deliveryOutcomes(readHistory()))
	event := integrationstest.SupportDeskBatch(secret, "ticket-closed-1", "user:export-subject", "7")
	queue := testhelper.RiverClientOn(t, env.SQLDB)
	env.Bus.UseJobs(nil)
	deliver(event, http.StatusInternalServerError, "")
	require.Empty(t, deliveryOutcomes(readHistory()))
	env.Bus.UseJobs(queue)
	deliver(event, http.StatusNoContent, "")
	require.Equal(t, []siteapi.BusinessEventDeliveryOutcome{siteapi.BusinessEventDeliveryOutcomePending}, deliveryOutcomes(readHistory()))
	exhaustDeliveryProcessing(t, env)
	require.Equal(t, []siteapi.BusinessEventDeliveryOutcome{siteapi.BusinessEventDeliveryOutcomeFailed}, deliveryOutcomes(readHistory()))
	delivery := readHistory().Items[0]
	assert.Equal(t, []siteapi.BusinessOperation{
		{Kind: siteapi.BusinessOperationKindIdentify, Outcome: siteapi.BusinessOperationOutcomeAccepted},
		{Kind: siteapi.BusinessOperationKindTrack, Outcome: siteapi.BusinessOperationOutcomeFailed},
		{Kind: siteapi.BusinessOperationKindOther, Outcome: siteapi.BusinessOperationOutcomePending, Reason: siteapi.NewOptString("unsupported change")},
		{Kind: siteapi.BusinessOperationKindOther, Outcome: siteapi.BusinessOperationOutcomePending},
		{Kind: siteapi.BusinessOperationKindTrack, Outcome: siteapi.BusinessOperationOutcomePending},
		{Kind: siteapi.BusinessOperationKindTrack, Outcome: siteapi.BusinessOperationOutcomePending},
		{Kind: siteapi.BusinessOperationKindOrder, Outcome: siteapi.BusinessOperationOutcomeRefused},
	}, delivery.Operations)
	retry := siteapi.SiteConnectionsRetryBusinessEventDeliveryParams{WorkspaceID: acme(), BusinessEventDeliveryID: delivery.ID}
	// test writes: a Member without connection management cannot retry the delivery.
	testhelper.SiteRefusal(t, member.SiteConnectionsRetryBusinessEventDelivery(ctx, retry), http.StatusForbidden)
	// test writes: retry processing through the Member-facing recovery control.
	require.NoError(t, owner.SiteConnectionsRetryBusinessEventDelivery(ctx, retry))
	env.PerformEnqueuedJobs(t, jobs.ProcessBusinessEventDeliveryArgs{}, jobs.EvaluateTriggerArgs{})
	deliver(event, http.StatusNoContent, "")
	env.PerformEnqueuedJobs(t, jobs.ProcessBusinessEventDeliveryArgs{}, jobs.EvaluateTriggerArgs{})
	require.Equal(t, []siteapi.BusinessEventDeliveryOutcome{siteapi.BusinessEventDeliveryOutcomeInvalid}, deliveryOutcomes(readHistory()))
	assertOrderedBusinessOutcomes(t, readHistory().Items[0].Operations)

	// test writes: inspect the Contact's recorded action through the export API.
	exported, err := owner.SiteContactDataExportsCreate(ctx, siteapi.SiteContactDataExportsCreateParams{
		WorkspaceID: acme(), ContactID: person,
	})
	require.NoError(t, err)
	var tickets []string
	exportEvents := readSiteExport(t, exported).Events
	for i := range exportEvents {
		entry := &exportEvents[i]
		if entry.Action == action || entry.Action == "Ticket Reopened" {
			tickets = append(tickets, entry.Action+" "+string(entry.Properties.Value["ticket"]))
		}
	}
	assert.ElementsMatch(t, []string{`Ticket Closed "7"`, `Ticket Reopened "7"`}, tickets)
	assert.EqualValues(t, 1, segmentCount())
	enrolled, err := owner.SiteEnrollmentsList(ctx, siteapi.SiteEnrollmentsListParams{
		WorkspaceID: acme(), AutomationID: automationID,
	})
	require.NoError(t, err)
	enrolledContacts := make([]siteapi.EntityID, 0, len(enrolled.Items))
	for i := range enrolled.Items {
		enrollment := &enrolled.Items[i]
		enrolledContacts = append(enrolledContacts, enrollment.ContactID)
	}
	assert.Equal(t, []siteapi.EntityID{person}, enrolledContacts)
	afterConsent, err := owner.SiteContactConsentsGet(ctx, consentParams)
	require.NoError(t, err)
	assert.Equal(t, beforeConsent, afterConsent)

	assertLiveContactEnrollments(t, env, deliver, segmentCount, secret)
}

// callbackRequest is the signed callback input sent to address.
func callbackRequest(ctx context.Context, input *v1.VerifyCallbackRequest, address string) *http.Request {
	req := httptest.NewRequestWithContext(ctx, input.GetMethod(), address, bytes.NewReader(input.GetBody()))
	for _, header := range input.GetHeaders() {
		for _, value := range header.GetValues() {
			req.Header.Add(header.GetName(), string(value))
		}
	}
	return req
}

// supportDeskReading is how a Connection of the support desk reads on its page and in the list of Integrations.
type supportDeskReading struct {
	status                siteapi.ConnectionStatus
	disabled              bool
	needsSetup, attention int32
}

func supportDeskStanding(t *testing.T, owner *siteapi.Client, connection siteapi.EntityID) supportDeskReading {
	t.Helper()
	account, err := owner.SiteConnectionsGet(t.Context(), siteapi.SiteConnectionsGetParams{WorkspaceID: acme(), ConnectionID: connection})
	require.NoError(t, err)
	sources, err := owner.SiteDataSourcesList(t.Context(), siteapi.SiteDataSourcesListParams{WorkspaceID: acme()})
	require.NoError(t, err)
	desk, found := lo.Find(sources, func(s siteapi.SiteDataSourceSummary) bool {
		return s.ProviderID == integrationstest.SupportDeskProviderID
	})
	require.True(t, found)
	return supportDeskReading{status: account.Status, disabled: desk.Disabled, needsSetup: desk.NeedsSetupCount, attention: desk.AttentionCount}
}

// assertAddressBeforeSettings returns the address a Connection has before its verification settings are
// saved: the service asks for it before it shows its secret. Until then the address refuses callbacks.
func assertAddressBeforeSettings(t *testing.T, env *testhelper.TestEnv, connection siteapi.EntityID, secret string) siteapi.NilString {
	t.Helper()
	ctx := t.Context()
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	unsaved, err := owner.SiteConnectionsGetReception(ctx, siteapi.SiteConnectionsGetReceptionParams{WorkspaceID: acme(), ConnectionID: connection})
	require.NoError(t, err)
	require.False(t, unsaved.Address.Null)
	assert.False(t, unsaved.Configured)
	waiting := supportDeskStanding(t, owner, connection)
	assert.Equal(t, siteapi.ConnectionStatusNeedsSetup, waiting.status)
	assert.True(t, waiting.disabled)
	assert.EqualValues(t, 1, waiting.needsSetup)
	assert.Zero(t, waiting.attention)
	early := integrationstest.SupportDeskClosure(secret, "ticket-closed-0", "user:export-subject", "7")
	// test writes: a callback that arrives before the settings are saved is refused.
	refused := env.Serve(callbackRequest(ctx, early, unsaved.Address.Value))
	require.Equal(t, http.StatusForbidden, refused.Code, refused.Body.String())
	history, err := owner.SiteConnectionsListBusinessEventDeliveries(ctx,
		siteapi.SiteConnectionsListBusinessEventDeliveriesParams{WorkspaceID: acme(), ConnectionID: connection})
	require.NoError(t, err)
	require.Empty(t, history.Items)
	return unsaved.Address
}

func assertOrderedBusinessOutcomes(t *testing.T, operations []siteapi.BusinessOperation) {
	t.Helper()
	assert.Equal(t, []siteapi.BusinessOperation{
		{Kind: siteapi.BusinessOperationKindIdentify, Outcome: siteapi.BusinessOperationOutcomeAccepted},
		{Kind: siteapi.BusinessOperationKindTrack, Outcome: siteapi.BusinessOperationOutcomeAccepted},
		{Kind: siteapi.BusinessOperationKindOther, Outcome: siteapi.BusinessOperationOutcomeIgnored, Reason: siteapi.NewOptString("unsupported change")},
		{Kind: siteapi.BusinessOperationKindOther, Outcome: siteapi.BusinessOperationOutcomeRefused},
		{Kind: siteapi.BusinessOperationKindTrack, Outcome: siteapi.BusinessOperationOutcomeRefused},
		{Kind: siteapi.BusinessOperationKindTrack, Outcome: siteapi.BusinessOperationOutcomeAccepted},
		{Kind: siteapi.BusinessOperationKindOrder, Outcome: siteapi.BusinessOperationOutcomeRefused},
	}, operations)
}

func assertLiveContactEnrollments(t *testing.T, env *testhelper.TestEnv, deliver func(*v1.VerifyCallbackRequest, int, string), segmentCount func() int32, secret string) {
	t.Helper()
	ctx := t.Context()
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	person := testhelper.EID[siteapi.EntityID](fixtures.ContactExportSubjectID)
	automationID := testhelper.EID[siteapi.EntityID](fixtures.AutomationTicketClosedID)
	// A live action can introduce a person without a preceding Identify.
	deliver(integrationstest.SupportDeskClosure(secret, "ticket-closed-2", "desk-new-person", "8"), http.StatusNoContent, "")
	// An ordered Identify also makes a claimed Contact available to its following action.
	deliver(integrationstest.SupportDeskBatch(secret, "ticket-closed-3", "desk-identified-person", "9"), http.StatusNoContent, "")
	env.PerformEnqueuedJobs(t, jobs.ProcessBusinessEventDeliveryArgs{}, jobs.EvaluateTriggerArgs{})
	require.EqualValues(t, 3, segmentCount())
	enrolled, err := owner.SiteEnrollmentsList(ctx, siteapi.SiteEnrollmentsListParams{
		WorkspaceID: acme(), AutomationID: automationID,
	})
	require.NoError(t, err)
	var newSubjects []string
	var knownEnrollments []siteapi.EntityID
	for i := range enrolled.Items {
		enrollment := &enrolled.Items[i]
		if enrollment.ContactID == person {
			knownEnrollments = append(knownEnrollments, enrollment.ContactID)
			continue
		}
		// test writes: read what the new Contact was created through and the event attributed to it.
		exported, err := owner.SiteContactDataExportsCreate(ctx, siteapi.SiteContactDataExportsCreateParams{
			WorkspaceID: acme(), ContactID: enrollment.ContactID,
		})
		require.NoError(t, err)
		doc := readSiteExport(t, exported)
		assert.Equal(t, siteapi.ContactCreatedVia("data_source"), doc.Contact.CreatedVia)
		newSubjects = append(newSubjects, doc.Contact.SubjectID.Value)
	}
	assert.ElementsMatch(t, []string{"desk-new-person", "desk-identified-person"}, newSubjects)
	assert.Equal(t, []siteapi.EntityID{person}, knownEnrollments)
}

func assertAccountFreeSupportDesk(t *testing.T, owner *siteapi.Client) {
	t.Helper()
	catalog, err := owner.SiteConnectionsCatalog(t.Context(), siteapi.SiteConnectionsCatalogParams{WorkspaceID: acme()})
	require.NoError(t, err)
	var source *siteapi.SiteProviderCatalogEntry
	for i := range catalog {
		if catalog[i].ProviderID == integrationstest.SupportDeskProviderID {
			source = &catalog[i]
			break
		}
	}
	require.NotNil(t, source)
	assert.Equal(t, "Example Support Desk", source.DisplayName)
	assert.NotEmpty(t, source.SetupSections)
}
