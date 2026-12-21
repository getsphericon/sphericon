package testhelper_test

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Cloudflare's `remoteip` is optional, and production leaves it out when the client's address is
// empty: the fake accepts such a verification.
func TestFakeTurnstileAcceptsAVerificationWithoutRemoteIP(t *testing.T) {
	fake := testhelper.NewFakeTurnstile(t)
	form := url.Values{"secret": {fake.SecretKey}, "response": {fake.Pass("signup")}, "idempotency_key": {"key-1"}}
	req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, fake.Server.URL, strings.NewReader(form.Encode()))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	res, err := http.DefaultClient.Do(req)

	require.NoError(t, err)
	defer func() { require.NoError(t, res.Body.Close()) }()
	assert.Equal(t, http.StatusOK, res.StatusCode)
}
