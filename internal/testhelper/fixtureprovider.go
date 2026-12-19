package testhelper

import (
	"context"
	"testing"

	providerexec "github.com/getsphericon/integrations"
	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/integrationstest"
)

// FixtureSendingProviderID is the id of the made-up sending Provider, one the app has never heard of.
const FixtureSendingProviderID = "fixture-sender"

// FixtureBuiltInProviderID is the id of the made-up Built-in provider, one the app has never heard
// of: its senders have no Connection.
const FixtureBuiltInProviderID = "fixture-builtin"

// FixtureWarningAPIKey is the API key of the made-up sending Provider whose check finds the key
// itself wanting: a warning on the `apiKey` property.
const FixtureWarningAPIKey = "key-with-warning"

type fixtureSendingProvider struct{}

// CheckConnection accepts every account, and warns of the property `apiKey` for FixtureWarningAPIKey.
func (fixtureSendingProvider) CheckConnection(_ context.Context, req *integrationv1.CheckConnectionRequest) (*integrationv1.CheckConnectionResponse, error) {
	report := &integrationv1.CheckConnectionResponse{
		Access: integrationv1.CheckState_CHECK_STATE_AVAILABLE,
		Features: []*integrationv1.FeatureCheck{
			{Capability: integrationv1.Capability_CAPABILITY_EMAIL_SEND, Availability: integrationv1.CheckState_CHECK_STATE_AVAILABLE},
			{Capability: integrationv1.Capability_CAPABILITY_SMS_SEND, Availability: integrationv1.CheckState_CHECK_STATE_AVAILABLE},
		},
	}
	if req.GetCredentials()["apiKey"] == FixtureWarningAPIKey {
		report.Warnings = []*integrationv1.CheckWarning{{Code: integrationv1.CheckWarningCode_CHECK_WARNING_CODE_SETTING_NOT_FOUND, Property: "apiKey"}}
	}
	return report, nil
}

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

type fixtureBuiltInProvider struct{}

func (fixtureBuiltInProvider) Manifest() *integrationv1.ProviderManifest {
	return &integrationv1.ProviderManifest{
		ProviderId: FixtureBuiltInProviderID, DisplayName: "Fixture Built-in", SettingsVersion: 1, BuiltIn: true,
		Description:       "A made-up Built-in provider: it has no account.",
		Maturity:          integrationv1.Maturity_MATURITY_STABLE,
		SendersPerAccount: integrationv1.SendersPerAccount_SENDERS_PER_ACCOUNT_MANY,
		Capabilities:      []integrationv1.Capability{integrationv1.Capability_CAPABILITY_EMAIL_SEND},
		UseSchemasJson: map[string]string{
			integrationv1.Capability_CAPABILITY_EMAIL_SEND.String(): `{"$schema":"https://json-schema.org/draft/2020-12/schema","type":"object","x-identity":["label"],"properties":{"label":{"type":"string","title":"Label"}}}`,
		},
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

// FixtureBuiltInExecutor registers the made-up Built-in provider in a fresh registry, the only one
// the Instance then knows. Pass it to WithProviderExecutor.
func FixtureBuiltInExecutor(t *testing.T) providerexec.Executor {
	t.Helper()
	registry := providerexec.NewRegistry()
	if err := registry.Register(fixtureBuiltInProvider{}); err != nil {
		t.Fatal(err)
	}
	return integrationstest.Remote(t, registry)
}
