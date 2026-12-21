package connections

import (
	"regexp"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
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
