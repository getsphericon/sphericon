package sources_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	providerexec "github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/segment"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/testhelper"
)

type normalizedAdapter struct {
	*providerexec.Registry

	results []*v1.EventSourceResult
}

func (adapter normalizedAdapter) NormalizeEventSource(context.Context, *v1.NormalizeEventSourceRequest) (*v1.NormalizeEventSourceResponse, error) {
	return &v1.NormalizeEventSourceResponse{Results: adapter.results}, nil
}

func TestAppRefusesBlankIDsFromAnAdapter(t *testing.T) {
	registry := providerexec.NewRegistry()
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
	registry := providerexec.NewRegistry()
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
	assert.Equal(t, []string{intakeNow.Format(time.RFC3339Nano) + ` {"kept":true}`}, prefix)
	assert.Empty(t, tail)
	assert.Equal(t, []string{"rejected", "accepted"}, outcomes)
}
