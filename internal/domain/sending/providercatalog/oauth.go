package providercatalog

import (
	"context"
	"errors"

	providerexec "github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

type OAuthApp struct {
	ClientID     string
	ClientSecret string
	RedirectURI  string
}

func (a OAuthApp) ready() bool {
	return a.ClientID != "" && a.ClientSecret != "" && a.RedirectURI != ""
}

func (m *Module) ConfigureOAuth(apps map[providers.ID]OAuthApp) {
	m.oauthApps = apps
}

type OAuthSettings struct {
	Manifest *v1.ProviderManifest
	App      OAuthApp
	account  *Schema
}

func (m *Module) OAuthSetup(ctx context.Context, provider providers.ID) (OAuthSettings, error) {
	observations, err := m.observations(ctx, false)
	if err != nil {
		return OAuthSettings{}, errCatalogUnavailable
	}
	app := m.oauthApps[provider]
	for _, observation := range observations {
		manifest := observation.Manifest
		if ManifestID(manifest) != provider {
			continue
		}
		if observation.Status != "" {
			return OAuthSettings{}, errCatalogUnavailable
		}
		reading := readManifest(manifest)
		if reading.status == SetupOAuth && app.ready() {
			return OAuthSettings{Manifest: manifest, App: app, account: reading.settings.Account}, nil
		}
	}
	return OAuthSettings{}, errSetupUnsupported
}

// AccountField is the required identifier used for OAuth checks and signed callbacks.
func (s OAuthSettings) AccountField() string { return s.account.Required[0] }

// CallbackHeaders names the headers the adapter needs to verify a store delivery.
func (s OAuthSettings) CallbackHeaders() []string { return s.account.CallbackHeaders }

// ValidateAccount applies the manifest to the single account identifier the OAuth operation takes.
func (s OAuthSettings) ValidateAccount(account string) error {
	err := s.account.Validate(map[string]string{s.AccountField(): account})
	if fields, ok := errors.AsType[*validation.FieldsError](err); ok {
		for i := range fields.Fields {
			fields.Fields[i].Name = "account"
		}
	}
	return err
}

func (m *Module) OAuth(ctx context.Context, request *v1.OAuthRequest) (*v1.OAuthResponse, error) {
	executor, ok := m.executor.(providerexec.OAuthExecutor)
	if !ok {
		return nil, errSetupUnsupported
	}
	result, err := executor.OAuth(ctx, request)
	if err != nil || result == nil {
		return nil, errCatalogUnavailable
	}
	return result, nil
}

func (m *Module) CheckOAuth(ctx context.Context, request *v1.CheckConnectionRequest) *v1.CheckConnectionResponse {
	checker, ok := m.executor.(providerexec.ConnectionChecker)
	if ok {
		report, err := checker.CheckConnection(ctx, request)
		if err == nil && report != nil {
			return report
		}
	}
	return &v1.CheckConnectionResponse{Issue: v1.CheckIssue_CHECK_ISSUE_TEMPORARILY_UNAVAILABLE}
}
