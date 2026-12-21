// Package customerimport reads store customer data and imports it through Contact intake.
package customerimport

import (
	"cmp"
	"context"
	"fmt"
	"math"
	"net/url"
	"slices"
	"strings"

	providerexec "github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"google.golang.org/protobuf/types/known/structpb"

	"github.com/getsphericon/sphericon/ent"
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
	errAccess      = validation.Conflict("customer import: customer access refused", i18n.ErrorsConnectionOauthRequired)
)

type UseCase struct {
	connections *connections.Module
	contacts    *contacts.Intake
	executor    providerexec.Executor
}

func New(accounts *connections.Module, people *contacts.Intake, executor providerexec.Executor) *UseCase {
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
	page, store, err := u.read(ctx, s, id, cursor)
	if err != nil {
		return Preview{}, err
	}
	examples := make(map[string]string, len(connections.CustomerImportFields))
	for _, field := range connections.CustomerImportFields {
		examples[field.Key] = ""
	}
	for _, customer := range page.GetCustomers() {
		for key, value := range fields(customer, store.prefix()) {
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

// Save stores the Connection's customer import settings and returns them as stored.
func (u *UseCase) Save(ctx context.Context, s *ent.Scoped, id int64, settings connections.CustomerImportSettings) (connections.CustomerImportSettings, error) {
	if err := u.connections.SaveCustomerImportSettings(ctx, s, id, settings); err != nil {
		return connections.CustomerImportSettings{}, err
	}
	return u.connections.CustomerImportSettings(ctx, s, id)
}

func (u *UseCase) Run(ctx context.Context, s *ent.Scoped, id int64, cursor string) (Page, error) {
	settings, err := u.connections.ActiveCustomerImportSettings(ctx, s, id)
	if err != nil {
		return Page{}, err
	}
	page, store, err := u.read(ctx, s, id, cursor)
	if err != nil {
		return Page{}, err
	}
	summary := Page{NextPageToken: page.GetNextPageToken()}
	rows := make([]contacts.IntakeInput, 0, len(page.GetCustomers()))
	for _, customer := range page.GetCustomers() {
		if customer.GetExternalId() == "" {
			summary.Skipped++
			continue
		}
		subject := store.subject(customer.GetExternalId())
		rows = append(rows, store.intake(subject, customer, settings))
	}
	if len(rows) == 0 {
		return summary, u.connections.NoteCustomerSync(ctx, s, id)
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
	return summary, u.connections.NoteCustomerSync(ctx, s, id)
}

// The Provider and stable account qualify each customer independently of the Connection.
type storeIdentity struct {
	provider, account string
}

func (s storeIdentity) prefix() string { return s.provider + "." }

func (s storeIdentity) subject(id string) string {
	return url.QueryEscape(s.provider) + ":" + url.QueryEscape(s.account) + ":" + url.QueryEscape(id)
}

func (u *UseCase) read(ctx context.Context, s *ent.Scoped, id int64, cursor string) (*v1.ListCustomersResponse, storeIdentity, error) {
	if err := connections.CheckCustomerCursor(cursor); err != nil {
		return nil, storeIdentity{}, err
	}
	reader, ok := u.executor.(providerexec.CustomerReader)
	if !ok {
		return nil, storeIdentity{}, errUnavailable
	}
	authorization, err := u.connections.AuthorizeStoreSync(ctx, s, id)
	if err != nil {
		return nil, storeIdentity{}, err
	}
	page, err := reader.ListCustomers(ctx, &v1.ListCustomersRequest{
		ProviderId: string(authorization.ProviderID), SettingsVersion: authorization.Version, Account: authorization.Account,
		AccessToken: authorization.AccessToken, PageToken: cursor,
	})
	if err != nil || page == nil || (cursor != "" && page.GetNextPageToken() == cursor) {
		return nil, storeIdentity{}, errUnavailable
	}
	switch page.GetIssue() {
	case v1.CheckIssue_CHECK_ISSUE_UNSPECIFIED:
		return page, storeIdentity{provider: string(authorization.ProviderID), account: cmp.Or(page.GetAccountKey(), authorization.Account)}, nil
	case v1.CheckIssue_CHECK_ISSUE_INVALID_CREDENTIALS, v1.CheckIssue_CHECK_ISSUE_PERMISSION_DENIED:
		return nil, storeIdentity{}, errAccess
	default:
		return nil, storeIdentity{}, errUnavailable
	}
}

func fields(customer *v1.Customer, prefix string) map[string]any {
	values := make(map[string]any, len(customer.GetProperties())+len(connections.CustomerImportFields))
	for _, field := range connections.CustomerImportFields {
		if value := field.Value(customer); value != "" {
			values[field.Key] = value
		}
	}
	for key, value := range customer.GetProperties() {
		if !connections.IsStoreProperty(key) {
			continue
		}
		switch v := value.GetKind().(type) {
		case *structpb.Value_StringValue:
			values[prefix+key] = v.StringValue
		case *structpb.Value_NumberValue:
			if !math.IsNaN(v.NumberValue) && !math.IsInf(v.NumberValue, 0) {
				values[prefix+key] = v.NumberValue
			}
		case *structpb.Value_BoolValue:
			values[prefix+key] = v.BoolValue
		}
	}
	return values
}

func (s storeIdentity) intake(subject string, customer *v1.Customer, settings connections.CustomerImportSettings) contacts.IntakeInput {
	values := fields(customer, s.prefix())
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
		if !strings.HasPrefix(key, s.prefix()) {
			delete(values, key)
		}
	}
	in.CustomFields = values
	return contacts.IntakeInput{UpsertInput: in}
}
