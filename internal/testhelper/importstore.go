package testhelper

import (
	"context"
	"time"

	providerexec "github.com/getsphericon/integrations"
	integrationexecutor "github.com/getsphericon/integrations/executor"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/samber/lo"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
)

// The streams of ImportStore, one of each kind of record.
const (
	ImportStoreCustomers = "people"
	ImportStoreEvents    = "history"
	ImportStoreOrders    = "orders"
)

// ImportStoreNewEmail is the customer of ImportStore that no Workspace of the fixtures holds.
const ImportStoreNewEmail = "new-customer@example.com"

// ImportStore is a made-up store with an Import stream of each kind, on the account of
// integrationstest.CustomerFeed. Its two pages of customers, both subscribed by the store's record,
// hold a new one, then an unsubscribed and a suppressed Contact of Acme.
type ImportStore struct{ integrationstest.CustomerFeed }

func (s ImportStore) Provider() providerexec.Provider {
	provider := s.CustomerFeed.Provider()
	provider.Manifest = s.Manifest()
	provider.ImportStreams = s
	return provider
}

// Manifest is the customer feed's with a stream of Events and one of orders.
func (s ImportStore) Manifest() *v1.ProviderManifest {
	manifest := s.CustomerFeed.Manifest()
	manifest.DataSource.ImportStreams = append(manifest.DataSource.ImportStreams,
		&v1.ImportStream{Id: ImportStoreEvents, DisplayName: "History", SyncModes: []string{"backfill"}, Reader: v1.ImportReader_IMPORT_READER_EVENTS},
		&v1.ImportStream{Id: ImportStoreOrders, DisplayName: "Orders", SyncModes: []string{"backfill"}, Reader: v1.ImportReader_IMPORT_READER_ORDERS},
	)
	return manifest
}

// ReadImportPage answers the page of the stream the request names.
func (s ImportStore) ReadImportPage(_ context.Context, req *v1.ReadImportPageRequest) (*v1.ReadImportPageResponse, error) {
	at := time.Date(2024, time.December, 1, 12, 0, 0, 0, time.UTC)
	switch {
	case req.GetStreamId() == ImportStoreCustomers && len(req.GetCheckpoint()) == 0:
		return &v1.ReadImportPageResponse{Checkpoint: []byte("second"), Operations: []*v1.ImportOperation{
			importStoreCustomer("person-1", ImportStoreNewEmail, at),
		}}, nil
	case req.GetStreamId() == ImportStoreCustomers:
		return &v1.ReadImportPageResponse{Complete: true, Operations: []*v1.ImportOperation{
			importStoreCustomer("person-2", fixtures.ContactUnsubscribedEverythingEmail, at),
			importStoreCustomer("person-3", fixtures.ContactBouncedEmail, at),
		}}, nil
	case req.GetStreamId() == ImportStoreEvents:
		return &v1.ReadImportPageResponse{Complete: true, Operations: []*v1.ImportOperation{
			{Effect: &v1.ImportOperation_Event{Event: &v1.EventSourceResult{
				MessageId: "history-1", Email: fixtures.ContactAliceEmail, Call: v1.EventSourceCall_EVENT_SOURCE_CALL_TRACK, OccurredAt: timestamppb.New(at),
				Operation: &v1.EventSourceResult_Track{Track: &v1.EventSourceTrack{Action: "Store Visited"}},
			}}},
		}}, nil
	default:
		return &v1.ReadImportPageResponse{Complete: true, Operations: []*v1.ImportOperation{
			{Effect: &v1.ImportOperation_Event{Event: &v1.EventSourceResult{Operation: &v1.EventSourceResult_Order{Order: &v1.Order{
				ExternalId: "order-1", Email: fixtures.ContactAliceEmail, OccurredAt: at.Format(time.RFC3339), UpdatedAt: at.Format(time.RFC3339), Currency: "USD", Total: "9.00",
			}}}}},
		}}, nil
	}
}

func importStoreCustomer(id, email string, subscribedAt time.Time) *v1.ImportOperation {
	return &v1.ImportOperation{Effect: &v1.ImportOperation_Customer{Customer: &v1.Customer{
		ExternalId: id, Email: email,
		EmailSubscription: &v1.EmailSubscription{
			State:      v1.EmailSubscriptionState_EMAIL_SUBSCRIPTION_STATE_SUBSCRIBED,
			RecordedAt: timestamppb.New(subscribedAt),
		},
	}}}
}

// ImportStoreInvoices is the stream of a kind the app does not know, which WithNewerImportStore adds.
const ImportStoreInvoices = "invoices"

// WithNewerImportStore runs ImportStore as an executor newer than the app lists it: with a stream of
// a kind of record the app does not know. A manifest of the app's own version cannot declare one.
func WithNewerImportStore() Option {
	registry := integrationexecutor.NewRegistry()
	lo.Must0(registry.Register(ImportStore{}.Provider()))
	listed := lo.Must(providerexecutor.New(registry, nil, providerexecutor.Policy{Now: time.Now, CheckCompatibility: connections.CheckManifest}))
	return WithProviderExecutor(newerImportStore{listed})
}

type newerImportStore struct{ providerexecutor.Providers }

func (s newerImportStore) Observations(ctx context.Context) []providerexecutor.Observation {
	return lo.Map(s.Providers.Observations(ctx), func(o providerexecutor.Observation, _ int) providerexecutor.Observation {
		if o.Manifest.GetProviderId() != (ImportStore{}).Manifest().GetProviderId() {
			return o
		}
		o.Manifest = proto.CloneOf(o.Manifest)
		o.Manifest.DataSource.ImportStreams = append(o.Manifest.DataSource.ImportStreams,
			&v1.ImportStream{Id: ImportStoreInvoices, DisplayName: "Invoices", SyncModes: []string{"backfill"}, Reader: v1.ImportReader(99)},
		)
		return o
	})
}
