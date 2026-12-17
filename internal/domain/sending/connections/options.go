package connections

import (
	"context"
	"maps"
	"slices"
	"strings"

	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

var errSenderOption = validation.Unprocessable("sender option unavailable for connection", i18n.ErrorsProviderSettingsInvalid)

type VonageSenderOptions struct {
	From         string
	Dependencies map[string]string
}

// ValidateVonageSender verifies the selected resource again during create or edit.
func (m *Module) ValidateVonageSender(ctx context.Context, scope *ent.Scoped, id int64, settings VonageSenderOptions) error {
	account, err := m.AuthorizeSMS(ctx, scope, id, false)
	if err != nil {
		return err
	}
	return m.validateSMSSender(ctx, account, settings)
}

func (m *Module) validateSMSSender(ctx context.Context, account SMSAccount, settings VonageSenderOptions) error {
	setup := account.Setup
	if _, exists := settings.Dependencies["from"]; exists {
		return errSenderOption
	}
	values := make(map[string]string, len(settings.Dependencies)+1)
	maps.Copy(values, settings.Dependencies)
	values["from"] = strings.TrimSpace(settings.From)
	if err := setup.SMS.Validate(values); err != nil {
		return err
	}
	if setup.SMS.Properties["from"].Options == nil {
		return nil
	}
	page, err := m.senderOptions(ctx, account, settings.Dependencies, "", "", values["from"])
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
		ProviderId: account.Provider, SettingsVersion: account.Version, Source: source.Source,
		Credentials:  account.SendCredentials(),
		Dependencies: dependencies, Search: search, PageToken: token, SelectedValue: selected,
	})
}
