package connections

import (
	"cmp"
	"context"
	"encoding/base64"
	"fmt"
	"maps"
	"math"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/samber/lo"
	"google.golang.org/protobuf/types/known/structpb"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/channelstop"
	"github.com/getsphericon/sphericon/internal/domain/contacts/confirmations"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/customerimportmode"
	"github.com/getsphericon/sphericon/internal/vocabulary/importstream"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/syncrun"
)

// ErrCustomerImportSettings refuses customer import settings, or a read of the store's customers,
// that the module's rules do not take.
var ErrCustomerImportSettings = validation.Refuse("connections: invalid customer import settings", i18n.ErrorsProviderSettingsInvalid)

// maxCustomerCursor is the longest cursor of a read of the store's customers a page may carry.
const maxCustomerCursor = 8192

var (
	errCustomerImportDisabled = validation.Conflict("connections: customer import disabled", i18n.ErrorsCustomerImportDisabled)
	storeProperty             = regexp.MustCompile(`^custom\.[a-zA-Z0-9_-]{1,40}$`)
)

const maxSelectedFields = 500

// customerField is one of a store customer's own fields: the key a customer import selects it by and
// how its value is read from a customer.
type customerField struct {
	key   string
	value func(*v1.Customer) string
}

var customerFields = []customerField{
	{"email", (*v1.Customer).GetEmail},
	{"phone", (*v1.Customer).GetPhone},
	{"firstName", (*v1.Customer).GetFirstName},
	{"lastName", (*v1.Customer).GetLastName},
	{"locale", (*v1.Customer).GetLocale},
}

type CustomerPreviewInput struct {
	SyncMode   string
	Parameters map[string]string
	PageToken  string
}

// CustomerPreviewField is a field the store's customers carry, with the first value found of it.
type CustomerPreviewField struct {
	Key     string
	Example string
}

type CustomerPreview struct {
	Fields        []CustomerPreviewField
	NextPageToken string
}

// PreviewCustomerImport reads a page of the store's customers and shows the fields an import can take.
func (m *Module) PreviewCustomerImport(ctx context.Context, s *ent.Scoped, target ImportTarget, in CustomerPreviewInput) (CustomerPreview, error) {
	checkpoint, err := base64.RawURLEncoding.DecodeString(in.PageToken)
	if err != nil || len(checkpoint) > maxCustomerCursor {
		return CustomerPreview{}, ErrCustomerImportSettings
	}
	access, err := m.requireImportStream(ctx, s, target.ConnectionID, target.StreamID)
	if err != nil {
		return CustomerPreview{}, err
	}
	if err := providercatalog.ValidateImportStream(access.stream, v1.ImportReader_IMPORT_READER_CUSTOMERS, in.SyncMode, in.Parameters); err != nil {
		return CustomerPreview{}, err
	}
	page, err := m.readImportPage(ctx, access.account, target.StreamID, ImportOptions{SyncMode: in.SyncMode, Parameters: in.Parameters}, checkpoint, nil)
	if err != nil {
		return CustomerPreview{}, err
	}
	store := storeOf(access.account, page)
	examples := make(map[string]string, len(customerFields))
	for _, field := range customerFields {
		examples[field.key] = ""
	}
	for _, operation := range page.GetOperations() {
		for key, value := range store.values(operation.GetCustomer()) {
			if examples[key] == "" {
				examples[key] = fmt.Sprint(value)
			}
		}
	}
	preview := CustomerPreview{Fields: make([]CustomerPreviewField, 0, len(examples))}
	if !page.GetComplete() {
		preview.NextPageToken = base64.RawURLEncoding.EncodeToString(page.GetCheckpoint())
	}
	for _, key := range slices.Sorted(maps.Keys(examples)) {
		preview.Fields = append(preview.Fields, CustomerPreviewField{Key: key, Example: examples[key]})
	}
	return preview, nil
}

// prepareCustomers checks the page's addresses, which asks the DNS, before the transaction.
func (m *Module) prepareCustomers(ctx context.Context, source recordsSource, page *v1.ReadImportPageResponse) (applyRecords, error) {
	store := storeOf(source.account, page)
	rows := make([]contacts.IntakeInput, 0, len(page.GetOperations()))
	for _, operation := range page.GetOperations() {
		if operation.GetSkipped() != nil {
			continue
		}
		customer := operation.GetCustomer()
		if customer == nil {
			return nil, errRecordsRejected
		}
		if customer.GetExternalId() != "" {
			rows = append(rows, store.intake(customer, source.settings))
		}
	}
	intake := m.people.PrepareBackfill(ctx, rows)
	return func(ctx context.Context, ts *ent.Scoped, applied *appliedPage) error {
		items := intake(ctx, ts).Items
		// row is the next customer of rows and items: the page's records in their order, so that the
		// last one skipped is the page's last.
		row := 0
		for _, operation := range page.GetOperations() {
			if record := operation.GetSkipped(); record != nil {
				applied.skip(record)
				continue
			}
			customer := operation.GetCustomer()
			if customer.GetExternalId() == "" {
				applied.countSkipped("", syncrun.RecordUnreadable)
				continue
			}
			item, email := items[row], rows[row].Email
			row++
			switch {
			case item.Err == nil && item.Value.Created:
				applied.Created++
			case item.Err == nil:
				applied.Updated++
			case refusesRecord(item.Err):
				applied.refuse(customer.GetExternalId(), item.Err)
			default:
				return item.Err
			}
			if err := m.recordStoreSubscription(ctx, ts, store, email, customer.GetEmailSubscription()); err != nil {
				return err
			}
		}
		return nil
	}, nil
}

// recordStoreSubscription opts the address out of marketing when the store says the customer
// unsubscribed there, whatever became of the customer's row, as the CSV import does (ADR 0138). A
// return to marketing later than the store's record stands (ADR 0154), and a refusal the store
// repeats without its time is not a new one (ADR 0384).
func (m *Module) recordStoreSubscription(ctx context.Context, ts *ent.Scoped, store storeIdentity, email *string, subscription *v1.EmailSubscription) error {
	if email == nil {
		return nil
	}
	var err error
	if subscription.GetState() == v1.EmailSubscriptionState_EMAIL_SUBSCRIPTION_STATE_UNSUBSCRIBED {
		at := recordedAt(subscription)
		// A store whose clock is ahead still says a time: only a refusal without one can be a repeat.
		if now := m.now(); at.After(now) {
			at = now
		}
		err = m.stops.UnsubscribedInStoreIn(events.WithCause(ctx, events.Backfill()), ts, channelstop.HandStop{
			Destination: *email, Source: sendingsource.Everything(), Via: events.UnsubscribedByImported, At: at,
		}, store.stamp())
	} else {
		err = m.stops.NotRefusedInStoreIn(ctx, ts, *email, store.stamp())
	}
	// An address the app cannot read has nothing to opt out; its row was refused for it.
	if validation.IsRefusal(err) {
		return nil
	}
	return err
}

// recordedAt is when the store recorded the subscription, the zero time when it does not say.
func recordedAt(subscription *v1.EmailSubscription) time.Time {
	if at := subscription.GetRecordedAt(); at != nil && at.IsValid() {
		return at.AsTime()
	}
	return time.Time{}
}

// storeIdentity is the Provider and the stable account, which qualify each customer independently of
// the Connection.
type storeIdentity struct {
	provider, account string
}

func storeOf(binding AccountBinding, page *v1.ReadImportPageResponse) storeIdentity {
	account := binding.AccountID
	if binding.OAuth != nil {
		account = cmp.Or(page.GetAccountKey(), account)
	}
	return storeIdentity{provider: string(binding.ProviderID), account: account}
}

// stamp names the store on the consent stamp of an address.
func (s storeIdentity) stamp() string {
	return url.QueryEscape(s.provider) + ":" + url.QueryEscape(s.account)
}

func (s storeIdentity) prefix() string { return s.provider + "." }

func (s storeIdentity) subject(id string) string {
	return s.stamp() + ":" + url.QueryEscape(id)
}

// values are the customer's fields by the key an import selects them by.
func (s storeIdentity) values(customer *v1.Customer) map[string]any {
	values := make(map[string]any, len(customer.GetProperties())+len(customerFields))
	for _, field := range customerFields {
		if value := field.value(customer); value != "" {
			values[field.key] = value
		}
	}
	for key, value := range customer.GetProperties() {
		if !storeProperty.MatchString(key) {
			continue
		}
		switch v := value.GetKind().(type) {
		case *structpb.Value_StringValue:
			values[s.prefix()+key] = v.StringValue
		case *structpb.Value_NumberValue:
			if !math.IsNaN(v.NumberValue) && !math.IsInf(v.NumberValue, 0) {
				values[s.prefix()+key] = v.NumberValue
			}
		case *structpb.Value_BoolValue:
			values[s.prefix()+key] = v.BoolValue
		}
	}
	return values
}

// intake is the customer as Contact intake takes it, with the fields the settings select and the
// store's own record of an email subscription (ADR 0339).
func (s storeIdentity) intake(customer *v1.Customer, settings importstream.Settings) contacts.IntakeInput {
	values := s.values(customer)
	if settings.Mode == customerimportmode.Manual {
		maps.DeleteFunc(values, func(key string, _ any) bool {
			_, selected := slices.BinarySearch(settings.Fields, key)
			return !selected
		})
	}
	subject := s.subject(customer.GetExternalId())
	in := contacts.UpsertInput{SubjectID: &subject}
	if email, ok := values["email"].(string); ok {
		in.Email = &email
	}
	if phone, ok := values["phone"].(string); ok {
		in.Phone = &phone
	}
	// Read as a trait is: a store's name past the contract's length is left out, not the customer.
	names, _ := contacts.FromTraits(lo.PickByKeys(values, []string{"firstName", "lastName"}))
	in.FirstName, in.LastName = names.FirstName, names.LastName
	if locale, ok := values["locale"].(string); ok {
		in.Locale = patch.Set(locale)
	}
	maps.DeleteFunc(values, func(key string, _ any) bool { return !strings.HasPrefix(key, s.prefix()) })
	in.CustomFields = values
	result := contacts.IntakeInput{UpsertInput: in}
	subscription := customer.GetEmailSubscription()
	if in.Email != nil && subscription.GetState() == v1.EmailSubscriptionState_EMAIL_SUBSCRIPTION_STATE_SUBSCRIBED {
		evidence := confirmations.StoreEmailSubscription(s.provider)
		evidence.OccurredAt = recordedAt(subscription)
		result.EmailConsent = &evidence
	}
	return result
}
