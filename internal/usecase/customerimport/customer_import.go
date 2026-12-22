// Package customerimport reads store customer data and imports it through Contact intake.
package customerimport

import (
	"cmp"
	"context"
	"encoding/base64"
	"fmt"
	"math"
	"net/url"
	"slices"
	"strings"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"google.golang.org/protobuf/types/known/structpb"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/confirmations"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/customerimportmode"
	"github.com/getsphericon/sphericon/internal/vocabulary/importstream"
)

type UseCase struct {
	connections *connections.Module
	contacts    *contacts.Intake
}

func New(accounts *connections.Module, people *contacts.Intake) *UseCase {
	return &UseCase{connections: accounts, contacts: people}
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

func (u *UseCase) Preview(ctx context.Context, s *ent.Scoped, target connections.ImportTarget, in connections.CustomerPreviewInput) (Preview, error) {
	settings, err := u.connections.CustomerImportSettings(ctx, s, target.ConnectionID, target.StreamID)
	if err != nil {
		return Preview{}, err
	}
	result, err := u.connections.PreviewCustomerImport(ctx, s, target, in)
	if err != nil {
		return Preview{}, err
	}
	page, binding := result.Page, result.Binding
	store := accountIdentity(binding, page)
	examples := make(map[string]string, len(connections.CustomerImportFields))
	for _, field := range connections.CustomerImportFields {
		examples[field.Key] = ""
	}
	for _, operation := range page.GetOperations() {
		for key, value := range fields(operation.GetCustomer(), store.prefix()) {
			if examples[key] == "" {
				examples[key] = fmt.Sprint(value)
			}
		}
	}
	preview := Preview{Settings: settings, Fields: make([]Field, 0, len(examples))}
	if !page.GetComplete() {
		preview.NextPageToken = base64.RawURLEncoding.EncodeToString(page.GetCheckpoint())
	}
	for key, value := range examples {
		preview.Fields = append(preview.Fields, Field{Key: key, Example: value})
	}
	slices.SortFunc(preview.Fields, func(a, b Field) int { return strings.Compare(a.Key, b.Key) })
	return preview, nil
}

// Prepare applies the pages of customers through Contact intake.
func (u *UseCase) Prepare() connections.PrepareImportEffects {
	return func(ctx context.Context, binding connections.AccountBinding, settings importstream.Settings, page *v1.ReadImportPageResponse) (func(context.Context, *ent.Scoped, *importstream.Progress) error, error) {
		return u.prepare(ctx, binding, settings, page, true)
	}
}

// PrepareReconciliation applies the pages of a reconciliation of customers as Prepare does, but
// records no consent: a run nobody asked for opts nobody in (ADR 0350).
func (u *UseCase) PrepareReconciliation() connections.PrepareImportEffects {
	return func(ctx context.Context, binding connections.AccountBinding, settings importstream.Settings, page *v1.ReadImportPageResponse) (func(context.Context, *ent.Scoped, *importstream.Progress) error, error) {
		return u.prepare(ctx, binding, settings, page, false)
	}
}

// prepare applies a page of customers (connections.PrepareImportEffects); consent records the
// store's own record of an email subscription.
func (u *UseCase) prepare(ctx context.Context, binding connections.AccountBinding, settings importstream.Settings, page *v1.ReadImportPageResponse, consent bool) (func(context.Context, *ent.Scoped, *importstream.Progress) error, error) {
	store := accountIdentity(binding, page)
	rows := make([]contacts.IntakeInput, 0, len(page.GetOperations()))
	var skipped int64
	for _, operation := range page.GetOperations() {
		customer := operation.GetCustomer()
		if customer == nil {
			return nil, validation.Refuse("customer import: expected a customer operation", i18n.ErrorsProviderSettingsInvalid)
		}
		if customer.GetExternalId() == "" {
			skipped++
			continue
		}
		row := store.intake(store.subject(customer.GetExternalId()), customer, settings)
		if !consent {
			row.EmailConsent = nil
		}
		rows = append(rows, row)
	}
	apply := u.contacts.PrepareBackfill(ctx, rows)
	return func(ctx context.Context, s *ent.Scoped, summary *importstream.Progress) error {
		summary.Skipped += skipped
		for _, item := range apply(ctx, s).Items {
			switch {
			case item.Err != nil:
				if !validation.IsRefusal(item.Err) {
					return item.Err
				}
				summary.Skipped++
			case item.Value.Created:
				summary.Created++
			default:
				summary.Updated++
			}
		}
		return nil
	}, nil
}

func accountIdentity(binding connections.AccountBinding, page *v1.ReadImportPageResponse) storeIdentity {
	account := binding.AccountID
	if binding.OAuth != nil {
		account = cmp.Or(page.GetAccountKey(), account)
	}
	return storeIdentity{provider: string(binding.ProviderID), account: account}
}

// The Provider and stable account qualify each customer independently of the Connection.
type storeIdentity struct {
	provider, account string
}

func (s storeIdentity) prefix() string { return s.provider + "." }

func (s storeIdentity) subject(id string) string {
	return url.QueryEscape(s.provider) + ":" + url.QueryEscape(s.account) + ":" + url.QueryEscape(id)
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

func (s storeIdentity) intake(subject string, customer *v1.Customer, settings importstream.Settings) contacts.IntakeInput {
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
	result := contacts.IntakeInput{UpsertInput: in}
	if subscription := customer.GetEmailSubscription(); in.Email != nil && subscription != nil {
		evidence := confirmations.StoreEmailSubscription(s.provider)
		if recorded := subscription.GetRecordedAt(); recorded != nil && recorded.IsValid() {
			evidence.OccurredAt = recorded.AsTime()
		}
		result.EmailConsent = &evidence
	}
	return result
}
