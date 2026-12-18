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
)

var errSenderOption = validation.Unprocessable("sender option unavailable for connection", i18n.ErrorsProviderSettingsInvalid)

// SMSSenderOptions is a sender as the Provider's SMS use schema describes it: `from` and the fields it depends on.
type SMSSenderOptions struct {
	Settings map[string]string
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
	values := make(map[string]string, len(settings.Settings))
	for name, value := range settings.Settings {
		values[name] = strings.TrimSpace(value)
	}
	if err := setup.SMS.Validate(values); err != nil {
		if form, ok := errors.AsType[*validation.FieldsError](err); ok {
			return form.Under(fieldname.Settings).Under(fieldname.Config)
		}
		return err
	}
	if setup.SMS.Properties["from"].Options == nil {
		return nil
	}
	page, err := m.senderOptions(ctx, account, withoutFrom(values), "", "", values["from"])
	if err != nil {
		return err
	}
	if page.NextPageToken != "" || !slices.ContainsFunc(page.Options, func(option providercatalog.ResourceOption) bool {
		return option.Value == values["from"]
	}) {
		return errSenderOption
	}
	return nil
}

// withoutFrom is the settings a sender option lookup depends on: every one but the sender it looks up.
func withoutFrom(values map[string]string) map[string]string {
	dependencies := maps.Clone(values)
	delete(dependencies, "from")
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
	if err := account.Setup.SMS.ValidateDependencies(in.Dependencies, "from"); err != nil {
		return providercatalog.OptionsPage{}, err
	}
	return m.senderOptions(ctx, account, in.Dependencies, in.Search, in.PageToken, "")
}

func (m *Module) senderOptions(ctx context.Context, account SMSAccount, dependencies map[string]string, search, token, selected string) (providercatalog.OptionsPage, error) {
	source := account.Setup.SMS.Properties["from"].Options
	if source == nil {
		return providercatalog.OptionsPage{}, errSenderOption
	}
	return m.catalog.SenderOptions(ctx, &integrationv1.ListOptionsRequest{
		ProviderId: string(account.Provider), SettingsVersion: account.Version, Source: source.Source,
		Credentials:  account.SendCredentials(),
		Dependencies: dependencies, Search: search, PageToken: token, SelectedValue: selected,
	})
}
