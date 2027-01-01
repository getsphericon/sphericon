package testhelper

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/getsphericon/integrations/providers/meta"

	externalapi "github.com/getsphericon/sphericon/gen/external"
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
	// Display is the phone number itself as Meta writes it, "" when Meta names none.
	Display string
}

// MetaDisplayNumber is the phone number of every number a test sets nothing of.
const MetaDisplayNumber = "+1 (415) 555-0100"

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
	// The callback addresses Meta holds: each number's own, and the app's.
	numberCallbacks map[string]string
	appCallback     string
	appFields       []string
	refusedWrites   map[string]int
	// serve answers a request to the app's own addresses, which Meta checks before it takes one.
	serve func(*http.Request) *httptest.ResponseRecorder
}

func newFakeMeta(t *testing.T) *FakeMeta {
	t.Helper()
	f := &FakeMeta{numbers: make(map[string]MetaNumber), templates: make(map[string][]whatsapp.Template), refused: make(map[string]int), broken: make(map[string]bool),
		numberCallbacks: make(map[string]string), refusedWrites: make(map[string]int)}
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
func (f *FakeMeta) Account(token string) externalapi.ConnectionAuthorizationInput {
	f.start.Do(f.server.Start)
	return ExternalAccess(
		map[string]string{"appId": "1000000001"},
		map[string]string{"accessToken": token, "appSecret": MetaAppSecret, "verifyToken": "fixture-verify-token"},
	)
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
	delete(f.refusedWrites, tokenOrID)
}

// SetNumberCallback sets the number's own callback address, as another system would, empty for none.
func (f *FakeMeta) SetNumberCallback(phoneNumberID, address string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.numberCallbacks[phoneNumberID] = address
}

// NumberCallback is the number's own callback address, empty for none.
func (f *FakeMeta) NumberCallback(phoneNumberID string) string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.numberCallbacks[phoneNumberID]
}

// SetAppCallback sets the app's callback address, empty for none, as another system would: it takes
// the messages alone.
func (f *FakeMeta) SetAppCallback(address string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.appCallback, f.appFields = address, []string{whatsapp.FieldMessages}
}

// SetOwnAppCallback sets the app's callback address as the Instance's save of a Connection leaves it,
// for a test whose Connection is a fixture: it takes the messages and the recipients' preferences.
func (f *FakeMeta) SetOwnAppCallback(address string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.appCallback, f.appFields = address, []string{whatsapp.FieldMessages, whatsapp.FieldUserPreferences}
}

// AppCallback is the app's callback address, empty for none.
func (f *FakeMeta) AppCallback() string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.appCallback
}

// AppFields are the webhook fields the app's callback address is subscribed to.
func (f *FakeMeta) AppFields() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.appFields)
}

// RefuseRegistration answers with Meta's error code every write of the number's callback address,
// until Accept: reads are answered.
func (f *FakeMeta) RefuseRegistration(phoneNumberID string, code int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.refusedWrites[phoneNumberID] = code
}

// Requests are the requests received so far, in order.
func (f *FakeMeta) Requests() []MetaRequest {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.requests)
}

// verifies is Meta's check of a callback address before it takes it: a GET with the verify token,
// which the address answers with the challenge. The fake is unlocked while the address answers, as
// the handler may ask the fake in turn.
func (f *FakeMeta) verifies(ctx context.Context, address, verifyToken string) bool {
	serve := f.serve
	f.mu.Unlock()
	defer f.mu.Lock()
	const challenge = "1158201444"
	query := url.Values{"hub.mode": {"subscribe"}, "hub.verify_token": {verifyToken}, "hub.challenge": {challenge}}
	res := serve(httptest.NewRequestWithContext(ctx, http.MethodGet, address+"?"+query.Encode(), nil))
	return res.Code == http.StatusOK && res.Body.String() == challenge
}

// ServeHTTP answers the callback address reads and writes of a number, its Messaging account and the
// app, GET /{version}/me, GET /{version}/{phone number id}, GET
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
	if f.serveCallbacks(w, r, id, edge, body) {
		return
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
			number = MetaNumber{Status: "CONNECTED", Throughput: "STANDARD", MessagingLimit: "TIER_1K", Display: MetaDisplayNumber}
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"id": id, "display_phone_number": number.Display, "status": number.Status, "throughput": map[string]any{"level": number.Throughput},
			"whatsapp_business_manager_messaging_limit": number.MessagingLimit,
		})
	default:
		// 100 is Meta's code for a request it does not know.
		metaError(w, 100)
	}
}

// serveCallbacks answers the reads and writes of the callback addresses, a number's, its Messaging
// account's and the app's, and reports whether the request was one of them.
func (f *FakeMeta) serveCallbacks(w http.ResponseWriter, r *http.Request, id, edge string, body []byte) bool {
	switch {
	case r.Method == http.MethodGet && edge == "" && r.URL.Query().Get("fields") == "webhook_configuration":
		writeJSON(w, http.StatusOK, map[string]any{"id": id, "webhook_configuration": map[string]any{
			"phone_number": f.numberCallbacks[id], "application": f.appCallback,
		}})
	case r.Method == http.MethodPost && edge == "" && strings.Contains(string(body), "webhook_configuration"):
		if code, ok := f.refusedWrites[id]; ok {
			metaError(w, code)
			return true
		}
		var written struct {
			Configuration struct {
				URL         string `json:"override_callback_uri"`
				VerifyToken string `json:"verify_token"`
			} `json:"webhook_configuration"`
		}
		if err := json.Unmarshal(body, &written); err != nil {
			metaError(w, 100)
			return true
		}
		// An empty address takes the override off, which Meta has nothing to check for.
		if address := written.Configuration.URL; address != "" && !f.verifies(r.Context(), address, written.Configuration.VerifyToken) {
			metaError(w, callbackNotVerified)
			return true
		}
		f.numberCallbacks[id] = written.Configuration.URL
		writeJSON(w, http.StatusOK, map[string]any{"success": true})
	case r.Method == http.MethodPost && edge == "subscribed_apps":
		writeJSON(w, http.StatusOK, map[string]any{"success": true})
	case r.Method == http.MethodGet && edge == "subscriptions":
		var subscriptions []map[string]any
		if f.appCallback != "" {
			subscriptions = []map[string]any{{"object": whatsapp.ObjectBusinessAccount, "callback_url": f.appCallback, "active": true, "fields": f.appFields}}
		}
		writeJSON(w, http.StatusOK, map[string]any{"data": subscriptions})
	case r.Method == http.MethodDelete && edge == "subscriptions":
		f.appCallback, f.appFields = "", nil
		writeJSON(w, http.StatusOK, map[string]any{"success": true})
	case r.Method == http.MethodPost && edge == "subscriptions":
		if code, ok := f.refusedWrites[id]; ok {
			metaError(w, code)
			return true
		}
		form, err := url.ParseQuery(string(body))
		if err != nil {
			metaError(w, 100)
			return true
		}
		if !f.verifies(r.Context(), form.Get("callback_url"), form.Get("verify_token")) {
			metaError(w, callbackNotVerified)
			return true
		}
		f.appCallback, f.appFields = form.Get("callback_url"), strings.Split(form.Get("fields"), ",")
		writeJSON(w, http.StatusOK, map[string]any{"success": true})
	default:
		return false
	}
	return true
}

// callbackNotVerified is Meta's code for a callback address that did not answer its check.
const callbackNotVerified = 2200

func metaError(w http.ResponseWriter, code int) {
	status := http.StatusBadRequest
	if code == 0 || code == 190 {
		status = http.StatusUnauthorized
	}
	writeJSON(w, status, map[string]any{errorKey: map[string]any{"code": code, "message": "fixture refusal"}})
}

// MetaAppSecret is the app secret of FakeMeta.Account, which Meta signs every webhook with.
const MetaAppSecret = "fixture-app-secret"

// PostMetaWebhook posts body to the hook at hookURL signed with appSecret, as Meta does.
func (env *TestEnv) PostMetaWebhook(t *testing.T, hookURL, appSecret, body string) *httptest.ResponseRecorder {
	t.Helper()
	mac := hmac.New(sha256.New, []byte(appSecret))
	mac.Write([]byte(body))
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, hookURL, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Hub-Signature-256", "sha256="+hex.EncodeToString(mac.Sum(nil)))
	return env.Serve(req)
}
