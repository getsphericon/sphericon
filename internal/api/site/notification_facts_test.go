package site_test

import (
	"context"
	"net/http"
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

	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/scoped"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/businesseventintake"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/deliveryperson"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/jobrun"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/contacterasure"
	"github.com/getsphericon/sphericon/internal/vocabulary/businesseventprocessing"
)

// escalatedPerson is whom the escalations of Deskside's desks are about: no Contact has the address.
const escalatedPerson = "escalated@example.com"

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

// escalation is the signed callback of a ticket of escalatedPerson.
func escalation(delivery string) *v1.VerifyCallbackRequest {
	return integrationstest.SupportDeskEscalation(deskSecret, delivery, "42", escalatedPerson)
}

// escalationRecorded reports whether the escalation of the person became an Event or a Contact.
func escalationRecorded(t *testing.T, env *testhelper.TestEnv) (escalated, held bool) {
	t.Helper()
	s := scoped.New(env.DB, fixtures.DesksideID)
	escalated, err := s.Event().Query().Where(event.Action("Ticket Escalated")).Exist(t.Context())
	require.NoError(t, err)
	held, err = s.Contact().Query().Where(contact.Email(escalatedPerson)).Exist(t.Context())
	require.NoError(t, err)
	return escalated, held
}

// erasedAs is an operation as an Erasure leaves it.
func erasedAs(kind businesseventprocessing.OperationKind) []businesseventprocessing.Operation {
	return []businesseventprocessing.Operation{{Kind: kind, Outcome: businesseventprocessing.OperationIgnored, Reason: new("erased")}}
}

// A reference waits with its facts sealed and its person only as a digest (ADR 0340): the paused desk takes it
// and reads nothing.
func TestTheFactsOfAReferenceAreSealedWhileItWaits(t *testing.T) {
	for mode, execution := range desksideModes {
		t.Run(mode, func(t *testing.T) {
			desk := newRecordingDesk()
			env := testhelper.Setup(t, execution(t, desk.Provider()))
			callback := deskCallback(t, desksideAddress(t, env, fixtures.ConnectionDesksideNotifiedID), escalation("escalation-1"))

			reply := env.Serve(callback)

			require.Equal(t, http.StatusNoContent, reply.Code, reply.Body.String())
			env.PerformEnqueuedJobs(t, jobs.ProcessBusinessEventDeliveryArgs{})
			rows := keptDeliveries(t, env, fixtures.ConnectionDesksideNotifiedID)
			states := processingStates(rows)
			require.Equal(t, []businesseventprocessing.State{businesseventprocessing.Pending, businesseventprocessing.Pending}, states, "the fixture delivery and the escalation")
			waiting := rows[1]
			inClear := string(waiting.NormalizedDelivery)
			assert.NotContains(t, inClear, escalatedPerson)
			assert.NotContains(t, inClear, "high")
			assert.NotEmpty(t, waiting.NotificationFactsEncrypted)
			assert.NotContains(t, waiting.NotificationFactsEncrypted, escalatedPerson)
			digests := deliveryperson.Named("", escalatedPerson, "").Digests(fixtures.DesksideID)
			assert.Equal(t, digests, waiting.PersonDigests)
			assert.Empty(t, *desk.read)
		})
	}
}

// The reference reaches the adapter again as it sent it, and its facts go once it is read (ADR 0340).
func TestAReferenceReachesTheAdapterAsItWasSent(t *testing.T) {
	for mode, execution := range desksideModes {
		t.Run(mode, func(t *testing.T) {
			desk := newRecordingDesk()
			sent, err := desk.VerifyCallback(t.Context(), deskSigned(escalation("escalation-1")))
			require.NoError(t, err)
			reference := sent.GetBusinessEvents().GetNotificationReferences()[0]
			env := testhelper.Setup(t, execution(t, desk.Provider()))
			callback := deskCallback(t, desksideAddress(t, env, fixtures.ConnectionDesksideLiveID), escalation("escalation-1"))

			reply := env.Serve(callback)

			require.Equal(t, http.StatusNoContent, reply.Code, reply.Body.String())
			env.PerformEnqueuedJobs(t, jobs.ProcessBusinessEventDeliveryArgs{}, jobs.EvaluateTriggerArgs{})
			facts := lo.Map(*desk.read, func(got *v1.NotificationReference, _ int) []byte { return got.GetFacts() })
			require.Equal(t, [][]byte{reference.GetFacts()}, facts)
			asSent := proto.Equal(reference, (*desk.read)[0])
			assert.True(t, asSent, "the reference read: %v", (*desk.read)[0])
			rows := keptDeliveries(t, env, fixtures.ConnectionDesksideLiveID)
			states := processingStates(rows)
			require.Equal(t, []businesseventprocessing.State{businesseventprocessing.Applied}, states)
			assert.Empty(t, rows[0].NotificationFactsEncrypted)
			assert.Empty(t, rows[0].PersonDigests)
		})
	}
}

// deskSigned is the callback with the settings of the Connection it reaches, as the app gives it to the adapter.
func deskSigned(callback *v1.VerifyCallbackRequest) *v1.VerifyCallbackRequest {
	callback.Settings = map[string]string{"secret": deskSecret}
	return callback
}

// An Erasure by an address no Contact holds ends every reference about it (ADR 0337): one that waits, one whose
// read failed, and one resolved to the service's id of the person alone, which is still the person's it was about.
// Nothing of the person is left to retry.
func TestAnErasureEndsTheReferencesAboutThePerson(t *testing.T) {
	for name, tc := range map[string]struct {
		delivery int64
		erased   []businesseventprocessing.Operation
	}{
		"waiting":              {fixtures.BusinessEventDeliveryDesksideWaitingID, erasedAs(businesseventprocessing.Other)},
		"failed to be read":    {fixtures.BusinessEventDeliveryDesksideUnreadID, erasedAs(businesseventprocessing.Other)},
		"resolved to a userId": {fixtures.BusinessEventDeliveryDesksideResolvedID, erasedAs(businesseventprocessing.Track)},
	} {
		t.Run(name, func(t *testing.T) {
			desk := newRecordingDesk()
			env := testhelper.Setup(t, testhelper.WithEmbeddedProvider(desk.Provider()))
			fern := env.SiteActor(t, fixtures.ForktonOwnerFernEmail)
			params := siteapi.SitePrivacyErasuresCreateParams{WorkspaceID: eid(fixtures.DesksideID)}
			form := &siteapi.SitePrivacyErasureInput{Address: escalatedPerson}

			err := fern.SitePrivacyErasuresCreate(t.Context(), form, params)

			require.NoError(t, err)
			ended := keptDelivery(t, env, tc.delivery)
			assert.Equal(t, businesseventprocessing.Ignored, ended.ProcessingState)
			assert.Equal(t, tc.erased, ended.Operations)
			assert.Empty(t, ended.NotificationFactsEncrypted)
			assert.Empty(t, ended.NormalizedDelivery)
			assert.Empty(t, ended.PersonDigests)
		})
	}
}

// The service may repeat a reference an Erasure ended: it is not kept again.
func TestAReferenceAnErasureEndedIsNotKeptAgain(t *testing.T) {
	desk := newRecordingDesk()
	env := testhelper.Setup(t, testhelper.WithEmbeddedProvider(desk.Provider()))
	kept := deliveryIDs(keptDeliveries(t, env, fixtures.ConnectionDesksideFailedID))
	callback := deskCallback(t, desksideAddress(t, env, fixtures.ConnectionDesksideFailedID), escalation("escalation-erased"))

	reply := env.Serve(callback)

	require.Equal(t, http.StatusNoContent, reply.Code, reply.Body.String())
	env.PerformEnqueuedJobs(t, jobs.ProcessBusinessEventDeliveryArgs{})
	after := deliveryIDs(keptDeliveries(t, env, fixtures.ConnectionDesksideFailedID))
	assert.Equal(t, kept, after)
	ended := keptDelivery(t, env, fixtures.BusinessEventDeliveryDesksideErasedID)
	assert.Equal(t, businesseventprocessing.Ignored, ended.ProcessingState)
	assert.Equal(t, erasedAs(businesseventprocessing.Other), ended.Operations)
	assert.Empty(t, ended.NotificationFactsEncrypted)
	assert.Empty(t, *desk.read)
}

// What a read under way answers after the Erasure of its person is dropped.
func TestAnErasureDuringTheReadOfAReferenceDropsTheAnswer(t *testing.T) {
	desk := newRecordingDesk()
	var env *testhelper.TestEnv
	desk.meanwhile = func() {
		// test writes: the Erasure comes while the desk answers, a moment no row can hold
		err := testhelper.Module[*contacterasure.UseCase](env).Erase(t.Context(), scoped.New(env.DB, fixtures.DesksideID),
			contacterasure.Identifier{Address: new(escalatedPerson)}, contacterasure.Requester{Kind: contactevents.RequestedByUser, ID: fixtures.ForktonOwnerFernID})
		require.NoError(t, err)
	}
	env = testhelper.Setup(t, testhelper.WithEmbeddedProvider(desk.Provider()))
	callback := deskCallback(t, desksideAddress(t, env, fixtures.ConnectionDesksideLiveID), escalation("escalation-1"))

	reply := env.Serve(callback)

	require.Equal(t, http.StatusNoContent, reply.Code, reply.Body.String())
	env.PerformEnqueuedJobs(t, jobs.ProcessBusinessEventDeliveryArgs{}, jobs.EvaluateTriggerArgs{})
	read := lo.Map(*desk.read, func(r *v1.NotificationReference, _ int) string { return r.GetDeliveryId() })
	assert.Equal(t, []string{"escalation-1"}, read)
	escalated, held := escalationRecorded(t, env)
	assert.False(t, escalated)
	assert.False(t, held)
	rows := keptDeliveries(t, env, fixtures.ConnectionDesksideLiveID)
	states := processingStates(rows)
	require.Equal(t, []businesseventprocessing.State{businesseventprocessing.Ignored}, states)
	assert.Equal(t, erasedAs(businesseventprocessing.Other), rows[0].Operations)
}

// A read the service holds back puts the delivery off, on the last attempt too, and says why (ADR 0351).
func TestAHeldReadOfAReferenceWaitsAndKeepsItsCause(t *testing.T) {
	desk := newRecordingDesk()
	desk.answer = func(reply *v1.ResolveNotificationResponse) {
		reply.Result = nil
		reply.Issue = &v1.Issue{Kind: v1.IssueKind_ISSUE_KIND_THROTTLED, RetryAfter: durationpb.New(time.Hour)}
	}
	env := testhelper.Setup(t, testhelper.WithEmbeddedProvider(desk.Provider()))
	callback := deskCallback(t, desksideAddress(t, env, fixtures.ConnectionDesksideLiveID), escalation("escalation-1"))

	reply := env.Serve(callback)

	require.Equal(t, http.StatusNoContent, reply.Code, reply.Body.String())
	waiting := keptDeliveries(t, env, fixtures.ConnectionDesksideLiveID)
	states := processingStates(waiting)
	require.Equal(t, []businesseventprocessing.State{businesseventprocessing.Pending}, states)
	// test writes: the last attempt of the processing is the operation under test
	outcome := testhelper.Module[*businesseventintake.Module](env).ProcessEvent(t.Context(), events.Ingest(scoped.New(env.DB, fixtures.DesksideID)), waiting[0].ID, jobrun.Attempt{Number: 5, Limit: 5})
	assert.Equal(t, time.Hour, outcome.Wait)
	throttled := &providerexecutor.ThrottledError{}
	require.ErrorAs(t, outcome.Err, &throttled)
	kept := keptDelivery(t, env, waiting[0].ID)
	assert.Equal(t, businesseventprocessing.Pending, kept.ProcessingState)
}

// Facts over the contract's limit refuse the callback whole, as any unreadable one.
func TestFactsOverTheLimitRefuseTheCallback(t *testing.T) {
	desk := &integrationstest.ManagedSupportDesk{}
	registry := integrationexecutor.NewRegistry()
	err := registry.Register(desk.Provider())
	require.NoError(t, err)
	response := &v1.VerifyCallbackResponse{
		Outcome: v1.CallbackOutcome_CALLBACK_OUTCOME_VERIFIED,
		Result: &v1.VerifyCallbackResponse_BusinessEvents{BusinessEvents: &v1.BusinessEvents{NotificationReferences: []*v1.NotificationReference{{
			Kind: "ticket-escalated", Id: "42", DeliveryId: "escalation-1", Facts: make([]byte, providerexec.MaxNotificationFactsBytes+1),
		}}}},
	}
	env := testhelper.Setup(t, testhelper.WithProviderExecutor(testhelper.VerifiedAs{Registry: registry, Response: response}))
	callback := deskCallback(t, desksideAddress(t, env, fixtures.ConnectionDesksideLiveID), escalation("escalation-1"))

	reply := env.Serve(callback)

	assert.Equal(t, http.StatusInternalServerError, reply.Code)
	kept := keptDeliveries(t, env, fixtures.ConnectionDesksideLiveID)
	assert.Empty(t, kept)
}
