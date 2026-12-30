package connections

import (
	"context"
	"errors"
	"slices"

	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

var errSenderOption = validation.RefuseField(fieldname.Field, "sender option source not declared", i18n.ErrorsProviderSettingsInvalid)

type SenderOptionsInput struct {
	Channel      channels.Channel
	Field        string
	Dependencies map[string]string
	Search       string
	PageToken    string
}

type ValidateSelectionsInput struct {
	Schema *providercatalog.Schema
	Values map[string]string
}

// ValidateSelections rechecks each selected resource against the account and the current values
// of its declared dependencies. Exact checks never include search or a page token.
func (m *Module) ValidateSelections(ctx context.Context, account OpenedAccount, in ValidateSelectionsInput) error {
	return m.validateSelections(ctx, account, in, fieldname.Config, fieldname.Values)
}

func (m *Module) validateSelections(ctx context.Context, account OpenedAccount, in ValidateSelectionsInput, path ...string) error {
	schema, values := in.Schema, in.Values
	for _, name := range schema.SelectedOptions(values) {
		source := schema.Properties[name].Options
		dependencies := make(map[string]string, len(source.DependsOn))
		for _, dependency := range source.DependsOn {
			if values[dependency] == "" {
				return underSettingPath(schema.Refuse(dependency, i18n.ErrorsIntegrationFieldRequired), path)
			}
			dependencies[dependency] = values[dependency]
		}
		lookup := SenderOptionsInput{Dependencies: dependencies}
		page, err := m.senderOptions(ctx, account, source.Source, lookup, values[name])
		if err != nil && !errors.Is(err, providercatalog.ErrOptionsAccess) {
			return err
		}
		if err != nil || page.NextPageToken != "" || !slices.ContainsFunc(page.Options, func(option providercatalog.ResourceOption) bool {
			return option.Value == values[name]
		}) {
			return underSettingPath(schema.Refuse(name, i18n.ErrorsProviderSettingNotOffered), path)
		}
	}
	return nil
}

func (m *Module) SenderOptions(ctx context.Context, scope *ent.Scoped, id int64, in SenderOptionsInput) (providercatalog.OptionsPage, error) {
	account, err := m.Authorize(ctx, scope, id)
	if err != nil {
		return providercatalog.OptionsPage{}, err
	}
	return m.lookupSenderOptions(ctx, account, in)
}

func (m *Module) senderOptions(ctx context.Context, account OpenedAccount, source string, in SenderOptionsInput, selected string) (providercatalog.OptionsPage, error) {
	return m.catalog.SenderOptions(ctx, &integrationv1.ListOptionsRequest{
		ProviderId: string(account.Provider), SettingsVersion: account.Version, Source: source,
		Credentials: account.SendCredentials(), Dependencies: in.Dependencies,
		Search: in.Search, PageToken: in.PageToken, SelectedValue: selected,
	})
}

type PreviewSenderOptionsInput struct {
	Provider      providers.ID
	Authorization map[string]string
	Lookup        SenderOptionsInput
}

// PreviewSenderOptions checks the supplied access before listing resources. Nothing is stored.
func (m *Module) PreviewSenderOptions(ctx context.Context, in PreviewSenderOptionsInput) (providercatalog.OptionsPage, error) {
	setup, err := m.catalog.AccountSetup(ctx, in.Provider)
	if err != nil {
		return providercatalog.OptionsPage{}, err
	}
	if err := setup.ValidateAccount(in.Authorization); err != nil {
		return providercatalog.OptionsPage{}, err
	}
	account := OpenedAccount{Provider: in.Provider, Version: setup.Version, Setup: setup, Authorization: in.Authorization}
	return m.lookupSenderOptions(ctx, account, in.Lookup)
}

func (m *Module) lookupSenderOptions(ctx context.Context, account OpenedAccount, in SenderOptionsInput) (providercatalog.OptionsPage, error) {
	use, err := m.catalog.SenderUse(ctx, account.Provider, in.Channel)
	if err != nil {
		return providercatalog.OptionsPage{}, err
	}
	source, dependencies, err := optionSource(use.Schema, in.Field, in.Dependencies)
	if err != nil {
		return providercatalog.OptionsPage{}, err
	}
	in.Dependencies = dependencies
	return m.senderOptions(ctx, account, source, in, "")
}

// optionSource is the options source the schema declares for field, with the dependencies of
// values it takes.
func optionSource(schema *providercatalog.Schema, field string, values map[string]string) (source string, dependencies map[string]string, err error) {
	options := schema.Properties[field].Options
	if options == nil || options.Source == "" {
		return "", nil, errSenderOption
	}
	dependencies, refusal := schema.ValidateDependencies(values, field)
	if refusal != nil {
		return "", nil, refusal.Under(fieldname.Dependencies)
	}
	return options.Source, dependencies, nil
}

func underSettingPath(refusal *validation.FieldsError, path []string) *validation.FieldsError {
	for _, key := range slices.Backward(path) {
		refusal = refusal.Under(key)
	}
	return refusal
}

// PreviewAccountOptions lists a declared setting using only the current form's account access.
func (m *Module) PreviewAccountOptions(ctx context.Context, in PreviewSenderOptionsInput) (providercatalog.OptionsPage, error) {
	setup, err := m.catalog.AccountSetup(ctx, in.Provider)
	if err != nil {
		return providercatalog.OptionsPage{}, err
	}
	if err := setup.RequireConnectableAccount(); err != nil {
		return providercatalog.OptionsPage{}, err
	}
	source, dependencies, err := optionSource(setup.Account, in.Lookup.Field, in.Lookup.Dependencies)
	if err != nil {
		return providercatalog.OptionsPage{}, err
	}
	in.Lookup.Dependencies = dependencies
	authorization := make(map[string]string, len(in.Authorization))
	for name, value := range in.Authorization {
		if property, ok := setup.Account.Properties[name]; ok && property.Options == nil && !property.ReadOnly {
			authorization[name] = value
		}
	}
	account := OpenedAccount{Provider: in.Provider, Version: setup.Version, Setup: setup, Authorization: authorization}
	return m.senderOptions(ctx, account, source, in.Lookup, "")
}
