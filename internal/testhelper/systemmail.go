package testhelper

import (
	"context"
	"sync"

	providerexec "github.com/getsphericon/integrations"
	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"google.golang.org/protobuf/proto"

	"github.com/getsphericon/sphericon/config"
)

const (
	SystemFixtureProvider = "example-courier"
	SystemFixtureFrom     = "notices@example.test"
	SystemFixtureFromName = "Example Notices"
	SystemFixtureReplyTo  = "replies@example.test"
)

// SystemMailFixture is an offline catalog Provider with its own credential and sender fields.
type SystemMailFixture struct {
	mu       sync.Mutex
	received []*integrationv1.SendEmailRequest
}

func (f *SystemMailFixture) Provider() providerexec.Provider {
	return providerexec.Provider{Manifest: f.Manifest(), Email: f}
}

func (*SystemMailFixture) Manifest() *integrationv1.ProviderManifest {
	return &integrationv1.ProviderManifest{
		ProviderId: SystemFixtureProvider, DisplayName: "Example Courier", SettingsVersion: 7, SettingsVersionsRead: []uint32{7},
		Capabilities:      []integrationv1.Capability{integrationv1.Capability_CAPABILITY_EMAIL_SEND},
		AccountSchemaJson: `{"type":"object","required":["permit"],"properties":{"permit":{"type":"string","minLength":4,"writeOnly":true}}}`,
		UseSchemasJson: map[string]string{
			"CAPABILITY_EMAIL_SEND": `{"type":"object","x-identity":["mailbox"],"required":["mailbox","station"],"properties":{"mailbox":{"type":"string","format":"email"},"station":{"type":"string","enum":["north"]}}}`,
		},
	}
}

func (f *SystemMailFixture) SendEmail(_ context.Context, req *integrationv1.SendEmailRequest) (*integrationv1.SendEmailResponse, error) {
	if req.GetAccount().GetCredentials().GetValues()["permit"] != "operator-fixture" {
		return &integrationv1.SendEmailResponse{
			Result: &integrationv1.SendResult{Outcome: integrationv1.SendOutcome_SEND_OUTCOME_REFUSED, Diagnostic: integrationv1.Diagnostic_DIAGNOSTIC_SENDER_CONFIGURATION, FailureKind: integrationv1.FailureKind_FAILURE_KIND_AUTHENTICATION},
		}, nil
	}
	if req.GetAccount().GetSettingsVersion() != 7 || req.GetSettings()["station"] != "north" || req.GetSettings()["mailbox"] != SystemFixtureFrom {
		return &integrationv1.SendEmailResponse{
			Result: &integrationv1.SendResult{Outcome: integrationv1.SendOutcome_SEND_OUTCOME_REFUSED, Diagnostic: integrationv1.Diagnostic_DIAGNOSTIC_INVALID_SETTINGS},
		}, nil
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.received = append(f.received, proto.CloneOf(req))
	return &integrationv1.SendEmailResponse{Result: &integrationv1.SendResult{Outcome: integrationv1.SendOutcome_SEND_OUTCOME_ACCEPTED}, MessageId: "courier-accepted"}, nil
}

// Messages returns all accepted requests at the offline delivery boundary.
func (f *SystemMailFixture) Messages() []*integrationv1.SendEmailRequest {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]*integrationv1.SendEmailRequest(nil), f.received...)
}

func ConfigureSystemMailFixture(cfg *config.Config) {
	cfg.SystemEmailProvider = SystemFixtureProvider
	cfg.SystemEmailCredentials = `{"permit":"operator-fixture"}`
	cfg.SystemEmailSettings = `{"station":"north"}`
	cfg.SystemEmailFrom, cfg.SystemEmailFromName, cfg.SystemEmailReplyTo = SystemFixtureFrom, SystemFixtureFromName, SystemFixtureReplyTo
}

// WithSystemMailProvider enables the production System sender with an offline catalog adapter.
func WithSystemMailProvider(provider providerexec.Provider) Option {
	return func(s *setup) {
		s.embeddedProviders = append(s.embeddedProviders, provider)
		s.useSystemMailProvider = true
	}
}
