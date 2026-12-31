package integrations_test

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	providerexec "github.com/getsphericon/integrations"
	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/integration"
	"github.com/getsphericon/sphericon/internal/domain/identity/noticedelivery"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	rule "github.com/getsphericon/sphericon/internal/domain/sending/stateless/silence"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/needsattentionreport"
)

// The Owners are told when a provider has not answered one Connection's account for an hour while
// something waits for it, and when it answers again (ADR 0327). The breakers that find the silence
// are one replica's, so the tests take what a replica of their own heard and store it as a send
// does.

// testClock is the clock of the Instance and of its replicas.
type testClock struct {
	mu sync.Mutex
	at time.Time
}

func newTestClock() *testClock { return &testClock{at: time.Now().Truncate(time.Microsecond)} }

func (c *testClock) now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.at
}

func (c *testClock) advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.at = c.at.Add(d)
}

const replicaProvider = "replica"

// replicaExecutor answers, or not, as the test says.
type replicaExecutor struct {
	providerexec.Executor

	diagnostic atomic.Int32
}

func (e *replicaExecutor) ListProviders(context.Context) ([]*integrationv1.ProviderManifest, error) {
	return []*integrationv1.ProviderManifest{{ProviderId: replicaProvider, DisplayName: "Replica"}}, nil
}

func (e *replicaExecutor) SendSMS(context.Context, *integrationv1.SendSMSRequest) (*integrationv1.SendSMSResponse, error) {
	if diagnostic := integrationv1.Diagnostic(e.diagnostic.Load()); diagnostic != 0 {
		return &integrationv1.SendSMSResponse{Result: &integrationv1.SendResult{Outcome: integrationv1.SendOutcome_SEND_OUTCOME_REFUSED, Diagnostic: diagnostic}}, nil
	}
	return &integrationv1.SendSMSResponse{Result: &integrationv1.SendResult{Outcome: integrationv1.SendOutcome_SEND_OUTCOME_ACCEPTED}}, nil
}

// replica is the provider executor of one replica of the app, or of this one after a restart:
// breakers of its own, in memory.
type replica struct {
	executor *replicaExecutor
	router   *providerexecutor.Router
}

func newReplica(t *testing.T, clock *testClock, diagnostic integrationv1.Diagnostic) replica {
	t.Helper()
	executor := &replicaExecutor{}
	executor.diagnostic.Store(int32(diagnostic))
	router, err := providerexecutor.New(executor, nil, providerexecutor.Policy{Now: clock.now})
	require.NoError(t, err)
	return replica{executor: executor, router: router}
}

func silentReplica(t *testing.T, clock *testClock) replica {
	t.Helper()
	return newReplica(t, clock, integrationv1.Diagnostic_DIAGNOSTIC_TRANSPORT_FAILURE)
}

// hears is what one send of the replica heard.
func (r replica) hears(t *testing.T) *providerexecutor.Heard {
	t.Helper()
	ctx, heard := providerexecutor.Listen(t.Context())
	// A send a pause holds back errors; what it heard is what the test reads.
	_, err := r.router.SendSMS(ctx, &integrationv1.SendSMSRequest{Account: &integrationv1.Account{ProviderId: replicaProvider, Access: providerexec.ByCredentials(nil)}})
	var paused *providerexecutor.PausedError
	if err != nil {
		require.ErrorAs(t, err, &paused)
	}
	return heard
}

// silence is a Connection the tests make silent: the Integration id of the Workspace of s.
type silence struct {
	env   *testhelper.TestEnv
	clock *testClock
	s     *ent.Scoped
	id    int64
}

func silenceOf(t *testing.T, workspaceID, integrationID int64, opts ...testhelper.Option) silence {
	t.Helper()
	clock := newTestClock()
	env := testhelper.Setup(t, append(opts, testhelper.WithClock(clock.now))...)
	return silence{env: env, clock: clock, s: env.DB.Scoped(workspaceID), id: integrationID}
}

// send is one send of the replica through the Integration, put off for waits when nothing answered
// it, as the send path stores it.
func (c silence) send(t *testing.T, r replica, waits time.Duration) {
	t.Helper()
	heard := r.hears(t)
	var until time.Time
	if waits != 0 && !heard.Answered() {
		until = c.clock.now().Add(waits)
	}
	in := integrations.HeardInput{Integration: reload(t, c.s, c.id), Heard: heard, WaitingUntil: until}
	// test writes: what a send heard is the operation under test
	require.NoError(t, standing(c.env).Heard(t.Context(), c.s, in))
}

// lasts has the replica send every five minutes for d, each send put off for five.
func (c silence) lasts(t *testing.T, r replica, d time.Duration) {
	t.Helper()
	const step = 5 * time.Minute
	for range 5 {
		c.send(t, r, step)
	}
	for passed := time.Duration(0); passed < d; passed += step {
		c.clock.advance(step)
		c.send(t, r, step)
		c.send(t, r, step)
	}
}

func (c silence) connection(t *testing.T) int64 {
	t.Helper()
	return accountOf(t, c.s, c.id)
}

func (c silence) since(t *testing.T) *time.Time {
	t.Helper()
	return stateOfAccount(t, c.s, c.connection(t)).SilenceStartedAt
}

// sweep is the minute's job.
func (c silence) sweep(t *testing.T) {
	t.Helper()
	c.env.EnqueueJob(t, jobs.SweepSilentAccountsArgs{})
	c.env.PerformEnqueuedJobs(t, jobs.SweepSilentAccountsArgs{})
	c.env.PerformEnqueuedJobs(t, jobs.SettleSilenceArgs{})
}

// told is the subjects of the Notices sent so far.
func (c silence) told() []string { return subjects(c.env.SystemMail.Messages()) }

// silentSubject and answeredSubject are what the Owners are told of the Connection.
func (c silence) silentSubject(t *testing.T, workspace string) string {
	t.Helper()
	return "The provider of " + connectionName(t, c.s, c.id) + " does not answer in " + workspace
}

func (c silence) answeredSubject(t *testing.T, workspace string) string {
	t.Helper()
	return "The provider of " + connectionName(t, c.s, c.id) + " answers again in " + workspace
}

func (c silence) needsAttention(t *testing.T) []needsattentionreport.Item {
	t.Helper()
	items, err := testhelper.Module[*needsattentionreport.UseCase](c.env).Items(t.Context(), c.s)
	require.NoError(t, err)
	var silent []needsattentionreport.Item
	for i := range items {
		if items[i].Kind == needsattentionreport.KindConnectionProviderSilent {
			silent = append(silent, items[i])
		}
	}
	return silent
}

func TestAProviderSilentForAnHourIsToldToEveryOwnerOnce(t *testing.T) {
	c := silenceOf(t, fixtures.DoomedID, fixtures.IntegrationDoomedDefaultID)
	r := silentReplica(t, c.clock)

	c.lasts(t, r, 50*time.Minute)
	c.sweep(t)
	early, earlyItems := c.env.SystemMail.Messages(), c.needsAttention(t)
	c.lasts(t, r, 15*time.Minute)
	c.sweep(t)
	c.sweep(t)

	assert.Empty(t, early, "silent for 50 minutes")
	assert.Empty(t, earlyItems)
	msgs := c.env.SystemMail.Messages()
	require.ElementsMatch(t, []string{fixtures.DoomedOwnerEmail, fixtures.DoomedCoOwnerEmail}, testhelper.MailRecipients(msgs))
	want := c.silentSubject(t, "Doomed")
	assert.Equal(t, []string{want, want}, subjects(msgs))
	assert.Contains(t, msgs[0].Text, "goes out by itself once it answers")
	assert.Contains(t, msgs[0].Text, c.env.AppURL+"/workspaces/")
}

func TestOnlyOwnersAreToldOfASilence(t *testing.T) {
	c := silenceOf(t, fixtures.AcmeID, fixtures.IntegrationAcmeDefaultID)

	c.lasts(t, silentReplica(t, c.clock), 70*time.Minute)
	c.sweep(t)

	recipients := testhelper.MailRecipients(c.env.SystemMail.Messages())
	assert.Equal(t, []string{fixtures.OwnerJohnEmail}, recipients)
}

// A restart forgets the breaker, and a second replica never knew it: the stored start stays.
func TestARestartNeitherMovesTheStartNorRepeatsTheNotice(t *testing.T) {
	c := silenceOf(t, fixtures.AcmeID, fixtures.IntegrationAcmeDefaultID)
	c.lasts(t, silentReplica(t, c.clock), 30*time.Minute)
	began := c.since(t)

	c.lasts(t, silentReplica(t, c.clock), 40*time.Minute)
	c.sweep(t)
	first := c.told()
	c.lasts(t, silentReplica(t, c.clock), 10*time.Minute)
	c.sweep(t)

	require.NotNil(t, began)
	kept, after, want := c.since(t), c.told(), []string{c.silentSubject(t, "Acme")}
	assert.Equal(t, began, kept)
	assert.Equal(t, want, first)
	assert.Equal(t, want, after)
}

// Sends that do not wait, such as transactional ones, leave nothing to tell of.
func TestASilenceWithNothingWaitingIsNotTold(t *testing.T) {
	c := silenceOf(t, fixtures.AcmeID, fixtures.IntegrationAcmeDefaultID)
	r := silentReplica(t, c.clock)

	for range 20 {
		c.send(t, r, 0)
		c.clock.advance(5 * time.Minute)
		c.sweep(t)
	}

	got := c.told()
	assert.Empty(t, got)
}

func TestASilenceIsNotToldOnceNothingWaitsAnyMore(t *testing.T) {
	c := silenceOf(t, fixtures.AcmeID, fixtures.IntegrationAcmeDefaultID)
	r := silentReplica(t, c.clock)
	c.lasts(t, r, 30*time.Minute)

	// What waited was cancelled: only sends that do not wait go on.
	for range 8 {
		c.clock.advance(5 * time.Minute)
		c.send(t, r, 0)
		c.sweep(t)
	}

	told := c.told()
	assert.Empty(t, told)
}

func TestTwoShortFailuresADayApartAreNoHourOfSilence(t *testing.T) {
	c := silenceOf(t, fixtures.AcmeID, fixtures.IntegrationAcmeDefaultID)
	c.lasts(t, silentReplica(t, c.clock), 10*time.Minute)
	first := c.since(t)

	c.clock.advance(24 * time.Hour)
	c.lasts(t, silentReplica(t, c.clock), 10*time.Minute)
	c.sweep(t)

	second, told := c.since(t), c.told()
	assert.Greater(t, second.Sub(*first), 23*time.Hour, "the second silence starts anew")
	assert.Empty(t, told)
}

func TestAnAnswerAfterTheNoticeTellsTheEndOnce(t *testing.T) {
	c := silenceOf(t, fixtures.AcmeID, fixtures.IntegrationAcmeDefaultID)
	c.lasts(t, silentReplica(t, c.clock), 70*time.Minute)
	c.sweep(t)
	silent, answered := c.silentSubject(t, "Acme"), c.answeredSubject(t, "Acme")
	before := c.told()
	require.Equal(t, []string{silent}, before)
	items := c.needsAttention(t)
	id := c.connection(t)

	// The answer comes to a replica whose breaker never opened.
	answering := newReplica(t, c.clock, 0)
	c.send(t, answering, 0)
	c.send(t, answering, 0)

	require.Equal(t, []int64{id}, lo.Map(items, func(i needsattentionreport.Item, _ int) int64 { return i.Subject.ID }))
	assert.Equal(t, needsattentionreport.SeverityDegraded, items[0].Severity)
	assert.NotNil(t, items[0].Since)
	msgs := c.env.SystemMail.Messages()
	require.Equal(t, []string{silent, answered}, subjects(msgs))
	assert.Contains(t, msgs[1].Text, "What waited for it goes out now")
	since, after := c.since(t), c.needsAttention(t)
	assert.Nil(t, since)
	assert.Empty(t, after)
}

func TestAnAnswerBeforeTheNoticeTellsNothing(t *testing.T) {
	c := silenceOf(t, fixtures.AcmeID, fixtures.IntegrationAcmeDefaultID)
	c.lasts(t, silentReplica(t, c.clock), 50*time.Minute)

	c.send(t, newReplica(t, c.clock, 0), 0)
	c.clock.advance(20 * time.Minute)
	c.sweep(t)

	since, told := c.since(t), c.told()
	assert.Nil(t, since)
	assert.Empty(t, told)
}

// The hour passed and was published, but the provider answered before the Notice was issued: the
// Owners were told of nothing.
func TestAnAnswerBeforeTheNoticeIsIssuedTellsNothing(t *testing.T) {
	c := silenceOf(t, fixtures.AcmeID, fixtures.IntegrationAcmeDefaultID)
	c.lasts(t, silentReplica(t, c.clock), 70*time.Minute)

	c.sweep(t)
	c.send(t, newReplica(t, c.clock, 0), 0)

	told := c.told()
	assert.Empty(t, told)
}

// An account read with no silence recorded costs no write.
func TestAnAnswerWithNoSilenceWritesNothing(t *testing.T) {
	c := silenceOf(t, fixtures.AcmeID, fixtures.IntegrationAcmeDefaultID)
	before := stateOfAccount(t, c.s, c.connection(t)).UpdatedAt

	c.send(t, newReplica(t, c.clock, 0), 0)

	after := stateOfAccount(t, c.s, c.connection(t)).UpdatedAt
	assert.Equal(t, before, after)
}

func TestAnExecutorThatCannotBeReachedIsNoSilenceOfTheProvider(t *testing.T) {
	c := silenceOf(t, fixtures.AcmeID, fixtures.IntegrationAcmeDefaultID)
	r := newReplica(t, c.clock, integrationv1.Diagnostic_DIAGNOSTIC_EXECUTOR_UNAVAILABLE)

	c.lasts(t, r, 70*time.Minute)
	c.sweep(t)

	since, told := c.since(t), c.told()
	assert.Nil(t, since)
	assert.Empty(t, told)
}

// Silent for 50 minutes, then the executor is out of reach: the hour has not passed.
func TestTheTimeAnExecutorCannotBeReachedDoesNotCountTowardsTheHour(t *testing.T) {
	c := silenceOf(t, fixtures.AcmeID, fixtures.IntegrationAcmeDefaultID)
	c.lasts(t, silentReplica(t, c.clock), 50*time.Minute)

	c.lasts(t, newReplica(t, c.clock, integrationv1.Diagnostic_DIAGNOSTIC_EXECUTOR_UNAVAILABLE), 15*time.Minute)
	c.sweep(t)

	told := c.told()
	assert.Empty(t, told)
}

// Silent for half an hour, out of reach for a quarter, silent again: 45 minutes of silence at the
// hour, and the Owners are told once the silence itself has lasted an hour.
func TestTheHourIsOfSilenceAloneAroundAnOutageOfTheExecutor(t *testing.T) {
	c := silenceOf(t, fixtures.AcmeID, fixtures.IntegrationAcmeDefaultID)
	c.lasts(t, silentReplica(t, c.clock), 30*time.Minute)
	c.lasts(t, newReplica(t, c.clock, integrationv1.Diagnostic_DIAGNOSTIC_EXECUTOR_UNAVAILABLE), 15*time.Minute)

	c.lasts(t, silentReplica(t, c.clock), 15*time.Minute)
	c.sweep(t)
	early := c.told()
	c.lasts(t, silentReplica(t, c.clock), 20*time.Minute)
	c.sweep(t)

	late, want := c.told(), []string{c.silentSubject(t, "Acme")}
	assert.Empty(t, early)
	assert.Equal(t, want, late)
}

// The last send was put off for five minutes and nothing tried again: nothing waits any more.
func TestNoNoticeGoesOutMinutesAfterNothingWaits(t *testing.T) {
	c := silenceOf(t, fixtures.AcmeID, fixtures.IntegrationAcmeDefaultID)
	c.lasts(t, silentReplica(t, c.clock), 70*time.Minute)

	c.clock.advance(9 * time.Minute)
	c.sweep(t)

	told := c.told()
	assert.Empty(t, told)
}

// The provider answers a send again, and what it said of the account holds the Connection.
func TestTheEndOfASilenceOfAHeldConnectionPromisesNoSending(t *testing.T) {
	c := told(t, fixtures.AcmeID, fixtures.IntegrationAcmeSesLiveID)
	reads(t, c.env, c.s, c.connection(t), shutdown)

	c.send(t, newReplica(t, c.clock, 0), 0)

	msgs := c.env.SystemMail.Messages()
	answered := c.answeredSubject(t, "Acme")
	ends := lo.Filter(msgs, func(m messaging.EmailMessage, _ int) bool { return m.Subject == answered })
	require.NotEmpty(t, ends)
	assert.NotContains(t, ends[0].Text, "goes out")
}

// Only an answer to a send ends a silence: a check and a read of the quota can be answered while
// the sends hang.
func TestACheckThatAnswersChangesNothingOfASilence(t *testing.T) {
	c := told(t, fixtures.AcmeID, fixtures.IntegrationAcmeSesLiveID)
	began, before := c.since(t), c.told()

	// test writes: the check is the operation under test
	_, err := testhelper.Module[*connections.Module](c.env).Check(t.Context(), c.s, c.connection(t), false)

	require.NoError(t, err)
	since, after, items := c.since(t), c.told(), c.needsAttention(t)
	assert.Equal(t, began, since)
	assert.Equal(t, before, after)
	assert.NotEmpty(t, items)
}

func TestAQuotaReadBeforeTheHourChangesNothingOfASilence(t *testing.T) {
	c := silenceOf(t, fixtures.AcmeID, fixtures.IntegrationAcmeSesLiveID)
	c.lasts(t, silentReplica(t, c.clock), 30*time.Minute)
	began := c.since(t)

	reads(t, c.env, c.s, c.connection(t), healthy)
	c.lasts(t, silentReplica(t, c.clock), 40*time.Minute)
	c.sweep(t)

	since, got, want := c.since(t), c.told(), []string{c.silentSubject(t, "Acme")}
	assert.Equal(t, began, since)
	assert.Equal(t, want, got)
}

func TestAQuotaReadAfterTheNoticeChangesNothingOfASilence(t *testing.T) {
	c := told(t, fixtures.AcmeID, fixtures.IntegrationAcmeSesLiveID)
	before := c.told()

	reads(t, c.env, c.s, c.connection(t), healthy)

	after, items := c.told(), c.needsAttention(t)
	assert.Equal(t, before, after)
	assert.NotEmpty(t, items)
}

// Such as a cancelled Broadcast: nothing is tried again, so nobody knows whether the provider
// answers, and no Notice says it does.
func TestASilenceNothingWaitsForIsDroppedWithoutANotice(t *testing.T) {
	c := told(t, fixtures.AcmeID, fixtures.IntegrationAcmeDefaultID)
	before := c.told()

	c.clock.advance(25 * time.Minute)
	c.sweep(t)

	since, items, after := c.since(t), c.needsAttention(t), c.told()
	assert.Nil(t, since)
	assert.Empty(t, items)
	assert.Equal(t, before, after)
}

func TestAnAnswerAfterTheSilenceLapsedTellsNothing(t *testing.T) {
	c := told(t, fixtures.AcmeID, fixtures.IntegrationAcmeDefaultID)
	before := c.told()

	c.clock.advance(25 * time.Minute)
	c.send(t, newReplica(t, c.clock, 0), 0)

	since, after := c.since(t), c.told()
	assert.Nil(t, since)
	assert.Equal(t, before, after)
}

func TestASecondOutageIsToldAfterAnHourOfItsOwn(t *testing.T) {
	c := told(t, fixtures.AcmeID, fixtures.IntegrationAcmeDefaultID)
	c.clock.advance(25 * time.Minute)
	c.sweep(t)

	c.lasts(t, silentReplica(t, c.clock), 50*time.Minute)
	c.sweep(t)
	early := c.told()
	c.lasts(t, silentReplica(t, c.clock), 15*time.Minute)
	c.sweep(t)

	late, silent := c.told(), c.silentSubject(t, "Acme")
	assert.Equal(t, []string{silent}, early)
	assert.Equal(t, []string{silent, silent}, late)
}

// The only waiting message is being tried, or was just put off: the item stays.
func TestTheItemStaysBetweenTwoTriesOfTheOnlyWaitingMessage(t *testing.T) {
	c := told(t, fixtures.AcmeID, fixtures.IntegrationAcmeDefaultID)

	c.clock.advance(10 * time.Minute)
	c.sweep(t)

	items := c.needsAttention(t)
	assert.NotEmpty(t, items)
}

// told is a silence the Owners were told of.
func told(t *testing.T, workspaceID, integrationID int64) silence {
	t.Helper()
	c := silenceOf(t, workspaceID, integrationID)
	c.lasts(t, silentReplica(t, c.clock), 70*time.Minute)
	c.sweep(t)
	before := c.told()
	require.NotEmpty(t, before)
	return c
}

func TestAPausedConnectionIsNotToldOfASilence(t *testing.T) {
	c := silenceOf(t, fixtures.AcmeID, fixtures.IntegrationAcmeDefaultID)
	c.lasts(t, silentReplica(t, c.clock), 70*time.Minute)
	setPaused(t, c.s, c.connection(t), true)

	c.sweep(t)

	got := c.told()
	assert.Empty(t, got)
}

func TestADeletedConnectionIsNotToldOfASilence(t *testing.T) {
	c := silenceOf(t, fixtures.AcmeID, fixtures.IntegrationAcmeDefaultID)
	c.lasts(t, silentReplica(t, c.clock), 70*time.Minute)
	id, at := c.connection(t), c.clock.now()
	// test writes: the discarded Connection is the case under test
	require.NoError(t, c.s.Connection().UpdateOneID(id).SetDiscardedAt(at).Exec(t.Context()))

	c.sweep(t)

	got := c.told()
	assert.Empty(t, got)
}

func TestAConnectionThatSendsNothingIsNotToldOfASilence(t *testing.T) {
	c := silenceOf(t, fixtures.AcmeID, fixtures.IntegrationAcmeDefaultID)
	c.lasts(t, silentReplica(t, c.clock), 70*time.Minute)
	id := c.connection(t)
	// test writes: an account nothing sends through is the case under test
	require.NoError(t, c.s.Integration().Update().Where(integration.ConnectionID(id)).SetEnabled(false).Exec(t.Context()))

	c.sweep(t)

	got := c.told()
	assert.Empty(t, got)
}

// The Owners were told and the Connection was paused since: the end is told, and nothing goes out.
func TestTheEndOfASilenceWithNothingGoingOutSaysSo(t *testing.T) {
	c := told(t, fixtures.AcmeID, fixtures.IntegrationAcmeDefaultID)
	setPaused(t, c.s, c.connection(t), true)

	c.send(t, newReplica(t, c.clock, 0), 0)

	msgs := c.env.SystemMail.Messages()
	got, want := subjects(msgs), []string{c.silentSubject(t, "Acme"), c.answeredSubject(t, "Acme")}
	require.Equal(t, want, got)
	assert.NotContains(t, msgs[1].Text, "goes out")
}

func TestNewCredentialsBeforeTheNoticeLeaveNothingToTell(t *testing.T) {
	c := silenceOf(t, fixtures.AcmeID, fixtures.IntegrationAcmeDefaultID)
	c.lasts(t, silentReplica(t, c.clock), 70*time.Minute)
	c.sweep(t)

	newCredentials(t, c.env, c.s, c.connection(t))

	got := c.told()
	assert.Empty(t, got)
}

// The sends of the Notice could not be queued and the provider answered before the retry: the Owners
// were told of no silence, so no end is owed.
func TestAnAnswerAfterANoticeThatWasNotQueuedTellsNothing(t *testing.T) {
	c := silenceOf(t, fixtures.AcmeID, fixtures.IntegrationAcmeDefaultID)
	c.lasts(t, silentReplica(t, c.clock), 70*time.Minute)
	c.sweep(t)
	published := testhelper.Queued[*sendingevents.ConnectionProviderSilent](t, c.env, sendingevents.NameConnectionProviderSilent)
	require.NotEmpty(t, published)
	failed := errors.New("the queue is down")
	// test writes: the issue whose Notices cannot be queued is the operation under test
	err := testhelper.Module[*noticedelivery.Module](c.env).Issue(t.Context(), published[0],
		func(context.Context, events.InTx, []noticedelivery.Notice) error { return failed })
	require.ErrorIs(t, err, failed)

	c.send(t, newReplica(t, c.clock, 0), 0)

	ends := testhelper.Queued[*sendingevents.ConnectionProviderAnswered](t, c.env, sendingevents.NameConnectionProviderAnswered)
	assert.Empty(t, ends)
}

func TestASaveOfNewCredentialsForgetsTheSilence(t *testing.T) {
	c := silenceOf(t, fixtures.AcmeID, fixtures.IntegrationAcmeDefaultID)
	c.lasts(t, silentReplica(t, c.clock), 70*time.Minute)
	c.sweep(t)
	want := []string{c.silentSubject(t, "Acme")}
	before := c.told()
	require.Equal(t, want, before)

	newCredentials(t, c.env, c.s, c.connection(t))
	c.send(t, newReplica(t, c.clock, 0), 0)

	state := stateOfAccount(t, c.s, c.connection(t))
	assert.Nil(t, state.SilenceStartedAt)
	assert.Nil(t, state.SilenceToldAt)
	told := c.told()
	assert.Equal(t, want, told, "who saved them knows")
}

// Several replicas find the hour passed at once: the silence is published once.
func TestTwoSweepsAtOncePublishTheSilenceOnce(t *testing.T) {
	c := silenceOf(t, fixtures.AcmeID, fixtures.IntegrationAcmeSesLiveID, testhelper.Committed())
	c.lasts(t, silentReplica(t, c.clock), 70*time.Minute)
	id := c.connection(t)
	ctx := context.WithoutCancel(t.Context())
	module := testhelper.Module[*connections.Module](c.env)
	sweeping := func(name string) testhelper.Writer {
		return testhelper.Writer{Name: name, Run: func() error {
			// test writes: two sweeps at once are the operation under test
			return module.SettleSilence(ctx, c.s, id)
		}}
	}

	errs := c.env.QueueBehind(t, holdState(t, c.env, id), sweeping("first"), sweeping("second"))

	require.NoError(t, errs["first"])
	require.NoError(t, errs["second"])
	published := testhelper.Queued[*sendingevents.ConnectionProviderSilent](t, c.env, sendingevents.NameConnectionProviderSilent)
	assert.Equal(t, []int64{id}, lo.Map(published, func(e *sendingevents.ConnectionProviderSilent, _ int) int64 { return e.ConnectionID }))
}

// Two sends that hear the answer at once end the silence once.
func TestTwoAnswersAtOncePublishTheEndOnce(t *testing.T) {
	c := silenceOf(t, fixtures.AcmeID, fixtures.IntegrationAcmeSesLiveID, testhelper.Committed())
	c.lasts(t, silentReplica(t, c.clock), 70*time.Minute)
	c.sweep(t)
	before, want := c.told(), []string{c.silentSubject(t, "Acme")}
	require.Equal(t, want, before)
	id := c.connection(t)
	ctx := context.WithoutCancel(t.Context())
	module := testhelper.Module[*connections.Module](c.env)
	read := stateOfAccount(t, c.s, id)
	answering := func(name string) testhelper.Writer {
		return testhelper.Writer{Name: name, Run: func() error {
			// test writes: two answers at once are the operation under test
			return module.HeardAnswer(ctx, c.s, read)
		}}
	}

	errs := c.env.QueueBehind(t, holdState(t, c.env, id), answering("first"), answering("second"))

	require.NoError(t, errs["first"])
	require.NoError(t, errs["second"])
	published := testhelper.Queued[*sendingevents.ConnectionProviderAnswered](t, c.env, sendingevents.NameConnectionProviderAnswered)
	assert.Equal(t, []int64{id}, lo.Map(published, func(e *sendingevents.ConnectionProviderAnswered, _ int) int64 { return e.ConnectionID }))
}

// An answer that lands as the Notice of the silence is issued: the Notice is not issued, so no end is
// owed.
func TestASilenceAnsweredAsItsNoticeIsIssuedIsNotToldOf(t *testing.T) {
	c := silenceOf(t, fixtures.AcmeID, fixtures.IntegrationAcmeSesLiveID, testhelper.Committed())
	c.lasts(t, silentReplica(t, c.clock), 70*time.Minute)
	c.sweep(t)
	id := c.connection(t)
	ctx := context.WithoutCancel(t.Context())
	module := testhelper.Module[*connections.Module](c.env)
	read := stateOfAccount(t, c.s, id)
	var told bool

	errs := c.env.QueueBehind(t, holdState(t, c.env, id),
		testhelper.Writer{Name: "answer", Run: func() error {
			// test writes: an answer beside the issue of the Notice is the operation under test
			return module.HeardAnswer(ctx, c.s, read)
		}},
		testhelper.Writer{Name: "notice", Run: func() (err error) {
			// test writes: an answer beside the issue of the Notice is the operation under test
			told, err = module.MarkSilenceTold(ctx, c.s, id, *read.SilenceStartedAt)
			return err
		}})

	require.NoError(t, errs["answer"])
	require.NoError(t, errs["notice"])
	assert.False(t, told)
	published := testhelper.Queued[*sendingevents.ConnectionProviderAnswered](t, c.env, sendingevents.NameConnectionProviderAnswered)
	assert.Empty(t, published)
}

// Two replicas that meet the first pause at once, each with the state as it read it, keep one start.
func TestTheSecondReplicaToMeetAPauseKeepsTheStart(t *testing.T) {
	c := silenceOf(t, fixtures.AcmeID, fixtures.IntegrationAcmeDefaultID)
	module := testhelper.Module[*connections.Module](c.env)
	read := stateOfAccount(t, c.s, c.connection(t))
	paused := rule.Hearing{Paused: true, WaitingUntil: c.clock.now().Add(time.Minute)}
	// test writes: what two replicas heard is the operation under test
	require.NoError(t, module.HeardSilence(t.Context(), c.s, read, paused))
	began := c.since(t)

	c.clock.advance(time.Minute)
	// test writes: what two replicas heard is the operation under test
	require.NoError(t, module.HeardSilence(t.Context(), c.s, read, paused))

	require.NotNil(t, began)
	kept := c.since(t)
	assert.Equal(t, began, kept)
}
