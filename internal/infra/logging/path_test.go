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
		"/e/u/signed.token":                               "/e/u/{redacted}",
		"/hooks/events/7/key":                             "/hooks/{redacted}",
		"/site/join-links/abc":                            "/site/join-links/{redacted}",
		"/site/join-links/abc/accept":                     "/site/join-links/{redacted}/accept",
		"/site/preferences/abc/opt-outs":                  "/site/preferences/{redacted}/opt-outs",
		"/site/workspaces/7/csv-exports/abc":              "/site/workspaces/7/csv-exports/{redacted}",
		"/site/workspaces/7/contact-imports/9/report/abc": "/site/workspaces/7/contact-imports/9/report/{redacted}",
		"/join/abc":                      "/join/{redacted}",
		"/invitations/abc":               "/invitations/{redacted}",
		"/site/workspaces/7/csv-exports": "/site/workspaces/7/csv-exports",
		"/site/workspaces/7/settings/team/invitations/new": "/site/workspaces/7/settings/team/invitations/new",
		"/console/invitations/new":                         "/console/invitations/new",
		"/workspaces/7/settings/team/invitations":          "/workspaces/7/settings/team/invitations",
		"/site/workspaces/7/contact-imports/9":             "/site/workspaces/7/contact-imports/9",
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
		"/site/legal-documents/{key}", "/site/me/optional-consents/{key}", "/legal/{key}",
		"/site/me/passkeys/{passkeyId}",
		"/site/workspaces/{workspaceId}/tokens/{tokenId}",
		"/site/workspaces/{workspaceId}/personal-tokens/{personalTokenId}",
		"/site/workspaces/{workspaceId}/event-source-inputs/{inputId}/keys/{keyId}",
		"/api/tokens/{tokenId}",
		"/staff/workspaces/{workspaceId}/holds/{holdKey}", "/service/workspaces/{workspaceId}/holds/{holdKey}",
	}
	routes := make([]string, 0, 1024)
	for contract, prefix := range map[string]string{
		"collect": paths.Collect, "external": paths.API, "forms": paths.Forms, "service": paths.Service,
		"site": paths.Site, "staff": paths.Staff, "staffee": paths.Staff,
	} {
		raw, err := os.ReadFile("../../../openapi/" + contract + ".openapi.json")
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
