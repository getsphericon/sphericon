package webhook_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/samber/lo"
	standardwebhooks "github.com/standard-webhooks/standard-webhooks/libraries/go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/infra/webhook"
)

// A valid Standard Webhooks secret (whsec_ + base64), from the spec's test vectors.
const testSecret = "whsec_MfKQ9r8GKYqrTwjUPD8ILPZIo2LaLaSw"

// receiver is an httptest server on loopback together with the allowlist that permits it.
func receiver(t *testing.T, h http.HandlerFunc) (*httptest.Server, webhook.Allowlist) {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	u, err := url.Parse(srv.URL)
	require.NoError(t, err)
	allow, err := webhook.ParseAllowlist(u.Host)
	require.NoError(t, err)
	return srv, allow
}

func ok(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) }

// Without an allowlist the hardened client refuses loopback (and by extension private and
// link-local) addresses, checked on the resolved IP: a name that resolves to loopback is
// refused too.
func TestClientRefusesLoopbackWithoutAllowlist(t *testing.T) {
	srv, _ := receiver(t, ok)
	u, err := url.Parse(srv.URL)
	require.NoError(t, err)
	byName := "http://localhost:" + u.Port()

	for _, target := range []string{srv.URL, byName} {
		err := webhook.Post(t.Context(), webhook.NewClient(2*time.Second), webhook.Call{URL: target, Secret: testSecret, ID: "msg_1", Body: []byte(`{}`), At: time.Now()})
		require.ErrorContains(t, err, "not found in allowlist", target)
	}
}

// A host:port the allowlist names is reached; the receiver verifies the Standard Webhooks
// signature with the same secret. The delivery carries no event header of our own (ADR 0222).
func TestClientReachesAnAllowlistedReceiverAndItVerifiesTheSignature(t *testing.T) {
	body := []byte(`{"id":"evt_1","type":"contact.created"}`)
	var verifyErr error
	var header http.Header
	srv, allow := receiver(t, func(w http.ResponseWriter, r *http.Request) {
		header = r.Header.Clone()
		received, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		wh, err := standardwebhooks.NewWebhook(testSecret)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		verifyErr = wh.Verify(received, r.Header)
		w.WriteHeader(http.StatusAccepted)
	})

	err := webhook.Post(t.Context(), webhook.NewClientAllowing(2*time.Second, allow), webhook.Call{URL: srv.URL, Secret: testSecret, ID: "evt_1", Body: body, At: time.Now()})
	require.NoError(t, err)
	require.NoError(t, verifyErr)
	assert.NotContains(t, header, "X-Sphericon-Event", "the payload's type names the event; no header of our own does")
}

// The allowlist names a port too: the same host on another port stays refused.
func TestAllowlistNamesThePortToo(t *testing.T) {
	srv, _ := receiver(t, ok)
	u, err := url.Parse(srv.URL)
	require.NoError(t, err)
	// Another port on the same host, whichever port the receiver took.
	otherPort := lo.Ternary(u.Port() == "1", "2", "1")
	allow, err := webhook.ParseAllowlist("127.0.0.1:" + otherPort)
	require.NoError(t, err)

	err = webhook.Post(t.Context(), webhook.NewClientAllowing(2*time.Second, allow), webhook.Call{URL: srv.URL, Secret: testSecret, ID: "msg_1", Body: []byte(`{}`), At: time.Now()})
	require.ErrorContains(t, err, "not found in allowlist")
}

// A redirect is surfaced, never followed, even from an allowlisted host.
func TestClientDoesNotFollowRedirects(t *testing.T) {
	var hits int
	target, _ := receiver(t, func(w http.ResponseWriter, _ *http.Request) { hits++; w.WriteHeader(http.StatusOK) })
	srv, allow := receiver(t, func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL, http.StatusFound)
	})

	err := webhook.Post(t.Context(), webhook.NewClientAllowing(2*time.Second, allow), webhook.Call{URL: srv.URL, Secret: testSecret, ID: "msg_1", Body: []byte(`{}`), At: time.Now()})
	require.ErrorContains(t, err, "302")
	assert.Zero(t, hits)
}

func TestSendErrorsOnNon2xx(t *testing.T) {
	srv, allow := receiver(t, func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusInternalServerError) })

	err := webhook.Post(t.Context(), webhook.NewClientAllowing(2*time.Second, allow), webhook.Call{URL: srv.URL, Secret: testSecret, ID: "msg_1", Body: []byte(`{}`), At: time.Now()})
	require.ErrorContains(t, err, "500")
}

func TestParseAllowlistRejectsMalformedValues(t *testing.T) {
	const noPort, badPort, badHost = "is not host:port", "is not a valid port", "the host must be a name or an IP address"
	for bad, want := range map[string]string{
		"n8n": noPort, "n8n:5678,oops": noPort,
		"n8n:": badPort, "n8n:0": badPort, "n8n:70000": badPort, "n8n:http": badPort,
		":5678": badHost, "*.lan:5678": badHost, "10.0.0.0/8:80": badHost,
	} {
		_, err := webhook.ParseAllowlist(bad)
		assert.ErrorContains(t, err, want, bad)
	}
}

func TestParseAllowlistAcceptsNamesAndAddresses(t *testing.T) {
	_, err := webhook.ParseAllowlist("n8n:5678, 10.0.0.5:8080 [::1]:9000\nnode-red.lan:1880")
	require.NoError(t, err)
	_, err = webhook.ParseAllowlist("")
	require.NoError(t, err)
}
