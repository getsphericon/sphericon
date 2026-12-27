package testhelper

import (
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/getsphericon/integrations/providers/meta"

	"github.com/getsphericon/sphericon/libs/whatsapp"
)

// MetaProviderID is the catalog's WhatsApp Provider. A test instance has the real adapter of it,
// pointed at FakeMeta.
const MetaProviderID = meta.ID

// MetaToken is an access token for FakeMeta.Account.
const MetaToken = "fixture-meta-token"

// MetaSender is the settings of a sender on the business phone number.
func MetaSender(phoneNumberID string) map[string]string {
	return map[string]string{"phoneNumberId": phoneNumberID, "messagingAccountId": "2000000001"}
}

// MetaNumber is what Meta reports of a business phone number, in its own words.
type MetaNumber struct {
	// Status is CONNECTED for a number that can send.
	Status string
	// Throughput is the throughput level: STANDARD or HIGH.
	Throughput string
	// MessagingLimit is the tier of the business portfolio, such as TIER_250.
	MessagingLimit string
}

// MetaRequest is a request the fake received.
type MetaRequest struct {
	Method, Path, Token, Body string
}

// FakeMeta is Meta's Graph API as the adapter calls it. Every token is accepted and every number is
// connected, of standard throughput and a limit of 1,000, until the test says otherwise.
type FakeMeta struct {
	server *httptest.Server
	start  sync.Once

	mu        sync.Mutex
	templates map[string][]whatsapp.Template
	sent      int
	numbers   map[string]MetaNumber
	refused   map[string]int
	broken    map[string]bool
	requests  []MetaRequest
}

func newFakeMeta(t *testing.T) *FakeMeta {
	t.Helper()
	f := &FakeMeta{numbers: make(map[string]MetaNumber), templates: make(map[string][]whatsapp.Template), refused: make(map[string]int), broken: make(map[string]bool)}
	// It serves from the first Account: an accept loop started inside a synctest bubble would never
	// block durably, and every other test has no use for it.
	f.server = httptest.NewUnstartedServer(f)
	t.Cleanup(f.server.Close)
	return f
}

// url is the base URL at which the fake serves the Graph API.
func (f *FakeMeta) url() string { return "http://" + f.server.Listener.Addr().String() }

// Account is the authorization of a Meta app with the access token given, the settings a Connection
// is made with. The fake serves from the first call, which every request of a test follows.
func (f *FakeMeta) Account(token string) map[string]string {
	f.start.Do(f.server.Start)
	return map[string]string{"accessToken": token, "appId": "1000000001", "appSecret": "fixture-app-secret", "verifyToken": "fixture-verify-token"}
}

// SetNumber sets what Meta reports of the number.
func (f *FakeMeta) SetNumber(phoneNumberID string, number MetaNumber) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.numbers[phoneNumberID] = number
}

// SetTemplates sets the templates the Messaging account holds now.
func (f *FakeMeta) SetTemplates(messagingAccountID string, templates ...whatsapp.Template) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.templates[messagingAccountID] = templates
}

// Refuse answers with Meta's error code every request made with the token, or about the object id
// (a phone number, a Messaging account), until Accept.
func (f *FakeMeta) Refuse(tokenOrID string, code int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.refused[tokenOrID] = code
}

// Break answers every request made with the token, or about the object id, with a 500 that is not
// Meta's error, until Accept.
func (f *FakeMeta) Break(tokenOrID string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.broken[tokenOrID] = true
}

// Accept undoes Refuse and Break.
func (f *FakeMeta) Accept(tokenOrID string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.refused, tokenOrID)
	delete(f.broken, tokenOrID)
}

// Requests are the requests received so far, in order.
func (f *FakeMeta) Requests() []MetaRequest {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.requests)
}

// ServeHTTP answers GET /{version}/me, GET /{version}/{phone number id}, GET
// /{version}/{Messaging account id}/message_templates and POST
// /{version}/{phone number id}/marketing_messages.
func (f *FakeMeta) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	_, path, _ := strings.Cut(strings.TrimPrefix(r.URL.Path, "/"), "/")
	id, edge, _ := strings.Cut(path, "/")

	f.mu.Lock()
	defer f.mu.Unlock()
	f.requests = append(f.requests, MetaRequest{Method: r.Method, Path: r.URL.Path, Token: token, Body: string(body)})

	for _, key := range []string{token, id} {
		if f.broken[key] {
			http.Error(w, "upstream unavailable", http.StatusInternalServerError)
			return
		}
		if code, ok := f.refused[key]; ok {
			metaError(w, code)
			return
		}
	}
	switch {
	case r.Method == http.MethodGet && edge == "message_templates":
		writeJSON(w, http.StatusOK, map[string]any{"data": f.templates[id], "paging": map[string]any{}})
	case r.Method == http.MethodPost && edge == "marketing_messages":
		f.sent++
		writeJSON(w, http.StatusOK, map[string]any{
			"messaging_product": "whatsapp", "messages": []map[string]any{{"id": "wamid.fixture-" + strconv.Itoa(f.sent)}},
		})
	case r.Method == http.MethodGet && id == "me" && edge == "":
		writeJSON(w, http.StatusOK, map[string]any{"id": "3000000001"})
	case r.Method == http.MethodGet && edge == "":
		number, ok := f.numbers[id]
		if !ok {
			number = MetaNumber{Status: "CONNECTED", Throughput: "STANDARD", MessagingLimit: "TIER_1K"}
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"id": id, "status": number.Status, "throughput": map[string]any{"level": number.Throughput},
			"whatsapp_business_manager_messaging_limit": number.MessagingLimit,
		})
	default:
		// 100 is Meta's code for a request it does not know.
		metaError(w, 100)
	}
}

func metaError(w http.ResponseWriter, code int) {
	status := http.StatusBadRequest
	if code == 0 || code == 190 {
		status = http.StatusUnauthorized
	}
	writeJSON(w, status, map[string]any{errorKey: map[string]any{"code": code, "message": "fixture refusal"}})
}
