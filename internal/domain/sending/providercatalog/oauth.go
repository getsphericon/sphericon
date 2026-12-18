package providercatalog

import (
	"context"

	providerexec "github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

type OAuthApp struct {
	ClientID     string
	ClientSecret string
	RedirectURI  string
}

func (m *Module) ConfigureOAuth(apps map[providers.ID]OAuthApp) {
	m.oauthApps = apps
}

type OAuthSettings struct {
	Manifest *v1.ProviderManifest
	App      OAuthApp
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
		if manifest.GetOauth() != nil && setupStatus(manifest) == SetupOAuth &&
			app.ClientID != "" && app.ClientSecret != "" && app.RedirectURI != "" {
			return OAuthSettings{Manifest: manifest, App: app}, nil
		}
	}
	return OAuthSettings{}, errSetupUnsupported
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
