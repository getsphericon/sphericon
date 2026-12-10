package testhelper

import (
	"net/http"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// RateLimitItems reads a `RateLimit` or `RateLimit-Policy` header of the IETF draft
// (draft-ietf-httpapi-ratelimit-headers): each policy named by the header with its integer
// parameters by name (`q` and `w` of a policy, `a` and `w` of a service limit). The header must be
// present and every item well formed.
func RateLimitItems(tb testing.TB, header http.Header, name string) map[string]map[string]int {
	tb.Helper()
	value := header.Get(name)
	require.NotEmpty(tb, value, "the %s header", name)
	items := map[string]map[string]int{}
	for item := range strings.SplitSeq(value, ",") {
		parts := strings.Split(strings.TrimSpace(item), ";")
		policy, err := strconv.Unquote(parts[0])
		require.NoError(tb, err, "the policy of %q in %s", item, name)
		params := map[string]int{}
		for _, param := range parts[1:] {
			key, raw, ok := strings.Cut(param, "=")
			require.True(tb, ok, "the parameter %q of %q in %s", param, item, name)
			n, err := strconv.Atoi(raw)
			require.NoError(tb, err, "the parameter %q of %q in %s", param, item, name)
			params[key] = n
		}
		require.NotContains(tb, items, policy, "%s names %q twice", name, policy)
		items[policy] = params
	}
	return items
}

// AssertNoLegacyRateLimitHeaders checks that a response carries none of the `X-RateLimit-*`
// headers the server no longer writes (ADR 0222).
func AssertNoLegacyRateLimitHeaders(tb testing.TB, header http.Header) {
	tb.Helper()
	var legacy []string
	for name := range header {
		if strings.HasPrefix(strings.ToLower(name), "x-ratelimit") {
			legacy = append(legacy, name)
		}
	}
	assert.Empty(tb, legacy, "X-RateLimit-* headers on the response")
}
