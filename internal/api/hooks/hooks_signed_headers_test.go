package hooks_test

import (
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/suppression"
	"github.com/getsphericon/sphericon/ent/unsubscribe"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// SendGrid, Resend and Telnyx sign a callback over headers of their own names, which the app hands to
// the adapter as the Provider's manifest declares them. Each request is signed at the real time: the
// adapters bound a signature's age by their own clock. The keys are the ones of the Umbrella
// Integrations in fixtures/integrations.yml and their Connections.

func postSigned(t *testing.T, env *testhelper.TestEnv, key, body string, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, paths.HookEndpoint.Link(key).String(), strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	for name, value := range headers {
		req.Header.Set(name, value)
	}
	return env.Serve(req)
}

func umbrellaSuppressed(t *testing.T, env *testhelper.TestEnv, destination string) bool {
	t.Helper()
	ok, err := env.Unscoped.Suppression.Query().
		Where(suppression.WorkspaceID(fixtures.UmbrellaID), suppression.Destination(destination), suppression.LiftedAtIsNil()).
		Exist(t.Context())
	require.NoError(t, err)
	return ok
}

// postSendGrid posts events as SendGrid's Event Webhook does, signed with the Umbrella Integration's key.
func postSendGrid(t *testing.T, env *testhelper.TestEnv, body string) *httptest.ResponseRecorder {
	t.Helper()
	seed := sha256.Sum256([]byte("sendgrid fixture webhook"))
	signingKey, err := ecdsa.ParseRawPrivateKey(elliptic.P256(), seed[:])
	require.NoError(t, err)
	timestamp := strconv.FormatInt(time.Now().Unix(), 10)
	digest := sha256.Sum256([]byte(timestamp + body))
	signature, err := ecdsa.SignASN1(rand.Reader, signingKey, digest[:])
	require.NoError(t, err)
	return postSigned(t, env, fixtures.IntegrationUmbrellaSendGridIngestKey, body, map[string]string{
		"X-Twilio-Email-Event-Webhook-Timestamp": timestamp,
		"X-Twilio-Email-Event-Webhook-Signature": base64.StdEncoding.EncodeToString(signature),
	})
}

func TestASignedSendGridCallbackIsAccepted(t *testing.T) {
	env := setupHooks(t)

	rec := postSendGrid(t, env, `[{"sg_event_id":"sg-1","email":"bounced@example.com","smtp-id":"<m1@umbrella.test>","event":"bounce","type":"bounce"}]`)

	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	suppressed := umbrellaSuppressed(t, env, "bounced@example.com")
	assert.True(t, suppressed)
}

func TestASignedResendCallbackIsAccepted(t *testing.T) {
	env := setupHooks(t)
	timestamp := strconv.FormatInt(time.Now().Unix(), 10)
	body := `{"type":"email.complained","data":{"email_id":"re-1","from":"hello@umbrella.test","to":["angry@example.com"]}}`
	mac := hmac.New(sha256.New, []byte("resend-fixture-signing-secret"))
	mac.Write([]byte("msg_1." + timestamp + "." + body))

	rec := postSigned(t, env, fixtures.IntegrationUmbrellaResendIngestKey, body, map[string]string{
		"svix-id":        "msg_1",
		"svix-timestamp": timestamp,
		"svix-signature": "v1," + base64.StdEncoding.EncodeToString(mac.Sum(nil)),
	})

	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	suppressed := umbrellaSuppressed(t, env, "angry@example.com")
	assert.True(t, suppressed)
}

func TestASignedTelnyxCallbackIsAccepted(t *testing.T) {
	env := setupHooks(t)
	seed := sha256.Sum256([]byte("telnyx fixture account"))
	timestamp := strconv.FormatInt(time.Now().Unix(), 10)
	body := `{"data":{"event_type":"message.received","payload":{"id":"11111111-2222-3333-4444-555555555555","direction":"inbound","text":"STOP","from":{"phone_number":"+14155550177"}}}}`
	signature := ed25519.Sign(ed25519.NewKeyFromSeed(seed[:]), []byte(timestamp+"|"+body))

	rec := postSigned(t, env, fixtures.IntegrationUmbrellaTelnyxIngestKey, body, map[string]string{
		"Telnyx-Timestamp":         timestamp,
		"Telnyx-Signature-Ed25519": base64.StdEncoding.EncodeToString(signature),
	})

	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	optedOut, err := env.Unscoped.Unsubscribe.Query().Where(
		unsubscribe.WorkspaceID(fixtures.UmbrellaID), unsubscribe.ChannelEQ(channels.SMS), unsubscribe.Destination("+14155550177"),
	).Exist(t.Context())
	require.NoError(t, err)
	assert.True(t, optedOut)
}
