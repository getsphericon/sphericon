package external_test

import (
	"encoding/json"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// personalName matches a parameter or path-variable name that carries an email address or a phone
// number.
var personalName = regexp.MustCompile(`(?i)(e-?mail|phone|msisdn)`)

// urlInput is one place of a URL an operation reads: a path variable or a query parameter.
type urlInput struct {
	where  string
	in     string
	name   string
	format string
}

// urlInputs lists every path variable and query parameter of the contract at path, which are the
// parts of a request that proxies and traces log.
func urlInputs(t *testing.T, contractPath string) []urlInput {
	t.Helper()
	raw, err := os.ReadFile(contractPath)
	require.NoError(t, err)

	type parameter struct {
		Ref    string `json:"$ref"`
		Name   string `json:"name"`
		In     string `json:"in"`
		Schema struct {
			Format string `json:"format"`
			Ref    string `json:"$ref"`
		} `json:"schema"`
	}
	var doc struct {
		Paths map[string]map[string]json.RawMessage `json:"paths"`
		Comps struct {
			Parameters map[string]parameter `json:"parameters"`
			Schemas    map[string]struct {
				Format string `json:"format"`
			} `json:"schemas"`
		} `json:"components"`
	}
	require.NoError(t, json.Unmarshal(raw, &doc))
	require.NotEmpty(t, doc.Paths)

	var found []urlInput
	for path, item := range doc.Paths {
		for segment := range strings.SplitSeq(path, "/") {
			variable := strings.Trim(segment, "{}")
			if variable != segment {
				found = append(found, urlInput{where: path, in: "path", name: variable})
			}
		}
		for method, op := range item {
			var o struct {
				Parameters []parameter `json:"parameters"`
			}
			// Not every member of a path item is an operation; one that is not has no parameters.
			if err := json.Unmarshal(op, &o); err != nil {
				continue
			}
			for _, p := range o.Parameters {
				if name, ok := strings.CutPrefix(p.Ref, "#/components/parameters/"); ok {
					p = doc.Comps.Parameters[name]
				}
				format := p.Schema.Format
				if name, ok := strings.CutPrefix(p.Schema.Ref, "#/components/schemas/"); ok {
					format = doc.Comps.Schemas[name].Format
				}
				found = append(found, urlInput{where: strings.ToUpper(method) + " " + path, in: p.In, name: p.Name, format: format})
			}
		}
	}
	return found
}

// No operation of the external API takes an email address or a phone number in its path or query
// (ADR 0222): a URL is logged by proxies and traces, so personal data goes in a body.
func TestExternalContractTakesNoEmailOrPhoneInAURL(t *testing.T) {
	inputs := urlInputs(t, "../../../openapi/external.openapi.json")
	require.NotEmpty(t, inputs)

	for _, in := range inputs {
		assert.Falsef(t, personalName.MatchString(in.name), "%s takes %s %q, an email address or a phone number, in its URL", in.where, in.in, in.name)
		assert.NotEqualf(t, "email", in.format, "%s takes %s %q, an email address, in its URL", in.where, in.in, in.name)
	}
}
