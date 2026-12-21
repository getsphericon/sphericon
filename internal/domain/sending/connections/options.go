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
func (m *Module) ValidateSelections(ctx context.Context, account SMSAccount, in ValidateSelectionsInput) error {
	schema, values := in.Schema, in.Values
	for _, name := range schema.SelectedOptions(values) {
		source := schema.Properties[name].Options
		dependencies := make(map[string]string, len(source.DependsOn))
		for _, dependency := range source.DependsOn {
			if values[dependency] == "" {
				return schema.Refuse(dependency, i18n.ErrorsIntegrationFieldRequired).Under(fieldname.Values).Under(fieldname.Config)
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
			return schema.Refuse(name, i18n.ErrorsProviderSettingNotOffered).Under(fieldname.Values).Under(fieldname.Config)
		}
	}
	return nil
}

func (m *Module) SenderOptions(ctx context.Context, scope *ent.Scoped, id int64, in SenderOptionsInput) (providercatalog.OptionsPage, error) {
	account, err := m.Authorize(ctx, scope, id, false)
	if err != nil {
		return providercatalog.OptionsPage{}, err
	}
	return m.lookupSenderOptions(ctx, account, in)
}

func (m *Module) senderOptions(ctx context.Context, account SMSAccount, source string, in SenderOptionsInput, selected string) (providercatalog.OptionsPage, error) {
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
	account := SMSAccount{Provider: in.Provider, Version: setup.Version, Setup: setup, Authorization: in.Authorization}
	return m.lookupSenderOptions(ctx, account, in.Lookup)
}

func (m *Module) lookupSenderOptions(ctx context.Context, account SMSAccount, in SenderOptionsInput) (providercatalog.OptionsPage, error) {
	use, err := m.catalog.SenderUse(ctx, account.Provider, in.Channel)
	if err != nil {
		return providercatalog.OptionsPage{}, err
	}
	source := use.Schema.Properties[in.Field].Options
	if source == nil || source.Source == "" {
		return providercatalog.OptionsPage{}, errSenderOption
	}
	dependencies, refusal := use.Schema.ValidateDependencies(in.Dependencies, in.Field)
	if refusal != nil {
		return providercatalog.OptionsPage{}, refusal.Under(fieldname.Dependencies)
	}
	in.Dependencies = dependencies
	return m.senderOptions(ctx, account, source.Source, in, "")
}
