package testhelper

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/providers/twilio"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/durationpb"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
)

// SMSProviderID is the catalog's SMS Provider the fixture SMS Integrations send through. A test
// instance has its manifest from the catalog and every one of its operations from FakeSMS.
const SMSProviderID = twilio.ID

// SMSNumber is the number the fixture SMS Integrations send from.
const SMSNumber = "+15017250604"

// SMSAccount is the authorization of an account of SMSProviderID no fixture has, for a test that
// connects one of its own: what SiteAccess and ExternalAccess take.
func SMSAccount() (values, secrets map[string]string) {
	return nil, map[string]string{"accountSid": "AC" + strings.Repeat("01234567", 4), "authToken": "fixture-token"}
}

// FakeSMS stands in for the adapter of SMSProviderID at the executor contract, as FakeSES does for
// SES: it accepts every text and every sender unless the test scripts a refusal, keeps the texts it
// accepted and the hook URLs it was given, and reads the callbacks PostSMSCallback posts. How the
// Provider itself words any of it is the adapter's, tested in the integrations module.
type FakeSMS struct {
	mu          sync.Mutex
	texts       []Text
	refuseAll   *integrationv1.SendSMSResponse
	refuseNext  *integrationv1.SendSMSResponse
	credentials []string
	hookAnswer  *integrationv1.ConfigureHookResponse
	hooks       fixtureSMSHookProvider
}

// Text is a text the fake accepted.
type Text struct {
	ID, From, To, Body string
	// HookURL is where the send asked for its delivery reports.
	HookURL string
}

func newFakeSMS() *FakeSMS {
	return &FakeSMS{hooks: fixtureSMSHookProvider{recorder: &FixtureHookRecorder{urls: make(map[string]string)}}}
}

// Texts are the texts accepted so far, in order.
func (f *FakeSMS) Texts() []Text {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.texts)
}

// RefuseNext refuses the next send alone, with the Provider's error code.
func (f *FakeSMS) RefuseNext(kind integrationv1.FailureKind, code int32) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.refuseNext = smsRefusal(kind, code)
}

// ThrottleNext refuses the next send alone, asking to wait.
func (f *FakeSMS) ThrottleNext(wait time.Duration) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.refuseNext = smsRefusal(integrationv1.FailureKind_FAILURE_KIND_THROTTLED, 0)
	f.refuseNext.Result.RetryAfter = durationpb.New(wait)
}

// RefuseAll refuses every send until AcceptAll.
func (f *FakeSMS) RefuseAll(kind integrationv1.FailureKind, code int32) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.refuseAll = smsRefusal(kind, code)
}

// GoSilent has the Provider answer no send from now on, until AcceptAll: every send fails on its way
// to it, so nothing was taken.
func (f *FakeSMS) GoSilent() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.refuseAll = &integrationv1.SendSMSResponse{
		Result: &integrationv1.SendResult{Outcome: integrationv1.SendOutcome_SEND_OUTCOME_REFUSED, Diagnostic: integrationv1.Diagnostic_DIAGNOSTIC_PROVIDER_TRANSPORT},
	}
}

// AcceptAll ends RefuseAll.
func (f *FakeSMS) AcceptAll() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.refuseAll = nil
}

// RevokeCredential refuses every operation asked with the credential, a value of the account's
// authorization, as a revoked key is refused.
func (f *FakeSMS) RevokeCredential(secret string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.credentials = append(f.credentials, secret)
}

// AnswerHooks answers every registration of a hook URL with response instead of taking the URL.
func (f *FakeSMS) AnswerHooks(response *integrationv1.ConfigureHookResponse) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.hookAnswer = response
}

// HookURLs are the hook URLs senders were registered at, in order.
func (f *FakeSMS) HookURLs() []string {
	var urls []string
	for _, call := range f.hooks.recorder.Received() {
		if call.Action == integrationv1.HookAction_HOOK_ACTION_REGISTER {
			urls = append(urls, call.URL)
		}
	}
	return urls
}

func smsRefusal(kind integrationv1.FailureKind, code int32) *integrationv1.SendSMSResponse {
	return &integrationv1.SendSMSResponse{
		Result: &integrationv1.SendResult{Outcome: integrationv1.SendOutcome_SEND_OUTCOME_REFUSED, Diagnostic: integrationv1.Diagnostic_DIAGNOSTIC_PROVIDER_REFUSED, FailureKind: kind, ErrorCode: code},
	}
}

// revoked reports whether the credentials hold a revoked one. The caller holds the lock.
func (f *FakeSMS) revoked(credentials map[string]string) bool {
	for _, value := range credentials {
		if slices.Contains(f.credentials, value) {
			return true
		}
	}
	return false
}

func (f *FakeSMS) sendSMS(req *integrationv1.SendSMSRequest) *integrationv1.SendSMSResponse {
	f.mu.Lock()
	defer f.mu.Unlock()
	switch {
	case f.revoked(req.GetAccount().GetCredentials().GetValues()):
		return smsRefusal(integrationv1.FailureKind_FAILURE_KIND_AUTHENTICATION, 0)
	case f.refuseAll != nil:
		return proto.CloneOf(f.refuseAll)
	case f.refuseNext != nil:
		refusal := f.refuseNext
		f.refuseNext = nil
		return refusal
	}
	text := Text{
		ID: "text-" + rand.Text(), From: req.GetSettings()["from"], To: req.GetTo(), Body: req.GetBody(),
		HookURL: req.GetDeliveryCallbackUrl(),
	}
	f.texts = append(f.texts, text)
	return &integrationv1.SendSMSResponse{Result: &integrationv1.SendResult{Outcome: integrationv1.SendOutcome_SEND_OUTCOME_ACCEPTED}, MessageId: text.ID}
}

func (f *FakeSMS) checkConnection(ctx context.Context, req *integrationv1.CheckConnectionRequest) (*integrationv1.CheckConnectionResponse, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.revoked(req.GetAccount().GetCredentials().GetValues()) {
		return &integrationv1.CheckConnectionResponse{
			Access: integrationv1.CheckState_CHECK_STATE_UNAVAILABLE, Issue: &integrationv1.Issue{Kind: integrationv1.IssueKind_ISSUE_KIND_INVALID_CREDENTIALS},
		}, nil
	}
	return f.hooks.CheckConnection(ctx, req)
}

func (f *FakeSMS) configureHook(ctx context.Context, req *integrationv1.ConfigureHookRequest) (*integrationv1.ConfigureHookResponse, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.revoked(req.GetAccount().GetCredentials().GetValues()) {
		return &integrationv1.ConfigureHookResponse{Issue: &integrationv1.Issue{Kind: integrationv1.IssueKind_ISSUE_KIND_INVALID_CREDENTIALS}}, nil
	}
	if f.hookAnswer != nil {
		return proto.CloneOf(f.hookAnswer), nil
	}
	return f.hooks.ConfigureHook(ctx, req)
}

// smsCallback is the body of a callback the fake reads: the URL it was signed for, the secret it
// was signed with and the reply the adapter reads it into.
type smsCallback struct {
	URL    string          `json:"url"`
	Secret string          `json:"secret,omitempty"`
	Reply  json.RawMessage `json:"reply"`
}

// verifyCallback is authentic for a callback signed for the URL it came to with a credential of the
// account; one that names no secret is taken as signed with the right one.
func (f *FakeSMS) verifyCallback(req *integrationv1.VerifyCallbackRequest) *integrationv1.VerifyCallbackResponse {
	var callback smsCallback
	reply := &integrationv1.VerifyCallbackResponse{}
	if json.Unmarshal(req.GetBody(), &callback) != nil || protojson.Unmarshal(callback.Reply, reply) != nil {
		return &integrationv1.VerifyCallbackResponse{Outcome: integrationv1.CallbackOutcome_CALLBACK_OUTCOME_MALFORMED}
	}
	signed := callback.Secret == ""
	for _, value := range req.GetAccount().GetCredentials().GetValues() {
		signed = signed || value == callback.Secret
	}
	if !signed || callback.URL != req.GetUrl() {
		return &integrationv1.VerifyCallbackResponse{Outcome: integrationv1.CallbackOutcome_CALLBACK_OUTCOME_UNAUTHENTIC}
	}
	if reply.GetOutcome() == integrationv1.CallbackOutcome_CALLBACK_OUTCOME_UNSPECIFIED {
		reply.Outcome = integrationv1.CallbackOutcome_CALLBACK_OUTCOME_VERIFIED
	}
	return reply
}

// SMSSender is a fixture SMS Integration: its id and the hook its callbacks come to.
type SMSSender struct {
	ID      siteapi.EntityID
	HookURL string
}

// SMSSender is the fixture SMS Integration id, whose hook has the ingest key.
func (env *TestEnv) SMSSender(id int64, ingestKey string) SMSSender {
	return SMSSender{ID: EID[siteapi.EntityID](id), HookURL: paths.HookEndpoint.Link(ingestKey).On(origin.Origin(env.AppURL))}
}

// SMSCallback is a callback posted to a hook: Reply is what the adapter reads it into. SignedFor
// and Secret are what it was signed for and with, by default the URL it is posted to and the
// account's own secret.
type SMSCallback struct {
	Reply             *integrationv1.VerifyCallbackResponse
	SignedFor, Secret string
}

// PostSMSCallback posts the callback to the hook URL and returns the response.
func (env *TestEnv) PostSMSCallback(t *testing.T, hookURL string, callback SMSCallback) *httptest.ResponseRecorder {
	t.Helper()
	reply, err := protojson.Marshal(callback.Reply)
	require.NoError(t, err)
	if callback.SignedFor == "" {
		callback.SignedFor = hookURL
	}
	body, err := json.Marshal(smsCallback{URL: callback.SignedFor, Secret: callback.Secret, Reply: reply})
	require.NoError(t, err)
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, hookURL, strings.NewReader(string(body)))
	req.Header.Set("Content-Type", "application/json")
	return env.Serve(req)
}

// InboundText is the callback of a text body from the number, which the Provider gave the id.
func InboundText(id, number, body string) SMSCallback {
	return SMSReply(&integrationv1.SMSEvents{Updates: []*integrationv1.SMSUpdate{{EventId: id, MessageId: id, Destination: number, Text: body}}})
}

// SMSReply is the callback that carries events.
func SMSReply(events *integrationv1.SMSEvents) SMSCallback {
	return SMSCallback{Reply: &integrationv1.VerifyCallbackResponse{Result: &integrationv1.VerifyCallbackResponse_Sms{Sms: events}}}
}

// PostText posts to the hook URL the text body from the number and returns the response.
func (env *TestEnv) PostText(t *testing.T, hookURL, id, number, body string) *httptest.ResponseRecorder {
	t.Helper()
	return env.PostSMSCallback(t, hookURL, InboundText(id, number, body))
}

// TextReport is what a delivery report says of a text; the zero one is of a status on the way,
// which the adapter reads into nothing.
type TextReport struct {
	Status integrationv1.DeliveryStatus
	Kind   integrationv1.FailureKind
	Code   string
}

// TextDelivered is the report of a text that reached its handset.
var TextDelivered = TextReport{Status: integrationv1.DeliveryStatus_DELIVERY_STATUS_DELIVERED}

// TextUndelivered is the report of a text that did not, with the Provider's error code and what the
// adapter reads it as.
func TextUndelivered(kind integrationv1.FailureKind, code string) TextReport {
	return TextReport{Status: integrationv1.DeliveryStatus_DELIVERY_STATUS_UNDELIVERED, Kind: kind, Code: code}
}

// ReportText posts the delivery report of the text to the hook its send named and returns the
// response.
func (env *TestEnv) ReportText(t *testing.T, text Text, report TextReport) *httptest.ResponseRecorder {
	t.Helper()
	require.NotEmpty(t, text.HookURL, "the text was sent without asking for its delivery reports")
	reply := &integrationv1.VerifyCallbackResponse{}
	if report.Status != integrationv1.DeliveryStatus_DELIVERY_STATUS_UNSPECIFIED {
		reply.Result = &integrationv1.VerifyCallbackResponse_Sms{Sms: &integrationv1.SMSEvents{Notices: []*integrationv1.DeliveryNotice{{
			EventId: text.ID + "/" + report.Status.String(), MessageId: text.ID, Status: report.Status, Destination: text.To,
			FailureKind: report.Kind, Code: report.Code,
		}}}}
	}
	return env.PostSMSCallback(t, text.HookURL, SMSCallback{Reply: reply})
}
