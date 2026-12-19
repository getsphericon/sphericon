package connections

import (
	"context"
	"errors"
	"maps"
	"slices"
	"strings"

	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

var errSenderOption = validation.Refuse("sender option unavailable for connection", i18n.ErrorsProviderSettingsInvalid)

// SMSSenderOptions is a sender as the Provider's SMS use schema describes it: `from` and the fields it depends on.
type SMSSenderOptions struct {
	Settings map[string]string
}

// Trimmed is the settings with the space around each value dropped: what is checked and stored.
func (o SMSSenderOptions) Trimmed() map[string]string {
	out := make(map[string]string, len(o.Settings))
	for name, value := range o.Settings {
		out[name] = strings.TrimSpace(value)
	}
	return out
}

// ValidateSender verifies the selected resource again during create or edit.
func (m *Module) ValidateSender(ctx context.Context, scope *ent.Scoped, id int64, settings SMSSenderOptions) error {
	account, err := m.AuthorizeSMS(ctx, scope, id, false)
	if err != nil {
		return err
	}
	return m.validateSMSSender(ctx, account, settings)
}

func (m *Module) validateSMSSender(ctx context.Context, account SMSAccount, settings SMSSenderOptions) error {
	setup := account.Setup
	values := settings.Trimmed()
	if err := setup.SMS.Validate(values); err != nil {
		if form, ok := errors.AsType[*validation.FieldsError](err); ok {
			return form.Under(fieldname.Settings).Under(fieldname.Config)
		}
		return err
	}
	if setup.SMS.Properties[providers.SMSSenderSetting].Options == nil {
		return nil
	}
	page, err := m.senderOptions(ctx, account, withoutFrom(values), "", "", values[providers.SMSSenderSetting])
	if err != nil {
		return err
	}
	if page.NextPageToken != "" || !slices.ContainsFunc(page.Options, func(option providercatalog.ResourceOption) bool {
		return option.Value == values[providers.SMSSenderSetting]
	}) {
		return setup.SMS.Refuse(providers.SMSSenderSetting, i18n.ErrorsProviderSettingNotOffered).Under(fieldname.Settings).Under(fieldname.Config)
	}
	return nil
}

// withoutFrom is the settings a sender option lookup depends on: every one but the sender it looks up.
func withoutFrom(values map[string]string) map[string]string {
	dependencies := maps.Clone(values)
	delete(dependencies, providers.SMSSenderSetting)
	return dependencies
}

type SenderOptionsInput struct {
	Dependencies map[string]string
	Search       string
	PageToken    string
}

func (m *Module) SenderOptions(ctx context.Context, scope *ent.Scoped, id int64, in SenderOptionsInput) (providercatalog.OptionsPage, error) {
	account, err := m.AuthorizeSMS(ctx, scope, id, false)
	if err != nil {
		return providercatalog.OptionsPage{}, err
	}
	if err := account.Setup.SMS.ValidateDependencies(in.Dependencies, providers.SMSSenderSetting); err != nil {
		if form, ok := errors.AsType[*validation.FieldsError](err); ok {
			return providercatalog.OptionsPage{}, form.Under(fieldname.Dependencies)
		}
		return providercatalog.OptionsPage{}, err
	}
	return m.senderOptions(ctx, account, in.Dependencies, in.Search, in.PageToken, "")
}

func (m *Module) senderOptions(ctx context.Context, account SMSAccount, dependencies map[string]string, search, token, selected string) (providercatalog.OptionsPage, error) {
	source := account.Setup.SMS.Properties[providers.SMSSenderSetting].Options
	if source == nil {
		return providercatalog.OptionsPage{}, errSenderOption
	}
	return m.catalog.SenderOptions(ctx, &integrationv1.ListOptionsRequest{
		ProviderId: string(account.Provider), SettingsVersion: account.Version, Source: source.Source,
		Credentials:  account.SendCredentials(),
		Dependencies: dependencies, Search: search, PageToken: token, SelectedValue: selected,
	})
}
