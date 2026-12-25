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
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/app"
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
	return newMadeSecretDesk(t, desk, desk)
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
		AccountId: "desk-42", Credentials: map[string]string{"apiKey": "desk-key"}, TopicId: "ticket-closed",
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

func (d *issueDesk) SetTopicSubscription(ctx context.Context, req *v1.TopicSubscriptionRequest) (*v1.TopicSubscriptionResponse, error) {
	response, err := d.ManagedSupportDesk.SetTopicSubscription(ctx, req)
	if err == nil && !d.answered {
		d.answered = true
		response.Issue = v1.CheckIssue_CHECK_ISSUE_SETUP_REQUIRED
	}
	return response, err
}

func TestSiteASecretMadeBesideAnIssueIsKept(t *testing.T) {
	desk := &issueDesk{ManagedSupportDesk: &integrationstest.ManagedSupportDesk{}}
	d := newMadeSecretDesk(t, desk, desk.ManagedSupportDesk)

	require.Equal(t, siteapi.TopicSubscriptionStateFailed, d.set("general").State)
	secret := d.secret()

	assert.Equal(t, http.StatusNoContent, d.deliver("", "ticket-1"))
	require.Equal(t, siteapi.TopicSubscriptionStateActive, d.set("general").State)
	assert.Equal(t, secret, d.secret())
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
		var queues []string
		for _, set := range d.desk.Subscription("ticket-closed").GetPreviousParameters() {
			queues = append(queues, set.GetValues()["queue"])
		}
		return queues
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

func (d *movedDesk) CheckConnection(ctx context.Context, req *v1.CheckConnectionRequest) (*v1.CheckConnectionResponse, error) {
	if d.moved && req.GetAccountId() == "" {
		return &v1.CheckConnectionResponse{Access: v1.CheckState_CHECK_STATE_AVAILABLE, AccountId: "desk-43"}, nil
	}
	return d.ManagedSupportDesk.CheckConnection(ctx, req)
}

func TestSiteACheckOfAConnectionNamesTheAccountItIsBoundTo(t *testing.T) {
	desk := &movedDesk{ManagedSupportDesk: &integrationstest.ManagedSupportDesk{}}
	d := newMadeSecretDesk(t, desk, desk.ManagedSupportDesk)
	desk.moved = true

	report, err := d.owner.SiteConnectionsCheck(t.Context(), siteapi.SiteConnectionsCheckParams{WorkspaceID: acme(), ConnectionID: d.connection})
	require.NoError(t, err)
	assert.Equal(t, siteapi.ConnectionCheckStateAvailable, report.Access)
	require.Equal(t, siteapi.TopicSubscriptionStateActive, d.set("general").State)
	d.remove()
	d.reapply(7 * time.Hour)
	assert.Equal(t, "desk-42", d.desk.Subscription("ticket-closed").GetAccountId())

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
	before := testhelper.Setup(t, subscriptionExecution(t, desk, "embedded"), testhelper.CommittedOn(database))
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

	d.env = testhelper.Setup(t, subscriptionExecution(t, desk, "embedded"), testhelper.CommittedOn(database),
		testhelper.WithConfig(func(cfg *config.Config) { cfg.EncryptionKey = retired }))
	assert.Equal(t, http.StatusNoContent, d.deliver("", "ticket-1"))
}
