package callbackinterpretation_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/contacts/bindings"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/sending/callbackinterpretation"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/inboundfacts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// receiveClock is the instant the hook believes it is, and the one callbacks are signed at.
var receiveClock = time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)

const secretGenericA = "secret-A0123456789"

func receiver(env *testhelper.TestEnv) *callbackinterpretation.Receiver {
	clock := func() time.Time { return receiveClock }
	ingest := testhelper.Module[*integrations.Ingest](env)
	interpretation := callbackinterpretation.New(env.Bus, ingest, testhelper.Module[*outboundmessages.Module](env), bindings.NewChats(env.Bus, clock), testhelper.Module[*contacts.Module](env), clock)
	return callbackinterpretation.NewReceiver(env.Unscoped, ingest, interpretation, clock, nil)
}

func bounce(t *testing.T, key, secret, dest string) inboundfacts.Callback {
	t.Helper()
	body := []byte(testhelper.Document(t, map[string]any{"id": "evt_1", "source": "aws.ses", "detail": map[string]any{
		"eventType": "Bounce",
		"mail":      map[string]any{"source": "hello@codebasics.dev", "messageId": "m-1"},
		"bounce":    map[string]any{"bounceType": "Permanent", "bouncedRecipients": []any{map[string]any{"emailAddress": dest}}},
	}}))
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, paths.HookEndpoint.Link(key).String(), nil)
	req.SetBasicAuth("hook", secret)
	return inboundfacts.Callback{Key: key, Method: http.MethodPost, Header: req.Header, Body: body}
}

func TestACallbackIsInterpretedInTheWorkspaceItsIngestKeyNames(t *testing.T) {
	env := testhelper.Setup(t)

	_, err := receiver(env).Receive(t.Context(), bounce(t, fixtures.IntegrationAcmeGenericAIngestKey, secretGenericA, fixtures.ContactAliceEmail))

	require.NoError(t, err)
	got := env.QueuedEnvelopes(t, systemevent.EmailBounced)
	workspaces := lo.Map(got, func(e events.Envelope, _ int) int64 { return e.WorkspaceID })
	assert.Equal(t, []int64{fixtures.AcmeID}, workspaces)
}

func TestACallbackToAnUnknownKeyHasNoHook(t *testing.T) {
	env := testhelper.Setup(t)

	_, err := receiver(env).Receive(t.Context(), bounce(t, "omik_does_not_exist", secretGenericA, fixtures.ContactAliceEmail))

	require.ErrorIs(t, err, inboundfacts.ErrNoHook)
}

// A Workspace in its deletion window takes no new data (ADR 0043).
func TestACallbackToADeletedWorkspacesKeyHasNoHook(t *testing.T) {
	env := testhelper.Setup(t)

	_, err := receiver(env).Receive(t.Context(), bounce(t, fixtures.IntegrationDoomedGenericIngestKey, secretGenericA, fixtures.ContactDoomedEmail))

	require.ErrorIs(t, err, inboundfacts.ErrNoHook)
	bounces := env.QueuedEnvelopes(t, systemevent.EmailBounced)
	assert.Empty(t, bounces)
}

// An Integration accepts only its own secret: the adapter's refusal comes back as it is.
func TestACallbackSignedForAnotherIntegrationIsNotAuthentic(t *testing.T) {
	env := testhelper.Setup(t)

	_, err := receiver(env).Receive(t.Context(), bounce(t, fixtures.IntegrationAcmeGenericBIngestKey, secretGenericA, fixtures.ContactAliceEmail))

	require.ErrorIs(t, err, inboundfacts.ErrUnauthentic)
	bounces := env.QueuedEnvelopes(t, systemevent.EmailBounced)
	assert.Empty(t, bounces)
}
