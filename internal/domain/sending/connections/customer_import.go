package connections

import (
	"context"
	"regexp"
	"slices"
	"strings"

	"github.com/getsphericon/integrations/providers/shopify"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

var (
	errCustomerImportSettings = validation.Unprocessable("connections: invalid customer import settings", i18n.ErrorsProviderSettingsInvalid)
	errCustomerImportDisabled = validation.Conflict("connections: customer import disabled", i18n.ErrorsCustomerImportDisabled)
	storeProperty             = regexp.MustCompile(`^custom\.[a-zA-Z0-9_-]{1,40}$`)
)

// CustomerImportPropertyPrefix starts the key of a store property in the selected fields.
const CustomerImportPropertyPrefix = "shopify."

const maxSelectedFields = 500

// IsStoreProperty tells whether key names a store property that a customer import may carry.
func IsStoreProperty(key string) bool { return storeProperty.MatchString(key) }

// CustomerImportFields are the keys of a store customer's own fields: the one list, which the
// customer import use case reads its values by.
var CustomerImportFields = []string{"email", "phone", "firstName", "lastName", "locale"}

// CustomerImportSettings is the saved policy for a store's customer fields.
type CustomerImportSettings struct {
	Mode   connection.CustomerImportMode
	Fields []string
}

func (m *Module) CustomerImportSettings(ctx context.Context, s *ent.Scoped, id int64) (CustomerImportSettings, error) {
	row, err := s.Connection().Query().Where(connection.ID(id), connection.ProviderID(shopify.ID)).
		Select(connection.FieldCustomerImportMode, connection.FieldCustomerImportFields).Only(ctx)
	if ent.IsNotFound(err) {
		return CustomerImportSettings{}, ErrNotFound
	}
	if err != nil {
		return CustomerImportSettings{}, err
	}
	return CustomerImportSettings{Mode: row.CustomerImportMode, Fields: slices.Clone(row.CustomerImportFields)}, nil
}

// ActiveCustomerImportSettings reads the settings of a store whose customer import is on.
func (m *Module) ActiveCustomerImportSettings(ctx context.Context, s *ent.Scoped, id int64) (CustomerImportSettings, error) {
	settings, err := m.CustomerImportSettings(ctx, s, id)
	if err != nil {
		return CustomerImportSettings{}, err
	}
	if settings.Mode == connection.CustomerImportModeDisabled {
		return CustomerImportSettings{}, errCustomerImportDisabled
	}
	return settings, nil
}

// SaveCustomerImportSettings checks the mode and the selected fields, drops the fields outside the
// manual mode and saves the sorted, distinct rest.
func (m *Module) SaveCustomerImportSettings(ctx context.Context, s *ent.Scoped, id int64, settings CustomerImportSettings) error {
	if connection.CustomerImportModeValidator(settings.Mode) != nil || len(settings.Fields) > maxSelectedFields {
		return errCustomerImportSettings
	}
	if settings.Mode != connection.CustomerImportModeManual {
		settings.Fields = []string{}
	}
	for _, key := range settings.Fields {
		if !slices.Contains(CustomerImportFields, key) {
			raw, ok := strings.CutPrefix(key, CustomerImportPropertyPrefix)
			if !ok || !storeProperty.MatchString(raw) {
				return errCustomerImportSettings
			}
		}
	}
	settings.Fields = slices.Clone(settings.Fields)
	slices.Sort(settings.Fields)
	settings.Fields = slices.Compact(settings.Fields)
	_, err := s.Connection().UpdateOneID(id).
		Where(connection.ProviderID(shopify.ID), connection.DiscardedAtIsNil()).
		SetCustomerImportMode(settings.Mode).SetCustomerImportFields(settings.Fields).Save(ctx)
	if ent.IsNotFound(err) {
		return ErrNotFound
	}
	return err
}
