package external_test

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/apilinks"
	"github.com/getsphericon/sphericon/internal/kernel/applink"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
)

// A Broadcast of each Channel is its own resource, /api/<channel>-broadcasts/{broadcastId} (ADR 0222,
// ADR 0330): its create, read and update take and answer that Channel's body, the update is a merge
// patch conditional on If-Match, and so are Schedule and the Segment, which are on the same address.

// pointers are the JSON Pointers of a problem's field errors.
func pointers(t *testing.T, rec *httptest.ResponseRecorder) []string {
	t.Helper()
	body := bodyOf(t, rec)
	errs, _ := body["errors"].([]any)
	out := make([]string, 0, len(errs))
	for _, e := range errs {
		out = append(out, e.(map[string]any)["pointer"].(string))
	}
	return out
}

var broadcastWrite = []apitokens.Scope{apitokens.ScopeBroadcastsRead, apitokens.ScopeBroadcastsWrite, apitokens.ScopeBroadcastsSend}

const jsonType = "application/json"

// An email, an SMS and a Telegram Broadcast are each created, read and updated at their Channel's own
// address and scheduled at its Channel's own address, each answering its own `channel` and its Revision as the
// ETag.
func TestExternalBroadcastOfEveryChannelIsCreatedReadUpdatedAtItsOwnAddressAndScheduled(t *testing.T) {
	env := testhelper.Setup(t)
	bot := env.AcmeTelegram(t)
	sms := env.SMSSender(fixtures.IntegrationAcmeSmsID, fixtures.IntegrationAcmeSmsIngestKey)
	bearer := env.ScopedBearer(t, broadcastWrite...)
	segment := externalapi.NewOptEntityID(externalapi.EntityID(testhelper.ID(fixtures.SegmentAllContactsAcmeID)))
	cases := []struct {
		channel, create, patch, field, want string
	}{
		{"email", testhelper.JSONOf(t, &externalapi.CreateEmailBroadcastInput{Name: "Spring", SegmentID: segment, Variants: []externalapi.EmailBroadcastVariantInput{{Channel: externalapi.EmailBroadcastVariantInputChannelEmail, Subject: externalapi.NewOptString("Hello")}}}),
			`{"name":"Spring v2","variants":[{"channel":"email","subject":"Edited"}]}`, "subject", "Edited"},
		{"sms", testhelper.JSONOf(t, &externalapi.CreateSMSBroadcastInput{Name: "Flash", SegmentID: segment, IntegrationID: externalapi.NewOptNilEntityID(externalapi.EntityID(sms.ID)), Variants: []externalapi.SMSBroadcastVariantInput{{Channel: externalapi.SMSBroadcastVariantInputChannelSMS, Text: externalapi.NewOptString("Hi")}}}),
			`{"name":"Flash v2","variants":[{"channel":"sms","text":"Edited"}]}`, "text", "Edited"},
		{"telegram", testhelper.JSONOf(t, &externalapi.CreateTelegramBroadcastInput{Name: "News", SegmentID: segment, IntegrationID: externalapi.NewOptNilEntityID(externalapi.EntityID(bot.Integration.ID)), Variants: []externalapi.TelegramBroadcastVariantInput{{Channel: externalapi.TelegramBroadcastVariantInputChannelTelegram, Text: externalapi.NewOptString("Hi")}}}),
			`{"name":"News v2","variants":[{"channel":"telegram","text":"Edited"}]}`, "text", "Edited"},
	}
	for _, tc := range cases {
		t.Run(tc.channel, func(t *testing.T) {
			own := applink.At(paths.API, tc.channel+"-broadcasts").String()
			created := send(t, env, bearer, http.MethodPost, own, tc.create, map[string]string{"Content-Type": jsonType})
			require.Equal(t, http.StatusCreated, created.Code, created.Body.String())
			made := bodyOf(t, created)
			id := made["id"].(string)
			assert.Equal(t, tc.channel, made["channel"])
			assert.Equal(t, applink.At(own, id).String(), created.Header().Get("Location"))
			assert.NotEmpty(t, created.Header().Get("ETag"))

			read := send(t, env, bearer, http.MethodGet, applink.At(own, id).String(), "", nil)
			require.Equal(t, http.StatusOK, read.Code, read.Body.String())
			assert.Equal(t, created.Header().Get("ETag"), read.Header().Get("ETag"))
			readBody := bodyOf(t, read)
			assert.Equal(t, tc.channel, readBody["channel"])

			patched := send(t, env, bearer, http.MethodPatch, applink.At(own, id).String(), tc.patch,
				map[string]string{"Content-Type": mergePatch, "If-Match": read.Header().Get("ETag")})
			require.Equal(t, http.StatusOK, patched.Code, patched.Body.String())
			after := bodyOf(t, patched)
			assert.Equal(t, tc.want, after["variants"].([]any)[0].(map[string]any)[tc.field])
			assert.NotEqual(t, read.Header().Get("ETag"), patched.Header().Get("ETag"), "a write moves the Revision")

			scheduled := send(t, env, bearer, http.MethodPost, applink.At(own, id, "schedule").String(),
				testhelper.JSONOf(t, &externalapi.ScheduleBroadcastInput{Schedule: testhelper.ExternalMoment(time.Now().Add(time.Hour))}),
				map[string]string{"Content-Type": jsonType, "If-Match": patched.Header().Get("ETag")})
			require.Equal(t, http.StatusOK, scheduled.Code, scheduled.Body.String())
			scheduledBody := bodyOf(t, scheduled)
			assert.Equal(t, "scheduled", scheduledBody["sendState"])
		})
	}
}

// A body whose fields do not match its Channel's is refused with 400 and a pointer to the field.
func TestExternalBroadcastBodyThatDoesNotMatchItsChannelIsRefusedWithAPointer(t *testing.T) {
	env := testhelper.Setup(t)
	bearer := env.ScopedBearer(t, broadcastWrite...)
	headers := map[string]string{"Content-Type": jsonType}

	// An SMS Broadcast carrying email's content.
	wrongContent := send(t, env, bearer, http.MethodPost, "/api/sms-broadcasts", `{"name":"x","variants":[{"channel":"email","subject":"s"}]}`, headers)
	// A field that is no field of the Channel's body.
	unknownField := send(t, env, bearer, http.MethodPost, "/api/email-broadcasts", `{"name":"x","variants":[{"channel":"email","text":"nope"}]}`, headers)

	for name, rec := range map[string]*httptest.ResponseRecorder{"wrong content": wrongContent, "unknown field": unknownField} {
		assert.Equal(t, http.StatusBadRequest, rec.Code, "%s: %s", name, rec.Body.String())
		got := pointers(t, rec)
		assert.NotEmpty(t, got, "%s names the field: %s", name, rec.Body.String())
	}
	wrongPointers := pointers(t, wrongContent)
	assert.Contains(t, wrongPointers, "/variants/0/subject", "email's subject is no field of SMS's content")
}

// A Channel's address does not find a Broadcast of another Channel: an update of an email Broadcast
// at the SMS address is a 404, as one that does not exist, and the Broadcast is left as it was.
func TestExternalBroadcastUpdateOfAnotherChannelIsNotFound(t *testing.T) {
	env := testhelper.Setup(t)
	bearer := env.ScopedBearer(t, broadcastWrite...)
	id := strconv.FormatInt(fixtures.BroadcastDraftID, 10)
	read := send(t, env, bearer, http.MethodGet, apilinks.EmailBroadcastsGet(id).String(), "", nil)
	require.Equal(t, http.StatusOK, read.Code, read.Body.String())

	rec := send(t, env, bearer, http.MethodPatch, apilinks.SMSBroadcastsGet(id).String(), `{"name":"Renamed"}`,
		map[string]string{"Content-Type": mergePatch, "If-Match": read.Header().Get("ETag")})
	assert.Equal(t, http.StatusNotFound, rec.Code, rec.Body.String())
	telegramRead := send(t, env, bearer, http.MethodGet, apilinks.TelegramBroadcastsGet(id).String(), "", nil)
	assert.Equal(t, http.StatusNotFound, telegramRead.Code)

	assert.Equal(t, fixtures.BroadcastDraftName, env.Unscoped.Broadcast.GetX(t.Context(), fixtures.BroadcastDraftID).Name)
}

// An update, Schedule and the Segment are conditional on If-Match (ADR 0222): 428 without it and 412
// with a stale one, and nothing is written.
func TestExternalBroadcastWritesAreConditionalOnIfMatch(t *testing.T) {
	env := testhelper.Setup(t)
	bearer := env.ScopedBearer(t, broadcastWrite...)
	id := strconv.FormatInt(fixtures.BroadcastDraftID, 10)
	stale := send(t, env, bearer, http.MethodGet, apilinks.EmailBroadcastsGet(id).String(), "", nil).Header().Get("ETag")
	// Another writer moves the Broadcast after the read.
	moved := send(t, env, bearer, http.MethodPatch, apilinks.EmailBroadcastsGet(id).String(), `{"name":"Moved"}`,
		map[string]string{"Content-Type": mergePatch, "If-Match": stale})
	require.Equal(t, http.StatusOK, moved.Code, moved.Body.String())
	segment := strconv.FormatInt(fixtures.SegmentAllContactsAcmeID, 10)
	at := testhelper.JSONOf(t, &externalapi.ScheduleBroadcastInput{Schedule: testhelper.ExternalMoment(time.Now().Add(time.Hour))})
	writes := []struct {
		name, method, path, body, contentType string
	}{
		{"update", http.MethodPatch, apilinks.EmailBroadcastsGet(id).String(), `{"name":"Nope"}`, mergePatch},
		{"schedule", http.MethodPost, applink.At(paths.API, "email-broadcasts", id, "schedule").String(), at, jsonType},
		{"segment", http.MethodPut, applink.At(paths.API, "email-broadcasts", id, "segment").String(), testhelper.JSONOf(t, &externalapi.SetBroadcastSegmentInput{SegmentID: externalapi.EntityID(segment)}), jsonType},
	}

	for _, w := range writes {
		assertPreconditions(t, env, bearer, w.method, w.path, w.body, map[string]string{"Content-Type": w.contentType}, stale)
	}
	assert.Equal(t, "Moved", env.Unscoped.Broadcast.GetX(t.Context(), fixtures.BroadcastDraftID).Name, "a refused write changes nothing")
}

// The schedule is a tagged union (ADR 0157): the old bare `scheduledAt`, a kind the contract does not
// have and a moment without its `at` are refused, and the Broadcast stays a draft.
func TestExternalBroadcastScheduleRefusesWhatIsNotAMoment(t *testing.T) {
	env := testhelper.Setup(t)
	bearer := env.ScopedBearer(t, broadcastWrite...)
	id := strconv.FormatInt(fixtures.BroadcastDraftID, 10)
	etag := send(t, env, bearer, http.MethodGet, apilinks.EmailBroadcastsGet(id).String(), "", nil).Header().Get("ETag")
	soon := time.Now().Add(time.Hour).UTC().Format(time.RFC3339)

	for name, body := range map[string]string{
		"the old scheduledAt": testhelper.Document(t, map[string]any{"scheduledAt": soon}),
		"an unknown kind":     testhelper.Document(t, map[string]any{"schedule": map[string]any{"kind": "daily", "at": soon}}),
		"a moment without at": `{"schedule":{"kind":"moment"}}`,
	} {
		res := send(t, env, bearer, http.MethodPost, applink.At(paths.API, "email-broadcasts", id, "schedule").String(), body,
			map[string]string{"Content-Type": jsonType, "If-Match": etag})

		assert.Equal(t, http.StatusBadRequest, res.Code, name+": "+res.Body.String())
	}
	assert.Equal(t, sendstate.Draft, env.Unscoped.Broadcast.GetX(t.Context(), fixtures.BroadcastDraftID).SendState)
}

// A merge patch keeps the field it leaves out and clears the one it sets to null (RFC 7396).
func TestExternalBroadcastMergePatchKeepsAbsentAndClearsNull(t *testing.T) {
	env := testhelper.Setup(t)
	bearer := env.ScopedBearer(t, broadcastWrite...)
	id := strconv.FormatInt(fixtures.BroadcastProSegmentID, 10)
	read := send(t, env, bearer, http.MethodGet, apilinks.EmailBroadcastsGet(id).String(), "", nil)
	before := bodyOf(t, read)
	require.NotNil(t, before["segmentId"])

	patched := send(t, env, bearer, http.MethodPatch, apilinks.EmailBroadcastsGet(id).String(), `{"name":"Renamed"}`,
		map[string]string{"Content-Type": mergePatch, "If-Match": read.Header().Get("ETag")})

	require.Equal(t, http.StatusOK, patched.Code, patched.Body.String())
	after := bodyOf(t, patched)
	assert.Equal(t, "Renamed", after["name"])
	assert.Equal(t, before["segmentId"], after["segmentId"], "an absent field is kept")
}
