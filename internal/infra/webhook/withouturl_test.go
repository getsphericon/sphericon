package webhook_test

import (
	"context"
	"fmt"
	"net/url"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"pgregory.net/rapid"

	"github.com/getsphericon/sphericon/internal/infra/webhook"
	"github.com/getsphericon/sphericon/internal/vocabulary/webhookerror"
)

// secretTarget is the path and the query of a URL that holds a token in each.
const secretTarget = "/hooks/path-secret?token=query-secret"

// The text of a failed call says what failed and never holds the URL, which is a secret: not where the
// client names it, and not where an answer that is not HTTP repeats it.
func TestATransportFailureSaysWhatFailedWithoutTheURL(t *testing.T) {
	canceledCtx, cancel := context.WithCancel(t.Context())
	cancel()
	expiredCtx, cancelExpired := context.WithDeadline(t.Context(), time.Now().Add(-time.Minute))
	t.Cleanup(cancelExpired)
	live := t.Context
	canceled := func() context.Context { return canceledCtx }
	expired := func() context.Context { return expiredCtx }
	refusing := closedPort(t)
	closing, untrusted := answering(t, ""), selfSigned(t)
	echo := answering(t, "POST "+secretTarget+" HTTP/1.1\r\n\r\n")
	echoInHeader := answering(t, "HTTP/1.1 200 OK\r\n"+secretTarget+"\r\n\r\n")
	brokenRedirect := answering(t, "HTTP/1.1 302 Found\r\nLocation: http://[::1"+secretTarget+"\r\nContent-Length: 0\r\n\r\n")
	for _, tc := range []struct {
		name string
		ctx  func() context.Context
		// origin is where the call goes, and allowed the host:port the allowlist permits.
		origin, allowed string
		kind            webhookerror.Kind
		retried         bool
		says            string
	}{
		{"a refused address", live, "http://127.0.0.1", "", webhookerror.BlockedAddress, false, "ip: 127.0.0.1 not found in allowlist"},
		{"a deadline", expired, "http://" + refusing, refusing, webhookerror.Timeout, true, "context deadline exceeded"},
		{"an unknown host", live, "http://receiver.invalid", "", webhookerror.DNS, true, "lookup receiver.invalid"},
		{"a port nothing listens on", live, "http://" + refusing, refusing, webhookerror.ConnectionRefused, true, "connection refused"},
		{"a connection closed before the answer", live, "http://" + closing, closing, webhookerror.ConnectionReset, true, "EOF"},
		{"a self-signed certificate", live, "https://" + untrusted, untrusted, webhookerror.TLS, true, "certificate"},
		{"an answer that repeats the request", live, "http://" + echo, echo, webhookerror.Protocol, true, "malformed HTTP status code"},
		{"a header that repeats the URL", live, "http://" + echoInHeader, echoInHeader, webhookerror.Protocol, true, "malformed MIME header"},
		{"a redirect to a URL that does not parse", live, "http://" + brokenRedirect, brokenRedirect, webhookerror.Protocol, true, "failed to parse Location header"},
		{"a call given up", canceled, "http://" + refusing, refusing, webhookerror.Network, true, "context canceled"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			allow, err := webhook.ParseAllowlist(tc.allowed)
			require.NoError(t, err)

			err = webhook.Post(tc.ctx(), webhook.NewClientAllowing(5*time.Second, allow), webhook.Call{URL: tc.origin + secretTarget, Body: []byte(`{}`), At: time.Now()})

			var failure *webhook.DeliveryError
			require.ErrorAs(t, err, &failure)
			text := failure.Error()
			assert.Equal(t, tc.kind, failure.Kind, text)
			retried := webhook.Retryable(err)
			assert.Equal(t, tc.retried, retried)
			assert.Contains(t, text, tc.says)
			assert.NotContains(t, text, "secret")
			assert.NotContains(t, text, "hooks")
		})
	}
}

// The cause is still there to match: a job tells a call its stopping client cancelled from a failure.
func TestATransportFailureStillHoldsItsCause(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	err := webhook.Post(ctx, webhook.NewClient(5*time.Second), webhook.Call{URL: "http://receiver.invalid" + secretTarget, Body: []byte(`{}`), At: time.Now()})

	assert.ErrorIs(t, err, context.Canceled)
}

// A URL that does not parse fails before the call, and its error holds no part of it either.
func TestAURLThatDoesNotParseIsNotInTheError(t *testing.T) {
	err := webhook.Post(t.Context(), webhook.NewClient(5*time.Second), webhook.Call{URL: "http://receiver.example/hooks/%zz-secret?token=query-secret", Body: []byte(`{}`), At: time.Now()})

	require.ErrorContains(t, err, "invalid URL escape")
	text := err.Error()
	assert.NotContains(t, text, "secret")
	assert.NotContains(t, text, "%zz")
	assert.NotContains(t, text, "hooks")
}

// Whatever the path and the query, the text is what the cause says before it quotes them.
func TestTheTextEndsBeforeWhatTheCauseQuotes(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		target := "/" + rapid.String().Draw(rt, "path") + "?" + rapid.String().Draw(rt, "query")
		failure := &url.Error{Op: "Post", URL: "http://receiver.example" + target, Err: fmt.Errorf("malformed HTTP response %q", target)}

		text := webhook.WithoutURL(failure).Error()

		assert.Equal(rt, "malformed HTTP response", text)
	})
}
