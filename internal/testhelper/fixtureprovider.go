package testhelper

import (
	"context"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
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

// FixtureUncheckedFrom is the From address of an email sender of the made-up sending Provider that its
// account does not know: the check warns of the property `from`.
const FixtureUncheckedFrom = "ghost@example.com"

type fixtureSendingProvider struct{}

// CheckConnection accepts every account, and warns of the property `apiKey` for FixtureWarningAPIKey
// and of `from` for a sender that sets FixtureUncheckedFrom.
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
	if req.GetUseSettings()["from"] == FixtureUncheckedFrom {
		report.Warnings = append(report.Warnings, &integrationv1.CheckWarning{Code: integrationv1.CheckWarningCode_CHECK_WARNING_CODE_SETTING_NOT_FOUND, Property: "from"})
	}
	return report, nil
}

// FixtureHookSignatureHeader is the header the made-up Provider's `fixture-hook` adapter reads its
// secret from, and FixtureHookDestination the address every verified callback reports as a hard
// bounce.
const (
	FixtureHookSignatureHeader = "X-Fixture-Signature"
	FixtureHookDestination     = "alice@example.com"
)

// VerifyCallback is the `fixture-hook` adapter: a callback whose signature header is the adapter's
// secret reports a hard bounce of FixtureHookDestination, any other is unauthentic.
func (fixtureSendingProvider) VerifyCallback(_ context.Context, req *integrationv1.VerifyCallbackRequest) (*integrationv1.VerifyCallbackResponse, error) {
	if req.GetSettings()["adapter"] != "fixture-hook" {
		return &integrationv1.VerifyCallbackResponse{Outcome: integrationv1.CallbackOutcome_CALLBACK_OUTCOME_UNSUPPORTED}, nil
	}
	secret := req.GetCredentials()["secret"]
	for _, header := range req.GetHeaders() {
		if !strings.EqualFold(header.GetName(), FixtureHookSignatureHeader) {
			continue
		}
		for _, value := range header.GetValues() {
			if secret != "" && string(value) == secret {
				return &integrationv1.VerifyCallbackResponse{
					Outcome: integrationv1.CallbackOutcome_CALLBACK_OUTCOME_VERIFIED,
					Result: &integrationv1.VerifyCallbackResponse_Notices{Notices: &integrationv1.DeliveryNotices{Notices: []*integrationv1.DeliveryNotice{{
						EventId: "fixture-event-1", Status: integrationv1.DeliveryStatus_DELIVERY_STATUS_BOUNCED, Destination: FixtureHookDestination,
						Email: &integrationv1.EmailDeliveryDetails{HardBounce: true, SendingDomain: "codebasics.dev"},
					}}}},
				}, nil
			}
		}
	}
	return &integrationv1.VerifyCallbackResponse{Outcome: integrationv1.CallbackOutcome_CALLBACK_OUTCOME_UNAUTHENTIC}, nil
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
			integrationv1.Capability_CAPABILITY_EMAIL_SEND.String():   `{` + draft + `,"required":["from"],"x-identity":["from"],"x-checked":["from"],"properties":{"from":{"type":"string","title":"From address"}}}`,
			integrationv1.Capability_CAPABILITY_SMS_SEND.String():     `{` + draft + `,"required":["from"],"x-identity":["from"],"properties":{"from":{"type":"string","title":"From number"}}}`,
			integrationv1.Capability_CAPABILITY_TELEGRAM_BOT.String(): `{` + draft + `,"required":["chat"],"x-identity":["chat"],"properties":{"chat":{"type":"string","title":"Chat"}}}`,
		},
		InboundAdapters: []*integrationv1.InboundAdapter{{
			Name: "fixture-hook", SigningScheme: "hmac-sha256",
			SecretSchemaJson: `{` + draft + `,"required":["secret"],"properties":{"secret":{"type":"string","title":"Secret","writeOnly":true}}}`,
		}},
	}
}

// FixtureSendingManifest is the made-up sending Provider's manifest, for a test that registers a
// variation of it (another id, no Inbound adapter) in a catalog of its own.
func FixtureSendingManifest() *integrationv1.ProviderManifest {
	return fixtureSendingProvider{}.Manifest()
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

// FixtureProvidersExecutor registers the made-up sending Provider and the made-up Built-in provider
// in one fresh registry, the only ones the Instance then knows. Pass it to WithProviderExecutor.
func FixtureProvidersExecutor(t *testing.T) providerexec.Executor {
	t.Helper()
	registry := providerexec.NewRegistry()
	for _, provider := range []providerexec.Provider{fixtureSendingProvider{}, fixtureBuiltInProvider{}} {
		if err := registry.Register(provider); err != nil {
			t.Fatal(err)
		}
	}
	return integrationstest.Remote(t, registry)
}

// FixtureHookedProviderID is the id of the made-up Provider that registers a sender's hook URL at
// its side (ADR 0319): one sender per account, an account identified by its `apiKey`, and one
// Inbound adapter whose secret the app generates.
const FixtureHookedProviderID = "fixture-hooked"

// FixtureHookCall is one ConfigureHook call the made-up hooked Provider received.
type FixtureHookCall struct {
	Action integrationv1.HookAction
	// Capability is the Capability of the sender the call is for.
	Capability integrationv1.Capability
	URL        string
	Secret     string
	APIKey     string
	Discard    bool
	Username   string
}

// FixtureHookRecorder is the calls the made-up hooked Provider received, in order.
type FixtureHookRecorder struct {
	mu    sync.Mutex
	calls []FixtureHookCall
}

// Received is a copy of what the Provider was asked so far.
func (r *FixtureHookRecorder) Received() []FixtureHookCall {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.calls)
}

type fixtureHookedProvider struct{ recorder *FixtureHookRecorder }

func (p fixtureHookedProvider) ConfigureHook(_ context.Context, req *integrationv1.ConfigureHookRequest) (*integrationv1.ConfigureHookResponse, error) {
	p.recorder.mu.Lock()
	defer p.recorder.mu.Unlock()
	p.recorder.calls = append(p.recorder.calls, FixtureHookCall{
		Action: req.GetAction(), Capability: req.GetCapability(), URL: req.GetUrl(), Secret: req.GetSecret(), APIKey: req.GetCredentials()["apiKey"],
		Discard: req.GetDiscardPending(), Username: req.GetSettings()["username"],
	})
	return &integrationv1.ConfigureHookResponse{Registered: req.GetAction() == integrationv1.HookAction_HOOK_ACTION_REGISTER}, nil
}

func (fixtureHookedProvider) Manifest() *integrationv1.ProviderManifest {
	const draft = `"$schema":"https://json-schema.org/draft/2020-12/schema","type":"object"`
	return &integrationv1.ProviderManifest{
		ProviderId: FixtureHookedProviderID, DisplayName: "Fixture Hooked", SettingsVersion: 1,
		Description:       "A made-up Provider that registers its senders' hook URLs.",
		Maturity:          integrationv1.Maturity_MATURITY_STABLE,
		SendersPerAccount: integrationv1.SendersPerAccount_SENDERS_PER_ACCOUNT_ONE,
		AccountNoun:       "workspace", AccountNounPlural: "workspaces",
		Capabilities:      []integrationv1.Capability{integrationv1.Capability_CAPABILITY_EMAIL_SEND, integrationv1.Capability_CAPABILITY_HOOK_SETUP},
		AccountSchemaJson: `{` + draft + `,"required":["apiKey"],"x-identity":["apiKey"],"properties":{"apiKey":{"type":"string","title":"API key","writeOnly":true}}}`,
		UseSchemasJson: map[string]string{
			integrationv1.Capability_CAPABILITY_EMAIL_SEND.String(): `{` + draft + `,"required":["username"],"x-identity":["username"],"properties":{"username":{"type":"string","title":"Username"}}}`,
		},
		InboundAdapters: []*integrationv1.InboundAdapter{{
			Name: "fixture-hook", SigningScheme: "hmac-sha256",
			SecretSchemaJson: `{` + draft + `,"required":["secret"],"properties":{"secret":{"type":"string","title":"Secret","writeOnly":true}}}`,
		}},
	}
}

// FixtureHookedExecutor registers the made-up hooked Provider in a fresh registry, the only one the
// Instance then knows, and returns the recorder of its ConfigureHook calls. Pass the executor to
// WithProviderExecutor.
func FixtureHookedExecutor(t *testing.T) (providerexec.Executor, *FixtureHookRecorder) {
	t.Helper()
	recorder := &FixtureHookRecorder{}
	registry := providerexec.NewRegistry()
	if err := registry.Register(fixtureHookedProvider{recorder: recorder}); err != nil {
		t.Fatal(err)
	}
	return integrationstest.Remote(t, registry), recorder
}

// FixtureSMSHookProviderID is the id of the made-up SMS Provider that points its senders' callbacks
// at the app's hook URL: its sender is an exclusive resource of its account, and it declares both
// the hook operation and callback setup.
const FixtureSMSHookProviderID = "fixture-sms-hook"

type fixtureSMSHookProvider struct {
	recorder *FixtureHookRecorder
	legacy   *atomic.Int32
}

func (fixtureSMSHookProvider) CheckConnection(context.Context, *integrationv1.CheckConnectionRequest) (*integrationv1.CheckConnectionResponse, error) {
	return &integrationv1.CheckConnectionResponse{
		Access: integrationv1.CheckState_CHECK_STATE_AVAILABLE,
		Features: []*integrationv1.FeatureCheck{
			{Capability: integrationv1.Capability_CAPABILITY_SMS_SEND, Availability: integrationv1.CheckState_CHECK_STATE_AVAILABLE},
		},
	}, nil
}

// ListOptions offers the number the sender names, the way a Provider lists the numbers of an account.
func (fixtureSMSHookProvider) ListOptions(_ context.Context, req *integrationv1.ListOptionsRequest) (*integrationv1.ListOptionsResponse, error) {
	if req.GetSelectedValue() == "" {
		return &integrationv1.ListOptionsResponse{}, nil
	}
	return &integrationv1.ListOptionsResponse{Options: []*integrationv1.ResourceOption{{Value: req.GetSelectedValue(), Label: req.GetSelectedValue()}}}, nil
}

func (p fixtureSMSHookProvider) ConfigureHook(_ context.Context, req *integrationv1.ConfigureHookRequest) (*integrationv1.ConfigureHookResponse, error) {
	p.recorder.mu.Lock()
	defer p.recorder.mu.Unlock()
	p.recorder.calls = append(p.recorder.calls, FixtureHookCall{
		Action: req.GetAction(), Capability: req.GetCapability(), URL: req.GetUrl(), Secret: req.GetSecret(),
		APIKey: req.GetCredentials()["apiKey"], Discard: req.GetDiscardPending(), Username: req.GetSettings()["from"],
	})
	return &integrationv1.ConfigureHookResponse{Registered: req.GetAction() == integrationv1.HookAction_HOOK_ACTION_REGISTER}, nil
}

// ConfigureSMSCallback is the operation the hook operation replaced: it counts a call so that a test
// sees the app never asks for it.
func (p fixtureSMSHookProvider) ConfigureSMSCallback(context.Context, *integrationv1.ConfigureSMSCallbackRequest) (*integrationv1.ConfigureSMSCallbackResponse, error) {
	p.legacy.Add(1)
	return &integrationv1.ConfigureSMSCallbackResponse{Registered: true}, nil
}

func (fixtureSMSHookProvider) ReadSMSCallback(context.Context, *integrationv1.ReadSMSCallbackRequest) (*integrationv1.ReadSMSCallbackResponse, error) {
	return &integrationv1.ReadSMSCallbackResponse{}, nil
}

func (fixtureSMSHookProvider) Manifest() *integrationv1.ProviderManifest {
	const draft = `"$schema":"https://json-schema.org/draft/2020-12/schema","type":"object"`
	return &integrationv1.ProviderManifest{
		ProviderId: FixtureSMSHookProviderID, DisplayName: "Fixture SMS Hook", SettingsVersion: 1,
		Description:       "A made-up SMS Provider that registers its senders' callbacks.",
		Maturity:          integrationv1.Maturity_MATURITY_STABLE,
		SendersPerAccount: integrationv1.SendersPerAccount_SENDERS_PER_ACCOUNT_MANY,
		AccountNoun:       "workspace", AccountNounPlural: "workspaces",
		Capabilities: []integrationv1.Capability{
			integrationv1.Capability_CAPABILITY_SMS_SEND,
			integrationv1.Capability_CAPABILITY_SMS_CALLBACK_SETUP,
			integrationv1.Capability_CAPABILITY_HOOK_SETUP,
		},
		AccountSchemaJson: `{` + draft + `,"required":["apiKey"],"properties":{"apiKey":{"type":"string","title":"API key","writeOnly":true}}}`,
		UseSchemasJson: map[string]string{
			integrationv1.Capability_CAPABILITY_SMS_SEND.String(): `{` + draft + `,"additionalProperties":false,"required":["from"],"x-identity":["from"],"properties":{"from":{"type":"string","title":"From number","x-options":{"source":"senders","exclusive":true}}}}`,
		},
	}
}

// FixtureSMSHookExecutor registers the made-up SMS hook Provider in a fresh registry, the only one the
// Instance then knows. It returns the recorder of its ConfigureHook calls and the count of
// ConfigureSMSCallback calls it received. Pass the executor to WithProviderExecutor.
func FixtureSMSHookExecutor(t *testing.T) (providerexec.Executor, *FixtureHookRecorder, *atomic.Int32) {
	t.Helper()
	recorder, legacy := &FixtureHookRecorder{}, &atomic.Int32{}
	registry := providerexec.NewRegistry()
	if err := registry.Register(fixtureSMSHookProvider{recorder: recorder, legacy: legacy}); err != nil {
		t.Fatal(err)
	}
	return integrationstest.Remote(t, registry), recorder, legacy
}
