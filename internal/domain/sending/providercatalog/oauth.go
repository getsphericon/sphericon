package providercatalog

import (
	"context"
	"errors"
	"maps"
	"time"

	providerexec "github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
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
	return OAuthSettings{}, ErrSetupUnsupported
}

// ValidateAccount checks the identifier and the other settings under their request fields.
func (s OAuthSettings) ValidateAccount(account string, settings map[string]string) error {
	identity := oauthAccountField(s.account)
	if _, provided := settings[identity]; provided {
		return s.account.Refuse(identity, i18n.ErrorsProviderSettingNotOffered).Under("settings")
	}
	values := make(map[string]string, len(settings)+1)
	maps.Copy(values, settings)
	values[identity] = account
	err := s.account.Validate(values)
	if fields, ok := errors.AsType[*validation.FieldsError](err); ok {
		for i := range fields.Fields {
			field := &fields.Fields[i]
			if field.Name == identity {
				field.Name = "account"
			} else {
				field.Name = validation.Nested("settings", field.Name)
			}
		}
	}
	return err
}

func (m *Module) OAuth(ctx context.Context, request *v1.OAuthRequest) (*v1.OAuthResponse, error) {
	executor, ok := m.executor.(providerexec.OAuthExecutor)
	if !ok {
		return nil, ErrSetupUnsupported
	}
	result, err := executor.OAuth(ctx, request)
	if err != nil || result == nil {
		if paused, ok := errors.AsType[*providerexecutor.PausedError](err); ok {
			return nil, errors.Join(errCatalogUnavailable, paused)
		}
		return nil, errCatalogUnavailable
	}
	return result, nil
}

// Inspection is one check of an account. PausedFor is how long the Provider's calls stay paused,
// which background work waits out; it is zero of a check that was not held back.
type Inspection struct {
	Report    *v1.CheckConnectionResponse
	PausedFor time.Duration
}

// InspectConnection checks an account. One that could not be asked is temporarily unavailable.
func (m *Module) InspectConnection(ctx context.Context, request *v1.CheckConnectionRequest) Inspection {
	var pausedFor time.Duration
	if checker, ok := m.executor.(providerexec.ConnectionChecker); ok {
		report, err := checker.CheckConnection(ctx, request)
		if err == nil && report != nil {
			return Inspection{Report: report}
		}
		if paused, ok := errors.AsType[*providerexecutor.PausedError](err); ok {
			pausedFor = paused.Wait
		}
	}
	return Inspection{Report: &v1.CheckConnectionResponse{Issue: v1.CheckIssue_CHECK_ISSUE_TEMPORARILY_UNAVAILABLE}, PausedFor: pausedFor}
}
