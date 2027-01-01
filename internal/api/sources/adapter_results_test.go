package sources_test

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	integrationexecutor "github.com/getsphericon/integrations/executor"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/providers/rudderstack"
	"github.com/getsphericon/integrations/providers/segment"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventsourceintake"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventsources"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

type normalizedAdapter struct {
	*integrationexecutor.Registry

	results []*v1.EventSourceResult
}

func (adapter normalizedAdapter) NormalizeEventSource(context.Context, *v1.NormalizeEventSourceRequest) (*v1.NormalizeEventSourceResponse, error) {
	return &v1.NormalizeEventSourceResponse{Results: adapter.results}, nil
}

func TestAppRefusesBlankIDsFromAnAdapter(t *testing.T) {
	registry := integrationexecutor.NewRegistry()
	require.NoError(t, registry.Register(segment.New()))
	adapter := normalizedAdapter{Registry: registry, results: []*v1.EventSourceResult{
		{MessageId: " \t", UserId: "user-1", Operation: &v1.EventSourceResult_Track{
			Track: &v1.EventSourceTrack{Action: "No message ID"},
		}},
		{MessageId: " \t", UserId: "user-1", Call: v1.EventSourceCall_EVENT_SOURCE_CALL_IDENTIFY,
			Operation: &v1.EventSourceResult_Identify{Identify: &v1.EventSourceIdentify{
				TraitsJson: []byte(`{"firstName":"Wrong"}`),
			}}},
	}}
	env := setup(t, testhelper.WithProviderExecutor(adapter))
	before := starkContact(t, env, "user-1")

	rec := deliver(t, env, delivery{path: segmentPath, key: segmentKey, body: "{}"})

	require.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
	detail := problemOf(t, rec)
	outcomes := attemptOutcomes(t, env, "segment")
	stored := storedEvents(t, env, "No message ID")
	after := starkContact(t, env, "user-1")
	assert.Contains(t, detail, "messageId is required")
	assert.Equal(t, []string{"rejected", "rejected"}, outcomes)
	assert.Empty(t, stored)
	assert.Equal(t, before.FirstName, after.FirstName)
}

func TestMalformedAdapterResultInterruptsAfterTheAppliedPrefix(t *testing.T) {
	registry := integrationexecutor.NewRegistry()
	require.NoError(t, registry.Register(segment.New()))
	adapter := normalizedAdapter{Registry: registry, results: []*v1.EventSourceResult{
		{MessageId: "valid-prefix", UserId: "user-1", Operation: &v1.EventSourceResult_Track{
			Track: &v1.EventSourceTrack{Action: "Valid prefix", PropertiesJson: []byte(`{"kept":true}`)},
		}},
		{MessageId: "malformed", UserId: "user-1", Operation: &v1.EventSourceResult_Track{
			Track: &v1.EventSourceTrack{Action: "Malformed item", PropertiesJson: []byte(`[]`)},
		}},
		{MessageId: "tail", UserId: "user-1", Operation: &v1.EventSourceResult_Track{
			Track: &v1.EventSourceTrack{Action: "Unprocessed tail"},
		}},
	}}
	env := setup(t, testhelper.Committed(), testhelper.WithProviderExecutor(adapter))

	rec := deliver(t, env, delivery{path: segmentPath, key: segmentKey, body: "{}"})

	require.Equal(t, http.StatusServiceUnavailable, rec.Code, rec.Body.String())
	assert.NotEmpty(t, rec.Header().Get("Retry-After"))
	prefix := storedEvents(t, env, "Valid prefix")
	tail := storedEvents(t, env, "Unprocessed tail")
	outcomes := attemptOutcomes(t, env, "segment")
	kept := intakeNow.Format(time.RFC3339Nano) + " " + testhelper.Document(t, map[string]any{"kept": true})
	assert.Equal(t, []string{kept}, prefix)
	assert.Empty(t, tail)
	assert.Equal(t, []string{"rejected", "accepted"}, outcomes)
}

type transitioningAdapter struct {
	*integrationexecutor.Registry

	transition func(context.Context) error
}

func (a transitioningAdapter) NormalizeEventSource(ctx context.Context, req *v1.NormalizeEventSourceRequest) (*v1.NormalizeEventSourceResponse, error) {
	if err := a.transition(ctx); err != nil {
		return nil, err
	}
	return a.Registry.NormalizeEventSource(ctx, req)
}

func TestIdentifyUsesTrustAfterAnInputIsDowngradedDuringNormalization(t *testing.T) {
	registry := integrationexecutor.NewRegistry()
	require.NoError(t, registry.Register(rudderstack.New()))
	var env *testhelper.TestEnv
	adapter := transitioningAdapter{Registry: registry, transition: func(ctx context.Context) error {
		source := testhelper.Module[*eventsources.Module](env)
		// test writes: lower the asserted authority before the in-flight Identify can use it.
		_, err := source.Update(ctx, scoped.New(env.DB, fixtures.StarkID),
			eventsources.UpdateInput{InputID: fixtures.EventSourceStarkRudderStackDefaultID, Name: "Default"})
		return err
	}}
	env = setup(t, testhelper.Committed(), testhelper.WithProviderExecutor(adapter))

	// test writes: a downgrade during normalization takes effect before Identify writes the Contact.
	deliverOK(t, env, delivery{path: rudderPath, key: rudderKey, body: recorded(t, "segment", "identify_existing_user")})

	after := starkContact(t, env, "user-1")
	assert.Equal(t, "Clear", *after.FirstName)
	assert.Equal(t, fixtures.ContactStarkFullEmail, after.Email.String())
	assert.Equal(t, new("Berlin"), after.City)
}

func TestADeliveryItsSenderDidNotWaitForSaysSo(t *testing.T) {
	registry := integrationexecutor.NewRegistry()
	require.NoError(t, registry.Register(segment.New()))
	ctx, leave := context.WithCancel(t.Context())
	defer leave()
	adapter := transitioningAdapter{Registry: registry, transition: func(ctx context.Context) error {
		leave()
		return ctx.Err()
	}}
	env := setup(t, testhelper.WithProviderExecutor(adapter))
	workspace := scoped.New(env.DB, fixtures.StarkID)
	source, err := workspace.EventSource().Get(t.Context(), fixtures.EventSourceStarkSegmentID)
	require.NoError(t, err)
	input, err := workspace.EventSourceInput().Get(t.Context(), fixtures.EventSourceStarkSegmentDefaultID)
	require.NoError(t, err)

	// test writes: the delivery under test, which its sender leaves during normalization.
	_, err = testhelper.Module[*eventsourceintake.Module](env).Receive(ctx, workspace, eventsourceintake.Request{
		Source: source, Input: input, Body: strings.NewReader("{}"),
	})

	require.ErrorIs(t, err, context.Canceled)
	require.ErrorContains(t, err, "event source normalization unavailable")
}

func TestTrackRefusesAKeyRevokedDuringNormalization(t *testing.T) {
	registry := integrationexecutor.NewRegistry()
	require.NoError(t, registry.Register(segment.New()))
	var env *testhelper.TestEnv
	adapter := transitioningAdapter{Registry: registry, transition: func(ctx context.Context) error {
		source := testhelper.Module[*eventsources.Module](env)
		// test writes: revoke the Key before the in-flight Track can use it.
		return source.RevokeKey(ctx, scoped.New(env.DB, fixtures.StarkID), fixtures.EventSourceStarkSegmentDefaultID)
	}}
	env = setup(t, testhelper.Committed(), testhelper.WithProviderExecutor(adapter))

	// test writes: a revocation during normalization prevents an already authenticated Track.
	rec := deliver(t, env, delivery{
		path: segmentPath, key: segmentKey,
		body: `{"type":"track","event":"Revoked delivery","userId":"user-1","messageId":"revoked-during-normalization"}`,
	})

	require.Equal(t, http.StatusUnauthorized, rec.Code, rec.Body.String())
	stored := storedEvents(t, env, "Revoked delivery")
	assert.Empty(t, stored)
}
