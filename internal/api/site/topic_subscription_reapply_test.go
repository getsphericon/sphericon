package site_test

import (
	"bytes"
	"context"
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
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/durationpb"

	"github.com/getsphericon/sphericon/config"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/site/resources"
	"github.com/getsphericon/sphericon/internal/app"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// madeSecretDesk is a Connection of the managed support desk with no reception form saved.
type madeSecretDesk struct {
	t          *testing.T
	env        *testhelper.TestEnv
	owner      *siteapi.Client
	desk       *integrationstest.ManagedSupportDesk
	clock      *testhelper.Clock
	connection siteapi.EntityID
}

func newMadeSecretDesk(t *testing.T, provider providerexec.Provider, desk *integrationstest.ManagedSupportDesk) *madeSecretDesk {
	t.Helper()
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, subscriptionExecution(t, provider, "embedded"), testhelper.WithClock(clock.Now))
	d := &madeSecretDesk{t: t, env: env, owner: env.SiteActor(t, fixtures.OwnerJohnEmail), desk: desk, clock: clock}
	// test writes: the account whose subscriptions are under test.
	row, err := d.owner.SiteConnectionsCreate(t.Context(), &siteapi.SiteCreateConnectionInput{
		Name: "Ticket notifications", ProviderID: integrationstest.SupportDeskProviderID,
		Authorization: siteapi.ConnectionSettings{"apiKey": "desk-key"},
	}, siteapi.SiteConnectionsCreateParams{WorkspaceID: acme()})
	require.NoError(t, err)
	d.connection = row.ID
	return d
}

func newPlainDesk(t *testing.T) *madeSecretDesk {
	t.Helper()
	desk := &integrationstest.ManagedSupportDesk{}
	return newMadeSecretDesk(t, desk.Provider(), desk)
}

func (d *madeSecretDesk) set(queue string) *siteapi.SiteTopicSubscription {
	d.t.Helper()
	// test writes: subscribing is the operation under test.
	result, err := d.owner.SiteConnectionsPutTopicSubscription(d.t.Context(),
		&siteapi.SiteTopicSubscriptionChange{Active: true, Parameters: siteapi.ConnectionSettings{"queue": queue}},
		siteapi.SiteConnectionsPutTopicSubscriptionParams{WorkspaceID: acme(), ConnectionID: d.connection, TopicID: "ticket-closed"})
	require.NoError(d.t, err)
	return result
}

func (d *madeSecretDesk) topic() siteapi.SiteTopicSubscription {
	d.t.Helper()
	topics, err := d.owner.SiteConnectionsListTopicSubscriptions(d.t.Context(),
		siteapi.SiteConnectionsListTopicSubscriptionsParams{WorkspaceID: acme(), ConnectionID: d.connection})
	require.NoError(d.t, err)
	return topics[0]
}

// deliver sends the closure to the address the desk holds, signed with secret, its own when empty.
func (d *madeSecretDesk) deliver(secret, id string) int {
	d.t.Helper()
	target, signed := d.desk.Registration("ticket-closed", id, "user:export-subject", "7")
	require.NotEmpty(d.t, target, "the desk holds a registration")
	if secret != "" {
		signed = integrationstest.SupportDeskClosure(secret, id, "user:export-subject", "7")
	}
	request := httptest.NewRequestWithContext(d.t.Context(), signed.GetMethod(), target, bytes.NewReader(signed.GetBody()))
	for _, header := range signed.GetHeaders() {
		for _, value := range header.GetValues() {
			request.Header.Add(header.GetName(), string(value))
		}
	}
	return d.env.Serve(request).Code
}

// reapply lets after pass and works the sweep of the due subscriptions.
func (d *madeSecretDesk) reapply(after time.Duration) {
	d.t.Helper()
	d.clock.Advance(after)
	d.env.EnqueueJob(d.t, jobs.SweepTopicSubscriptionsArgs{})
	d.env.PerformEnqueuedJobs(d.t, jobs.SweepTopicSubscriptionsArgs{}, jobs.ReapplyTopicSubscriptionArgs{})
}

// remove ends the registration at the service, behind the app's back.
func (d *madeSecretDesk) remove() {
	d.t.Helper()
	_, err := d.desk.SetTopicSubscription(context.Background(), &v1.TopicSubscriptionRequest{
		Account: &v1.Account{Id: "desk-42", Access: providerexec.ByCredentials(map[string]string{"apiKey": "desk-key"})},
		TopicId: "ticket-closed",
	})
	require.NoError(d.t, err)
}

func (d *madeSecretDesk) secret() string {
	return d.desk.Subscription("ticket-closed").GetVerificationSettings()["secret"]
}

func TestSiteASubscriptionMakesTheSecretThatVerifiesItsCallbacks(t *testing.T) {
	d := newPlainDesk(t)
	require.True(t, d.topic().CanActivate, "no form is asked for")

	require.Equal(t, siteapi.TopicSubscriptionStateActive, d.set("general").State)
	secret := d.secret()
	require.NotEmpty(t, secret)
	assert.Equal(t, http.StatusNoContent, d.deliver("", "ticket-1"))
	assert.Equal(t, http.StatusForbidden, d.deliver("another-secret", "ticket-2"))

	d.set("priority")
	assert.Equal(t, secret, d.secret(), "the made secret is passed back")

	// A secret the Member enters afterwards replaces the made one.
	_, err := d.owner.SiteConnectionsPutReception(t.Context(),
		&siteapi.SiteReceptionInput{Settings: siteapi.ConnectionSettings{"secret": "entered-secret"}, ConsentQuestions: siteapi.ConnectionSettings{}},
		siteapi.SiteConnectionsPutReceptionParams{WorkspaceID: acme(), ConnectionID: d.connection})
	require.NoError(t, err)
	assert.Equal(t, "entered-secret", d.secret())
	assert.Equal(t, http.StatusNoContent, d.deliver("", "ticket-3"))
}

// issueDesk makes its secret and then fails a later step of the first registration.
type issueDesk struct {
	*integrationstest.ManagedSupportDesk

	answered bool
}

func (d *issueDesk) Provider() providerexec.Provider {
	provider := d.ManagedSupportDesk.Provider()
	provider.Topics = d
	return provider
}

func (d *issueDesk) SetTopicSubscription(ctx context.Context, req *v1.TopicSubscriptionRequest) (*v1.TopicSubscriptionResponse, error) {
	response, err := d.ManagedSupportDesk.SetTopicSubscription(ctx, req)
	if err == nil && !d.answered {
		d.answered = true
		response.Issue = &v1.Issue{Kind: v1.IssueKind_ISSUE_KIND_SETUP_REQUIRED}
	}
	return response, err
}

func TestSiteASecretMadeBesideAnIssueIsKept(t *testing.T) {
	desk := &issueDesk{ManagedSupportDesk: &integrationstest.ManagedSupportDesk{}}
	d := newMadeSecretDesk(t, desk.Provider(), desk.ManagedSupportDesk)

	require.Equal(t, siteapi.TopicSubscriptionStateFailed, d.set("general").State)
	secret := d.secret()

	assert.Equal(t, http.StatusNoContent, d.deliver("", "ticket-1"))
	require.Equal(t, siteapi.TopicSubscriptionStateActive, d.set("general").State)
	assert.Equal(t, secret, d.secret())
}

// newAddressSecretDesk is a desk whose webhooks take a secret of the caller's own.
func newAddressSecretDesk(t *testing.T) *madeSecretDesk {
	t.Helper()
	desk := &integrationstest.ManagedSupportDesk{}
	provider := desk.Provider()
	provider.Manifest = proto.CloneOf(provider.Manifest)
	reception := provider.Manifest.GetDataSource().GetReceiveEvents()
	reception.AddressSecretSetting, reception.SettingsSchemaJson = "secret", ""
	return newMadeSecretDesk(t, provider, desk)
}

func TestSiteALostAnswerLosesNoSecretOfTheAddress(t *testing.T) {
	d := newAddressSecretDesk(t)
	d.desk.LoseNextSubscriptionResponse()

	d.set("general")
	secret := d.secret()
	require.NotEmpty(t, secret)
	assert.Equal(t, http.StatusNoContent, d.deliver("", "ticket-1"), "the desk registered it, and its answer was lost")

	d.set("priority")
	d.reapply(7 * time.Hour)
	assert.Equal(t, secret, d.secret(), "the secret stays as long as the address")
	assert.Equal(t, http.StatusNoContent, d.deliver("", "ticket-2"))
	assert.Equal(t, http.StatusForbidden, d.deliver("another-secret", "ticket-3"))
}

func TestSiteASubscriptionRemovedAtTheServiceComesBack(t *testing.T) {
	d := newPlainDesk(t)
	d.set("general")
	secret := d.secret()
	d.remove()

	d.reapply(time.Hour)
	require.Nil(t, d.desk.Subscription("ticket-closed"), "not due yet")
	d.reapply(6 * time.Hour)

	require.NotNil(t, d.desk.Subscription("ticket-closed"))
	assert.Equal(t, secret, d.secret())
	assert.Equal(t, siteapi.TopicSubscriptionStateActive, d.topic().State)
	assert.Equal(t, http.StatusNoContent, d.deliver("", "ticket-1"))

	// An answer the service never gave says nothing: the state stays and it is asked again sooner.
	d.desk.LoseNextSubscriptionResponse()
	d.reapply(7 * time.Hour)
	assert.Equal(t, siteapi.TopicSubscriptionStateActive, d.topic().State)
	d.remove()
	d.reapply(20 * time.Minute)
	assert.NotNil(t, d.desk.Subscription("ticket-closed"))
}

func TestSiteAPausedConnectionIsNotSubscribedAgain(t *testing.T) {
	d := newPlainDesk(t)
	d.set("general")
	d.remove()
	_, err := d.owner.SiteConnectionsPause(t.Context(), siteapi.SiteConnectionsPauseParams{WorkspaceID: acme(), ConnectionID: d.connection})
	require.NoError(t, err)

	d.reapply(7 * time.Hour)

	assert.Nil(t, d.desk.Subscription("ticket-closed"))
}

func TestSiteParametersChangedWhileTheServiceFailsAreAllToldToIt(t *testing.T) {
	d := newPlainDesk(t)
	previous := func() []string {
		return lo.Map(d.desk.Subscription("ticket-closed").GetPreviousParameters(), func(set *v1.TopicParameters, _ int) string {
			return set.GetValues()["queue"]
		})
	}

	d.set("general")
	assert.Empty(t, previous())
	d.desk.LoseNextSubscriptionResponse()
	require.Equal(t, siteapi.TopicSubscriptionStateFailed, d.set("priority").State)
	assert.Equal(t, []string{"general"}, previous())
	d.desk.LoseNextSubscriptionResponse()
	require.Equal(t, siteapi.TopicSubscriptionStateFailed, d.set("general").State)
	assert.Equal(t, []string{"general", "priority"}, previous())
	require.Equal(t, siteapi.TopicSubscriptionStateActive, d.set("priority").State)
	assert.Equal(t, []string{"general", "priority"}, previous())

	d.set("general")
	assert.Equal(t, []string{"priority"}, previous(), "a success starts the list anew")
}

// movedDesk is the desk whose credential, once moved, answers for desk-43 unless a check names the
// account.
type movedDesk struct {
	*integrationstest.ManagedSupportDesk

	moved bool
}

func (d *movedDesk) Provider() providerexec.Provider {
	provider := d.ManagedSupportDesk.Provider()
	provider.Connection = d
	return provider
}

func (d *movedDesk) CheckConnection(ctx context.Context, req *v1.CheckConnectionRequest) (*v1.CheckConnectionResponse, error) {
	if d.moved && req.GetAccount().GetId() == "" {
		return &v1.CheckConnectionResponse{Access: v1.CheckState_CHECK_STATE_AVAILABLE, AccountId: "desk-43"}, nil
	}
	return d.ManagedSupportDesk.CheckConnection(ctx, req)
}

func TestSiteACheckOfAConnectionNamesTheAccountItIsBoundTo(t *testing.T) {
	desk := &movedDesk{ManagedSupportDesk: &integrationstest.ManagedSupportDesk{}}
	d := newMadeSecretDesk(t, desk.Provider(), desk.ManagedSupportDesk)
	desk.moved = true

	report, err := d.owner.SiteConnectionsCheck(t.Context(), siteapi.SiteConnectionsCheckParams{WorkspaceID: acme(), ConnectionID: d.connection})
	require.NoError(t, err)
	assert.Equal(t, siteapi.ConnectionCheckStateAvailable, report.Access)
	require.Equal(t, siteapi.TopicSubscriptionStateActive, d.set("general").State)
	d.remove()
	d.reapply(7 * time.Hour)
	assert.Equal(t, "desk-42", d.desk.Subscription("ticket-closed").GetAccount().GetId())

	// A new authorization of the Connection is checked for the same account.
	_, err = d.owner.SiteConnectionsUpdate(t.Context(), &siteapi.SiteUpdateConnectionInput{
		Name: "Ticket notifications", Authorization: siteapi.NewOptConnectionSettings(siteapi.ConnectionSettings{"apiKey": "desk-key"}),
	}, siteapi.SiteConnectionsUpdateParams{WorkspaceID: acme(), ConnectionID: d.connection})
	require.NoError(t, err)
}

// The operator's rotation re-encrypts the made secrets too, so the old key can be retired.
func TestSiteAMadeSecretVerifiesAfterAKeyRotation(t *testing.T) {
	database := testhelper.RealDBURL(t)
	desk := &integrationstest.ManagedSupportDesk{}
	before := testhelper.Setup(t, subscriptionExecution(t, desk.Provider(), "embedded"), testhelper.CommittedOn(database))
	d := &madeSecretDesk{t: t, env: before, owner: before.SiteActor(t, fixtures.OwnerJohnEmail), desk: desk}
	// test writes: an account with a subscription whose secret the desk makes.
	row, err := d.owner.SiteConnectionsCreate(t.Context(), &siteapi.SiteCreateConnectionInput{
		Name: "Ticket notifications", ProviderID: integrationstest.SupportDeskProviderID,
		Authorization: siteapi.ConnectionSettings{"apiKey": "desk-key"},
	}, siteapi.SiteConnectionsCreateParams{WorkspaceID: acme()})
	require.NoError(t, err)
	d.connection = row.ID
	d.set("general")

	cfg, err := config.Load(config.EnvTest)
	require.NoError(t, err)
	rotated, err := secrets.Rotate(cfg.EncryptionKey)
	require.NoError(t, err)
	cipher, err := secrets.NewCipher(rotated)
	require.NoError(t, err)
	_, err = cipher.Reencrypt(t.Context(), app.SecretSweeps(before.DB, before.Unscoped)...)
	require.NoError(t, err)
	retired, err := secrets.Retire(rotated)
	require.NoError(t, err)

	d.env = testhelper.Setup(t, subscriptionExecution(t, desk.Provider(), "embedded"), testhelper.CommittedOn(database),
		testhelper.WithConfig(func(cfg *config.Config) { cfg.EncryptionKey = retired }))
	assert.Equal(t, http.StatusNoContent, d.deliver("", "ticket-1"))
}

// scriptedDesk answers a change of a subscription by script, when one is set, in place of the desk.
type scriptedDesk struct {
	*integrationstest.ManagedSupportDesk

	// checkIssue, when set, is why the desk does not say anything of the account.
	checkIssue *v1.Issue

	next func(context.Context, *v1.TopicSubscriptionRequest) (*v1.TopicSubscriptionResponse, error)
}

func (d *scriptedDesk) Provider() providerexec.Provider {
	provider := d.ManagedSupportDesk.Provider()
	provider.Connection, provider.Topics = d, d
	return provider
}

func (d *scriptedDesk) SetTopicSubscription(ctx context.Context, req *v1.TopicSubscriptionRequest) (*v1.TopicSubscriptionResponse, error) {
	if next := d.next; next != nil {
		d.next = nil
		return next(ctx, req)
	}
	return d.ManagedSupportDesk.SetTopicSubscription(ctx, req)
}

func (d *scriptedDesk) CheckConnection(ctx context.Context, req *v1.CheckConnectionRequest) (*v1.CheckConnectionResponse, error) {
	if d.checkIssue != nil {
		return &v1.CheckConnectionResponse{Issue: d.checkIssue}, nil
	}
	return d.ManagedSupportDesk.CheckConnection(ctx, req)
}

func newScriptedDesk(t *testing.T) (*madeSecretDesk, *scriptedDesk) {
	t.Helper()
	desk := &scriptedDesk{ManagedSupportDesk: &integrationstest.ManagedSupportDesk{}}
	return newMadeSecretDesk(t, desk.Provider(), desk.ManagedSupportDesk), desk
}

func answering(issue *v1.Issue) func(context.Context, *v1.TopicSubscriptionRequest) (*v1.TopicSubscriptionResponse, error) {
	return func(context.Context, *v1.TopicSubscriptionRequest) (*v1.TopicSubscriptionResponse, error) {
		return &v1.TopicSubscriptionResponse{Issue: issue}, nil
	}
}

// reapplyNow applies the subscription again outside a job, so that the desk can call the app back
// while it is asked.
func (d *madeSecretDesk) reapplyNow() {
	d.t.Helper()
	d.clock.Advance(7 * time.Hour)
	// test writes: the re-apply is the operation under test.
	require.NoError(d.t, testhelper.Module[*connections.Module](d.env).ReapplyTopicSubscription(
		d.t.Context(), d.env.DB.Scoped(fixtures.AcmeID), resources.EntityKey(d.connection), "ticket-closed"))
}

// needsAttention is whether the desk's one Connection is counted as needing the Member.
func (d *madeSecretDesk) needsAttention() bool {
	d.t.Helper()
	rows, err := d.owner.SiteDataSourcesList(d.t.Context(), siteapi.SiteDataSourcesListParams{WorkspaceID: acme()})
	require.NoError(d.t, err)
	source, found := lo.Find(rows, func(row siteapi.SiteDataSourceSummary) bool {
		return row.ProviderID == integrationstest.SupportDeskProviderID
	})
	require.True(d.t, found, "the desk is no Data source")
	require.EqualValues(d.t, 1, source.ConnectionCount)
	return source.AttentionCount == 1
}

func TestSiteARefusedReapplyFailsTheSubscriptionAndNeedsAttention(t *testing.T) {
	d, desk := newScriptedDesk(t)
	d.set("general")

	desk.next = func(ctx context.Context, req *v1.TopicSubscriptionRequest) (*v1.TopicSubscriptionResponse, error) {
		//nolint:contextcheck // the helpers of the harness take the test's context
		assert.False(t, d.needsAttention(), "a subscription asked again is still in effect")
		return desk.ManagedSupportDesk.SetTopicSubscription(ctx, req)
	}
	d.reapplyNow()
	assert.False(t, d.needsAttention())

	desk.next = answering(&v1.Issue{Kind: v1.IssueKind_ISSUE_KIND_PERMISSION_DENIED})
	d.reapply(7 * time.Hour)

	topic := d.topic()
	assert.Equal(t, siteapi.TopicSubscriptionStateFailed, topic.State)
	assert.Equal(t, siteapi.ConnectionCheckIssuePermissionDenied, topic.Issue.Value)
	assert.True(t, d.needsAttention())
}

func TestSiteAThrottledReapplyWaitsForTheRetry(t *testing.T) {
	d, desk := newScriptedDesk(t)
	d.set("general")
	d.remove()

	desk.next = answering(&v1.Issue{Kind: v1.IssueKind_ISSUE_KIND_THROTTLED})
	d.reapply(7 * time.Hour)
	assert.Equal(t, siteapi.TopicSubscriptionStateActive, d.topic().State)
	d.reapply(time.Minute)
	assert.Nil(t, d.desk.Subscription("ticket-closed"), "not asked again so soon")
	d.reapply(15 * time.Minute)

	assert.NotNil(t, d.desk.Subscription("ticket-closed"))
}

func TestSiteARefusedCheckLeavesTheSubscriptionAndIsAskedAgainSoon(t *testing.T) {
	d, desk := newScriptedDesk(t)
	d.set("general")
	d.remove()

	desk.checkIssue = &v1.Issue{Kind: v1.IssueKind_ISSUE_KIND_REQUEST_REFUSED}
	d.reapply(7 * time.Hour)
	assert.Equal(t, siteapi.TopicSubscriptionStateActive, d.topic().State)
	desk.checkIssue = nil
	d.reapply(16 * time.Minute)

	assert.NotNil(t, d.desk.Subscription("ticket-closed"))
}

func TestSiteAThrottledChangeWaitsAsLongAsTheServiceAsks(t *testing.T) {
	d, desk := newScriptedDesk(t)
	d.set("general")
	desk.next = answering(&v1.Issue{Kind: v1.IssueKind_ISSUE_KIND_THROTTLED, RetryAfter: durationpb.New(time.Hour)})
	require.Equal(t, siteapi.TopicSubscriptionStateFailed, d.set("priority").State)

	d.reapply(16 * time.Minute)
	assert.Equal(t, siteapi.TopicSubscriptionStateFailed, d.topic().State, "not asked before the wait is over")
	d.reapply(time.Hour)

	assert.Equal(t, siteapi.TopicSubscriptionStateActive, d.topic().State)
}

func TestSiteAThrottledReapplyWaitsAsLongAsTheServiceAsks(t *testing.T) {
	d, desk := newScriptedDesk(t)
	d.set("general")
	d.remove()

	desk.next = answering(&v1.Issue{Kind: v1.IssueKind_ISSUE_KIND_THROTTLED, RetryAfter: durationpb.New(time.Hour)})
	d.reapply(7 * time.Hour)
	d.reapply(15 * time.Minute)
	assert.Nil(t, d.desk.Subscription("ticket-closed"), "not asked before the wait is over")
	d.reapply(time.Hour)

	assert.NotNil(t, d.desk.Subscription("ticket-closed"))
}

// The removal reached the service and its answer was lost.
func TestSiteATopicSwitchedOffStaysOff(t *testing.T) {
	d := newPlainDesk(t)
	d.set("general")
	d.desk.LoseNextSubscriptionResponse()
	// test writes: switching the topic off is the operation under test.
	result, err := d.owner.SiteConnectionsPutTopicSubscription(t.Context(), &siteapi.SiteTopicSubscriptionChange{Parameters: siteapi.ConnectionSettings{}},
		siteapi.SiteConnectionsPutTopicSubscriptionParams{WorkspaceID: acme(), ConnectionID: d.connection, TopicID: "ticket-closed"})
	require.NoError(t, err)
	require.Equal(t, siteapi.TopicSubscriptionStateFailed, result.State)

	d.reapply(7 * time.Hour)

	assert.Nil(t, d.desk.Subscription("ticket-closed"))
}

func TestSiteALateAnswerToAReapplyLeavesTheLaterChange(t *testing.T) {
	d, desk := newScriptedDesk(t)
	d.set("general")

	desk.next = func(context.Context, *v1.TopicSubscriptionRequest) (*v1.TopicSubscriptionResponse, error) {
		d.clock.Advance(2 * time.Minute)
		d.set("priority") //nolint:contextcheck // the helpers of the harness take the test's context
		return &v1.TopicSubscriptionResponse{Issue: &v1.Issue{Kind: v1.IssueKind_ISSUE_KIND_PERMISSION_DENIED}}, nil
	}
	d.reapplyNow()

	topic := d.topic()
	assert.Equal(t, siteapi.TopicSubscriptionStateActive, topic.State)
	assert.Equal(t, "priority", topic.Parameters["queue"])
}

// A process that stopped while the desk was asked leaves the change unanswered: asking for what the
// subscription already holds changes nothing.
func TestSiteAskingForTheSameAfterAStoppedReapplyAsksNothing(t *testing.T) {
	d, desk := newScriptedDesk(t)
	d.set("general")
	desk.next = func(context.Context, *v1.TopicSubscriptionRequest) (*v1.TopicSubscriptionResponse, error) {
		panic("the process stopped")
	}
	assert.Panics(t, d.reapplyNow)
	d.clock.Advance(2 * time.Minute)
	d.remove()

	assert.Equal(t, siteapi.TopicSubscriptionStateActive, d.set("general").State)

	assert.Nil(t, d.desk.Subscription("ticket-closed"))
}

func TestSiteAChangeTheServiceDidNotAnswerIsAppliedAgainSoon(t *testing.T) {
	d := newPlainDesk(t)
	d.set("general")
	d.desk.LoseNextSubscriptionResponse()
	require.Equal(t, siteapi.TopicSubscriptionStateFailed, d.set("priority").State)

	d.reapply(16 * time.Minute)

	assert.Equal(t, siteapi.TopicSubscriptionStateActive, d.topic().State)
}

// The subscription whose last change failed still receives, so a new secret reaches it too.
func TestSiteANewSecretReachesASubscriptionWhoseChangeFailed(t *testing.T) {
	d := newPlainDesk(t)
	d.set("general")
	d.desk.LoseNextSubscriptionResponse()
	require.Equal(t, siteapi.TopicSubscriptionStateFailed, d.set("priority").State)

	_, err := d.owner.SiteConnectionsPutReception(t.Context(),
		&siteapi.SiteReceptionInput{Settings: siteapi.ConnectionSettings{"secret": "entered-secret"}, ConsentQuestions: siteapi.ConnectionSettings{}},
		siteapi.SiteConnectionsPutReceptionParams{WorkspaceID: acme(), ConnectionID: d.connection})
	require.NoError(t, err)

	assert.Equal(t, "entered-secret", d.secret())
	assert.Equal(t, siteapi.TopicSubscriptionStateActive, d.topic().State)
	assert.Equal(t, http.StatusNoContent, d.deliver("", "ticket-1"))
}
