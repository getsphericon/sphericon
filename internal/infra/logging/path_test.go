package logging_test

import (
	"encoding/json"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/infra/logging"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
)

func TestRedactedPathKeepsTheRestOfThePath(t *testing.T) {
	for path, want := range map[string]string{
		"/e/u/signed.token":                             "/e/u/{redacted}",
		"/hooks/connections/key":                        "/hooks/{redacted}",
		"/ui/join-links/abc":                            "/ui/join-links/{redacted}",
		"/ui/join-links/abc/accept":                     "/ui/join-links/{redacted}/accept",
		"/ui/preferences/abc/opt-outs":                  "/ui/preferences/{redacted}/opt-outs",
		"/ui/workspaces/7/csv-exports/abc":              "/ui/workspaces/7/csv-exports/{redacted}",
		"/ui/workspaces/7/contact-imports/9/report/abc": "/ui/workspaces/7/contact-imports/9/report/{redacted}",
		"/join/abc":                    "/join/{redacted}",
		"/invitations/abc":             "/invitations/{redacted}",
		"/ui/workspaces/7/csv-exports": "/ui/workspaces/7/csv-exports",
		"/ui/workspaces/7/settings/team/invitations/new": "/ui/workspaces/7/settings/team/invitations/new",
		"/console/invitations/new":                       "/console/invitations/new",
		"/workspaces/7/settings/team/invitations":        "/workspaces/7/settings/team/invitations",
		"/ui/workspaces/7/contact-imports/9":             "/ui/workspaces/7/contact-imports/9",
	} {
		got := logging.RedactedPath(path)

		assert.Equal(t, want, got, path)
	}
}

// Every path of a contract and every page with a parameter named like a credential is redacted,
// so a new one fails here until RedactedPath knows it, or until it is named public below.
func TestRedactedPathHidesEveryCredentialParameter(t *testing.T) {
	credentialName := regexp.MustCompile(`(?i)token|key|secret|code`)
	// Parameters whose name matches but which identify a record or a public document.
	public := []string{
		"/ui/legal-documents/{key}", "/ui/me/optional-consents/{key}", "/legal/{key}",
		"/ui/me/passkeys/{passkeyId}",
		"/ui/workspaces/{workspaceId}/tokens/{tokenId}",
		"/ui/workspaces/{workspaceId}/personal-tokens/{personalTokenId}",
		"/ui/workspaces/{workspaceId}/event-source-inputs/{inputId}/keys/{keyId}",
		"/api/tokens/{tokenId}",
		"/ui-staff/workspaces/{workspaceId}/holds/{holdKey}", "/service/workspaces/{workspaceId}/holds/{holdKey}",
	}
	routes := make([]string, 0, 1024)
	for contract, prefix := range map[string]string{
		"openapi/collect": paths.Collect, "openapi/external": paths.API, "openapi/forms": paths.Forms, "openapi/site": paths.Site,
		"openapi/staff": paths.Staff, "ee/openapi/service": paths.Service, "ee/openapi/staffee": paths.Staff,
	} {
		raw, err := os.ReadFile("../../../" + contract + ".openapi.json")
		require.NoError(t, err)
		var spec struct {
			Paths map[string]json.RawMessage `json:"paths"`
		}
		require.NoError(t, json.Unmarshal(raw, &spec))
		for path := range spec.Paths {
			routes = append(routes, prefix+path)
		}
	}
	pages, err := os.ReadFile("../../kernel/pagelinks/pages_gen.go")
	require.NoError(t, err)
	for _, page := range regexp.MustCompile(`NewEndpoint\("([^"]+)"\)`).FindAllStringSubmatch(string(pages), -1) {
		routes = append(routes, page[1])
	}

	parameter := regexp.MustCompile(`\{(\w+)\}`)
	filled := lo.Map(lo.Without(routes, public...), func(route string, _ int) string {
		return parameter.ReplaceAllStringFunc(route, func(segment string) string {
			return lo.Ternary(credentialName.MatchString(segment), "credential-value", "7")
		})
	})
	carrying := lo.Filter(filled, func(path string, _ int) bool { return strings.Contains(path, "credential-value") })

	redacted := lo.Map(carrying, func(path string, _ int) string { return logging.RedactedPath(path) })

	require.NotEmpty(t, carrying)
	left := lo.Filter(redacted, func(path string, _ int) bool { return strings.Contains(path, "credential-value") })
	assert.Empty(t, left)
}
