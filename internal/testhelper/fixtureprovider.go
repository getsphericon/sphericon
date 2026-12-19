package testhelper

import (
	"testing"

	providerexec "github.com/getsphericon/integrations"
	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/integrationstest"
)

// FixtureSendingProviderID is the id of the made-up sending Provider, one the app has never heard of.
const FixtureSendingProviderID = "fixture-sender"

type fixtureSendingProvider struct{}

func (fixtureSendingProvider) Manifest() *integrationv1.ProviderManifest {
	const (
		draft = `"$schema":"https://json-schema.org/draft/2020-12/schema","type":"object"`
	)
	return &integrationv1.ProviderManifest{
		ProviderId: FixtureSendingProviderID, DisplayName: "Fixture Sender", SettingsVersion: 1,
		Description:       "A made-up Provider that sends email, SMS and Telegram messages.",
		DocumentationUrl:  "https://example.com/fixture-sender",
		Maturity:          integrationv1.Maturity_MATURITY_STABLE,
		SendersPerAccount: integrationv1.SendersPerAccount_SENDERS_PER_ACCOUNT_ONE,
		AccountNoun:       "workspace", AccountNounPlural: "workspaces",
		Capabilities: []integrationv1.Capability{
			integrationv1.Capability_CAPABILITY_EMAIL_SEND,
			integrationv1.Capability_CAPABILITY_SMS_SEND,
			integrationv1.Capability_CAPABILITY_TELEGRAM_BOT,
		},
		AccountSchemaJson: `{` + draft + `,"required":["apiKey"],"properties":{"apiKey":{"type":"string","title":"API key","writeOnly":true}}}`,
		UseSchemasJson: map[string]string{
			integrationv1.Capability_CAPABILITY_EMAIL_SEND.String():   `{` + draft + `,"required":["from"],"x-identity":["from"],"properties":{"from":{"type":"string","title":"From address"}}}`,
			integrationv1.Capability_CAPABILITY_SMS_SEND.String():     `{` + draft + `,"required":["from"],"x-identity":["from"],"properties":{"from":{"type":"string","title":"From number"}}}`,
			integrationv1.Capability_CAPABILITY_TELEGRAM_BOT.String(): `{` + draft + `,"required":["chat"],"x-identity":["chat"],"properties":{"chat":{"type":"string","title":"Chat"}}}`,
		},
		InboundAdapters: []*integrationv1.InboundAdapter{{
			Name: "fixture-hook", SigningScheme: "hmac-sha256",
			SecretSchemaJson: `{` + draft + `,"required":["secret"],"properties":{"secret":{"type":"string","title":"Secret","writeOnly":true}}}`,
		}},
	}
}

// FixtureSendingExecutor registers the made-up sending Provider in a fresh registry, the only one
// the Instance then knows, the way the event source test registers its own. Pass it to
// WithProviderExecutor.
func FixtureSendingExecutor(t *testing.T) providerexec.Executor {
	t.Helper()
	registry := providerexec.NewRegistry()
	if err := registry.Register(fixtureSendingProvider{}); err != nil {
		t.Fatal(err)
	}
	return integrationstest.Remote(t, registry)
}
