package providercatalog

import (
	"context"
	"errors"
	"maps"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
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
	observation, err := m.observationOf(ctx, provider)
	if err != nil {
		return OAuthSettings{}, err
	}
	if observation.Status != "" {
		return OAuthSettings{}, errCatalogUnavailable
	}
	app := m.oauthApps[provider]
	reading := readManifest(observation.Manifest)
	if reading.status != SetupOAuth || !app.ready() {
		return OAuthSettings{}, ErrSetupUnsupported
	}
	return OAuthSettings{Manifest: observation.Manifest, App: app, account: reading.settings.Account}, nil
}

// AccountSchema is the schema of the settings an authorization starts with.
func (s OAuthSettings) AccountSchema() *Schema { return s.account }

// AccountProperty is the property of the account schema that identifies the account.
func (s OAuthSettings) AccountProperty() string { return oauthAccountField(s.account) }

// JoinAuthorization is Schema.Join of the settings an authorization starts with.
func (s OAuthSettings) JoinAuthorization(in Fields) (map[string]string, error) {
	values, refusal := s.account.Join(in)
	if refusal != nil {
		return nil, refusal.Under(fieldname.Authorization)
	}
	return values, nil
}

// SplitAuthorization checks the values an authorization starts with, and parts the account's
// identifier from the other settings, which go to the Provider apart from it. A refusal names its
// fields under `authorization`, where the request holds them.
func (s OAuthSettings) SplitAuthorization(authorization map[string]string) (account string, settings map[string]string, err error) {
	err = s.account.Validate(authorization)
	if form, ok := errors.AsType[*validation.FieldsError](err); ok {
		return "", nil, s.account.Place(form).Under(fieldname.Authorization)
	}
	if err != nil {
		return "", nil, err
	}
	identity := s.AccountProperty()
	settings = maps.Clone(authorization)
	delete(settings, identity)
	return authorization[identity], settings, nil
}

func (m *Module) OAuth(ctx context.Context, request *v1.OAuthRequest) (*v1.OAuthResponse, error) {
	result, err := m.executor.OAuth(ctx, request)
	if err != nil || result == nil {
		return nil, unavailable(err)
	}
	return result, nil
}

// Inspection is one check of an account. Held is why a check got no word of the account for now, which
// background work waits out (providerexecutor.Postponed); nil of a check that was not held back.
type Inspection struct {
	Report *v1.CheckConnectionResponse
	Held   error
}

// InspectConnection checks an account. One that could not be asked is temporarily unavailable.
func (m *Module) InspectConnection(ctx context.Context, request *v1.CheckConnectionRequest) Inspection {
	report, err := m.executor.CheckConnection(ctx, request)
	if err == nil && report != nil {
		return Inspection{Report: report, Held: providerexecutor.Throttle(report.GetIssue(), nil)}
	}
	var held error
	if _, postponed := providerexecutor.Postponed(err); postponed {
		held = err
	}
	return Inspection{Report: &v1.CheckConnectionResponse{Issue: &v1.Issue{Kind: v1.IssueKind_ISSUE_KIND_TEMPORARILY_UNAVAILABLE}}, Held: held}
}
