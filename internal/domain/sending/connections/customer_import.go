package connections

import (
	"context"
	"regexp"
	"slices"
	"strings"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/customerimportmode"
)

// ErrCustomerImportSettings refuses customer import settings, or a read of the store's customers,
// that the module's rules do not take.
var ErrCustomerImportSettings = validation.Refuse("connections: invalid customer import settings", i18n.ErrorsProviderSettingsInvalid)

// maxCustomerCursor is the longest cursor of a read of the store's customers a page may carry.
const maxCustomerCursor = 8192

// CheckCustomerCursor refuses a cursor of a read of the store's customers that is too long to be
// one the store gave.
func CheckCustomerCursor(cursor string) error {
	if len(cursor) > maxCustomerCursor {
		return ErrCustomerImportSettings
	}
	return nil
}

var (
	errCustomerImportDisabled = validation.Conflict("connections: customer import disabled", i18n.ErrorsCustomerImportDisabled)
	storeProperty             = regexp.MustCompile(`^custom\.[a-zA-Z0-9_-]{1,40}$`)
)

const maxSelectedFields = 500

// IsStoreProperty tells whether key names a store property that a customer import may carry.
func IsStoreProperty(key string) bool { return storeProperty.MatchString(key) }

// CustomerField is one of a store customer's own fields: the key a customer import selects it by
// and how its value is read from a customer.
type CustomerField struct {
	Key   string
	Value func(*v1.Customer) string
}

// CustomerImportFields are a store customer's own fields: the one declaration of them, which the
// settings check their keys by and the customer import use case reads their values by.
var CustomerImportFields = []CustomerField{
	{"email", (*v1.Customer).GetEmail},
	{"phone", (*v1.Customer).GetPhone},
	{"firstName", (*v1.Customer).GetFirstName},
	{"lastName", (*v1.Customer).GetLastName},
	{"locale", (*v1.Customer).GetLocale},
}

// CustomerImportSettings is the saved policy for a store's customer fields.
type CustomerImportSettings struct {
	Mode   customerimportmode.Mode
	Fields []string
}

func (m *Module) CustomerImportSettings(ctx context.Context, s *ent.Scoped, id int64) (CustomerImportSettings, error) {
	row, err := s.Connection().Query().Where(connection.ID(id), connection.ExternalAccountNotNil()).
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
	if settings.Mode == customerimportmode.Disabled {
		return CustomerImportSettings{}, errCustomerImportDisabled
	}
	return settings, nil
}

// SaveCustomerImportSettings checks the mode and the selected fields, drops the fields outside the
// manual mode and saves the sorted, distinct rest.
func (m *Module) SaveCustomerImportSettings(ctx context.Context, s *ent.Scoped, id int64, settings CustomerImportSettings) error {
	if connection.CustomerImportModeValidator(settings.Mode) != nil || len(settings.Fields) > maxSelectedFields {
		return ErrCustomerImportSettings
	}
	if settings.Mode != customerimportmode.Manual {
		settings.Fields = []string{}
	}
	row, err := readOAuthAccount(ctx, s, id)
	if err != nil {
		return err
	}
	if settings.Mode != customerimportmode.Disabled {
		if err := m.requireStoreCapability(ctx, s, id, v1.Capability_CAPABILITY_COMMERCE_SYNC, fieldname.Mode); err != nil {
			return err
		}
	}
	for _, key := range settings.Fields {
		if !slices.ContainsFunc(CustomerImportFields, func(f CustomerField) bool { return f.Key == key }) {
			raw, ok := strings.CutPrefix(key, string(row.ProviderID)+".")
			if !ok || !storeProperty.MatchString(raw) {
				return ErrCustomerImportSettings
			}
		}
	}
	settings.Fields = slices.Clone(settings.Fields)
	slices.Sort(settings.Fields)
	settings.Fields = slices.Compact(settings.Fields)
	_, err = s.Connection().UpdateOneID(id).
		Where(connection.ProviderID(row.ProviderID), connection.DiscardedAtIsNil()).
		SetCustomerImportMode(settings.Mode).SetCustomerImportFields(settings.Fields).Save(ctx)
	if ent.IsNotFound(err) {
		return ErrNotFound
	}
	return err
}
