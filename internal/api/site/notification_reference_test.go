package site_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	providerexec "github.com/getsphericon/integrations"
	integrationexecutor "github.com/getsphericon/integrations/executor"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestNotificationReferenceJourney(t *testing.T) {
	for mode, executor := range map[string]func(*testing.T, providerexec.Provider) testhelper.Option{
		"embedded": func(t *testing.T, desk providerexec.Provider) testhelper.Option {
			t.Helper()
			registry := integrationexecutor.NewRegistry()
			require.NoError(t, registry.Register(desk))
			return testhelper.WithProviderExecutor(registry)
		},
		"remote": func(t *testing.T, desk providerexec.Provider) testhelper.Option {
			t.Helper()
			return testhelper.ConfiguredProviderExecution(t, desk)
		},
	} {
		t.Run(mode, func(t *testing.T) {
			var unavailable atomic.Bool
			unavailable.Store(true)
			occurred := time.Now().UTC().Truncate(time.Second).Add(-time.Minute)
			readAt := occurred.Add(31 * 24 * time.Hour)
			clock := testhelper.NewClock(time.Now())
			desk := integrationstest.ReferenceSupportDesk{
				PersonEmail: fixtures.ContactExportSubjectEmail,
				OccurredAt:  occurred, ReadAt: readAt, ReadUnavailable: unavailable.Load,
			}
			env := testhelper.Setup(t, executor(t, desk.Provider()), testhelper.WithClock(clock.Now))
			notificationReferenceJourney(t, env, clock, &unavailable, occurred, readAt)
		})
	}
}

// notifiedDesk connects the desk that sends signed references and configures its reception; deliver
// posts the reference of the object id to it.
func notifiedDesk(t *testing.T, env *testhelper.TestEnv) (owner *siteapi.Client, connection siteapi.EntityID, deliver func(id string)) {
	t.Helper()
	ctx := t.Context()
	owner = env.SiteActor(t, fixtures.OwnerJohnEmail)
	// test writes: connect the account that will read the signed references after acknowledgement.
	row, err := owner.SiteConnectionsCreate(ctx, &siteapi.SiteCreateConnectionInput{
		Name: "Ticket notifications", ProviderID: integrationstest.SupportDeskProviderID,
		Authorization: siteapi.ConnectionSettings{"apiKey": "desk-key"},
	}, siteapi.SiteConnectionsCreateParams{WorkspaceID: acme()})
	require.NoError(t, err)
	const secret = "desk-fixture-secret"
	// test writes: verify that the configured endpoint accepts signed references.
	reception, err := owner.SiteConnectionsPutReception(ctx, &siteapi.SiteReceptionInput{Settings: siteapi.ConnectionSettings{"secret": secret}, ConsentQuestions: siteapi.ConnectionSettings{}},
		siteapi.SiteConnectionsPutReceptionParams{WorkspaceID: acme(), ConnectionID: row.ID})
	require.NoError(t, err)
	return owner, row.ID, func(id string) {
		t.Helper()
		input := integrationstest.SupportDeskReference(secret, "delivery-"+id, id)
		req := httptest.NewRequestWithContext(ctx, http.MethodPost, reception.Address.Value, bytes.NewReader(input.GetBody()))
		for _, header := range input.GetHeaders() {
			for _, value := range header.GetValues() {
				req.Header.Add(header.GetName(), string(value))
			}
		}
		// test writes: send the original signed reference through the public endpoint.
		reply := env.Serve(req)
		require.Equal(t, http.StatusNoContent, reply.Code, reply.Body.String())
	}
}

func notificationReferenceJourney(t *testing.T, env *testhelper.TestEnv, clock *testhelper.Clock, unavailable *atomic.Bool, occurred, readAt time.Time) {
	t.Helper()
	ctx := t.Context()
	owner, connection, deliver := notifiedDesk(t, env)
	history := func() *siteapi.SiteConnectionsListBusinessEventDeliveriesOK {
		t.Helper()
		page, err := owner.SiteConnectionsListBusinessEventDeliveries(ctx, siteapi.SiteConnectionsListBusinessEventDeliveriesParams{
			WorkspaceID: acme(), ConnectionID: connection,
		})
		require.NoError(t, err)
		return page
	}

	deliver("current")
	deliver("current")
	require.Equal(t, []siteapi.BusinessEventDeliveryOutcome{siteapi.BusinessEventDeliveryOutcomePending}, deliveryOutcomes(history()))
	for attempt := range 5 {
		env.TryPerformEnqueuedJobs(t, jobs.ProcessBusinessEventDeliveryArgs{})
		if attempt < 4 {
			env.RetryJobs(t, jobs.ProcessBusinessEventDeliveryArgs{})
		}
	}
	failed := history().Items[0]
	require.Equal(t, siteapi.BusinessEventDeliveryOutcomeFailed, failed.Outcome)
	unavailable.Store(false)
	clock.Set(readAt)
	retry := siteapi.SiteConnectionsRetryBusinessEventDeliveryParams{WorkspaceID: acme(), BusinessEventDeliveryID: failed.ID}
	// test writes: recover the kept delivery after the original live window has passed.
	require.NoError(t, owner.SiteConnectionsRetryBusinessEventDelivery(ctx, retry))
	exhaustDeliveryProcessing(t, env)
	partial := history().Items[0]
	require.Equal(t, siteapi.BusinessEventDeliveryOutcomeFailed, partial.Outcome)
	asOf := siteapi.NewOptTimestamp(siteapi.Timestamp(readAt))
	assert.Equal(t, []siteapi.BusinessOperation{
		{Kind: siteapi.BusinessOperationKindIdentify, Outcome: siteapi.BusinessOperationOutcomeAccepted},
		{Kind: siteapi.BusinessOperationKindTrack, Outcome: siteapi.BusinessOperationOutcomeFailed, PropertiesAsOf: asOf},
	}, partial.Operations)
	unavailable.Store(true)
	// test writes: the saved results let the worker retry the Track during another provider outage.
	require.NoError(t, owner.SiteConnectionsRetryBusinessEventDelivery(ctx, retry))
	env.PerformEnqueuedJobs(t, jobs.ProcessBusinessEventDeliveryArgs{})
	processed := history().Items[0]
	require.Equal(t, siteapi.BusinessEventDeliveryOutcomeApplied, processed.Outcome)
	assert.Equal(t, []siteapi.BusinessOperation{
		{Kind: siteapi.BusinessOperationKindIdentify, Outcome: siteapi.BusinessOperationOutcomeAccepted},
		{Kind: siteapi.BusinessOperationKindTrack, Outcome: siteapi.BusinessOperationOutcomeAccepted, PropertiesAsOf: asOf},
	}, processed.Operations)

	// test writes: request the Contact's export to observe the recorded Event.
	exported, err := owner.SiteContactDataExportsCreate(ctx, siteapi.SiteContactDataExportsCreateParams{
		WorkspaceID: acme(), ContactID: testhelper.EID[siteapi.EntityID](fixtures.ContactExportSubjectID),
	})
	require.NoError(t, err)
	var facts []string
	historyEvents := readSiteExport(t, exported).Events
	for i := range historyEvents {
		event := &historyEvents[i]
		if event.Action == "Ticket Closed" {
			facts = append(facts, time.Time(event.OccurredAt).UTC().Format(time.RFC3339)+" "+strconv.FormatBool(event.GetBackfill())+" "+string(event.Properties.Value["state"]))
		}
	}
	assert.Equal(t, []string{occurred.Format(time.RFC3339) + ` false "reopened"`}, facts)

	// test writes: a paused Connection acknowledges a reference and waits for the Member to resume it.
	_, err = owner.SiteConnectionsPause(ctx, siteapi.SiteConnectionsPauseParams{WorkspaceID: acme(), ConnectionID: connection})
	require.NoError(t, err)
	deliver("missing")
	env.PerformEnqueuedJobs(t, jobs.ProcessBusinessEventDeliveryArgs{})
	require.Equal(t, siteapi.BusinessEventDeliveryOutcomePending, history().Items[0].Outcome)
	// test writes: resuming must release the pending notification.
	_, err = owner.SiteConnectionsResume(ctx, siteapi.SiteConnectionsResumeParams{WorkspaceID: acme(), ConnectionID: connection})
	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, jobs.ProcessBusinessEventDeliveryArgs{})
	ignored := history().Items[0]
	require.Equal(t, siteapi.BusinessEventDeliveryOutcomeIgnored, ignored.Outcome)
	assert.Equal(t, []siteapi.BusinessOperation{{
		Kind: siteapi.BusinessOperationKindOther, Outcome: siteapi.BusinessOperationOutcomeIgnored, Reason: siteapi.NewOptString("not_found"),
	}}, ignored.Operations)
}

// A reference whose account read finds no free worker for its Provider, or that the service throttles, waits and
// spends none of the attempts that would give the delivery up.
func TestAHeldBackNotificationReferenceWaits(t *testing.T) {
	t.Run("over the share", func(t *testing.T) {
		heldBackReference(t, func(env *testhelper.TestEnv, _ *atomic.Bool) func() {
			return env.OccupyProvider(t, integrationstest.SupportDeskProviderID, jobs.ProcessBusinessEventDeliveryArgs{})
		})
	})
	t.Run("throttled", func(t *testing.T) {
		heldBackReference(t, func(_ *testhelper.TestEnv, throttled *atomic.Bool) func() {
			throttled.Store(true)
			return func() { throttled.Store(false) }
		})
	})
}

func heldBackReference(t *testing.T, hold func(*testhelper.TestEnv, *atomic.Bool) func()) {
	t.Helper()
	var throttled atomic.Bool
	occurred := time.Now().UTC().Truncate(time.Second).Add(-time.Minute)
	desk := integrationstest.ReferenceSupportDesk{
		PersonEmail: fixtures.ContactExportSubjectEmail, OccurredAt: occurred, ReadAt: occurred.Add(time.Hour),
		ReadUnavailable: func() bool { return false }, ReadThrottled: throttled.Load,
	}
	env := testhelper.Setup(t, testhelper.WithEmbeddedProvider(desk.Provider()))
	owner, connection, deliver := notifiedDesk(t, env)
	free := hold(env, &throttled)
	deliver("current")

	// More tries than a delivery has attempts.
	for range 8 {
		env.PerformEnqueuedJobs(t, jobs.ProcessBusinessEventDeliveryArgs{})
		env.RunScheduledJobs(t, jobs.ProcessBusinessEventDeliveryArgs{})
	}
	outcomes := func() []siteapi.BusinessEventDeliveryOutcome {
		page, err := owner.SiteConnectionsListBusinessEventDeliveries(t.Context(), siteapi.SiteConnectionsListBusinessEventDeliveriesParams{WorkspaceID: acme(), ConnectionID: connection})
		require.NoError(t, err)
		return deliveryOutcomes(page)
	}
	waiting := outcomes()
	assert.Equal(t, []siteapi.BusinessEventDeliveryOutcome{siteapi.BusinessEventDeliveryOutcomePending}, waiting)

	free()
	env.PerformEnqueuedJobs(t, jobs.ProcessBusinessEventDeliveryArgs{})
	applied := outcomes()
	assert.Equal(t, []siteapi.BusinessEventDeliveryOutcome{siteapi.BusinessEventDeliveryOutcomeApplied}, applied)
}

// One callback can name several occurrences: each is kept, read and settled by itself, and stays itself in
// whichever callback it is repeated.
func TestNotificationReferencesOfOneCallbackAreKeptApart(t *testing.T) {
	occurred := time.Now().UTC().Truncate(time.Second).Add(-time.Minute)
	desk := integrationstest.ReferenceSupportDesk{
		PersonEmail: fixtures.ContactExportSubjectEmail, OccurredAt: occurred, ReadAt: occurred.Add(time.Hour),
		ReadUnavailable: func() bool { return false },
	}
	env := testhelper.Setup(t, testhelper.WithEmbeddedProvider(desk.Provider()))
	owner, connection, _ := notifiedDesk(t, env)
	reception, err := owner.SiteConnectionsGetReception(t.Context(), siteapi.SiteConnectionsGetReceptionParams{WorkspaceID: acme(), ConnectionID: connection})
	require.NoError(t, err)
	send := func(first [2]string, more ...[2]string) int {
		t.Helper()
		input := integrationstest.SupportDeskReferences("desk-fixture-secret", first, more...)
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, reception.Address.Value, bytes.NewReader(input.GetBody()))
		for _, header := range input.GetHeaders() {
			for _, value := range header.GetValues() {
				req.Header.Add(header.GetName(), string(value))
			}
		}
		// test writes: send the signed references through the public endpoint.
		return env.Serve(req).Code
	}
	history := func() []siteapi.BusinessEventDeliveryOutcome {
		t.Helper()
		page, err := owner.SiteConnectionsListBusinessEventDeliveries(t.Context(), siteapi.SiteConnectionsListBusinessEventDeliveriesParams{WorkspaceID: acme(), ConnectionID: connection})
		require.NoError(t, err)
		return deliveryOutcomes(page)
	}

	require.Equal(t, http.StatusNoContent, send([2]string{"delivery-stored", "stored"}, [2]string{"delivery-missing", "missing"}, [2]string{"delivery-current", "current"}, [2]string{"delivery-stored", "stored"}))
	env.PerformEnqueuedJobs(t, jobs.ProcessBusinessEventDeliveryArgs{})
	settled := []siteapi.BusinessEventDeliveryOutcome{
		siteapi.BusinessEventDeliveryOutcomeApplied, siteapi.BusinessEventDeliveryOutcomeIgnored, siteapi.BusinessEventDeliveryOutcomeApplied,
	}
	assert.Equal(t, settled, history())

	require.Equal(t, http.StatusNoContent, send([2]string{"delivery-missing", "current"}))
	assert.Equal(t, settled, history())

	// One reference without its delivery id refuses the whole callback.
	assert.Equal(t, http.StatusBadGateway, send([2]string{"delivery-new", "stored"}, [2]string{"", "stored"}))
	assert.Equal(t, settled, history())
}
