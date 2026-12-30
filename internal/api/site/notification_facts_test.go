package site_test

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	providerexec "github.com/getsphericon/integrations"
	integrationexecutor "github.com/getsphericon/integrations/executor"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/businesseventdelivery"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/event"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/businesseventintake"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/deliveryperson"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/jobrun"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/businesseventprocessing"
)

const (
	escalatedPerson = "escalated@example.com"
	deskSecret      = "desk-fixture-secret"
)

// recordingDesk is the managed support desk that keeps the references it was asked to read, and runs
// meanwhile while a read is under way.
type recordingDesk struct {
	*integrationstest.ManagedSupportDesk

	read      *[]*v1.NotificationReference
	meanwhile func()
	answer    func(*v1.ResolveNotificationResponse)
}

func newRecordingDesk() recordingDesk {
	return recordingDesk{ManagedSupportDesk: &integrationstest.ManagedSupportDesk{}, read: new([]*v1.NotificationReference)}
}

func (d recordingDesk) Provider() providerexec.Provider {
	provider := d.ManagedSupportDesk.Provider()
	provider.Notifications = d
	return provider
}

func (d recordingDesk) ResolveNotification(ctx context.Context, req *v1.ResolveNotificationRequest) (*v1.ResolveNotificationResponse, error) {
	*d.read = append(*d.read, proto.CloneOf(req.GetReference()))
	reply, err := d.ManagedSupportDesk.ResolveNotification(ctx, req)
	// The desk dates its escalations in the past; one that has just happened is recorded for a person the
	// Workspace does not know yet.
	for _, item := range reply.GetOperations().GetItems() {
		item.OccurredAt = timestamppb.Now()
	}
	if d.meanwhile != nil {
		d.meanwhile()
	}
	if d.answer != nil {
		d.answer(reply)
	}
	return reply, err
}

// escalations is a connected desk of Acme that receives escalations.
type escalations struct {
	env        *testhelper.TestEnv
	owner      *siteapi.Client
	connection siteapi.EntityID
	address    string
}

func connectDesk(t *testing.T, env *testhelper.TestEnv) escalations {
	t.Helper()
	ctx := t.Context()
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	// test writes: connect the account that reads the escalations.
	row, err := owner.SiteConnectionsCreate(ctx, &siteapi.SiteCreateConnectionInput{
		Name: "Ticket escalations", ProviderID: integrationstest.SupportDeskProviderID,
		Authorization: siteapi.ConnectionSettings{"apiKey": "desk-key"},
	}, siteapi.SiteConnectionsCreateParams{WorkspaceID: acme()})
	require.NoError(t, err)
	// test writes: the address that accepts the desk's signed callbacks.
	reception, err := owner.SiteConnectionsPutReception(ctx, &siteapi.SiteReceptionInput{Settings: siteapi.ConnectionSettings{"secret": deskSecret}, ConsentQuestions: siteapi.ConnectionSettings{}},
		siteapi.SiteConnectionsPutReceptionParams{WorkspaceID: acme(), ConnectionID: row.ID})
	require.NoError(t, err)
	return escalations{env: env, owner: owner, connection: row.ID, address: reception.Address.Value}
}

func (e escalations) deliver(t *testing.T, delivery, email string) int {
	t.Helper()
	input := integrationstest.SupportDeskEscalation(deskSecret, delivery, "42", email)
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, e.address, bytes.NewReader(input.GetBody()))
	for _, header := range input.GetHeaders() {
		for _, value := range header.GetValues() {
			req.Header.Add(header.GetName(), string(value))
		}
	}
	// test writes: the signed escalation through the public endpoint.
	return e.env.Serve(req).Code
}

func (e escalations) history(t *testing.T) []siteapi.BusinessEventDelivery {
	t.Helper()
	page, err := e.owner.SiteConnectionsListBusinessEventDeliveries(t.Context(), siteapi.SiteConnectionsListBusinessEventDeliveriesParams{
		WorkspaceID: acme(), ConnectionID: e.connection,
	})
	require.NoError(t, err)
	return page.Items
}

// row is the one delivery the desk's Connection keeps.
func (e escalations) row(t *testing.T) *ent.BusinessEventDelivery {
	t.Helper()
	id, err := strconv.ParseInt(string(e.connection), 10, 64)
	require.NoError(t, err)
	kept, err := e.env.Unscoped.BusinessEventDelivery.Query().Where(businesseventdelivery.ConnectionID(id)).Only(t.Context())
	require.NoError(t, err)
	return kept
}

func (e escalations) pause(t *testing.T) {
	t.Helper()
	// test writes: a paused Connection keeps the escalation unread.
	_, err := e.owner.SiteConnectionsPause(t.Context(), siteapi.SiteConnectionsPauseParams{WorkspaceID: acme(), ConnectionID: e.connection})
	require.NoError(t, err)
}

func (e escalations) resume(t *testing.T) {
	t.Helper()
	// test writes: resuming queues what was kept.
	_, err := e.owner.SiteConnectionsResume(t.Context(), siteapi.SiteConnectionsResumeParams{WorkspaceID: acme(), ConnectionID: e.connection})
	require.NoError(t, err)
}

func (e escalations) erase(t *testing.T, address string) {
	t.Helper()
	// test writes: the Erasure is the operation under test.
	err := e.owner.SitePrivacyErasuresCreate(t.Context(), &siteapi.SitePrivacyErasureInput{Address: address}, siteapi.SitePrivacyErasuresCreateParams{WorkspaceID: acme()})
	require.NoError(t, err)
}

// recorded reports whether the escalation of the person became an Event or a Contact.
func (e escalations) recorded(t *testing.T) (escalated, held bool) {
	t.Helper()
	s := e.env.DB.Scoped(fixtures.AcmeID)
	escalated, err := s.Event().Query().Where(event.Action("Ticket Escalated")).Exist(t.Context())
	require.NoError(t, err)
	held, err = s.Contact().Query().Where(contact.Email(escalatedPerson)).Exist(t.Context())
	require.NoError(t, err)
	return escalated, held
}

var erasedReference = []siteapi.BusinessOperation{{
	Kind: siteapi.BusinessOperationKindOther, Outcome: siteapi.BusinessOperationOutcomeIgnored, Reason: siteapi.NewOptString("erased"),
}}

// A reference waits with its facts sealed and its person only as a digest, and reaches the adapter again as it
// sent it (ADR 0340).
func TestTheFactsOfAReferenceAreSealedUntilItIsRead(t *testing.T) {
	for _, mode := range []string{"embedded", "remote"} {
		t.Run(mode, func(t *testing.T) {
			desk := newRecordingDesk()
			execution := func() testhelper.Option {
				if mode == "remote" {
					return testhelper.ConfiguredProviderExecution(t, desk.Provider())
				}
				return testhelper.WithEmbeddedProvider(desk.Provider())
			}()
			sent, err := desk.VerifyCallback(t.Context(), integrationstest.SupportDeskEscalation(deskSecret, "escalation-1", "42", escalatedPerson))
			require.NoError(t, err)
			reference := sent.GetBusinessEvents().GetNotificationReferences()[0]
			env := testhelper.Setup(t, execution)
			e := connectDesk(t, env)
			e.pause(t)

			delivered := e.deliver(t, "escalation-1", escalatedPerson)
			require.Equal(t, http.StatusNoContent, delivered)

			waiting := e.row(t)
			assert.NotContains(t, string(waiting.NormalizedDelivery), escalatedPerson)
			assert.NotContains(t, string(waiting.NormalizedDelivery), "high")
			assert.NotEmpty(t, waiting.NotificationFactsEncrypted)
			assert.NotContains(t, waiting.NotificationFactsEncrypted, escalatedPerson)
			assert.Equal(t, deliveryperson.Named("", escalatedPerson, "").Digests(fixtures.AcmeID), waiting.PersonDigests)

			e.resume(t)
			env.PerformEnqueuedJobs(t, jobs.ProcessBusinessEventDeliveryArgs{}, jobs.EvaluateTriggerArgs{})

			read := *desk.read
			facts := lo.Map(read, func(got *v1.NotificationReference, _ int) []byte { return got.GetFacts() })
			require.Equal(t, [][]byte{reference.GetFacts()}, facts)
			asSent := proto.Equal(reference, read[0])
			assert.True(t, asSent, "the reference read: %v", read[0])
			settled := e.row(t)
			applied := e.history(t)[0]
			assert.Equal(t, siteapi.BusinessEventDeliveryOutcomeApplied, applied.Outcome)
			assert.Empty(t, settled.NotificationFactsEncrypted)
			assert.Empty(t, settled.PersonDigests)
		})
	}
}

// An Erasure by an address no Contact holds ends the reference about it, which is neither read afterwards nor
// kept again when the service repeats it (ADR 0337).
func TestAnErasureEndsAWaitingReferenceAboutThePerson(t *testing.T) {
	desk := newRecordingDesk()
	env := testhelper.Setup(t, testhelper.WithEmbeddedProvider(desk.Provider()))
	e := connectDesk(t, env)
	e.pause(t)
	delivered := e.deliver(t, "escalation-1", escalatedPerson)
	require.Equal(t, http.StatusNoContent, delivered)

	e.erase(t, escalatedPerson)
	repeated := e.deliver(t, "escalation-1", escalatedPerson)
	require.Equal(t, http.StatusNoContent, repeated)
	e.resume(t)
	env.PerformEnqueuedJobs(t, jobs.ProcessBusinessEventDeliveryArgs{})

	history := e.history(t)
	assert.Equal(t, []siteapi.BusinessEventDeliveryOutcome{siteapi.BusinessEventDeliveryOutcomeIgnored}, lo.Map(history, func(item siteapi.BusinessEventDelivery, _ int) siteapi.BusinessEventDeliveryOutcome {
		return item.Outcome
	}))
	assert.Equal(t, erasedReference, history[0].Operations)
	assert.Empty(t, *desk.read)
	row := e.row(t)
	assert.Empty(t, row.NotificationFactsEncrypted)
	assert.Empty(t, row.NormalizedDelivery)
	assert.Empty(t, row.PersonDigests)
}

// An Erasure ends a failed reference too, and nothing retries it.
func TestAnErasureEndsAFailedReferenceAboutThePerson(t *testing.T) {
	desk := newRecordingDesk()
	desk.answer = func(reply *v1.ResolveNotificationResponse) { reply.Result = nil }
	env := testhelper.Setup(t, testhelper.WithEmbeddedProvider(desk.Provider()))
	e := connectDesk(t, env)
	delivered := e.deliver(t, "escalation-1", escalatedPerson)
	require.Equal(t, http.StatusNoContent, delivered)
	exhaustReferenceProcessing(t, env)
	failed := e.history(t)[0]
	require.Equal(t, siteapi.BusinessEventDeliveryOutcomeFailed, failed.Outcome)

	e.erase(t, escalatedPerson)

	ended := e.history(t)[0]
	assert.Equal(t, siteapi.BusinessEventDeliveryOutcomeIgnored, ended.Outcome)
	assert.Equal(t, erasedReference, ended.Operations)
	row := e.row(t)
	assert.Empty(t, row.NotificationFactsEncrypted)
}

// What a read under way answers after the Erasure of its person is dropped.
func TestAnErasureDuringTheReadOfAReferenceDropsTheAnswer(t *testing.T) {
	desk := newRecordingDesk()
	var e escalations
	desk.meanwhile = func() { e.erase(t, escalatedPerson) }
	env := testhelper.Setup(t, testhelper.WithEmbeddedProvider(desk.Provider()))
	e = connectDesk(t, env)
	delivered := e.deliver(t, "escalation-1", escalatedPerson)
	require.Equal(t, http.StatusNoContent, delivered)

	env.PerformEnqueuedJobs(t, jobs.ProcessBusinessEventDeliveryArgs{}, jobs.EvaluateTriggerArgs{})

	escalated, held := e.recorded(t)
	assert.False(t, escalated)
	assert.False(t, held)
	ended := e.history(t)[0]
	assert.Equal(t, erasedReference, ended.Operations)
}

// A reference resolved to the service's id of the person alone is still the person's it was about.
func TestAnErasureEndsAResolvedReferenceWhoseOperationsNameThePersonByNoAddress(t *testing.T) {
	desk := newRecordingDesk()
	desk.answer = func(reply *v1.ResolveNotificationResponse) {
		for _, item := range reply.GetOperations().GetItems() {
			item.Email, item.UserId = "", "desk-user-7"
		}
	}
	env := testhelper.Setup(t, testhelper.WithEmbeddedProvider(desk.Provider()))
	env.Bus.UseSubscribers(events.Subscriber{
		Wants: func(_ events.Envelope, ev events.DomainEvent) bool {
			_, collected := ev.(*events.CollectedEvent)
			return collected
		},
		Handle: func(context.Context, *ent.Scoped, events.Envelope, events.DomainEvent) error {
			return errors.New("the Event cannot be recorded")
		},
	})
	e := connectDesk(t, env)
	delivered := e.deliver(t, "escalation-1", escalatedPerson)
	require.Equal(t, http.StatusNoContent, delivered)
	exhaustReferenceProcessing(t, env)
	failed := e.history(t)[0]
	require.Equal(t, siteapi.BusinessEventDeliveryOutcomeFailed, failed.Outcome)
	resolved := e.row(t)
	require.Empty(t, resolved.NotificationFactsEncrypted)

	e.erase(t, escalatedPerson)

	ended := e.history(t)[0]
	assert.Equal(t, siteapi.BusinessEventDeliveryOutcomeIgnored, ended.Outcome)
	assert.Equal(t, []siteapi.BusinessOperation{{
		Kind: siteapi.BusinessOperationKindTrack, Outcome: siteapi.BusinessOperationOutcomeIgnored, Reason: siteapi.NewOptString("erased"),
	}}, ended.Operations)
	row := e.row(t)
	assert.Empty(t, row.NormalizedDelivery)
}

// A read the service holds back puts the delivery off, on the last attempt too, and says why (ADR 0351).
func TestAHeldReadOfAReferenceWaitsAndKeepsItsCause(t *testing.T) {
	desk := newRecordingDesk()
	desk.answer = func(reply *v1.ResolveNotificationResponse) {
		reply.Result = nil
		reply.Issue = &v1.Issue{Kind: v1.IssueKind_ISSUE_KIND_THROTTLED, RetryAfter: durationpb.New(time.Hour)}
	}
	env := testhelper.Setup(t, testhelper.WithEmbeddedProvider(desk.Provider()))
	e := connectDesk(t, env)
	delivered := e.deliver(t, "escalation-1", escalatedPerson)
	require.Equal(t, http.StatusNoContent, delivered)
	intake := testhelper.Module[*businesseventintake.Module](env)

	// test writes: the processing is the operation under test.
	outcome := intake.ProcessEvent(t.Context(), events.Ingest(env.DB.Scoped(fixtures.AcmeID)), e.row(t).ID, jobrun.Attempt{Number: 5, Limit: 5})

	assert.Equal(t, time.Hour, outcome.Wait)
	throttled := &providerexecutor.ThrottledError{}
	require.ErrorAs(t, outcome.Err, &throttled)
	kept := e.row(t)
	assert.Equal(t, businesseventprocessing.Pending, kept.ProcessingState)
}

// Facts over the contract's limit refuse the callback whole, as any unreadable one.
func TestFactsOverTheLimitRefuseTheCallback(t *testing.T) {
	desk := &integrationstest.ManagedSupportDesk{}
	registry := integrationexecutor.NewRegistry()
	require.NoError(t, registry.Register(desk.Provider()))
	response := &v1.VerifyCallbackResponse{
		Outcome: v1.CallbackOutcome_CALLBACK_OUTCOME_VERIFIED,
		Result: &v1.VerifyCallbackResponse_BusinessEvents{BusinessEvents: &v1.BusinessEvents{NotificationReferences: []*v1.NotificationReference{{
			Kind: "ticket-escalated", Id: "42", DeliveryId: "escalation-1", Facts: make([]byte, providerexec.MaxNotificationFactsBytes+1),
		}}}},
	}
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(testhelper.VerifiedAs{Registry: registry, Response: response}))
	e := connectDesk(t, env)

	status := e.deliver(t, "escalation-1", escalatedPerson)

	assert.Equal(t, http.StatusInternalServerError, status)
	kept := e.history(t)
	assert.Empty(t, kept)
}

// exhaustReferenceProcessing gives a delivery every attempt it has.
func exhaustReferenceProcessing(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	for attempt := range 5 {
		env.TryPerformEnqueuedJobs(t, jobs.ProcessBusinessEventDeliveryArgs{})
		if attempt < 4 {
			env.RetryJobs(t, jobs.ProcessBusinessEventDeliveryArgs{})
		}
	}
}
