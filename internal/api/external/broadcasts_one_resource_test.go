package external_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcast"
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

// channelBroadcast is one Channel's create body and patch of a Broadcast, with the id of Acme's fixture
// draft on it.
type channelBroadcast struct {
	channel, create, patch, field string
	draft                         int64
}

// channelBroadcasts are an email, an SMS and a Telegram Broadcast.
func channelBroadcasts(t *testing.T) map[string]channelBroadcast {
	t.Helper()
	segment := externalapi.NewOptEntityID(externalapi.EntityID(testhelper.ID(fixtures.SegmentAllContactsAcmeID)))
	return map[string]channelBroadcast{
		"an email Broadcast": {"email", testhelper.JSONOf(t, &externalapi.CreateEmailBroadcastInput{Name: "Spring", SegmentID: segment, Variants: []externalapi.EmailBroadcastVariantInput{{Channel: externalapi.EmailBroadcastVariantInputChannelEmail, Subject: externalapi.NewOptString("Hello")}}}),
			`{"name":"Spring v2","variants":[{"channel":"email","subject":"Edited"}]}`, "subject", fixtures.BroadcastDraftID},
		"an SMS Broadcast": {"sms", testhelper.JSONOf(t, &externalapi.CreateSMSBroadcastInput{Name: "Flash", SegmentID: segment, IntegrationID: externalapi.NewOptNilEntityID(externalapi.EntityID(testhelper.ID(fixtures.IntegrationAcmeSmsID))), Variants: []externalapi.SMSBroadcastVariantInput{{Channel: externalapi.SMSBroadcastVariantInputChannelSMS, Text: externalapi.NewOptString("Hi")}}}),
			`{"name":"Flash v2","variants":[{"channel":"sms","text":"Edited"}]}`, "text", fixtures.BroadcastSmsDraftID},
		"a Telegram post": {"telegram", testhelper.JSONOf(t, &externalapi.CreateTelegramBroadcastInput{Name: "News", SegmentID: segment, IntegrationID: externalapi.NewOptNilEntityID(externalapi.EntityID(testhelper.ID(fixtures.IntegrationAcmeTelegramID))), Variants: []externalapi.TelegramBroadcastVariantInput{{Channel: externalapi.TelegramBroadcastVariantInputChannelTelegram, Text: externalapi.NewOptString("Hi")}}}),
			`{"name":"News v2","variants":[{"channel":"telegram","text":"Edited"}]}`, "text", fixtures.BroadcastTelegramDraftID},
	}
}

// An email, an SMS and a Telegram Broadcast are each created at their Channel's own address, answering
// their own `channel`, their address as the Location and their Revision as the ETag.
func TestExternalBroadcastOfEveryChannelIsCreatedAtItsOwnAddress(t *testing.T) {
	for name, tc := range channelBroadcasts(t) {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			bearer := env.ScopedBearer(t, broadcastWrite...)
			own := applink.At(paths.API, tc.channel+"-broadcasts").String()

			rec := send(t, env, bearer, http.MethodPost, own, tc.create, map[string]string{"Content-Type": jsonType})

			require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
			made := bodyOf(t, rec)
			assert.Equal(t, tc.channel, made["channel"])
			stored := env.Unscoped.Broadcast.Query().Where(broadcast.WorkspaceID(fixtures.AcmeID)).Order(ent.Desc(broadcast.FieldID)).FirstX(t.Context())
			id := testhelper.ID(stored.ID)
			assert.Equal(t, id, made["id"])
			assert.Equal(t, applink.At(own, id).String(), rec.Header().Get("Location"))
			assert.Equal(t, testhelper.ETag(stored.Revision), rec.Header().Get("ETag"))
			assert.Equal(t, tc.channel, string(stored.Channel))
		})
	}
}

func TestExternalBroadcastOfEveryChannelIsReadAtItsOwnAddress(t *testing.T) {
	for name, tc := range channelBroadcasts(t) {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			bearer := env.ScopedBearer(t, broadcastWrite...)
			url := applink.At(paths.API, tc.channel+"-broadcasts", testhelper.ID(tc.draft)).String()

			rec := send(t, env, bearer, http.MethodGet, url, "", nil)

			require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
			assert.Equal(t, testhelper.ETag(1), rec.Header().Get("ETag"))
			body := bodyOf(t, rec)
			assert.Equal(t, tc.channel, body["channel"])
		})
	}
}

// A write moves the Revision, which the answer names as the ETag.
func TestExternalBroadcastOfEveryChannelIsUpdatedAtItsOwnAddress(t *testing.T) {
	for name, tc := range channelBroadcasts(t) {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			bearer := env.ScopedBearer(t, broadcastWrite...)
			url := applink.At(paths.API, tc.channel+"-broadcasts", testhelper.ID(tc.draft)).String()
			headers := map[string]string{"Content-Type": mergePatch, "If-Match": testhelper.ETag(1)}

			rec := send(t, env, bearer, http.MethodPatch, url, tc.patch, headers)

			require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
			body := bodyOf(t, rec)
			assert.Equal(t, "Edited", body["variants"].([]any)[0].(map[string]any)[tc.field])
			stored := storedBroadcast(t, env, tc.draft)
			assert.Equal(t, int64(2), stored.Revision)
			assert.Equal(t, testhelper.ETag(2), rec.Header().Get("ETag"))
		})
	}
}

// A body whose fields do not match its Channel's is refused with 400 and a pointer to the field.
func TestExternalBroadcastBodyThatDoesNotMatchItsChannelIsRefusedWithAPointer(t *testing.T) {
	for name, tc := range map[string]struct{ path, body, pointer string }{
		// An SMS Broadcast carrying email's content: email's subject is no field of it.
		"wrong content": {"/api/sms-broadcasts", `{"name":"x","variants":[{"channel":"email","subject":"s"}]}`, "/variants/0/subject"},
		"unknown field": {"/api/email-broadcasts", `{"name":"x","variants":[{"channel":"email","text":"nope"}]}`, "/variants/0/text"},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			bearer := env.ScopedBearer(t, broadcastWrite...)

			rec := send(t, env, bearer, http.MethodPost, tc.path, tc.body, map[string]string{"Content-Type": jsonType})

			assert.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
			got := pointers(t, rec)
			assert.Contains(t, got, tc.pointer)
			made := env.Unscoped.Broadcast.Query().Where(broadcast.Name("x")).ExistX(t.Context())
			assert.False(t, made)
		})
	}
}

// A Channel's address does not find a Broadcast of another Channel: an update of an email Broadcast
// at the SMS address is a 404, as one that does not exist, and the Broadcast is left as it was.
func TestExternalBroadcastUpdateOfAnotherChannelIsNotFound(t *testing.T) {
	env := testhelper.Setup(t)
	bearer := env.ScopedBearer(t, broadcastWrite...)
	url := apilinks.SMSBroadcastsGet(testhelper.ID(fixtures.BroadcastDraftID)).String()
	headers := map[string]string{"Content-Type": mergePatch, "If-Match": testhelper.ETag(1)}

	rec := send(t, env, bearer, http.MethodPatch, url, `{"name":"Renamed"}`, headers)

	assert.Equal(t, http.StatusNotFound, rec.Code, rec.Body.String())
	stored := storedBroadcast(t, env, fixtures.BroadcastDraftID)
	assert.Equal(t, fixtures.BroadcastDraftName, stored.Name)
}

// An update, Schedule and the Segment are conditional on If-Match (ADR 0222): 428 without it and 412
// with a former Revision (Rebuy's draft is at 2), and nothing is written.
func TestExternalBroadcastWritesAreConditionalOnIfMatch(t *testing.T) {
	address := applink.At(paths.API, "email-broadcasts", testhelper.ID(fixtures.BroadcastRebuyDraftID)).String()
	writes := map[string]struct{ method, path, body, contentType string }{
		"update":   {http.MethodPatch, address, `{"name":"Nope"}`, mergePatch},
		"schedule": {http.MethodPost, applink.At(address, "schedule").String(), scheduleInAnHour(t), jsonType},
		"segment": {http.MethodPut, applink.At(address, "segment").String(),
			testhelper.JSONOf(t, &externalapi.SetBroadcastSegmentInput{SegmentID: externalapi.EntityID(testhelper.ID(fixtures.SegmentRebuyBuyersID))}), jsonType},
	}
	preconditions := map[string]struct {
		headers map[string]string
		status  int
		code    string
	}{
		"without If-Match":       {nil, http.StatusPreconditionRequired, "precondition_required"},
		"with a former Revision": {map[string]string{"If-Match": testhelper.ETag(1)}, http.StatusPreconditionFailed, "revision_changed"},
	}
	for name, w := range writes {
		for condition, tc := range preconditions {
			t.Run(name+" "+condition, func(t *testing.T) {
				env := testhelper.Setup(t)
				bearer := env.ScopedBearerFor(t, fixtures.RebuyID, broadcastWrite...)
				headers := lo.Assign(map[string]string{"Content-Type": w.contentType}, tc.headers)
				before := storedBroadcast(t, env, fixtures.BroadcastRebuyDraftID).String()

				rec := send(t, env, bearer, w.method, w.path, w.body, headers)

				assert.Equal(t, tc.status, rec.Code, rec.Body.String())
				body := bodyOf(t, rec)
				assert.Equal(t, tc.code, body["code"])
				after := storedBroadcast(t, env, fixtures.BroadcastRebuyDraftID).String()
				assert.Equal(t, before, after)
				assertNoSendJobQueued(t, env)
			})
		}
	}
}

// The schedule is a tagged union (ADR 0157): the old bare `scheduledAt`, a kind the contract does not
// have and a moment without its `at` are refused, and the Broadcast stays a draft.
func TestExternalBroadcastScheduleRefusesWhatIsNotAMoment(t *testing.T) {
	soon := time.Now().Add(time.Hour).UTC().Format(time.RFC3339)
	for name, body := range map[string]string{
		"the old scheduledAt": testhelper.Document(t, map[string]any{"scheduledAt": soon}),
		"an unknown kind":     testhelper.Document(t, map[string]any{"schedule": map[string]any{"kind": "daily", "at": soon}}),
		"a moment without at": `{"schedule":{"kind":"moment"}}`,
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			bearer := env.ScopedBearer(t, broadcastWrite...)
			url := applink.At(paths.API, "email-broadcasts", testhelper.ID(fixtures.BroadcastDraftID), "schedule").String()
			headers := map[string]string{"Content-Type": jsonType, "If-Match": testhelper.ETag(1)}

			rec := send(t, env, bearer, http.MethodPost, url, body, headers)

			assert.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
			stored := storedBroadcast(t, env, fixtures.BroadcastDraftID)
			assert.Equal(t, sendstate.Draft, stored.SendState)
			assertNoSendJobQueued(t, env)
		})
	}
}

// A merge patch keeps the field it leaves out (RFC 7396).
func TestExternalBroadcastMergePatchKeepsAnAbsentField(t *testing.T) {
	env := testhelper.Setup(t)
	bearer := env.ScopedBearer(t, broadcastWrite...)
	url := apilinks.EmailBroadcastsGet(testhelper.ID(fixtures.BroadcastProSegmentID)).String()
	headers := map[string]string{"Content-Type": mergePatch, "If-Match": testhelper.ETag(1)}

	rec := send(t, env, bearer, http.MethodPatch, url, `{"name":"Renamed"}`, headers)

	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	body := bodyOf(t, rec)
	assert.Equal(t, "Renamed", body["name"])
	assert.Equal(t, testhelper.ID(fixtures.SegmentProPlanID), body["segmentId"], "an absent field is kept")
	stored := storedBroadcast(t, env, fixtures.BroadcastProSegmentID)
	assert.Equal(t, "Renamed", stored.Name)
	assert.Equal(t, new(int64(fixtures.SegmentProPlanID)), stored.SegmentID)
}
