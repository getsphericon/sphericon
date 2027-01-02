package app_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/providers/segment"
	"github.com/samber/do/v2"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/app"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/inputtrust"
)

const segmentKey = "omes_starksegment_stark-segment-secret-0000000000000000000"

// segmentTrack is a track call of Segment about the seats of the page a Visitor viewed.
func segmentTrack(t *testing.T, messageID string, seats int) string {
	t.Helper()
	return testhelper.Document(t, map[string]any{
		"type": "track", "event": "Pricing Viewed", "anonymousId": "segment-switch-visitor", "messageId": messageID,
		"properties": map[string]any{"seats": seats},
	})
}

func TestSegmentIntakeSwitchesToTheSelectedRemoteExecutor(t *testing.T) {
	var calls atomic.Int32
	deliveries := make(chan *integrationv1.NormalizeEventSourceRequest, 4)
	transport, stop := testhelper.ProviderExecutorServer(t, segment.New(), grpc.UnaryInterceptor(
		func(ctx context.Context, req any, _ *grpc.UnaryServerInfo, next grpc.UnaryHandler) (any, error) {
			if delivery, ok := req.(*integrationv1.NormalizeEventSourceRequest); ok {
				calls.Add(1)
				incoming, _ := metadata.FromIncomingContext(ctx)
				assert.Empty(t, incoming.Get("authorization"))
				deliveries <- delivery
			}
			return next(ctx, req)
		}))
	cfg := segmentExecutorConfig(t)
	embedded, _ := segmentExecutorApp(t, cfg)
	track := segmentTrack(t, "segment-switch-first", 3)
	first := postSegment(t, embedded, segmentKey, track)
	require.Equal(t, http.StatusOK, first.Code)

	remote, client := segmentExecutorApp(t, segmentRemoteConfig(t, cfg, transport))
	wrong := postSegment(t, remote, "omes_starksegment_stark-segment-secret-1111111111111111111", track)
	require.Equal(t, http.StatusUnauthorized, wrong.Code)
	require.Zero(t, calls.Load())

	auth := postSegmentAt(t, remote, "/sources/segment/test-auth", segmentKey, "")
	require.Equal(t, http.StatusOK, auth.Code)
	require.Empty(t, recordedSegmentDelivery(deliveries).GetBody())
	sample := postSegmentAt(t, remote, "/sources/segment/test", segmentKey, track)
	require.Equal(t, http.StatusOK, sample.Code)
	require.JSONEq(t, track, string(recordedSegmentDelivery(deliveries).GetBody()))

	second := segmentTrack(t, "segment-switch-second", 4)
	for _, body := range []string{track, second} {
		response := postSegment(t, remote, segmentKey, body)
		require.Equal(t, http.StatusOK, response.Code)
		delivery := recordedSegmentDelivery(deliveries)
		require.True(t, proto.Equal(delivery, &integrationv1.NormalizeEventSourceRequest{
			ProviderId: segment.ID, SettingsVersion: 1, Body: []byte(body),
		}), "only the body and operation selector reach the executor")
	}

	malformed := postSegment(t, remote, segmentKey, `{"private-field":`)
	require.Equal(t, http.StatusBadRequest, malformed.Code)
	assert.Contains(t, malformed.Body.String(), "the body is not valid JSON")
	assert.NotContains(t, malformed.Body.String(), "private-field")

	stop()
	auth = postSegmentAt(t, remote, "/sources/segment/test-auth", segmentKey, "")
	require.Equal(t, http.StatusServiceUnavailable, auth.Code)
	third := segmentTrack(t, "segment-switch-third", 3)
	unavailable := postSegment(t, remote, segmentKey, third)
	require.Equal(t, http.StatusServiceUnavailable, unavailable.Code)

	scope := scoped.New(client, fixtures.StarkID)
	input, err := scope.EventSourceInput().Get(t.Context(), fixtures.EventSourceStarkSegmentDefaultID)
	require.NoError(t, err)
	assert.Equal(t, inputtrust.Claim, input.TrustState)
	events, err := scope.Event().Query().Where(event.EventSourceID(input.EventSourceID), event.VisitorID("segment-switch-visitor"), event.Action("Pricing Viewed")).All(t.Context())
	require.NoError(t, err)
	properties := lo.Map(events, func(e *ent.Event, _ int) map[string]any { return e.Properties })
	assert.ElementsMatch(t, []map[string]any{{"seats": 3.0}, {"seats": 4.0}}, properties)
}

func recordedSegmentDelivery(deliveries <-chan *integrationv1.NormalizeEventSourceRequest) *integrationv1.NormalizeEventSourceRequest {
	select {
	case delivery := <-deliveries:
		return delivery
	default:
		return nil
	}
}

func TestSegmentIntakeWithholdsTheBodyFromAnIncompatibleExecutor(t *testing.T) {
	var calls atomic.Int32
	transport, _ := testhelper.ProviderExecutorServer(t, segment.New(), grpc.UnaryInterceptor(
		func(ctx context.Context, req any, _ *grpc.UnaryServerInfo, next grpc.UnaryHandler) (any, error) {
			switch req.(type) {
			case *integrationv1.ListProvidersRequest:
				return nil, status.Error(codes.FailedPrecondition, "incompatible protocol")
			case *integrationv1.NormalizeEventSourceRequest:
				calls.Add(1)
			}
			return next(ctx, req)
		}))
	cfg := segmentExecutorConfig(t)
	handler, _ := segmentExecutorApp(t, segmentRemoteConfig(t, cfg, transport))
	response := postSegment(t, handler, segmentKey, segmentTrack(t, "segment-switch-first", 3))
	assert.Equal(t, http.StatusServiceUnavailable, response.Code)
	assert.Zero(t, calls.Load())
}

func segmentExecutorConfig(t *testing.T) *config.Config {
	t.Helper()
	cfg, err := config.Load(config.EnvTest)
	require.NoError(t, err)
	cfg.DatabaseURL = testhelper.RealDBURL(t)
	cfg.ProviderExecution = config.ProviderExecution{}
	cfg.ProviderCatalogCache = filepath.Join(t.TempDir(), "providers.json")
	return cfg
}

func segmentRemoteConfig(t *testing.T, embedded *config.Config, service config.RemoteExecutor) *config.Config {
	t.Helper()
	remote := *embedded
	remote.ProviderExecution = config.ProviderExecution{
		Services: map[string]config.RemoteExecutor{"cdp": service},
		Routes:   map[string]string{segment.ID: "cdp"},
	}
	return &remote
}

func segmentExecutorApp(t *testing.T, cfg *config.Config) (http.Handler, *ent.Client) {
	t.Helper()
	injector := app.Container(cfg)
	t.Cleanup(func() { app.ReportShutdown(injector.ShutdownWithContext(context.WithoutCancel(t.Context()))) })
	handler, err := do.Invoke[app.Handler](injector)
	require.NoError(t, err)
	client, err := do.Invoke[*ent.Client](injector)
	require.NoError(t, err)
	return handler, client
}

func postSegment(t *testing.T, handler http.Handler, key, body string) *httptest.ResponseRecorder {
	t.Helper()
	return postSegmentAt(t, handler, "/sources/segment", key, body)
}

func postSegmentAt(t *testing.T, handler http.Handler, path, key, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, path, strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+key)
	req.Header.Set("Content-Type", "application/json")
	return testhelper.ServeHandler(handler, req)
}
