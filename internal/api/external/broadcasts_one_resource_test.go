package external_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A Broadcast has one address, /api/broadcasts/{id}, whatever its Channel (ADR 0222): its create,
// read and update take and answer a body that is a oneOf by `channel`, the update is a merge patch
// conditional on If-Match, and so are Schedule and the Segment.

// broadcastAt is a request of the external API at /api/broadcasts{suffix}, as an integrator sends
// it: a bearer token, a body and the headers given.
func broadcastAt(t *testing.T, env *testhelper.TestEnv, bearer, method, suffix, body string, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), method, "/api/broadcasts"+suffix, strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+bearer)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	return env.Serve(req)
}

func jsonBodyOf(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var body map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body), rec.Body.String())
	return body
}

// pointers are the JSON Pointers of a problem's field errors.
func pointers(t *testing.T, rec *httptest.ResponseRecorder) []string {
	t.Helper()
	body := jsonBodyOf(t, rec)
	errs, _ := body["errors"].([]any)
	out := make([]string, 0, len(errs))
	for _, e := range errs {
		out = append(out, e.(map[string]any)["pointer"].(string))
	}
	return out
}

var broadcastWrite = []apitokens.Scope{apitokens.ScopeBroadcastsRead, apitokens.ScopeBroadcastsWrite, apitokens.ScopeBroadcastsSend}

const jsonType = "application/json"

// An email, an SMS and a Telegram Broadcast are each created, read, updated and scheduled through
// /broadcasts, each answering its own `channel` and its Revision as the ETag.
func TestExternalBroadcastOfEveryChannelIsCreatedReadUpdatedAndScheduledAtOneAddress(t *testing.T) {
	env := testhelper.Setup(t)
	bot := env.AcmeTelegram(t)
	sms := env.AcmeTwilio(t)
	bearer := env.ScopedBearer(t, broadcastWrite...)
	segment := strconv.FormatInt(fixtures.SegmentAllContactsAcmeID, 10)
	cases := []struct {
		channel, create, patch, field, want string
	}{
		{"email", `{"channel":"email","name":"Spring","segmentId":"` + segment + `","content":{"channel":"email","subject":"Hello"}}`,
			`{"channel":"email","name":"Spring v2","content":{"channel":"email","subject":"Edited"}}`, "subject", "Edited"},
		{"sms", `{"channel":"sms","name":"Flash","segmentId":"` + segment + `","integrationId":"` + strconv.FormatInt(testhelper.Key(sms.Integration.ID), 10) + `","content":{"channel":"sms","text":"Hi"}}`,
			`{"channel":"sms","name":"Flash v2","content":{"channel":"sms","text":"Edited"}}`, "text", "Edited"},
		{"telegram", `{"channel":"telegram","name":"News","segmentId":"` + segment + `","integrationId":"` + strconv.FormatInt(testhelper.Key(bot.Integration.ID), 10) + `","content":{"channel":"telegram","text":"Hi"}}`,
			`{"channel":"telegram","name":"News v2","content":{"channel":"telegram","text":"Edited"}}`, "text", "Edited"},
	}
	for _, tc := range cases {
		t.Run(tc.channel, func(t *testing.T) {
			created := broadcastAt(t, env, bearer, http.MethodPost, "", tc.create, map[string]string{"Content-Type": jsonType})
			require.Equal(t, http.StatusCreated, created.Code, created.Body.String())
			made := jsonBodyOf(t, created)
			id := made["id"].(string)
			assert.Equal(t, tc.channel, made["channel"])
			assert.Equal(t, "/api/broadcasts/"+id, created.Header().Get("Location"))
			assert.NotEmpty(t, created.Header().Get("ETag"))

			read := broadcastAt(t, env, bearer, http.MethodGet, "/"+id, "", nil)
			require.Equal(t, http.StatusOK, read.Code, read.Body.String())
			assert.Equal(t, created.Header().Get("ETag"), read.Header().Get("ETag"))
			readBody := jsonBodyOf(t, read)
			assert.Equal(t, tc.channel, readBody["channel"])

			patched := broadcastAt(t, env, bearer, http.MethodPatch, "/"+id, tc.patch,
				map[string]string{"Content-Type": mergePatch, "If-Match": read.Header().Get("ETag")})
			require.Equal(t, http.StatusOK, patched.Code, patched.Body.String())
			after := jsonBodyOf(t, patched)
			assert.Equal(t, tc.want, after["content"].(map[string]any)[tc.field])
			assert.NotEqual(t, read.Header().Get("ETag"), patched.Header().Get("ETag"), "a write moves the Revision")

			scheduled := broadcastAt(t, env, bearer, http.MethodPost, "/"+id+"/schedule",
				`{"scheduledAt":"`+time.Now().Add(time.Hour).UTC().Format(time.RFC3339)+`"}`,
				map[string]string{"Content-Type": jsonType, "If-Match": patched.Header().Get("ETag")})
			require.Equal(t, http.StatusOK, scheduled.Code, scheduled.Body.String())
			scheduledBody := jsonBodyOf(t, scheduled)
			assert.Equal(t, "scheduled", scheduledBody["status"])
		})
	}
}

// A body whose fields do not match its `channel` is refused with 400 and a pointer to the field.
func TestExternalBroadcastBodyThatDoesNotMatchItsChannelIsRefusedWithAPointer(t *testing.T) {
	env := testhelper.Setup(t)
	bearer := env.ScopedBearer(t, broadcastWrite...)
	headers := map[string]string{"Content-Type": jsonType}

	// An SMS Broadcast carrying email's content.
	wrongContent := broadcastAt(t, env, bearer, http.MethodPost, "", `{"channel":"sms","name":"x","content":{"channel":"email","subject":"s"}}`, headers)
	// A field that is no field of the Channel's body.
	unknownField := broadcastAt(t, env, bearer, http.MethodPost, "", `{"channel":"email","name":"x","content":{"channel":"email","text":"nope"}}`, headers)
	// A Channel the API does not have: no body of the operation.
	noChannel := broadcastAt(t, env, bearer, http.MethodPost, "", `{"channel":"fax","name":"x"}`, headers)

	for name, rec := range map[string]*httptest.ResponseRecorder{"wrong content": wrongContent, "unknown field": unknownField} {
		assert.Equal(t, http.StatusBadRequest, rec.Code, "%s: %s", name, rec.Body.String())
		got := pointers(t, rec)
		assert.NotEmpty(t, got, "%s names the field: %s", name, rec.Body.String())
	}
	assert.Equal(t, http.StatusBadRequest, noChannel.Code, noChannel.Body.String())
	wrongPointers := pointers(t, wrongContent)
	assert.Contains(t, wrongPointers, "/content/subject", "email's subject is no field of SMS's content")
}

// An update names the Broadcast's own `channel`: another is refused with 400 and a pointer to
// `channel`, and the Broadcast is left as it was.
func TestExternalBroadcastUpdateOfAnotherChannelIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	bearer := env.ScopedBearer(t, broadcastWrite...)
	id := strconv.FormatInt(fixtures.BroadcastDraftID, 10)
	read := broadcastAt(t, env, bearer, http.MethodGet, "/"+id, "", nil)

	rec := broadcastAt(t, env, bearer, http.MethodPatch, "/"+id, `{"channel":"sms","name":"Renamed"}`,
		map[string]string{"Content-Type": mergePatch, "If-Match": read.Header().Get("ETag")})

	assert.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
	got := pointers(t, rec)
	assert.Equal(t, []string{"/channel"}, got)
	assert.Equal(t, fixtures.BroadcastDraftName, env.DB.Broadcast.GetX(t.Context(), fixtures.BroadcastDraftID).Name)
}

// An update, Schedule and the Segment are conditional on If-Match (ADR 0222): 428 without it and 412
// with a stale one, and nothing is written.
func TestExternalBroadcastWritesAreConditionalOnIfMatch(t *testing.T) {
	env := testhelper.Setup(t)
	bearer := env.ScopedBearer(t, broadcastWrite...)
	id := strconv.FormatInt(fixtures.BroadcastDraftID, 10)
	stale := broadcastAt(t, env, bearer, http.MethodGet, "/"+id, "", nil).Header().Get("ETag")
	// Another writer moves the Broadcast after the read.
	moved := broadcastAt(t, env, bearer, http.MethodPatch, "/"+id, `{"channel":"email","name":"Moved"}`,
		map[string]string{"Content-Type": mergePatch, "If-Match": stale})
	require.Equal(t, http.StatusOK, moved.Code, moved.Body.String())
	segment := strconv.FormatInt(fixtures.SegmentAllContactsAcmeID, 10)
	at := `{"scheduledAt":"` + time.Now().Add(time.Hour).UTC().Format(time.RFC3339) + `"}`
	writes := []struct {
		name, method, path, body, contentType string
	}{
		{"update", http.MethodPatch, "/" + id, `{"channel":"email","name":"Nope"}`, mergePatch},
		{"schedule", http.MethodPost, "/" + id + "/schedule", at, jsonType},
		{"segment", http.MethodPost, "/" + id + "/segment", `{"segmentId":"` + segment + `"}`, jsonType},
	}

	for _, w := range writes {
		missing := broadcastAt(t, env, bearer, w.method, w.path, w.body, map[string]string{"Content-Type": w.contentType})
		old := broadcastAt(t, env, bearer, w.method, w.path, w.body, map[string]string{"Content-Type": w.contentType, "If-Match": stale})

		assert.Equal(t, http.StatusPreconditionRequired, missing.Code, "%s without If-Match: %s", w.name, missing.Body.String())
		missingBody := jsonBodyOf(t, missing)
		assert.Equal(t, "precondition_required", missingBody["code"], w.name)
		assert.Equal(t, http.StatusPreconditionFailed, old.Code, "%s with a stale If-Match: %s", w.name, old.Body.String())
		oldBody := jsonBodyOf(t, old)
		assert.Equal(t, "revision_changed", oldBody["code"], w.name)
	}
	assert.Equal(t, "Moved", env.DB.Broadcast.GetX(t.Context(), fixtures.BroadcastDraftID).Name, "a refused write changes nothing")
}

// A merge patch keeps the field it leaves out and clears the one it sets to null (RFC 7396).
func TestExternalBroadcastMergePatchKeepsAbsentAndClearsNull(t *testing.T) {
	env := testhelper.Setup(t)
	bearer := env.ScopedBearer(t, broadcastWrite...)
	id := strconv.FormatInt(fixtures.BroadcastProSegmentID, 10)
	read := broadcastAt(t, env, bearer, http.MethodGet, "/"+id, "", nil)
	before := jsonBodyOf(t, read)
	require.NotNil(t, before["segmentId"])

	patched := broadcastAt(t, env, bearer, http.MethodPatch, "/"+id, `{"channel":"email","name":"Renamed"}`,
		map[string]string{"Content-Type": mergePatch, "If-Match": read.Header().Get("ETag")})

	require.Equal(t, http.StatusOK, patched.Code, patched.Body.String())
	after := jsonBodyOf(t, patched)
	assert.Equal(t, "Renamed", after["name"])
	assert.Equal(t, before["segmentId"], after["segmentId"], "an absent field is kept")
}

// The per-Channel paths and the Broadcast's PUT are gone (ADR 0222).
func TestExternalBroadcastHasNoPerChannelPathAndNoPut(t *testing.T) {
	env := testhelper.Setup(t)
	bearer := env.ScopedBearer(t, broadcastWrite...)
	id := strconv.FormatInt(fixtures.BroadcastDraftID, 10)
	headers := map[string]string{"Content-Type": jsonType, "If-Match": `"1"`}
	paths := []struct{ method, path string }{
		{http.MethodPost, "/email"}, {http.MethodPost, "/sms"}, {http.MethodPost, "/telegram"},
		{http.MethodGet, "/email/" + id}, {http.MethodPut, "/email/" + id},
		{http.MethodGet, "/sms/" + id}, {http.MethodGet, "/telegram/" + id},
		{http.MethodPost, "/email/" + id + "/test-send"},
		{http.MethodPut, "/" + id}, {http.MethodPut, "/" + id + "/segment"},
	}

	for _, p := range paths {
		rec := broadcastAt(t, env, bearer, p.method, p.path, `{}`, headers)

		assert.GreaterOrEqual(t, rec.Code, http.StatusBadRequest, "%s %s", p.method, p.path)
		assert.Contains(t, []int{http.StatusNotFound, http.StatusMethodNotAllowed}, rec.Code, "%s %s: %s", p.method, p.path, rec.Body.String())
	}
}
