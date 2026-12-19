// Package customerimport reads store customer data and imports it through Contact intake.
package customerimport

import (
	"context"
	"fmt"
	"math"
	"regexp"
	"slices"
	"strings"

	providerexec "github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/providers/shopify"
	"google.golang.org/protobuf/types/known/structpb"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/customerimportmode"
)

var (
	errUnavailable = validation.Unavailable("customer import: provider unavailable", i18n.ErrorsConnectionVerificationUnavailable)
	errAccess      = validation.Unprocessable("customer import: customer access refused", i18n.ErrorsConnectionOauthRequired)
	errSettings    = validation.Unprocessable("customer import: invalid import settings", i18n.ErrorsProviderSettingsInvalid)
	errDisabled    = validation.Conflict("customer import: import disabled", i18n.ErrorsCustomerImportDisabled)
	storeProperty  = regexp.MustCompile(`^custom\.[a-zA-Z0-9_-]{1,40}$`)
	customerID     = regexp.MustCompile(`^gid://shopify/Customer/(\d+)$`)
)

const propertyPrefix = "shopify."
const maxSelectedFields = 500

type UseCase struct {
	connections *connections.Module
	contacts    *contacts.Module
	executor    providerexec.Executor
}

func New(accounts *connections.Module, people *contacts.Module, executor providerexec.Executor) *UseCase {
	return &UseCase{connections: accounts, contacts: people, executor: executor}
}

type Field struct {
	Key     string
	Example string
}

type Preview struct {
	Settings      connections.CustomerImportSettings
	Fields        []Field
	NextPageToken string
}

type Page struct {
	Created, Updated, Skipped int32
	NextPageToken             string
}

func (u *UseCase) Preview(ctx context.Context, s *ent.Scoped, id int64, cursor string) (Preview, error) {
	settings, err := u.connections.CustomerImportSettings(ctx, s, id)
	if err != nil {
		return Preview{}, err
	}
	page, _, err := u.read(ctx, s, id, cursor)
	if err != nil {
		return Preview{}, err
	}
	examples := make(map[string]string, len(customerFields))
	for _, field := range customerFields {
		examples[field.key] = ""
	}
	for _, customer := range page.GetCustomers() {
		for key, value := range fields(customer) {
			if examples[key] == "" {
				examples[key] = fmt.Sprint(value)
			}
		}
	}
	preview := Preview{Settings: settings, Fields: make([]Field, 0, len(examples)), NextPageToken: page.GetNextPageToken()}
	for key, value := range examples {
		preview.Fields = append(preview.Fields, Field{Key: key, Example: value})
	}
	slices.SortFunc(preview.Fields, func(a, b Field) int { return strings.Compare(a.Key, b.Key) })
	return preview, nil
}

func (u *UseCase) Save(ctx context.Context, s *ent.Scoped, id int64, settings connections.CustomerImportSettings) error {
	if connection.CustomerImportModeValidator(settings.Mode) != nil || len(settings.Fields) > maxSelectedFields {
		return errSettings
	}
	if settings.Mode != customerimportmode.Manual {
		settings.Fields = []string{}
	}
	for _, key := range settings.Fields {
		if !slices.ContainsFunc(customerFields, func(f customerField) bool { return f.key == key }) {
			raw, ok := strings.CutPrefix(key, propertyPrefix)
			if !ok || !storeProperty.MatchString(raw) {
				return errSettings
			}
		}
	}
	slices.Sort(settings.Fields)
	settings.Fields = slices.Compact(settings.Fields)
	return u.connections.SaveCustomerImportSettings(ctx, s, id, settings)
}

func (u *UseCase) Run(ctx context.Context, s *ent.Scoped, id int64, cursor string) (Page, error) {
	settings, err := u.connections.CustomerImportSettings(ctx, s, id)
	if err != nil {
		return Page{}, err
	}
	if settings.Mode == customerimportmode.Disabled {
		return Page{}, errDisabled
	}
	page, shop, err := u.read(ctx, s, id, cursor)
	if err != nil {
		return Page{}, err
	}
	summary := Page{NextPageToken: page.GetNextPageToken()}
	rows := make([]contacts.IntakeInput, 0, len(page.GetCustomers()))
	for _, customer := range page.GetCustomers() {
		match := customerID.FindStringSubmatch(customer.GetExternalId())
		if len(match) != 2 {
			summary.Skipped++
			continue
		}
		// The store, independent of the Connection, is in the account-qualified
		// subject key. Identical Shopify IDs in two stores must stay distinct.
		subject := "shopify:" + strings.TrimSuffix(shop, ".myshopify.com") + ":" + match[1]
		rows = append(rows, intake(subject, customer, settings))
	}
	if len(rows) == 0 {
		return summary, nil
	}
	result, err := u.contacts.Import(ctx, s, contacts.ImportInput{Rows: rows, Cause: events.Backfill()})
	if err != nil {
		return Page{}, err
	}
	for _, item := range result.Items {
		switch {
		case item.Err != nil:
			if !validation.IsRefusal(item.Err) {
				return Page{}, item.Err
			}
			summary.Skipped++
		case item.Value.Created:
			summary.Created++
		default:
			summary.Updated++
		}
	}
	return summary, nil
}

func (u *UseCase) read(ctx context.Context, s *ent.Scoped, id int64, cursor string) (*v1.ListCustomersResponse, string, error) {
	if len(cursor) > 8192 {
		return nil, "", errSettings
	}
	reader, ok := u.executor.(providerexec.CustomerReader)
	if !ok {
		return nil, "", errUnavailable
	}
	authorization, err := u.connections.AuthorizeShopify(ctx, s, id)
	if err != nil {
		return nil, "", err
	}
	page, err := reader.ListCustomers(ctx, &v1.ListCustomersRequest{
		ProviderId: shopify.ID, SettingsVersion: shopify.SettingsVersion, Account: authorization["shop"],
		AccessToken: authorization["accessToken"], PageToken: cursor,
	})
	if err != nil || page == nil || (cursor != "" && page.GetNextPageToken() == cursor) {
		return nil, "", errUnavailable
	}
	switch page.GetIssue() {
	case v1.CheckIssue_CHECK_ISSUE_UNSPECIFIED:
		return page, authorization["shop"], nil
	case v1.CheckIssue_CHECK_ISSUE_INVALID_CREDENTIALS, v1.CheckIssue_CHECK_ISSUE_PERMISSION_DENIED:
		return nil, "", errAccess
	default:
		return nil, "", errUnavailable
	}
}

type customerField struct {
	key  string
	read func(*v1.Customer) string
}

var customerFields = []customerField{
	{"email", (*v1.Customer).GetEmail},
	{"phone", (*v1.Customer).GetPhone},
	{"firstName", (*v1.Customer).GetFirstName},
	{"lastName", (*v1.Customer).GetLastName},
	{"locale", (*v1.Customer).GetLocale},
}

func fields(customer *v1.Customer) map[string]any {
	values := make(map[string]any, len(customer.GetProperties())+len(customerFields))
	for _, field := range customerFields {
		if value := field.read(customer); value != "" {
			values[field.key] = value
		}
	}
	for key, value := range customer.GetProperties() {
		if !storeProperty.MatchString(key) {
			continue
		}
		switch v := value.GetKind().(type) {
		case *structpb.Value_StringValue:
			values[propertyPrefix+key] = v.StringValue
		case *structpb.Value_NumberValue:
			if !math.IsNaN(v.NumberValue) && !math.IsInf(v.NumberValue, 0) {
				values[propertyPrefix+key] = v.NumberValue
			}
		case *structpb.Value_BoolValue:
			values[propertyPrefix+key] = v.BoolValue
		}
	}
	return values
}

func intake(subject string, customer *v1.Customer, settings connections.CustomerImportSettings) contacts.IntakeInput {
	values := fields(customer)
	if settings.Mode == customerimportmode.Manual {
		for key := range values {
			if _, selected := slices.BinarySearch(settings.Fields, key); !selected {
				delete(values, key)
			}
		}
	}
	in := contacts.UpsertInput{SubjectID: &subject}
	if email, ok := values["email"].(string); ok {
		in.Email = &email
	}
	if phone, ok := values["phone"].(string); ok {
		in.Phone = &phone
	}
	if first, ok := values["firstName"].(string); ok {
		in.FirstName = patch.Set(first)
	}
	if last, ok := values["lastName"].(string); ok {
		in.LastName = patch.Set(last)
	}
	if locale, ok := values["locale"].(string); ok {
		in.Locale = patch.Set(locale)
	}
	for key := range values {
		if !strings.HasPrefix(key, propertyPrefix) {
			delete(values, key)
		}
	}
	in.CustomFields = values
	return contacts.IntakeInput{UpsertInput: in}
}
