package site_test

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	providerexec "github.com/getsphericon/integrations"
	integrationexecutor "github.com/getsphericon/integrations/executor"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connectiontopicsubscription"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/topicstate"
)

// topicDeskProvider is the Provider of the Connections of the Workspace TopicDesk.
const topicDeskProvider = "fixture-topic-desk"

// topicDesk is the support desk under topicDeskProvider. It keeps what it was asked, and takes the
// answer of its next call from the test.
type topicDesk struct {
	*integrationstest.ManagedSupportDesk

	// key is the one API key the desk takes.
	key string
	// signsByKey makes the desk return its API key as the secret its deliveries are signed with.
	signsByKey bool
	// takesAddressSecret makes the desk take the secret of an address from the app.
	takesAddressSecret bool
	// moved makes the credential answer for another account unless a check names one.
	moved bool

	// checkIssue and issue are what the next check and the next change of a subscription answer;
	// whileChecked and whileAsked run before that answer.
	checkIssue, issue        *v1.Issue
	whileChecked, whileAsked func()

	asked []*v1.TopicSubscriptionRequest
}

func newTopicDesk() *topicDesk {
	return &topicDesk{ManagedSupportDesk: &integrationstest.ManagedSupportDesk{}, key: "desk-key"}
}

func (d *topicDesk) Provider() providerexec.Provider {
	provider := d.ManagedSupportDesk.Provider()
	provider.Manifest = topicDeskManifest(provider.Manifest)
	if d.takesAddressSecret {
		reception := provider.Manifest.GetDataSource().GetReceiveEvents()
		reception.AddressSecretSetting, reception.SettingsSchemaJson = "secret", ""
	}
	provider.Connection, provider.Topics = d, d
	return provider
}

// deskTopic starts the ids of the topics at the support desk, which topicDeskManifest leaves out.
const deskTopic = "ticket-"

// topicDeskManifest is the manifest of the support desk as TopicDesk's Provider declares it. Its topics have ids
// of their own, so that a test that looks for a topic of the support desk finds none of TopicDesk's.
func topicDeskManifest(manifest *v1.ProviderManifest) *v1.ProviderManifest {
	out := proto.CloneOf(manifest)
	out.ProviderId = topicDeskProvider
	for _, topic := range out.GetDataSource().GetSubscriptionTopics() {
		topic.Id = strings.TrimPrefix(topic.GetId(), deskTopic)
	}
	return out
}

// admitted is the account as the embedded desk takes it, with no credentials for a key that is not the
// current one.
func (d *topicDesk) admitted(account *v1.Account) *v1.Account {
	out := proto.CloneOf(account)
	var credentials map[string]string
	if account.GetCredentials().GetValues()["apiKey"] == d.key {
		credentials = map[string]string{"apiKey": "desk-key"}
	}
	out.Access = providerexec.ByCredentials(credentials)
	return out
}

func (d *topicDesk) CheckConnection(ctx context.Context, req *v1.CheckConnectionRequest) (*v1.CheckConnectionResponse, error) {
	issue, meanwhile := d.checkIssue, d.whileChecked
	d.checkIssue, d.whileChecked = nil, nil
	if meanwhile != nil {
		meanwhile()
	}
	if issue != nil {
		return &v1.CheckConnectionResponse{Issue: issue}, nil
	}
	if d.moved && req.GetAccount().GetId() == "" {
		return &v1.CheckConnectionResponse{Access: v1.CheckState_CHECK_STATE_AVAILABLE, AccountId: "desk-43"}, nil
	}
	asked := proto.CloneOf(req)
	asked.Account = d.admitted(req.GetAccount())
	response, err := d.ManagedSupportDesk.CheckConnection(ctx, asked)
	for _, topic := range response.GetSubscriptionTopics() {
		topic.Id = strings.TrimPrefix(topic.GetId(), deskTopic)
	}
	return response, err
}

func (d *topicDesk) SetTopicSubscription(ctx context.Context, req *v1.TopicSubscriptionRequest) (*v1.TopicSubscriptionResponse, error) {
	d.asked = append(d.asked, proto.CloneOf(req))
	issue, meanwhile := d.issue, d.whileAsked
	d.issue, d.whileAsked = nil, nil
	asked := proto.CloneOf(req)
	asked.Account, asked.TopicId = d.admitted(req.GetAccount()), deskTopic+req.GetTopicId()
	response, err := d.ManagedSupportDesk.SetTopicSubscription(ctx, asked)
	if err == nil && d.signsByKey {
		response.VerificationSettings = map[string]string{"secret": req.GetAccount().GetCredentials().GetValues()["apiKey"]}
	}
	if err == nil && issue != nil {
		response.Issue = issue
	}
	if meanwhile != nil {
		meanwhile()
	}
	return response, err
}

// toldQueues are, of each change the desk was asked for, the queues it was told the subscription may still hold.
func (d *topicDesk) toldQueues() [][]string {
	return lo.Map(d.asked, func(req *v1.TopicSubscriptionRequest, _ int) []string {
		return lo.Map(req.GetPreviousParameters(), func(set *v1.TopicParameters, _ int) string { return set.GetValues()["queue"] })
	})
}

func setupTopicDesk(t *testing.T, desk *topicDesk, opts ...testhelper.Option) *testhelper.TestEnv {
	t.Helper()
	return testhelper.SetupAtFixturesNow(t, append([]testhelper.Option{testhelper.WithEmbeddedProvider(desk.Provider())}, opts...)...)
}

// closedTopicOf names the closed-ticket subscription of a Connection of TopicDesk.
func closedTopicOf(connectionID int64) siteapi.SiteConnectionsPutTopicSubscriptionParams {
	return siteapi.SiteConnectionsPutTopicSubscriptionParams{
		WorkspaceID: eid(fixtures.TopicDeskID), ConnectionID: eid(connectionID), TopicID: "closed",
	}
}

func storedTopic(t *testing.T, env *testhelper.TestEnv, connectionID int64, topic string) *ent.ConnectionTopicSubscription {
	t.Helper()
	row, err := env.Unscoped.ConnectionTopicSubscription.Query().Where(
		connectiontopicsubscription.ConnectionID(connectionID), connectiontopicsubscription.TopicID(topic),
	).Only(t.Context())
	require.NoError(t, err)
	return row
}

// topicSecretOf is the secret the app keeps for the address of the subscription.
func topicSecretOf(t *testing.T, env *testhelper.TestEnv, row *ent.ConnectionTopicSubscription) string {
	t.Helper()
	settings, err := secrets.OpenJSON[map[string]string](env.Cipher, row.VerificationSettingsEncrypted)
	require.NoError(t, err)
	return settings["secret"]
}

// topicDeskAddress is where the addresses of TopicDesk's subscriptions start: a key follows.
const topicDeskAddress = "https://app.example.com/hooks/connections/"

// topicDeskSecret is the secret the service made for the closed-ticket subscriptions of TopicDesk.
const topicDeskSecret = "madeSecretOfTheService01"

// topicDeskRequest is the signed callback as the desk sends it to address.
func topicDeskRequest(ctx context.Context, address string, signed *v1.VerifyCallbackRequest) *http.Request {
	request := httptest.NewRequestWithContext(ctx, signed.GetMethod(), address, bytes.NewReader(signed.GetBody()))
	for _, header := range signed.GetHeaders() {
		for _, value := range header.GetValues() {
			request.Header.Add(header.GetName(), string(value))
		}
	}
	return request
}

// Changes of one subscription reach the desk one at a time.
func TestSiteATopicSubscriptionIsNotChangedWhileAnotherChangeIsInFlight(t *testing.T) {
	desk := newTopicDesk()
	env := setupTopicDesk(t, desk)
	ivy := env.SiteActor(t, fixtures.TopicDeskOwnerEmail)
	params := closedTopicOf(fixtures.ConnectionTopicDeskChangingID)
	form := &siteapi.SiteTopicSubscriptionChange{Active: false, Parameters: siteapi.ConnectionSettings{}}

	// test writes: the change of the subscription is the operation under test.
	_, err := ivy.SiteConnectionsPutTopicSubscription(t.Context(), form, params)

	refused := testhelper.SiteRefusal(t, err, http.StatusConflict)
	message := testhelper.SiteMessage(refused)
	assert.Equal(t, "Another change of this subscription is still in progress. Try again in a minute.", message)
	assert.Empty(t, desk.asked)
	kept := storedTopic(t, env, fixtures.ConnectionTopicDeskChangingID, "closed")
	assert.True(t, kept.DesiredActive)
	assert.Equal(t, "fixture-changing", kept.Operation)
}

// A change whose process stopped before the answer blocks the subscription for the lease only.
func TestSiteATopicSubscriptionChangeTakesOverALapsedOne(t *testing.T) {
	desk := newTopicDesk()
	env := setupTopicDesk(t, desk)
	ivy := env.SiteActor(t, fixtures.TopicDeskOwnerEmail)
	params := closedTopicOf(fixtures.ConnectionTopicDeskStoppedID)
	form := fakeTopicSubscriptionForm(gofakeit.New(1))
	form.Parameters["queue"] = "priority"

	// test writes: the change of the subscription is the operation under test.
	changed, err := ivy.SiteConnectionsPutTopicSubscription(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.TopicSubscriptionStateActive, changed.State)
	assert.Equal(t, siteapi.ConnectionSettings{"queue": "priority"}, changed.Parameters)
	told := desk.toldQueues()
	assert.Equal(t, [][]string{{"general"}}, told)
}

// A Member who leaves the page while the desk is asked leaves no subscription in progress behind.
func TestSiteAnAbandonedTopicSubscriptionRequestIsSettled(t *testing.T) {
	desk := newTopicDesk()
	env := setupTopicDesk(t, desk, testhelper.Committed())
	ivy := env.SiteActor(t, fixtures.TopicDeskOwnerEmail)
	params := closedTopicOf(fixtures.ConnectionTopicDeskFreshID)
	form := fakeTopicSubscriptionForm(gofakeit.New(1))
	ctx, leave := context.WithCancel(t.Context())
	desk.whileAsked = leave

	// test writes: the change of the subscription is the operation under test.
	_, err := ivy.SiteConnectionsPutTopicSubscription(ctx, form, params)

	t.Logf("the abandoned request ended with: %v", err)
	require.Eventually(t, func() bool {
		return storedTopic(t, env, fixtures.ConnectionTopicDeskFreshID, "closed").SubscriptionState != topicstate.Pending
	}, 10*time.Second, 50*time.Millisecond)
	settled := storedTopic(t, env, fixtures.ConnectionTopicDeskFreshID, "closed")
	assert.Nil(t, settled.LeaseEndsAt)
	assert.Empty(t, settled.Operation)
}

// heldAnswer is an answer a service keeps back: arrived closes once it is asked, and the answer leaves once
// released is closed (connection_oauth_lease_test.go).
type heldAnswer struct {
	arrived, released chan struct{}
}

// subscriptionReceptionSecret signs the deliveries of a desk whose secret a Member entered
// (dropped_function_test.go).
const subscriptionReceptionSecret = "desk-secret"

// subscriptionDesk is one account of the support desk in Acme, ready to subscribe its topics, for the
// tests of a release that reads settings it does not know.
type subscriptionDesk struct {
	t          *testing.T
	env        *testhelper.TestEnv
	owner      *siteapi.Client
	desk       *integrationstest.ManagedSupportDesk
	connection siteapi.EntityID
}

func newSubscriptionDesk(t *testing.T, mode string, opts ...testhelper.Option) *subscriptionDesk {
	t.Helper()
	desk := &integrationstest.ManagedSupportDesk{}
	env := testhelper.Setup(t, append([]testhelper.Option{managedSupportDeskExecution(t, desk, mode)}, opts...)...)
	d := &subscriptionDesk{t: t, env: env, owner: env.SiteActor(t, fixtures.OwnerJohnEmail), desk: desk}
	// test writes: an account of the desk with reception configured is what the subscriptions need.
	row, err := d.owner.SiteConnectionsCreate(t.Context(), &siteapi.SiteCreateConnectionInput{
		Name: "Ticket notifications", ProviderID: integrationstest.SupportDeskProviderID,
		Authorization: siteapi.ConnectionSettings{"apiKey": "desk-key"},
	}, siteapi.SiteConnectionsCreateParams{WorkspaceID: acme()})
	require.NoError(t, err)
	d.connection = row.ID
	return d
}

func (d *subscriptionDesk) subscribe(topic string) {
	d.t.Helper()
	// test writes: a subscription in effect is what the settings under test belong to.
	result, err := d.owner.SiteConnectionsPutTopicSubscription(d.t.Context(),
		&siteapi.SiteTopicSubscriptionChange{Active: true, Parameters: siteapi.ConnectionSettings{"queue": "general"}},
		siteapi.SiteConnectionsPutTopicSubscriptionParams{WorkspaceID: acme(), ConnectionID: d.connection, TopicID: topic})
	require.NoError(d.t, err)
	require.Equal(d.t, siteapi.TopicSubscriptionStateActive, result.State)
}

func managedSupportDeskExecution(t *testing.T, provider *integrationstest.ManagedSupportDesk, mode string) testhelper.Option {
	t.Helper()
	if mode == "remote" {
		return testhelper.ConfiguredProviderExecution(t, provider.Provider())
	}
	registry := integrationexecutor.NewRegistry()
	require.NoError(t, registry.Register(provider.Provider()))
	return testhelper.WithProviderExecutor(registry)
}
