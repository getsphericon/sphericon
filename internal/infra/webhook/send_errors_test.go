package webhook_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/infra/webhook"
)

func TestSendRejectsAnInvalidSecretWithoutCalling(t *testing.T) {
	var hits int
	srv, allow := receiver(t, func(w http.ResponseWriter, _ *http.Request) { hits++; w.WriteHeader(http.StatusOK) })

	err := webhook.Post(t.Context(), webhook.NewClientAllowing(2*time.Second, allow), webhook.Call{URL: srv.URL, Secret: "whsec_%%%not-base64", ID: "evt_1", Body: []byte(`{}`), At: time.Now()})
	require.ErrorContains(t, err, "webhook secret")
	assert.Zero(t, hits, "an unsignable delivery is never attempted")
}

func TestSendRejectsAnInvalidURL(t *testing.T) {
	err := webhook.Post(t.Context(), webhook.NewClient(2*time.Second), webhook.Call{URL: "http://bad host/\x7f", Secret: testSecret, ID: "evt_1", Body: []byte(`{}`), At: time.Now()})
	require.Error(t, err)
}

func TestSendReturnsTransportErrors(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	allow, err := webhook.ParseAllowlist(srv.Listener.Addr().String())
	require.NoError(t, err)
	url := srv.URL
	srv.Close()

	err = webhook.Post(t.Context(), webhook.NewClientAllowing(2*time.Second, allow), webhook.Call{URL: url, Secret: testSecret, ID: "evt_1", Body: []byte(`{}`), At: time.Now()})
	require.Error(t, err)
}

func TestSendSetsDeliveryHeaders(t *testing.T) {
	var got http.Header
	srv, allow := receiver(t, func(w http.ResponseWriter, r *http.Request) {
		got = r.Header.Clone()
		w.WriteHeader(http.StatusNoContent)
	})

	err := webhook.Post(t.Context(), webhook.NewClientAllowing(2*time.Second, allow), webhook.Call{URL: srv.URL, Secret: testSecret, ID: "evt_42", Body: []byte(`{}`), At: time.Now()})
	require.NoError(t, err)
	assert.Equal(t, "application/json", got.Get("Content-Type"))
	assert.Equal(t, "evt_42", got.Get("Webhook-Id"))
	assert.NotEmpty(t, got.Get("Webhook-Timestamp"))
	assert.NotEmpty(t, got.Get("Webhook-Signature"))
}
