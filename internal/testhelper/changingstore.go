package testhelper

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	providerexec "github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/providers/shopify"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/durationpb"

	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

// ChangingStoreID is the Provider ID of a ChangingStore.
const ChangingStoreID = "fixture-changes"

// StoreRead is one page of a store's orders the app asked for.
type StoreRead struct {
	Shop string
	// Changes says a reconciliation read it, From and Until bounding its window; otherwise an import
	// of history did.
	Changes     bool
	From, Until time.Time
	Checkpoint  string
}

// ChangingStore is a commerce adapter whose stores' orders a test changes. It lists them by the time
// of their change, one a page, and pages by the last one given, so orders of one instant are told
// apart by their ids. It authorizes a store and subscribes to its orders as Shopify does.
type ChangingStore struct {
	shopify providerexec.Provider

	mu       sync.Mutex
	webhooks ShopifyWebhooks
	orders   map[string]map[string]time.Time
	reads    []StoreRead
	// OnRead, when set, runs before a page is read; its error is the read's, a ThrottledError the
	// answer of a service that asks for its wait.
	OnRead func(StoreRead) error
	// Down answers every account check as an outage.
	Down atomic.Bool
}

// NewChangingStore is a ChangingStore with no orders.
func NewChangingStore(tb testing.TB) *ChangingStore {
	tb.Helper()
	store := &ChangingStore{orders: map[string]map[string]time.Time{}}
	store.shopify = shopify.New(&http.Client{Transport: roundTripFunc(store.reply)})
	return store
}

// reply is the Admin API of the stores, as far as authorizing one and subscribing to its orders goes.
func (s *ChangingStore) reply(req *http.Request) (*http.Response, error) {
	response := httptest.NewRecorder()
	if req.URL.Path == "/admin/oauth/access_token" {
		_, err := response.WriteString(`{"access_token":"fixture-access","refresh_token":"fixture-refresh","expires_in":3600,"refresh_token_expires_in":7200,"scope":"read_orders,read_customers"}`)
		return response.Result(), err
	}
	var operation struct {
		Query     string         `json:"query"`
		Variables map[string]any `json:"variables"`
	}
	if err := json.NewDecoder(req.Body).Decode(&operation); err != nil {
		return nil, err
	}
	if strings.Contains(operation.Query, "currentAppInstallation") {
		_, err := response.WriteString(`{"data":{"currentAppInstallation":{"accessScopes":[{"handle":"read_orders"},{"handle":"read_customers"}]}}}`)
		return response.Result(), err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	handled, err := s.webhooks.Reply(response, operation.Query, operation.Variables)
	if err == nil && !handled {
		err = errors.New("testhelper: a ChangingStore does not answer " + operation.Query)
	}
	return response.Result(), err
}

// Provider is Shopify's under ChangingStoreID, with the orders of s.
func (s *ChangingStore) Provider() providerexec.Provider {
	provider := s.shopify
	provider.Manifest = s.Manifest()
	provider.Connection, provider.ImportStreams = s, s
	return provider
}

// Manifest is Shopify's under ChangingStoreID.
func (s *ChangingStore) Manifest() *v1.ProviderManifest {
	manifest := proto.CloneOf(s.shopify.Manifest)
	manifest.ProviderId = ChangingStoreID
	manifest.DisplayName = "Example Commerce"
	return manifest
}

// CheckConnection is Shopify's, unless the store is Down.
func (s *ChangingStore) CheckConnection(ctx context.Context, req *v1.CheckConnectionRequest) (*v1.CheckConnectionResponse, error) {
	if s.Down.Load() {
		return &v1.CheckConnectionResponse{Issue: &v1.Issue{Kind: v1.IssueKind_ISSUE_KIND_TEMPORARILY_UNAVAILABLE}}, nil
	}
	return s.shopify.Connection.CheckConnection(ctx, req)
}

// Change records that the order id of shop changed at.
func (s *ChangingStore) Change(shop, id string, at time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.orders[shop] == nil {
		s.orders[shop] = map[string]time.Time{}
	}
	s.orders[shop][id] = at.UTC()
}

// Taken is the reads since the last call.
func (s *ChangingStore) Taken() []StoreRead {
	s.mu.Lock()
	defer s.mu.Unlock()
	reads := s.reads
	s.reads = nil
	return reads
}

// Reads is the reads since the last call of Taken, which it leaves to the next one.
func (s *ChangingStore) Reads() []StoreRead {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.reads)
}

// ReadImportPage answers the next order of the window the request asks for.
func (s *ChangingStore) ReadImportPage(_ context.Context, req *v1.ReadImportPageRequest) (*v1.ReadImportPageResponse, error) {
	read := StoreRead{Shop: req.GetAccount().GetId(), Checkpoint: string(req.GetCheckpoint())}
	bound := req.GetWindow().GetOccurredBefore()
	if from := req.GetWindow().GetUpdatedFrom(); from != "" {
		read.Changes, bound = true, req.GetWindow().GetUpdatedUntil()
		at, err := time.Parse(time.RFC3339Nano, from)
		if err != nil {
			return nil, err
		}
		read.From = at
	}
	until, err := time.Parse(time.RFC3339Nano, bound)
	if err != nil {
		return nil, err
	}
	read.Until = until
	s.mu.Lock()
	s.reads = append(s.reads, read)
	hook := s.OnRead
	s.mu.Unlock()
	if hook != nil {
		err := hook(read)
		if throttled, ok := errors.AsType[*providerexecutor.ThrottledError](err); ok {
			return &v1.ReadImportPageResponse{Issue: &v1.Issue{Kind: v1.IssueKind_ISSUE_KIND_THROTTLED, RetryAfter: durationpb.New(throttled.Wait)}}, nil
		}
		if err != nil {
			return nil, err
		}
	}
	return s.page(read), nil
}

// position is the checkpoint of a page that ended with the order id. The caller holds s.mu.
func (s *ChangingStore) position(shop, id string) string {
	return s.orders[shop][id].Format("2006-01-02T15:04:05.000000000") + "|" + id
}

func (s *ChangingStore) page(read StoreRead) *v1.ReadImportPageResponse {
	s.mu.Lock()
	defer s.mu.Unlock()
	position := func(id string) string { return s.position(read.Shop, id) }
	var ids []string
	for id, at := range s.orders[read.Shop] {
		if !at.Before(read.From) && at.Before(read.Until) && position(id) > read.Checkpoint {
			ids = append(ids, id)
		}
	}
	slices.SortFunc(ids, func(a, b string) int { return cmp.Compare(position(a), position(b)) })
	if len(ids) == 0 {
		return &v1.ReadImportPageResponse{Complete: true}
	}
	id := ids[0]
	page := &v1.ReadImportPageResponse{Complete: len(ids) == 1}
	if !page.GetComplete() {
		page.Checkpoint = []byte(position(id))
	}
	page.Operations = []*v1.ImportOperation{{Effect: &v1.ImportOperation_Event{Event: &v1.EventSourceResult{
		Operation: &v1.EventSourceResult_Order{Order: &v1.Order{
			ExternalId: id, Email: fixtures.ContactCappedDanEmail,
			OccurredAt: s.orders[read.Shop][id].Format(time.RFC3339), UpdatedAt: s.orders[read.Shop][id].Format(time.RFC3339),
			Currency: "USD", Total: "9.00",
		}},
	}}}}
	return page
}
