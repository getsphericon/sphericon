package site_test

import (
	"context"
	"net"
	"net/http"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	providerexec "github.com/getsphericon/integrations"
	integrationexecutor "github.com/getsphericon/integrations/executor"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/resolver"
	"google.golang.org/grpc/resolver/manual"
	"google.golang.org/grpc/test/bufconn"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// executorCopies are the copies a and b of one remote executor, which a test stops and starts.
type executorCopies struct {
	t        *testing.T
	registry *integrationexecutor.Registry

	mu        sync.Mutex
	listeners map[string]*bufconn.Listener
	servers   map[string]*grpc.Server
}

var copyNames = []string{"a", "b"}

// start runs a copy, anew if it was stopped.
func (c *executorCopies) start(name string) {
	c.t.Helper()
	listener, server, checks := bufconn.Listen(1<<16), grpc.NewServer(), health.NewServer()
	integrationexecutor.RegisterServer(server, c.registry)
	healthpb.RegisterHealthServer(server, checks)
	done := make(chan error, 1)
	go func() { done <- server.Serve(listener) }()
	c.mu.Lock()
	c.listeners[name], c.servers[name] = listener, server
	c.mu.Unlock()
	c.t.Cleanup(func() {
		server.Stop()
		if err := <-done; err != nil {
			assert.ErrorIs(c.t, err, grpc.ErrServerStopped)
		}
	})
}

func (c *executorCopies) stop(name string) {
	c.mu.Lock()
	server := c.servers[name]
	c.mu.Unlock()
	server.GracefulStop()
}

// client is the app's client of the copies, dialled as the app dials a remote executor.
func (c *executorCopies) client() providerexec.Executor {
	c.t.Helper()
	name := manual.NewBuilderWithScheme("copies")
	name.InitialState(resolver.State{Endpoints: lo.Map(copyNames, func(address string, _ int) resolver.Endpoint {
		return resolver.Endpoint{Addresses: []resolver.Address{{Addr: address}}}
	})})
	conn, err := providerexecutor.NewConn(name.Scheme()+":///executor", grpc.WithResolvers(name),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithContextDialer(func(ctx context.Context, address string) (net.Conn, error) {
			c.mu.Lock()
			listener := c.listeners[address]
			c.mu.Unlock()
			return listener.DialContext(ctx)
		}))
	require.NoError(c.t, err)
	c.t.Cleanup(func() { require.NoError(c.t, conn.Close()) })
	return integrationexecutor.NewRemote(conn)
}

// stoppedCopies is Bindery behind two copies of the executor, both stopped. later moves the clock of the
// breakers, whose pauses a test passes at once.
func stoppedCopies(t *testing.T) (copies *executorCopies, env *testhelper.TestEnv, adapter *integrationstest.VersionedMail, later *atomic.Int64) {
	t.Helper()
	adapter, later = integrationstest.NewVersionedMail(1), &atomic.Int64{}
	copies = &executorCopies{t: t, registry: integrationexecutor.NewRegistry(), listeners: map[string]*bufconn.Listener{}, servers: map[string]*grpc.Server{}}
	require.NoError(t, copies.registry.Register(adapter.Provider()))
	for _, name := range copyNames {
		copies.start(name)
	}
	router, err := providerexecutor.New(integrationexecutor.NewRegistry(), map[string]providerexec.Executor{"remote": copies.client()},
		providerexecutor.Policy{
			Routes: map[string]string{integrationstest.VersionedMailProviderID: "remote"},
			Now:    func() time.Time { return time.Now().Add(time.Duration(later.Load())) },
		})
	require.NoError(t, err)
	_, err = router.ListProviders(t.Context())
	require.NoError(t, err)
	env = testhelper.Setup(t, testhelper.Committed(), testhelper.WithProviderExecutor(router), testhelper.WorkspaceMailThroughExecutor())
	for _, name := range copyNames {
		copies.stop(name)
	}
	return copies, env, adapter, later
}

// A send nobody is there to take is refused as not sent, and is not left Unconfirmed (ADR 0351).
func TestATransactionalEmailIsRefusedWhileNoCopyIsThere(t *testing.T) {
	_, env, adapter, _ := stoppedCopies(t)
	client := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.BinderyID, apitokens.ScopeEmailsSend))
	form := &externalapi.SendTransactionalEmailInput{
		TemplateID: testhelper.EID[externalapi.EntityID](fixtures.TemplateBinderyReceiptID), Destination: fixtures.ContactBinderyAdaEmail,
	}

	// test writes: the write is the operation under test
	_, err := client.EmailsSend(t.Context(), form, externalapi.EmailsSendParams{})

	problem := testhelper.ExternalRefusal(t, err, http.StatusServiceUnavailable)
	assert.Contains(t, problem.Detail.Or(""), "nothing was sent")
	sent := adapter.Deliveries()
	assert.Empty(t, sent)
}

// Copies of a remote executor restarted one after the other may leave a moment with no copy to take
// a send. Such a send waits, and none becomes Unconfirmed or goes out twice (ADR 0351).
func TestSendsWaitOutCopiesRestartedOneAfterTheOther(t *testing.T) {
	copies, env, adapter, later := stoppedCopies(t)
	owner := env.SiteActor(t, fixtures.BinderyOwnerEmail)
	params := siteapi.SiteEmailBroadcastsGetParams{WorkspaceID: eid(fixtures.BinderyID), BroadcastID: eid(fixtures.BroadcastBinderyDraftID)}
	// test writes: a sequence under test, the Broadcast waits while no copy is there and goes out through the restarted ones.
	waits := env.SendBroadcastThrough(t, testhelper.Module[*outboundmessages.Module](env), fixtures.BroadcastBinderyDraftID)
	require.ErrorIs(t, waits, testhelper.ErrBroadcastWaits)
	waiting := adapter.Deliveries()
	require.Empty(t, waiting)
	for _, name := range copyNames {
		copies.start(name)
	}
	// The copies are restarted again, one after the other, while the Broadcast goes out.
	restarted := make(chan struct{})
	go func() {
		defer close(restarted)
		for _, name := range copyNames {
			copies.stop(name)
			copies.start(name)
		}
	}()
	require.EventuallyWithT(t, func(collect *assert.CollectT) {
		later.Add(int64(time.Minute))
		delivered := env.DeliverQueuedBroadcastsThrough(t, testhelper.Module[*outboundmessages.Module](env))
		assert.NoError(collect, delivered)
	}, 30*time.Second, 100*time.Millisecond)
	<-restarted

	report, err := owner.SiteEmailBroadcastsGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.BroadcastSendStateSent, report.SendState)
	assert.Equal(t, int32(0), report.Stats.UnconfirmedCount)
	recipients := lo.Map(adapter.Deliveries(), func(d integrationstest.VersionedDelivery, _ int) string { return d.To })
	assert.ElementsMatch(t, []string{fixtures.ContactBinderyAdaEmail, fixtures.ContactBinderyBenEmail}, recipients, "each is sent to once")
}
