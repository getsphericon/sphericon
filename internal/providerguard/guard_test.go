package providerguard_test

import (
	"os"
	"testing"
	"testing/fstest"

	"github.com/getsphericon/integrations/catalog"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/providerguard"
)

func TestApplicationUsesProviderManifests(t *testing.T) {
	registry, err := catalog.New(catalog.Options{})
	require.NoError(t, err)
	manifests, err := registry.ListProviders(t.Context())
	require.NoError(t, err)
	require.NotEmpty(t, manifests)
	found, err := providerguard.Scan(os.DirFS("../.."), manifests)
	require.NoError(t, err)
	require.Empty(t, found, "rule 6: source must take external Provider behavior from its manifest (ADR 0335)")
}

func TestProviderGuideMustMatchTheManifest(t *testing.T) {
	const registry = "internal/kernel/docslinks/links.json"
	manifests := []*v1.ProviderManifest{{
		ProviderId: "example-sync", DocumentationUrl: "https://getsphericon.com/docs/integrations/example-sync/",
	}}
	found, err := providerguard.Scan(fstest.MapFS{
		registry: {Data: []byte(`{"integration-example-sync":"/docs/integrations/example-sync"}`)},
	}, manifests)
	require.NoError(t, err)
	require.Empty(t, found)

	found, err = providerguard.Scan(fstest.MapFS{
		registry: {Data: []byte(`{"integration-example-sync":"/docs/integrations/other"}`)},
	}, manifests)
	require.NoError(t, err)
	require.NotEmpty(t, found)
}

func TestProviderGuardReportsHardcodedAdapterBehavior(t *testing.T) {
	manifests := []*v1.ProviderManifest{
		{ProviderId: "example-sync", DisplayName: "Example Sync", DataSource: &v1.DataSourceDefinition{}},
		{ProviderId: "telegram", DisplayName: "Telegram"},
		{ProviderId: "meta", DisplayName: "WhatsApp (Meta Cloud API)"},
		{ProviderId: "segment", DisplayName: "Segment", DataSource: &v1.DataSourceDefinition{}},
		{ProviderId: "postgres", DisplayName: "PostgreSQL", DataSource: &v1.DataSourceDefinition{}},
		{
			ProviderId: "ses", DisplayName: "Amazon SES",
			MailFromPermission: "ses:GetEmailIdentity", SendQuotaPermission: "ses:GetAccount",
		},
	}
	for _, tc := range []struct{ path, body string }{
		{"internal/app/startup.go", `package app; import _ "github.com/getsphericon/integrations/providers/telegram"`},
		{"internal/doctor/diagnose.go", `package doctor; import _ "github.com/getsphericon/integrations/providers/example-sync"`},
		{"internal/sources/route.go", `package sources; func route(id string) bool { return id == "example-sync" }`},
		{"internal/api/sources/segments.go", `package sources; func handle(platform string) bool { return platform == "segment" }`},
		{"internal/vocabulary/visitornamespace/namespace.go", `package visitornamespace; const Segment Namespace = "segment"; type Namespace string`},
		{"internal/api/sources/diagnostic.go", `package sources; func diagnose(platform string) string { if platform == "segment" { return "invalid" }; return "other" }`},
		{"internal/infra/eventintake/metrics.go", `package eventintake; func label() map[string]string { return map[string]string{"platform": "segment"} }`},
		{"typespec/site/resources/sources.tsp", "enum VisitorNamespace {\n  segment,\n}"},
		{"src/pages/workspace/settings/sources.tsx", `if (entry.platform === 'segment') showSetup()`},
		{"deploy/compose.yaml", `environment: { SPHERICON_SEGMENT_ENDPOINT: "https://example.org" }`},
		{"internal/kernel/docslinks/links.json", `{"integration-segment":"/docs/integrations/segment"}`},
		{"internal/sources/route.go", `package sources; func route(provider string) { switch provider { case "telegram": return } }`},
		{"config/config.go", "package config; type Config struct { Endpoint string `env:\"SPHERICON_EXAMPLE_SYNC_ENDPOINT\"` }"},
		{"internal/sources/route.go", `package sources; const endpoint = "https://api.telegram.org"`},
		{"src/pages/setup.tsx", `const hint = 'Open Example Sync and select Integrations'`},
		{"src/pages/setup.tsx", `if (entry.providerId === 'telegram') configureBot()`},
		{"src/pages/setup.tsx", "switch (entry.providerId) {\n  case 'telegram': configureBot(); break\n}"},
		{"internal/imports/route.go", `package imports; func route(provider string) bool { return provider == "postgres" }`},
		{"typespec/site/provider.tsp", "enum ProviderId {\n  telegram,\n}"},
		{"typespec/site/provider.tsp", `@doc("Open Example Sync and select Integrations")`},
		{"locales/en/translation.json", `{"setup":"Open Example Sync and select Integrations"}`},
		{"locales/es/translation.json", `{"sandbox":"En el entorno de pruebas de SES, el correo no llega a todos"}`},
		{"locales/en/translation.json", `{"quota":"Grant the ses:GetAccount permission to the access key"}`},
		{"internal/kernel/i18n/locales/en.json", `{"limit":"an SES-compatible service needs its limit"}`},
		{"internal/doctor/envelope.go", `package doctor; const hint = "allow ses:GetEmailIdentity"`},
	} {
		t.Run(tc.path, func(t *testing.T) {
			found, err := providerguard.Scan(fstest.MapFS{tc.path: {Data: []byte(tc.body)}}, manifests)
			require.NoError(t, err)
			require.NotEmpty(t, found)
		})
	}
}

func TestProviderGuardAllowsProviderIndependentBehavior(t *testing.T) {
	found, err := providerguard.Scan(fstest.MapFS{
		"internal/route.go": {Data: []byte(`package route; func find(id string, manifests map[string]int) int { meta := manifests[id]; return meta }
func use(channel string) bool { return channel == "telegram" }`)},
		"src/channel.ts":                          {Data: []byte("switch (channel) {\n case 'telegram': sendMessage(); break\n}")},
		"locales/en/translation.json":             {Data: []byte(`{"channel":"Telegram messages"}`)},
		"internal/infra/messaging/inbox/inbox.go": {Data: []byte("package inbox; const id = \"test-inbox\"")},
		"internal/route_test.go":                  {Data: []byte("package route; const id = \"example-sync\"")},
		"internal/fixtures/manifest.json":         {Data: []byte(`{"provider":"example-sync"}`)},
		"docs/provider.md":                        {Data: []byte("Configure example-sync")},
		"typespec/site/channels.tsp":              {Data: []byte("enum Channel {\n telegram,\n}")},
		"internal/db.go":                          {Data: []byte(`package db; const hint = "PostgreSQL is too old: upgrade Postgres"; const driver = "postgres"`)},
		"internal/credentials.go":                 {Data: []byte(`package credentials; const serviceTag = "smsc"`)},
		"locales/es/translation.json":             {Data: []byte(`{"relay":"Todos los envíos por SMTP","session":"SESSION"}`)},
	}, []*v1.ProviderManifest{
		{ProviderId: "telegram"},
		{ProviderId: "meta"},
		{ProviderId: "example-sync"},
		{ProviderId: "postgres", DisplayName: "PostgreSQL", DataSource: &v1.DataSourceDefinition{}},
		{ProviderId: "smsc", DisplayName: "SMSC"},
		{ProviderId: "smtp", DisplayName: "SMTP"},
		{ProviderId: "ses", DisplayName: "Amazon SES"},
	})
	require.NoError(t, err)
	require.Empty(t, found)
}
