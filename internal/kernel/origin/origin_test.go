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
		"https://Пример.рф":             "https://xn--e1afmkfd.xn--p1ai",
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
	for _, raw := range []string{"", "app.example.com", "ftp://app.example.com", "https://", "https://u:p@app.example.com",
		"https://app.example.com/app", "https://app.example.com?x=1", "https://app.example.com#top", "not a url"} {
		_, err := origin.Parse(raw)
		assert.Error(t, err, raw)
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
