package site_test

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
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
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// heldDesk is the support desk that can keep back its answer about one topic.
type heldDesk struct {
	*integrationstest.ManagedSupportDesk

	held atomic.Pointer[heldAnswer]
}

type heldAnswer struct {
	topic             string
	arrived, released chan struct{}
}

// holdNext keeps back the answer of the next change of topic: arrived closes once the desk has done
// it, and the answer leaves once released is closed.
func (d *heldDesk) holdNext(topic string) *heldAnswer {
	answer := &heldAnswer{topic: topic, arrived: make(chan struct{}), released: make(chan struct{})}
	d.held.Store(answer)
	return answer
}

func (d *heldDesk) SetTopicSubscription(ctx context.Context, req *v1.TopicSubscriptionRequest) (*v1.TopicSubscriptionResponse, error) {
	response, err := d.ManagedSupportDesk.SetTopicSubscription(ctx, req)
	if answer := d.held.Load(); answer != nil && answer.topic == req.GetTopicId() && d.held.CompareAndSwap(answer, nil) {
		close(answer.arrived)
		<-answer.released
	}
	return response, err
}

// subscriptionDesk is one account of the support desk, ready to subscribe its topics, on a database
// whose transactions meet.
type subscriptionDesk struct {
	t          *testing.T
	env        *testhelper.TestEnv
	owner      *siteapi.Client
	desk       *heldDesk
	connection siteapi.EntityID
}

const subscriptionReceptionSecret = "desk-secret"

func newSubscriptionDesk(t *testing.T, mode string, opts ...testhelper.Option) *subscriptionDesk {
	t.Helper()
	desk := &heldDesk{ManagedSupportDesk: &integrationstest.ManagedSupportDesk{}}
	execution := subscriptionExecution(t, desk, mode)
	env := testhelper.Setup(t, append([]testhelper.Option{execution}, opts...)...)
	d := &subscriptionDesk{t: t, env: env, owner: env.SiteActor(t, fixtures.OwnerJohnEmail), desk: desk}
	// test writes: an account of the desk with reception configured is what the subscriptions need.
	row, err := d.owner.SiteConnectionsCreate(t.Context(), &siteapi.SiteCreateConnectionInput{
		Name: "Ticket notifications", ProviderID: integrationstest.SupportDeskProviderID,
		Authorization: siteapi.ConnectionSettings{"apiKey": "desk-key"},
	}, siteapi.SiteConnectionsCreateParams{WorkspaceID: acme()})
	require.NoError(t, err)
	d.connection = row.ID
	// test writes: subscribing asks for the reception's verification settings.
	_, err = d.owner.SiteConnectionsPutReception(t.Context(),
		&siteapi.SiteReceptionInput{Settings: siteapi.ConnectionSettings{"secret": subscriptionReceptionSecret}, ConsentQuestions: siteapi.ConnectionSettings{}},
		siteapi.SiteConnectionsPutReceptionParams{WorkspaceID: acme(), ConnectionID: row.ID})
	require.NoError(t, err)
	return d
}

func subscriptionExecution(t *testing.T, adapter providerexec.Provider, mode string) testhelper.Option {
	t.Helper()
	if mode == "remote" {
		return configuredProviderExecution(t, adapter)
	}
	registry := providerexec.NewRegistry()
	require.NoError(t, registry.Register(adapter))
	return testhelper.WithProviderExecutor(registry)
}

func (d *subscriptionDesk) set(ctx context.Context, topic string, active bool) (*siteapi.SiteTopicSubscription, error) {
	parameters := siteapi.ConnectionSettings{}
	if active && topic == "ticket-closed" {
		parameters["queue"] = "general"
	}
	// test writes: changing a subscription is the operation under test.
	return d.owner.SiteConnectionsPutTopicSubscription(ctx, &siteapi.SiteTopicSubscriptionChange{Active: active, Parameters: parameters},
		siteapi.SiteConnectionsPutTopicSubscriptionParams{WorkspaceID: acme(), ConnectionID: d.connection, TopicID: topic})
}

func (d *subscriptionDesk) subscribe(topic string) {
	d.t.Helper()
	result, err := d.set(d.t.Context(), topic, true)
	require.NoError(d.t, err)
	require.Equal(d.t, siteapi.TopicSubscriptionStateActive, result.State)
}

func (d *subscriptionDesk) states() map[string]siteapi.TopicSubscriptionState {
	d.t.Helper()
	topics, err := d.owner.SiteConnectionsListTopicSubscriptions(d.t.Context(),
		siteapi.SiteConnectionsListTopicSubscriptionsParams{WorkspaceID: acme(), ConnectionID: d.connection})
	require.NoError(d.t, err)
	states := make(map[string]siteapi.TopicSubscriptionState, len(topics))
	for _, topic := range topics {
		states[topic.ID] = topic.State
	}
	return states
}

// delivery is a signed delivery of the topic to the address the desk registered for it, as env answers it.
func (d *subscriptionDesk) delivery(env *testhelper.TestEnv, topic, id string) int {
	d.t.Helper()
	target, signed := d.desk.Registration(topic, id, "user:export-subject", "7")
	require.NotEmpty(d.t, target, "the desk holds a registration of %s", topic)
	request := httptest.NewRequestWithContext(d.t.Context(), signed.GetMethod(), target, bytes.NewReader(signed.GetBody()))
	for _, header := range signed.GetHeaders() {
		for _, value := range header.GetValues() {
			request.Header.Add(header.GetName(), string(value))
		}
	}
	return env.Serve(request).Code
}

// overlap changes the held topic in the background, runs during while the desk's answer to it is
// kept back, then lets the answer go and returns what the held change got.
func (d *subscriptionDesk) overlap(topic string, active bool, during func(release func())) *siteapi.SiteTopicSubscription {
	d.t.Helper()
	answer := d.desk.holdNext(topic)
	type outcome struct {
		item *siteapi.SiteTopicSubscription
		err  error
	}
	done := make(chan outcome, 1)
	go func() {
		item, err := d.set(d.t.Context(), topic, active)
		done <- outcome{item, err}
	}()
	select {
	case <-answer.arrived:
	case held := <-done:
		require.FailNow(d.t, "the change ended before the desk was asked", "%v", held.err)
	}
	released := false
	release := func() {
		if !released {
			released = true
			close(answer.released)
		}
	}
	defer release()
	during(release)
	release()
	held := <-done
	require.NoError(d.t, held.err)
	return held.item
}

func TestSiteTwoSubscriptionsChangedAtTheSameTimeBothHold(t *testing.T) {
	for _, mode := range []string{"embedded", "remote"} {
		t.Run(mode, func(t *testing.T) {
			d := newSubscriptionDesk(t, mode, testhelper.Committed())
			held := d.overlap("ticket-closed", true, func(func()) {
				ctx, cancel := context.WithTimeout(d.t.Context(), 20*time.Second)
				defer cancel()
				other, err := d.set(ctx, "ticket-resolved", true)
				require.NoError(t, err, "the other subscription does not wait for the held one")
				assert.Equal(t, siteapi.TopicSubscriptionStateActive, other.State)
			})
			assert.Equal(t, siteapi.TopicSubscriptionStateActive, held.State)

			states := d.states()
			assert.Equal(t, siteapi.TopicSubscriptionStateActive, states["ticket-closed"])
			assert.Equal(t, siteapi.TopicSubscriptionStateActive, states["ticket-resolved"])
			assert.Equal(t, http.StatusNoContent, d.delivery(d.env, "ticket-closed", "ticket-1"))
			assert.Equal(t, http.StatusNoContent, d.delivery(d.env, "ticket-resolved", "ticket-2"))
		})
	}
}

// A removal asked for while the addition is in flight reaches the desk after it, never before.
func TestSiteChangesOfOneSubscriptionReachTheProviderInOrder(t *testing.T) {
	d := newSubscriptionDesk(t, "embedded", testhelper.Committed())
	removed := make(chan error, 1)
	d.overlap("ticket-closed", true, func(func()) {
		go func() {
			_, err := d.set(d.t.Context(), "ticket-closed", false)
			removed <- err
		}()
		select {
		case err := <-removed:
			removed <- err
			assert.Fail(t, "the removal did not wait for the addition", "%v", err)
		case <-time.After(500 * time.Millisecond):
		}
	})
	require.NoError(t, <-removed)
	assert.Equal(t, siteapi.TopicSubscriptionStateInactive, d.states()["ticket-closed"])
	address, _ := d.desk.Registration("ticket-closed", "ticket-1", "user:export-subject", "7")
	assert.Empty(t, address)
}

func TestSiteLostSubscriptionAnswerAndConnectionEditLeaveTheOthersAlone(t *testing.T) {
	for _, mode := range []string{"embedded", "remote"} {
		t.Run(mode, func(t *testing.T) {
			d := newSubscriptionDesk(t, mode)
			d.subscribe("ticket-resolved")
			d.desk.LoseNextSubscriptionResponse()
			lost, err := d.set(t.Context(), "ticket-closed", true)
			require.NoError(t, err)
			require.Equal(t, siteapi.TopicSubscriptionStateFailed, lost.State)
			assert.Equal(t, siteapi.TopicSubscriptionStateActive, d.states()["ticket-resolved"])
			assert.Equal(t, http.StatusNoContent, d.delivery(d.env, "ticket-resolved", "ticket-1"))

			d.subscribe("ticket-closed")
			assert.Equal(t, http.StatusNoContent, d.delivery(d.env, "ticket-closed", "ticket-2"))

			before := d.states()
			_, err = d.owner.SiteConnectionsUpdate(t.Context(), &siteapi.SiteUpdateConnectionInput{
				Name: "Renamed desk", MaxPerDay: siteapi.NewOptNilMaxPerDay(500),
			}, siteapi.SiteConnectionsUpdateParams{WorkspaceID: acme(), ConnectionID: d.connection})
			require.NoError(t, err)
			assert.Equal(t, before, d.states())
			assert.Equal(t, http.StatusNoContent, d.delivery(d.env, "ticket-closed", "ticket-3"))
			assert.Equal(t, http.StatusNoContent, d.delivery(d.env, "ticket-resolved", "ticket-4"))
		})
	}
}

// The operator's rotation: restart on the rotated keyset, re-encrypt, retire the old key.
func TestSiteSubscriptionDeliveriesAreVerifiedAfterAKeyRotation(t *testing.T) {
	database := testhelper.RealDBURL(t)
	d := newSubscriptionDesk(t, "embedded", testhelper.CommittedOn(database))
	d.subscribe("ticket-closed")
	d.subscribe("ticket-resolved")
	assert.Equal(t, http.StatusNoContent, d.delivery(d.env, "ticket-closed", "ticket-1"))
	assert.Equal(t, http.StatusNoContent, d.delivery(d.env, "ticket-resolved", "ticket-2"))

	cfg, err := config.Load(config.EnvTest)
	require.NoError(t, err)
	rotated, err := secrets.Rotate(cfg.EncryptionKey)
	require.NoError(t, err)
	cipher, err := secrets.NewCipher(rotated)
	require.NoError(t, err)
	_, err = cipher.Reencrypt(t.Context(), app.SecretSweeps(d.env.DB, d.env.Unscoped)...)
	require.NoError(t, err)
	retired, err := secrets.Retire(rotated)
	require.NoError(t, err)

	after := testhelper.Setup(t, subscriptionExecution(t, d.desk, "embedded"), testhelper.CommittedOn(database),
		testhelper.WithConfig(func(cfg *config.Config) { cfg.EncryptionKey = retired }))
	assert.Equal(t, http.StatusNoContent, d.delivery(after, "ticket-closed", "ticket-3"))
	assert.Equal(t, http.StatusNoContent, d.delivery(after, "ticket-resolved", "ticket-4"))
}
