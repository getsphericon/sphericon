package integrations_test

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	providerexec "github.com/getsphericon/integrations"
	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/riverqueue/river"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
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
		return &integrationv1.SendSMSResponse{Outcome: integrationv1.SendOutcome_SEND_OUTCOME_REFUSED, Diagnostic: diagnostic}, nil
	}
	return &integrationv1.SendSMSResponse{Outcome: integrationv1.SendOutcome_SEND_OUTCOME_ACCEPTED}, nil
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
	_, err := r.router.SendSMS(ctx, &integrationv1.SendSMSRequest{ProviderId: replicaProvider})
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
	return stateOfAccount(t, c.s, c.connection(t)).SilentSince
}

// sweep is the minute's job.
func (c silence) sweep(t *testing.T) {
	t.Helper()
	worker := jobs.NewPeriodicWorker[jobs.SweepSilentAccountsArgs](jobs.Deps{
		Connections: testhelper.Module[*connections.Module](c.env), Unscoped: c.env.Unscoped,
	})
	// test writes: the sweep is the operation under test
	require.NoError(t, worker.Work(t.Context(), &river.Job[jobs.SweepSilentAccountsArgs]{}))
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

	since, told := c.since(t), c.told()
	assert.NotNil(t, since)
	assert.Empty(t, told)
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

func TestTheTimeAnExecutorCannotBeReachedDoesNotCountTowardsTheHour(t *testing.T) {
	c := silenceOf(t, fixtures.AcmeID, fixtures.IntegrationAcmeDefaultID)
	c.lasts(t, silentReplica(t, c.clock), 30*time.Minute)

	c.lasts(t, newReplica(t, c.clock, integrationv1.Diagnostic_DIAGNOSTIC_EXECUTOR_UNAVAILABLE), 30*time.Minute)
	c.sweep(t)

	told := c.told()
	assert.Empty(t, told)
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
	assert.Nil(t, state.SilentSince)
	assert.Nil(t, state.SilenceToldAt)
	told := c.told()
	assert.Equal(t, want, told, "who saved them knows")
}

func TestAReadOfTheQuotaIsAnAnswer(t *testing.T) {
	c := silenceOf(t, fixtures.AcmeID, fixtures.IntegrationAcmeSesLiveID)
	c.lasts(t, silentReplica(t, c.clock), 70*time.Minute)
	c.sweep(t)
	silent, answered := c.silentSubject(t, "Acme"), c.answeredSubject(t, "Acme")
	before := c.told()
	require.Equal(t, []string{silent}, before)

	reads(t, c.env, c.s, c.connection(t), healthy)

	since, told := c.since(t), c.told()
	assert.Nil(t, since)
	assert.Equal(t, []string{silent, answered}, told)
}

func TestACheckTheProviderAnswersEndsASilence(t *testing.T) {
	c := silenceOf(t, fixtures.AcmeID, fixtures.IntegrationAcmeSesLiveID)
	c.lasts(t, silentReplica(t, c.clock), 10*time.Minute)

	// test writes: the check is the operation under test
	_, err := testhelper.Module[*connections.Module](c.env).Check(t.Context(), c.s, c.connection(t))

	require.NoError(t, err)
	since := c.since(t)
	assert.Nil(t, since)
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
			return module.ReportSilences(ctx, c.env.Unscoped)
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
			told, err = module.MarkSilenceTold(ctx, c.s, id, *read.SilentSince)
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
	paused := connections.Silence{Paused: true, WaitingUntil: c.clock.now().Add(time.Minute)}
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
