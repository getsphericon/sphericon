package docslinks_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/kernel/docslinks"
)

// A manifest is untrusted text that becomes a link in the frontend, so only a page about an
// integration on the project's own site is shown (ADR 0422).
func TestProviderGuide(t *testing.T) {
	const page = "https://getsphericon.com/docs/integrations/example"
	for name, tc := range map[string]struct{ raw, want string }{
		"a page":                       {page, page},
		"a trailing slash":             {page + "/", page},
		"a page no list names":         {page + "-new/setup", page + "-new/setup"},
		"a dot segment inside":         {"https://getsphericon.com/docs/integrations/other/../example", page},
		"nothing":                      {"", ""},
		"http":                         {"http://getsphericon.com/docs/integrations/example", ""},
		"no scheme":                    {"//getsphericon.com/docs/integrations/example", ""},
		"a script":                     {"javascript:alert(1)", ""},
		"an opaque address":            {"https:getsphericon.com/docs/integrations/example", ""},
		"another host":                 {"https://example.com/docs/integrations/example", ""},
		"a look-alike host":            {"https://getsphericon.com.example.com/docs/integrations/example", ""},
		"a subdomain":                  {"https://docs.getsphericon.com/docs/integrations/example", ""},
		"the site as a user":           {"https://getsphericon.com@example.com/docs/integrations/example", ""},
		"a user of the site":           {"https://someone@getsphericon.com/docs/integrations/example", ""},
		"a port":                       {"https://getsphericon.com:8443/docs/integrations/example", ""},
		"a backslash before a host":    {`https://getsphericon.com\@example.com/docs/integrations/example`, ""},
		"another part of the site":     {"https://getsphericon.com/docs/guide/api", ""},
		"the section itself":           {"https://getsphericon.com/docs/integrations/", ""},
		"a longer name of the section": {"https://getsphericon.com/docs/integrations-example", ""},
		"a way out":                    {"https://getsphericon.com/docs/integrations/../example", ""},
		"an encoded way out":           {"https://getsphericon.com/docs/integrations/%2e%2e/example", ""},
		"a query":                      {"https://getsphericon.com/docs/integrations/example?next=1", ""},
		"an empty query":               {page + "?", ""},
		"a fragment":                   {page + "#setup", ""},
		"not an address":               {"https://getsphericon.com/%zz", ""},
	} {
		t.Run(name, func(t *testing.T) {
			got := docslinks.ProviderGuide(tc.raw)

			assert.Equal(t, tc.want, got)
		})
	}
}

// For any text a manifest may hold, the guide is none or an address inside the section, which reads
// back as itself.
func FuzzProviderGuide(f *testing.F) {
	f.Add("https://getsphericon.com/docs/integrations/example/")
	f.Add("https://getsphericon.com/docs/integrations/%2e%2e/example")
	f.Add("https://getsphericon.com@example.com/docs/integrations/example")
	f.Fuzz(func(t *testing.T, raw string) {
		got := docslinks.ProviderGuide(raw)
		again := docslinks.ProviderGuide(got)
		inside := got == "" || strings.HasPrefix(got, "https://getsphericon.com/docs/integrations/")

		assert.True(t, inside, got)
		assert.Equal(t, got, again)
	})
}
