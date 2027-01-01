package site_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	providerexec "github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/businesseventdelivery"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/scoped"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/businesseventprocessing"
)

// The desks of Deskside take callbacks that name what happened by a reference, which the app then reads from
// the account (ADR 0336). The stub desk names the person of its closed tickets by the address of
// ContactDesksideCora.

// deskSecret signs the callbacks of every desk of Deskside.
const deskSecret = "desk-fixture-secret"

// desksideModes are the two ways an Instance runs a Provider.
var desksideModes = map[string]func(*testing.T, providerexec.Provider) testhelper.Option{
	"embedded": func(t *testing.T, desk providerexec.Provider) testhelper.Option {
		t.Helper()
		return testhelper.WithEmbeddedProvider(desk)
	},
	"remote": func(t *testing.T, desk providerexec.Provider) testhelper.Option {
		t.Helper()
		return testhelper.ConfiguredProviderExecution(t, desk)
	},
}

// deskCallback is the signed callback as the desk posts it to the address.
func deskCallback(t *testing.T, address string, callback *v1.VerifyCallbackRequest) *http.Request {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), callback.GetMethod(), address, bytes.NewReader(callback.GetBody()))
	req.Header = deskHeader(callback)
	return req
}

// desksideAddress is the address that takes the callbacks of the desk.
func desksideAddress(t *testing.T, env *testhelper.TestEnv, connectionID int64) string {
	t.Helper()
	address, err := testhelper.Module[*connections.Module](env).DirectAddress(t.Context(), scoped.New(env.DB, fixtures.DesksideID), connectionID, "")
	require.NoError(t, err)
	return address
}

// keptDelivery is the delivery with the id.
func keptDelivery(t *testing.T, env *testhelper.TestEnv, id int64) *ent.BusinessEventDelivery {
	t.Helper()
	row, err := env.Unscoped.BusinessEventDelivery.Get(t.Context(), id)
	require.NoError(t, err)
	return row
}

// keptDeliveries are the deliveries the desk keeps, in the order they arrived.
func keptDeliveries(t *testing.T, env *testhelper.TestEnv, connectionID int64) []*ent.BusinessEventDelivery {
	t.Helper()
	rows, err := env.Unscoped.BusinessEventDelivery.Query().Where(businesseventdelivery.ConnectionID(connectionID)).Order(ent.Asc(businesseventdelivery.FieldID)).All(t.Context())
	require.NoError(t, err)
	return rows
}

func deliveryIDs(rows []*ent.BusinessEventDelivery) []int64 {
	return lo.Map(rows, func(row *ent.BusinessEventDelivery, _ int) int64 { return row.ID })
}

func processingStates(rows []*ent.BusinessEventDelivery) []businesseventprocessing.State {
	return lo.Map(rows, func(row *ent.BusinessEventDelivery, _ int) businesseventprocessing.State { return row.ProcessingState })
}

// referenceDesk is the desk whose account reads answer about the person of ContactDesksideCora.
func referenceDesk(occurred, readAt time.Time) integrationstest.ReferenceSupportDesk {
	return integrationstest.ReferenceSupportDesk{
		PersonEmail: fixtures.ContactDesksideCoraEmail, OccurredAt: occurred, ReadAt: readAt, ReadUnavailable: func() bool { return false },
	}
}

// An unavailable account fails the delivery once its attempts are spent.
func TestAReferenceThatCannotBeReadFails(t *testing.T) {
	for mode, execution := range desksideModes {
		t.Run(mode, func(t *testing.T) {
			desk := referenceDesk(time.Now().Add(-time.Minute), time.Now())
			desk.ReadUnavailable = func() bool { return true }
			env := testhelper.Setup(t, execution(t, desk.Provider()))
			callback := deskCallback(t, desksideAddress(t, env, fixtures.ConnectionDesksideLiveID), integrationstest.SupportDeskReference(deskSecret, "delivery-1", "current"))

			reply := env.Serve(callback)

			require.Equal(t, http.StatusNoContent, reply.Code, reply.Body.String())
			exhaustReferenceProcessing(t, env)
			states := processingStates(keptDeliveries(t, env, fixtures.ConnectionDesksideLiveID))
			assert.Equal(t, []businesseventprocessing.State{businesseventprocessing.Failed}, states)
		})
	}
}

// exhaustReferenceProcessing gives a delivery every attempt it has.
func exhaustReferenceProcessing(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	for range 4 {
		env.TryPerformEnqueuedJobs(t, jobs.ProcessBusinessEventDeliveryArgs{})
		env.RetryJobs(t, jobs.ProcessBusinessEventDeliveryArgs{})
	}
	env.TryPerformEnqueuedJobs(t, jobs.ProcessBusinessEventDeliveryArgs{})
}

// The retry of a delivery received 31 days ago reads the account now and says as of when the facts are. The Event
// is live: it was received within the live window of when it happened.
func TestARetriedReferenceIsReadAsOfNowAndRecordedLive(t *testing.T) {
	for mode, execution := range desksideModes {
		t.Run(mode, func(t *testing.T) {
			readAt := time.Now().UTC().Truncate(time.Second)
			occurred := readAt.Add(-31*24*time.Hour - time.Minute)
			env := testhelper.Setup(t, execution(t, referenceDesk(occurred, readAt).Provider()))
			fern := env.SiteActor(t, fixtures.ForktonOwnerFernEmail)
			params := siteapi.SiteConnectionsRetryBusinessEventDeliveryParams{WorkspaceID: eid(fixtures.DesksideID), BusinessEventDeliveryID: eid(fixtures.BusinessEventDeliveryDesksideCurrentID)}

			err := fern.SiteConnectionsRetryBusinessEventDelivery(t.Context(), params)

			require.NoError(t, err)
			env.PerformEnqueuedJobs(t, jobs.ProcessBusinessEventDeliveryArgs{})
			settled := keptDelivery(t, env, fixtures.BusinessEventDeliveryDesksideCurrentID)
			assert.Equal(t, businesseventprocessing.Applied, settled.ProcessingState)
			assert.Equal(t, []businesseventprocessing.Operation{
				{Kind: businesseventprocessing.Identify, Outcome: businesseventprocessing.OperationAccepted},
				{Kind: businesseventprocessing.Track, Outcome: businesseventprocessing.OperationAccepted, PropertiesAsOf: &readAt},
			}, settled.Operations)
			closed := ticketClosed(t, env)
			happened := closed.OccurredAt.UTC()
			assert.Equal(t, occurred, happened)
			history := events.WasHistory(closed)
			assert.False(t, history)
			assert.Equal(t, map[string]any{"state": "reopened"}, closed.Properties)
		})
	}
}

// ticketClosed is the one Event of a closed ticket of ContactDesksideCora.
func ticketClosed(t *testing.T, env *testhelper.TestEnv) *ent.Event {
	t.Helper()
	closed, err := env.Unscoped.Event.Query().Where(event.ContactID(fixtures.ContactDesksideCoraID), event.Action("Ticket Closed")).Only(t.Context())
	require.NoError(t, err)
	return closed
}

// An operation that fails leaves the ones recorded before it accepted, and what was read stays with the delivery.
func TestARetriedReferenceKeepsWhatItRecordedBeforeItFailed(t *testing.T) {
	readAt := time.Now().UTC().Truncate(time.Second)
	env := testhelper.Setup(t, testhelper.WithEmbeddedProvider(referenceDesk(readAt.Add(-31*24*time.Hour), readAt).Provider()))
	fern := env.SiteActor(t, fixtures.ForktonOwnerFernEmail)
	params := siteapi.SiteConnectionsRetryBusinessEventDeliveryParams{WorkspaceID: eid(fixtures.DesksideID), BusinessEventDeliveryID: eid(fixtures.BusinessEventDeliveryDesksideCurrentID)}

	err := fern.SiteConnectionsRetryBusinessEventDelivery(t.Context(), params)

	require.NoError(t, err)
	exhaustDeliveryProcessing(t, env)
	failed := keptDelivery(t, env, fixtures.BusinessEventDeliveryDesksideCurrentID)
	assert.Equal(t, businesseventprocessing.Failed, failed.ProcessingState)
	assert.Equal(t, []businesseventprocessing.Operation{
		{Kind: businesseventprocessing.Identify, Outcome: businesseventprocessing.OperationAccepted},
		{Kind: businesseventprocessing.Track, Outcome: businesseventprocessing.OperationFailed, PropertiesAsOf: &readAt},
	}, failed.Operations)
}

// The saved results let the worker finish the Track during an outage of the account.
func TestARetriedReferenceIsNotReadTwice(t *testing.T) {
	desk := referenceDesk(time.Now(), time.Now())
	desk.ReadUnavailable = func() bool { return true }
	env := testhelper.Setup(t, testhelper.WithEmbeddedProvider(desk.Provider()))
	fern := env.SiteActor(t, fixtures.ForktonOwnerFernEmail)
	params := siteapi.SiteConnectionsRetryBusinessEventDeliveryParams{WorkspaceID: eid(fixtures.DesksideID), BusinessEventDeliveryID: eid(fixtures.BusinessEventDeliveryDesksidePartialID)}

	err := fern.SiteConnectionsRetryBusinessEventDelivery(t.Context(), params)

	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, jobs.ProcessBusinessEventDeliveryArgs{})
	settled := keptDelivery(t, env, fixtures.BusinessEventDeliveryDesksidePartialID)
	assert.Equal(t, businesseventprocessing.Applied, settled.ProcessingState)
	asOf := time.Date(2026, time.January, 3, 0, 0, 0, 0, time.UTC)
	assert.Equal(t, []businesseventprocessing.Operation{
		{Kind: businesseventprocessing.Identify, Outcome: businesseventprocessing.OperationAccepted},
		{Kind: businesseventprocessing.Track, Outcome: businesseventprocessing.OperationAccepted, PropertiesAsOf: &asOf},
	}, settled.Operations)
	closed := ticketClosed(t, env)
	assert.Equal(t, map[string]any{"state": "reopened"}, closed.Properties)
}

// Resuming the desk releases the reference it kept, whose ticket the account does not have.
func TestResumingADeskReadsTheReferenceItKept(t *testing.T) {
	for mode, execution := range desksideModes {
		t.Run(mode, func(t *testing.T) {
			env := testhelper.Setup(t, execution(t, referenceDesk(time.Now(), time.Now()).Provider()))
			fern := env.SiteActor(t, fixtures.ForktonOwnerFernEmail)
			params := siteapi.SiteConnectionsResumeParams{WorkspaceID: eid(fixtures.DesksideID), ConnectionID: eid(fixtures.ConnectionDesksideNotifiedID)}

			_, err := fern.SiteConnectionsResume(t.Context(), params)

			require.NoError(t, err)
			env.PerformEnqueuedJobs(t, jobs.ProcessBusinessEventDeliveryArgs{})
			settled := keptDelivery(t, env, fixtures.BusinessEventDeliveryDesksideMissingID)
			assert.Equal(t, businesseventprocessing.Ignored, settled.ProcessingState)
			assert.Equal(t, []businesseventprocessing.Operation{
				{Kind: businesseventprocessing.Other, Outcome: businesseventprocessing.OperationIgnored, Reason: new("not_found")},
			}, settled.Operations)
		})
	}
}

// The Member reads each delivery of the desk with what came of its operations, newest first.
func TestTheDeliveriesOfADeskReadWithTheirOperations(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithEmbeddedProvider(referenceDesk(time.Now(), time.Now()).Provider()))
	fern := env.SiteActor(t, fixtures.ForktonOwnerFernEmail)
	params := siteapi.SiteConnectionsListBusinessEventDeliveriesParams{WorkspaceID: eid(fixtures.DesksideID), ConnectionID: eid(fixtures.ConnectionDesksideFailedID)}

	page, err := fern.SiteConnectionsListBusinessEventDeliveries(t.Context(), params)

	require.NoError(t, err)
	outcomes := deliveryOutcomes(page)
	require.Equal(t, []siteapi.BusinessEventDeliveryOutcome{
		siteapi.BusinessEventDeliveryOutcomeIgnored, siteapi.BusinessEventDeliveryOutcomeFailed, siteapi.BusinessEventDeliveryOutcomeFailed,
		siteapi.BusinessEventDeliveryOutcomeFailed, siteapi.BusinessEventDeliveryOutcomeFailed,
	}, outcomes)
	assert.Equal(t, []siteapi.BusinessOperation{{
		Kind: siteapi.BusinessOperationKindOther, Outcome: siteapi.BusinessOperationOutcomeIgnored, Reason: siteapi.NewOptString("erased"),
	}}, page.Items[0].Operations)
	assert.Equal(t, []siteapi.BusinessOperation{
		{Kind: siteapi.BusinessOperationKindIdentify, Outcome: siteapi.BusinessOperationOutcomeAccepted},
		{
			Kind: siteapi.BusinessOperationKindTrack, Outcome: siteapi.BusinessOperationOutcomeFailed,
			PropertiesAsOf: siteapi.NewOptTimestamp(siteapi.Timestamp(time.Date(2026, time.January, 3, 0, 0, 0, 0, time.UTC))),
		},
	}, page.Items[1].Operations)
}

// A reference whose account read finds no free worker for its Provider waits and spends none of the attempts that
// would give the delivery up; it is read once a worker is free.
func TestAReferenceOverTheProvidersShareWaits(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithEmbeddedProvider(referenceDesk(time.Now().Add(-time.Minute), time.Now()).Provider()))
	free := env.OccupyProvider(t, integrationstest.SupportDeskProviderID, jobs.ProcessBusinessEventDeliveryArgs{})
	callback := deskCallback(t, desksideAddress(t, env, fixtures.ConnectionDesksideLiveID), integrationstest.SupportDeskReference(deskSecret, "delivery-1", "current"))

	reply := env.Serve(callback)

	require.Equal(t, http.StatusNoContent, reply.Code, reply.Body.String())
	tryReferenceEightTimes(t, env)
	waiting := processingStates(keptDeliveries(t, env, fixtures.ConnectionDesksideLiveID))
	assert.Equal(t, []businesseventprocessing.State{businesseventprocessing.Pending}, waiting)
	free()
	env.PerformEnqueuedJobs(t, jobs.ProcessBusinessEventDeliveryArgs{})
	applied := processingStates(keptDeliveries(t, env, fixtures.ConnectionDesksideLiveID))
	assert.Equal(t, []businesseventprocessing.State{businesseventprocessing.Applied}, applied)
}

// tryReferenceEightTimes tries the queued delivery more times than it has attempts.
func tryReferenceEightTimes(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	for range 8 {
		env.PerformEnqueuedJobs(t, jobs.ProcessBusinessEventDeliveryArgs{})
		env.RunScheduledJobs(t, jobs.ProcessBusinessEventDeliveryArgs{})
	}
}

// So does one the service throttles.
func TestAThrottledReferenceWaits(t *testing.T) {
	desk := referenceDesk(time.Now().Add(-time.Minute), time.Now())
	throttled := true
	desk.ReadThrottled = func() bool { return throttled }
	env := testhelper.Setup(t, testhelper.WithEmbeddedProvider(desk.Provider()))
	callback := deskCallback(t, desksideAddress(t, env, fixtures.ConnectionDesksideLiveID), integrationstest.SupportDeskReference(deskSecret, "delivery-1", "current"))

	reply := env.Serve(callback)

	require.Equal(t, http.StatusNoContent, reply.Code, reply.Body.String())
	tryReferenceEightTimes(t, env)
	waiting := processingStates(keptDeliveries(t, env, fixtures.ConnectionDesksideLiveID))
	assert.Equal(t, []businesseventprocessing.State{businesseventprocessing.Pending}, waiting)
	throttled = false
	env.PerformEnqueuedJobs(t, jobs.ProcessBusinessEventDeliveryArgs{})
	applied := processingStates(keptDeliveries(t, env, fixtures.ConnectionDesksideLiveID))
	assert.Equal(t, []businesseventprocessing.State{businesseventprocessing.Applied}, applied)
}

// One callback can name several occurrences: each is kept, read and settled by itself, one repeated in it once.
func TestNotificationReferencesOfOneCallbackAreKeptApart(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithEmbeddedProvider(referenceDesk(time.Now().Add(-time.Minute), time.Now()).Provider()))
	callback := deskCallback(t, desksideAddress(t, env, fixtures.ConnectionDesksideLiveID), integrationstest.SupportDeskReferences(deskSecret,
		[2]string{"delivery-stored", "stored"}, [2]string{"delivery-missing", "missing"}, [2]string{"delivery-current", "current"}, [2]string{"delivery-stored", "stored"}))

	reply := env.Serve(callback)

	require.Equal(t, http.StatusNoContent, reply.Code, reply.Body.String())
	env.PerformEnqueuedJobs(t, jobs.ProcessBusinessEventDeliveryArgs{})
	states := processingStates(keptDeliveries(t, env, fixtures.ConnectionDesksideLiveID))
	assert.Equal(t, []businesseventprocessing.State{businesseventprocessing.Applied, businesseventprocessing.Ignored, businesseventprocessing.Applied}, states)
}

// A reference stays itself in whichever callback it is repeated: the delivery that waits is not kept twice, nor
// does it take what the repeated one says.
func TestARepeatedReferenceIsTheOneKept(t *testing.T) {
	for name, callback := range map[string]*v1.VerifyCallbackRequest{
		"the same callback":                   integrationstest.SupportDeskReference(deskSecret, "delivery-missing", "missing"),
		"a callback that says something else": integrationstest.SupportDeskReference(deskSecret, "delivery-missing", "current"),
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t, testhelper.WithEmbeddedProvider(referenceDesk(time.Now(), time.Now()).Provider()))
			kept := keptDelivery(t, env, fixtures.BusinessEventDeliveryDesksideMissingID)
			repeated := deskCallback(t, desksideAddress(t, env, fixtures.ConnectionDesksideNotifiedID), callback)

			reply := env.Serve(repeated)

			require.Equal(t, http.StatusNoContent, reply.Code, reply.Body.String())
			rows := keptDeliveries(t, env, fixtures.ConnectionDesksideNotifiedID)
			ids := deliveryIDs(rows)
			require.Equal(t, []int64{kept.ID}, ids)
			assert.Equal(t, kept.NormalizedDelivery, rows[0].NormalizedDelivery)
		})
	}
}

// One reference without its delivery id refuses the whole callback.
func TestAReferenceWithoutItsDeliveryIDRefusesTheWholeCallback(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithEmbeddedProvider(referenceDesk(time.Now(), time.Now()).Provider()))
	callback := deskCallback(t, desksideAddress(t, env, fixtures.ConnectionDesksideLiveID), integrationstest.SupportDeskReferences(deskSecret,
		[2]string{"delivery-new", "stored"}, [2]string{"", "stored"}))

	reply := env.Serve(callback)

	assert.Equal(t, http.StatusBadGateway, reply.Code)
	kept := keptDeliveries(t, env, fixtures.ConnectionDesksideLiveID)
	assert.Empty(t, kept)
}
