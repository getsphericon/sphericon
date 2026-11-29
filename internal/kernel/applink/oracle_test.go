package applink_test

import (
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"pgregory.net/rapid"

	"github.com/getsphericon/sphericon/internal/kernel/applink"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
)

// origins are origins as origin.Parse leaves them: with a port, an IPv4 or IPv6 literal, and none.
var origins = []origin.Origin{
	"", "https://app.example", "http://localhost:8080", "http://127.0.0.1:8080", "http://[::1]:8080",
	"https://[2001:db8::1]", "https://sub.app.example:8443",
}

// pieces make up a path parameter: every character a parameter must escape, an escape of its own
// and a dot segment among them.
var pieces = []string{
	"a", "Z", "0", "-", "_", "~", ".", "..", "/", " ", "?", "#", "%", "%2F", "+", "&", "=", ";", ":",
	"@", "!", "'", "(", "[", "é", "жё", "😀",
}

func segment() *rapid.Generator[string] {
	return rapid.Custom(func(t *rapid.T) string {
		return strings.Join(rapid.SliceOf(rapid.SampledFrom(pieces)).Draw(t, "pieces"), "")
	})
}

func query() *rapid.Generator[url.Values] {
	return rapid.Custom(func(t *rapid.T) url.Values {
		return rapid.MapOf(segment(), rapid.SliceOf(segment())).Draw(t, "parameters")
	})
}

// standard is the absolute link as net/url writes it from the path and its escaped form, which is
// how On built it before a Link kept the escaped path alone: the model the link must agree with.
func standard(o origin.Origin, path, escaped string, q url.Values) string {
	scheme, host, _ := strings.Cut(o.String(), "://")
	u := url.URL{Scheme: scheme, Host: host, Path: path, RawPath: escaped, RawQuery: q.Encode()}
	return u.String()
}

// joined is the path and its escaped form of prefix and segments, as At writes them.
func joined(prefix string, segments []string) (path, escaped string) {
	prefix = strings.TrimSuffix(prefix, "/")
	escapedSegments := make([]string, len(segments))
	for i, s := range segments {
		escapedSegments[i] = url.PathEscape(s)
	}
	return strings.Join(append([]string{prefix}, segments...), "/"),
		strings.Join(append([]string{prefix}, escapedSegments...), "/")
}

func TestALinkOfAPathIsTheStandardURL(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		o := rapid.SampledFrom(origins).Draw(t, "origin")
		prefix := rapid.SampledFrom([]string{"/hooks/", "/e/o", "/l", "/"}).Draw(t, "prefix")
		segments := rapid.SliceOfN(segment(), 1, 3).Draw(t, "segments")
		q := query().Draw(t, "query")

		got := applink.At(prefix, segments...).With(q).On(o)

		path, escaped := joined(prefix, segments)
		assert.Equal(t, standard(o, path, escaped, q), got)
	})
}

func TestALinkOfAnEndpointIsTheStandardURL(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		o := rapid.SampledFrom(origins).Draw(t, "origin")
		workspace := segment().Draw(t, "workspace")
		token := segment().Draw(t, "token")
		q := query().Draw(t, "query")

		got := applink.NewEndpoint("/w/{workspace}/reports/{token}").Link(workspace, token).With(q).On(o)

		path, escaped := joined("/w", []string{workspace, "reports", token})
		assert.Equal(t, standard(o, path, escaped, q), got)
	})
}

// A parameter with no value adds nothing to the query, so the link has no lone "?".
func TestAQueryOfNoValueIsNoQuery(t *testing.T) {
	link := applink.At("/l", "x").With(url.Values{"empty": {}})

	relative := link.String()
	absolute := link.On("https://app.example")

	assert.Equal(t, "/l/x", relative)
	assert.Equal(t, "https://app.example/l/x", absolute)
}
