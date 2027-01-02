package testhelper

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"sync"
	"testing"

	providerexec "github.com/getsphericon/integrations"
	integrationexecutor "github.com/getsphericon/integrations/executor"
	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/samber/lo"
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
const FixtureUncheckedFrom = "ghost@mail.initech.test"

// SettingsSchema is the JSON Schema of a made-up Provider's settings: an object of the draft the catalog
// takes, with the keywords of a JSON object.
func SettingsSchema(keywords string) string {
	var schema map[string]any
	lo.Must0(json.Unmarshal([]byte(keywords), &schema))
	schema["$schema"] = "https://json-schema.org/draft/2020-12/schema"
	schema["type"] = "object"
	return string(lo.Must(json.Marshal(schema)))
}

type fixtureSendingProvider struct{}

func (p fixtureSendingProvider) Provider() providerexec.Provider {
	// An empty Registry answers what no test asks of it as unsupported.
	return providerexec.Provider{Manifest: p.Manifest(), Callbacks: p, Connection: p, Email: integrationexecutor.NewRegistry(), SMS: integrationexecutor.NewRegistry(), Telegram: integrationexecutor.NewRegistry()}
}

// CheckConnection accepts every account, and warns of the property `apiKey` for FixtureWarningAPIKey
// and of `from` for a sender that sets FixtureUncheckedFrom.
func (fixtureSendingProvider) CheckConnection(_ context.Context, req *integrationv1.CheckConnectionRequest) (*integrationv1.CheckConnectionResponse, error) {
	report := &integrationv1.CheckConnectionResponse{
		Access: integrationv1.CheckState_CHECK_STATE_AVAILABLE,
		Features: []*integrationv1.FeatureCheck{
			{Capability: integrationv1.Capability_CAPABILITY_EMAIL_SEND, Availability: integrationv1.CheckState_CHECK_STATE_AVAILABLE},
			{Capability: integrationv1.Capability_CAPABILITY_SMS_SEND, Availability: integrationv1.CheckState_CHECK_STATE_AVAILABLE},
			{
				Capability: integrationv1.Capability_CAPABILITY_TELEGRAM_BOT, Availability: integrationv1.CheckState_CHECK_STATE_AVAILABLE,
				UseSettings: map[string]string{"chat": "shop_bulletin"},
			},
		},
	}
	if req.GetAccount().GetCredentials().GetValues()["apiKey"] == FixtureWarningAPIKey {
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
	secret := req.GetAccount().GetCredentials().GetValues()["secret"]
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
	return &integrationv1.ProviderManifest{
		ProviderId: FixtureSendingProviderID, DisplayName: "Fixture Sender", SettingsVersion: 1, SettingsVersionsRead: []uint32{1},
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
		AccountSchemaJson: SettingsSchema(`{"required":["apiKey"],"properties":{"apiKey":{"type":"string","title":"API key","writeOnly":true}}}`),
		UseSchemasJson: map[string]string{
			integrationv1.Capability_CAPABILITY_EMAIL_SEND.String():   SettingsSchema(`{"required":["from"],"x-identity":["from"],"x-checked":["from"],"properties":{"from":{"type":"string","title":"From address"}}}`),
			integrationv1.Capability_CAPABILITY_SMS_SEND.String():     SettingsSchema(`{"required":["from"],"x-identity":["from"],"properties":{"from":{"type":"string","title":"From number"}}}`),
			integrationv1.Capability_CAPABILITY_TELEGRAM_BOT.String(): SettingsSchema(`{"required":["chat"],"x-identity":["chat"],"properties":{"chat":{"type":"string","title":"Chat","readOnly":true}}}`),
		},
		RequestHeaders: []string{FixtureHookSignatureHeader},
		InboundAdapters: []*integrationv1.InboundAdapter{{
			Name: "fixture-hook", SigningScheme: "hmac-sha256",
			SecretSchemaJson: SettingsSchema(`{"required":["secret"],"properties":{"secret":{"type":"string","title":"Secret","writeOnly":true}}}`),
		}},
	}
}

// FixtureSendingManifest is the made-up sending Provider's manifest, for a test that registers a
// variation of it (another id, no Inbound adapter) in a catalog of its own.
func FixtureSendingManifest() *integrationv1.ProviderManifest {
	return fixtureSendingProvider{}.Manifest()
}

type fixtureBuiltInProvider struct{}

func (p fixtureBuiltInProvider) Provider() providerexec.Provider {
	// An empty Registry answers what no test asks of it as unsupported.
	return providerexec.Provider{Manifest: p.Manifest(), Email: integrationexecutor.NewRegistry()}
}

func (fixtureBuiltInProvider) Manifest() *integrationv1.ProviderManifest {
	return &integrationv1.ProviderManifest{
		ProviderId: FixtureBuiltInProviderID, DisplayName: "Fixture Built-in", SettingsVersion: 1, SettingsVersionsRead: []uint32{1}, BuiltIn: true,
		Description:       "A made-up Built-in provider: it has no account.",
		Maturity:          integrationv1.Maturity_MATURITY_STABLE,
		SendersPerAccount: integrationv1.SendersPerAccount_SENDERS_PER_ACCOUNT_MANY,
		Capabilities:      []integrationv1.Capability{integrationv1.Capability_CAPABILITY_EMAIL_SEND},
		UseSchemasJson: map[string]string{
			integrationv1.Capability_CAPABILITY_EMAIL_SEND.String(): SettingsSchema(`{"x-identity":["label"],"properties":{"label":{"type":"string","title":"Label"}}}`),
		},
	}
}

// fixtureExecutor registers providers in a fresh registry, behind the gRPC client when remote.
func fixtureExecutor(t *testing.T, remote bool, providers ...providerexec.Provider) providerexec.Executor {
	t.Helper()
	registry := integrationexecutor.NewRegistry()
	for i := range providers {
		if err := registry.Register(providers[i]); err != nil {
			t.Fatal(err)
		}
	}
	if remote {
		return integrationstest.Remote(t, registry)
	}
	return registry
}

// FixtureSendingExecutor registers the made-up sending Provider in a fresh registry, the only one
// the Instance then knows, the way the event source test registers its own. Pass it to
// WithProviderExecutor.
func FixtureSendingExecutor(t *testing.T) providerexec.Executor {
	t.Helper()
	return fixtureExecutor(t, true, fixtureSendingProvider{}.Provider())
}

// FixtureBuiltInExecutor registers the made-up Built-in provider in a fresh registry, the only one
// the Instance then knows. Pass it to WithProviderExecutor.
func FixtureBuiltInExecutor(t *testing.T) providerexec.Executor {
	t.Helper()
	return fixtureExecutor(t, true, fixtureBuiltInProvider{}.Provider())
}

// FixtureProvidersExecutor registers the made-up sending Provider and the made-up Built-in provider
// in one fresh registry, the only ones the Instance then knows. Pass it to WithProviderExecutor.
func FixtureProvidersExecutor(t *testing.T) providerexec.Executor {
	t.Helper()
	return fixtureExecutor(t, true, fixtureSendingProvider{}.Provider(), fixtureBuiltInProvider{}.Provider())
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
	urls      map[string]string
	mu        sync.Mutex
	calls     []FixtureHookCall
	loseReply bool
	failRead  bool
	// meanwhileConfigure and meanwhileInspect run while the next call of their kind waits for its answer.
	meanwhileConfigure, meanwhileInspect func()
}

// OnNextConfigure runs fn once, while the next ConfigureHook call waits for its answer: the Provider
// has done what it was asked and has not said so yet.
func (r *FixtureHookRecorder) OnNextConfigure(fn func()) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.meanwhileConfigure = fn
}

// OnNextInspect runs fn once, while the next InspectHook call waits for its answer.
func (r *FixtureHookRecorder) OnNextInspect(fn func()) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.meanwhileInspect = fn
}

// wait runs what was set to happen while a call waits, outside the recorder's lock so fn may call the
// Provider again.
func (r *FixtureHookRecorder) wait(pending *func()) {
	r.mu.Lock()
	fn := *pending
	*pending = nil
	r.mu.Unlock()
	if fn != nil {
		fn()
	}
}

// URL is the hook URL the Provider holds for the account's sender, blank when it holds none.
func (r *FixtureHookRecorder) URL(account, sender string) string {
	r.mu.Lock()
	defer r.mu.Unlock()
	key := account
	if sender != "" {
		key += "/" + sender
	}
	return r.urls[key]
}

// Received is a copy of what the Provider was asked so far.
func (r *FixtureHookRecorder) Received() []FixtureHookCall {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.calls)
}

// HoldURL simulates another route taking over the provider's endpoint.
func (r *FixtureHookRecorder) HoldURL(account, sender, address string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	key := account
	if sender != "" {
		key += "/" + sender
	}
	r.urls[key] = address
}

// LoseNextReply interrupts the next write response and the first ownership read after it.
func (r *FixtureHookRecorder) LoseNextReply() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.loseReply = true
}

func (r *FixtureHookRecorder) inspect(key string) *integrationv1.InspectHookResponse {
	defer r.wait(&r.meanwhileInspect)
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.failRead {
		r.failRead = false
		return &integrationv1.InspectHookResponse{Issue: &integrationv1.Issue{Kind: integrationv1.IssueKind_ISSUE_KIND_TEMPORARILY_UNAVAILABLE}}
	}
	return &integrationv1.InspectHookResponse{Url: r.urls[key]}
}

func (r *FixtureHookRecorder) configure(key string, req *integrationv1.ConfigureHookRequest) (*integrationv1.ConfigureHookResponse, error) {
	if r.urls == nil {
		r.urls = make(map[string]string)
	}
	current := r.urls[key]
	if req.GetAction() == integrationv1.HookAction_HOOK_ACTION_RELEASE {
		if current == req.GetUrl() {
			delete(r.urls, key)
		}
		return &integrationv1.ConfigureHookResponse{HeldElsewhere: current != "" && current != req.GetUrl()}, nil
	}
	if current != "" && current != req.GetUrl() && current != req.GetPreviousUrl() {
		return &integrationv1.ConfigureHookResponse{HeldElsewhere: true}, nil
	}
	r.urls[key] = req.GetUrl()
	if r.loseReply {
		r.loseReply, r.failRead = false, true
		return nil, errors.New("fixture lost the reply after writing the hook")
	}
	return &integrationv1.ConfigureHookResponse{Registered: true}, nil
}

// record keeps the ConfigureHook call, with the sender's username, and configures the hook under key.
func (r *FixtureHookRecorder) record(key, username string, req *integrationv1.ConfigureHookRequest) (*integrationv1.ConfigureHookResponse, error) {
	defer r.wait(&r.meanwhileConfigure)
	r.mu.Lock()
	defer r.mu.Unlock()
	r.calls = append(r.calls, FixtureHookCall{
		Action: req.GetAction(), Capability: req.GetCapability(), URL: req.GetUrl(), Secret: req.GetSecret(), APIKey: req.GetAccount().GetCredentials().GetValues()["apiKey"],
		Discard: req.GetDiscardPending(), Username: username,
	})
	return r.configure(key, req)
}

type fixtureHookedProvider struct{ recorder *FixtureHookRecorder }

func (p fixtureHookedProvider) Provider() providerexec.Provider {
	// An empty Registry answers what no test asks of it as unsupported.
	return providerexec.Provider{Manifest: p.Manifest(), Hooks: p, Email: integrationexecutor.NewRegistry(), Callbacks: integrationexecutor.NewRegistry()}
}

func (p fixtureHookedProvider) ConfigureHook(_ context.Context, req *integrationv1.ConfigureHookRequest) (*integrationv1.ConfigureHookResponse, error) {
	return p.recorder.record(req.GetAccount().GetCredentials().GetValues()["apiKey"], req.GetSettings()["username"], req)
}

func (p fixtureHookedProvider) InspectHook(_ context.Context, req *integrationv1.InspectHookRequest) (*integrationv1.InspectHookResponse, error) {
	return p.recorder.inspect(req.GetAccount().GetCredentials().GetValues()["apiKey"]), nil
}

func (fixtureHookedProvider) Manifest() *integrationv1.ProviderManifest {
	return &integrationv1.ProviderManifest{
		ProviderId: FixtureHookedProviderID, DisplayName: "Fixture Hooked", SettingsVersion: 1, SettingsVersionsRead: []uint32{1},
		Description:       "A made-up Provider that registers its senders' hook URLs.",
		Maturity:          integrationv1.Maturity_MATURITY_STABLE,
		SendersPerAccount: integrationv1.SendersPerAccount_SENDERS_PER_ACCOUNT_ONE,
		AccountNoun:       "workspace", AccountNounPlural: "workspaces",
		Capabilities:      []integrationv1.Capability{integrationv1.Capability_CAPABILITY_EMAIL_SEND, integrationv1.Capability_CAPABILITY_HOOK_SETUP},
		AccountSchemaJson: SettingsSchema(`{"required":["apiKey"],"x-identity":["apiKey"],"properties":{"apiKey":{"type":"string","title":"API key","writeOnly":true}}}`),
		UseSchemasJson: map[string]string{
			integrationv1.Capability_CAPABILITY_EMAIL_SEND.String(): SettingsSchema(`{"required":["username"],"x-identity":["username"],"properties":{"username":{"type":"string","title":"Username"}}}`),
		},
		RequestHeaders: []string{FixtureHookSignatureHeader},
		InboundAdapters: []*integrationv1.InboundAdapter{{
			Name: "fixture-hook", SigningScheme: "hmac-sha256",
			SecretSchemaJson: SettingsSchema(`{"required":["secret"],"properties":{"secret":{"type":"string","title":"Secret","writeOnly":true}}}`),
		}},
	}
}

// FixtureHookedExecutor registers the made-up hooked Provider in a fresh registry, the only one the
// Instance then knows, and returns the recorder of its ConfigureHook calls. Pass the executor to
// WithProviderExecutor.
func FixtureHookedExecutor(t *testing.T, remote bool) (providerexec.Executor, *FixtureHookRecorder) {
	t.Helper()
	recorder := &FixtureHookRecorder{urls: make(map[string]string)}
	return fixtureExecutor(t, remote, fixtureHookedProvider{recorder: recorder}.Provider()), recorder
}

// FixtureSMSHookProviderID is the id of the made-up SMS Provider that points its senders' callbacks
// at the app's hook URL: its sender is an exclusive resource of its account, and it declares
// hook setup.
const FixtureSMSHookProviderID = "fixture-sms-hook"

type fixtureSMSHookProvider struct {
	recorder *FixtureHookRecorder
}

func (p fixtureSMSHookProvider) Provider() providerexec.Provider {
	// An empty Registry answers what no test asks of it as unsupported.
	return providerexec.Provider{Manifest: p.Manifest(), Connection: p, Hooks: p, Options: p, SMS: integrationexecutor.NewRegistry()}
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
	return p.recorder.record(req.GetAccount().GetCredentials().GetValues()["apiKey"]+"/"+req.GetSettings()["from"], req.GetSettings()["from"], req)
}

func (p fixtureSMSHookProvider) InspectHook(_ context.Context, req *integrationv1.InspectHookRequest) (*integrationv1.InspectHookResponse, error) {
	return p.recorder.inspect(req.GetAccount().GetCredentials().GetValues()["apiKey"] + "/" + req.GetSettings()["from"]), nil
}

func (fixtureSMSHookProvider) Manifest() *integrationv1.ProviderManifest {
	return &integrationv1.ProviderManifest{
		ProviderId: FixtureSMSHookProviderID, DisplayName: "Fixture SMS Hook", SettingsVersion: 1, SettingsVersionsRead: []uint32{1},
		Description:       "A made-up SMS Provider that registers its senders' callbacks.",
		Maturity:          integrationv1.Maturity_MATURITY_STABLE,
		SendersPerAccount: integrationv1.SendersPerAccount_SENDERS_PER_ACCOUNT_MANY,
		AccountNoun:       "workspace", AccountNounPlural: "workspaces",
		Capabilities: []integrationv1.Capability{
			integrationv1.Capability_CAPABILITY_SMS_SEND,
			integrationv1.Capability_CAPABILITY_HOOK_SETUP,
		},
		// The `apiKey` names the account and `token` is what a new authorization replaces.
		AccountSchemaJson: SettingsSchema(`{"required":["apiKey"],"x-identity":["apiKey"],"properties":{"apiKey":{"type":"string","title":"API key","writeOnly":true},"token":{"type":"string","title":"Token","writeOnly":true}}}`),
		UseSchemasJson: map[string]string{
			integrationv1.Capability_CAPABILITY_SMS_SEND.String(): SettingsSchema(`{"additionalProperties":false,"required":["from"],"x-identity":["from"],"properties":{"from":{"type":"string","title":"From number","x-options":{"source":"senders","exclusive":true}}}}`),
		},
	}
}

// FixtureSMSHookExecutor registers the made-up SMS hook Provider in a fresh registry, the only one the
// Instance then knows. It returns the recorder of its ConfigureHook calls.
func FixtureSMSHookExecutor(t *testing.T, remote bool) (providerexec.Executor, *FixtureHookRecorder) {
	t.Helper()
	recorder := &FixtureHookRecorder{urls: make(map[string]string)}
	return fixtureExecutor(t, remote, fixtureSMSHookProvider{recorder: recorder}.Provider()), recorder
}
