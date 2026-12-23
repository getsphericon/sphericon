package origin_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/kernel/origin"
)

func TestParseKeepsTheSchemeAndHostOnly(t *testing.T) {
	cases := map[string]origin.Origin{
		"https://App.Example.com":       "https://app.example.com",
		"https://app.example.com/":      "https://app.example.com",
		"http://localhost:3000":         "http://localhost:3000",
		"HTTPS://[::1]:8443":            "https://[::1]:8443",
		"https://sphericon.localhost./": "https://sphericon.localhost.",
		"https://Bücher.de":             "https://xn--bcher-kva.de",
		"https://bücher.example:8443/":  "https://xn--bcher-kva.example:8443",
	}
	for raw, want := range cases {
		got, err := origin.Parse(raw)
		require.NoError(t, err, raw)
		assert.Equal(t, want, got, raw)
	}

	padded, err := origin.Parse(" https://app.example.com ")
	require.NoError(t, err)
	assert.Equal(t, origin.Origin("https://app.example.com"), padded, "surrounding space is dropped")
}

func TestParseRefusesWhatIsNotAnOrigin(t *testing.T) {
	const badScheme, bare = "the scheme must be http or https", "it must have no path, query or fragment"
	for raw, want := range map[string]string{
		"": badScheme, "app.example.com": badScheme, "ftp://app.example.com": badScheme, "not a url": badScheme,
		"https://":                    "the host is missing",
		"https://u:p@app.example.com": "it must not carry a user name or password",
		"https://app.example.com/app": bare, "https://app.example.com?x=1": bare, "https://app.example.com#top": bare,
	} {
		_, err := origin.Parse(raw)
		assert.ErrorContains(t, err, want, raw)
	}
}

func TestHostIsTheNameWithoutPortOrTrailingDot(t *testing.T) {
	cases := map[origin.Origin]string{
		"https://app.example.com":      "app.example.com",
		"http://localhost:3000":        "localhost",
		"https://[::1]:8443":           "::1",
		"https://sphericon.localhost.": "sphericon.localhost",
		"":                             "",
	}
	for o, want := range cases {
		assert.Equal(t, want, o.Host(), o)
	}
}

func TestSecureIsHTTPS(t *testing.T) {
	assert.True(t, origin.Origin("https://app.example.com").Secure())
	assert.False(t, origin.Origin("http://localhost:3000").Secure())
	assert.False(t, origin.Origin("").Secure())
}
