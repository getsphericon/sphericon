package app_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/providers/segment"
	"github.com/samber/do/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/proto"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/eventsourceinput"
	"github.com/getsphericon/sphericon/internal/app"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

const segmentKey = "omes_starksegment_stark-segment-secret-0000000000000000000"

const segmentTrack = `{"type":"track","event":"Pricing Viewed","anonymousId":"segment-switch-visitor","messageId":"segment-switch-first","properties":{"seats":3}}`

func TestSegmentIntakeSwitchesToTheSelectedRemoteExecutor(t *testing.T) {
	var calls atomic.Int32
	deliveries := make(chan *integrationv1.NormalizeEventSourceRequest, 4)
	transport, stop := providerExecutorServer(t, segment.New(), grpc.UnaryInterceptor(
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
	first := postSegment(t, embedded, segmentKey, segmentTrack)
	require.Equal(t, http.StatusOK, first.Code)

	remote, client := segmentExecutorApp(t, segmentRemoteConfig(t, cfg, transport))
	wrong := postSegment(t, remote, "omes_starksegment_stark-segment-secret-1111111111111111111", segmentTrack)
	require.Equal(t, http.StatusUnauthorized, wrong.Code)
	require.Zero(t, calls.Load())

	auth := postSegmentAt(t, remote, "/sources/segment/test-auth", segmentKey, "")
	require.Equal(t, http.StatusOK, auth.Code)
	require.Empty(t, recordedSegmentDelivery(deliveries).GetBody())
	sample := postSegmentAt(t, remote, "/sources/segment/test", segmentKey, segmentTrack)
	require.Equal(t, http.StatusOK, sample.Code)
	require.JSONEq(t, segmentTrack, string(recordedSegmentDelivery(deliveries).GetBody()))

	second := strings.NewReplacer("segment-switch-first", "segment-switch-second", `"seats":3`, `"seats":4`).Replace(segmentTrack)
	for _, body := range []string{segmentTrack, second} {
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
	third := strings.Replace(segmentTrack, "segment-switch-first", "segment-switch-third", 1)
	unavailable := postSegment(t, remote, segmentKey, third)
	require.Equal(t, http.StatusServiceUnavailable, unavailable.Code)

	scoped := client.Scoped(fixtures.StarkID)
	input, err := scoped.EventSourceInput().Get(t.Context(), fixtures.EventSourceStarkSegmentDefaultID)
	require.NoError(t, err)
	assert.Equal(t, eventsourceinput.TrustStateClaim, input.TrustState)
	events, err := scoped.Event().Query().Where(event.EventSourceID(input.EventSourceID), event.VisitorID("segment-switch-visitor"), event.Action("Pricing Viewed")).All(t.Context())
	require.NoError(t, err)
	properties := make([]string, 0, len(events))
	for _, recorded := range events {
		payload, err := json.Marshal(recorded.Properties)
		require.NoError(t, err)
		properties = append(properties, string(payload))
	}
	assert.ElementsMatch(t, []string{`{"seats":3}`, `{"seats":4}`}, properties)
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
	transport, _ := providerExecutorServer(t, incompatibleSegment{}, grpc.UnaryInterceptor(
		func(ctx context.Context, req any, _ *grpc.UnaryServerInfo, next grpc.UnaryHandler) (any, error) {
			if _, ok := req.(*integrationv1.NormalizeEventSourceRequest); ok {
				calls.Add(1)
			}
			return next(ctx, req)
		}))
	cfg := segmentExecutorConfig(t)
	handler, _ := segmentExecutorApp(t, segmentRemoteConfig(t, cfg, transport))
	response := postSegment(t, handler, segmentKey, segmentTrack)
	assert.Equal(t, http.StatusServiceUnavailable, response.Code)
	assert.Zero(t, calls.Load())
}

type incompatibleSegment struct{ segment.Provider }

func (p incompatibleSegment) Manifest() *integrationv1.ProviderManifest {
	manifest := p.Provider.Manifest()
	manifest.SettingsVersion = 2
	return manifest
}

func segmentExecutorConfig(t *testing.T) *config.Config {
	t.Helper()
	cfg, err := config.Load(config.EnvTest)
	require.NoError(t, err)
	cfg.DatabaseURL = testhelper.RealDBURL(t)
	cfg.ProviderExecution = ""
	cfg.VonageExecutor = config.VonageExecutor{}
	cfg.ProviderCatalogCache = filepath.Join(t.TempDir(), "providers.json")
	return cfg
}

func segmentRemoteConfig(t *testing.T, embedded *config.Config, service config.VonageExecutor) *config.Config {
	t.Helper()
	remote := *embedded
	execution, err := json.Marshal(map[string]any{
		"services": map[string]config.VonageExecutor{"cdp": service},
		"routes":   map[string]string{segment.ID: "cdp"},
	})
	require.NoError(t, err)
	remote.ProviderExecution = string(execution)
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
