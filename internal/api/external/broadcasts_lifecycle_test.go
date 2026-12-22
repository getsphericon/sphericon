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
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A Broadcast's lifecycle runs at its Channel's own address (ADR 0344): the read, Schedule, Unschedule,
// Archive and Unarchive of each Channel's Broadcast answer at /api/<channel>-broadcasts/{broadcastId},
// where it was created, with the Revision as the ETag.

// channelDrafts creates one draft Broadcast on each Channel and returns the Channel's path segment and
// the draft's id and ETag.
func channelDrafts(t *testing.T, env *testhelper.TestEnv, bearer string) map[string][2]string {
	t.Helper()
	drafts := map[string][2]string{}
	for _, channel := range externalapi.BroadcastChannel("").AllValues() {
		created := send(t, env, bearer, http.MethodPost, "/api/"+string(channel)+"-broadcasts", draftBody(t, env, channel, true), map[string]string{"Content-Type": jsonType})
		require.Equal(t, http.StatusCreated, created.Code, created.Body.String())
		drafts[string(channel)] = [2]string{bodyOf(t, created)["id"].(string), created.Header().Get("ETag")}
	}
	return drafts
}

// draftBody is the create body of a draft Broadcast on a Channel, naming the Segment when asked.
func draftBody(t *testing.T, env *testhelper.TestEnv, channel externalapi.BroadcastChannel, withSegment bool) string {
	t.Helper()
	segment := ""
	if withSegment {
		segment = `"segmentId":"` + strconv.FormatInt(fixtures.SegmentAllContactsAcmeID, 10) + `",`
	}
	name := func(n string) string { return `{"name":"` + n + `",` + segment }
	switch channel {
	case externalapi.BroadcastChannelEmail:
		return name("Spring") + `"content":{"channel":"email","subject":"Hello"}}`
	case externalapi.BroadcastChannelSMS:
		return name("Flash") + `"integrationId":"` + strconv.FormatInt(testhelper.Key(env.AcmeTwilio(t).Integration.ID), 10) + `","content":{"channel":"sms","text":"Hi"}}`
	case externalapi.BroadcastChannelTelegram:
		return name("News") + `"integrationId":"` + strconv.FormatInt(testhelper.Key(env.AcmeTelegram(t).Integration.ID), 10) + `","content":{"channel":"telegram","text":"Hi"}}`
	}
	require.FailNow(t, "a Channel without a draft body", string(channel))
	return ""
}

// otherChannels are the Channels but the given one.
func otherChannels(channel string) []string {
	var others []string
	for _, c := range externalapi.BroadcastChannel("").AllValues() {
		if string(c) != channel {
			others = append(others, string(c))
		}
	}
	return others
}

func TestExternalBroadcastLifecycleRunsAtItsChannelsAddress(t *testing.T) {
	env := testhelper.Setup(t)
	bearer := env.ScopedBearer(t, broadcastWrite...)
	for channel, draft := range channelDrafts(t, env, bearer) {
		t.Run(channel, func(t *testing.T) {
			own := "/api/" + channel + "-broadcasts/" + draft[0]
			state := func(rec *httptest.ResponseRecorder, body map[string]any, want string) {
				t.Helper()
				assert.Equal(t, want, body["sendState"])
				assert.NotEmpty(t, rec.Header().Get("ETag"))
			}

			at := time.Now().Add(time.Hour).UTC().Format(time.RFC3339)
			scheduled := send(t, env, bearer, http.MethodPost, own+"/schedule", `{"schedule":{"kind":"moment","at":"`+at+`"}}`,
				map[string]string{"Content-Type": jsonType, "If-Match": draft[1]})
			require.Equal(t, http.StatusOK, scheduled.Code, scheduled.Body.String())
			state(scheduled, bodyOf(t, scheduled), "scheduled")

			stale := send(t, env, bearer, http.MethodPost, own+"/schedule", `{"schedule":{"kind":"moment","at":"`+at+`"}}`,
				map[string]string{"Content-Type": jsonType, "If-Match": draft[1]})
			assert.Equal(t, http.StatusPreconditionFailed, stale.Code, "Schedule names the Revision it approves: %s", stale.Body.String())

			unscheduled := send(t, env, bearer, http.MethodPost, own+"/unschedule", "", nil)
			require.Equal(t, http.StatusOK, unscheduled.Code, unscheduled.Body.String())
			state(unscheduled, bodyOf(t, unscheduled), "draft")

			archived := send(t, env, bearer, http.MethodPost, own+"/archive", "", nil)
			require.Equal(t, http.StatusOK, archived.Code, archived.Body.String())
			archivedAt := bodyOf(t, archived)["archivedAt"]
			assert.NotNil(t, archivedAt)

			read := send(t, env, bearer, http.MethodGet, own, "", nil)
			require.Equal(t, http.StatusOK, read.Code, read.Body.String())
			readBody := bodyOf(t, read)
			assert.Equal(t, channel, readBody["channel"])
			assert.NotNil(t, readBody["archivedAt"], "an archived Broadcast is still read at its address")

			unarchived := send(t, env, bearer, http.MethodPost, own+"/unarchive", "", nil)
			require.Equal(t, http.StatusOK, unarchived.Code, unarchived.Body.String())
			restoredAt := bodyOf(t, unarchived)["archivedAt"]
			assert.Nil(t, restoredAt)

			notSending := send(t, env, bearer, http.MethodPost, own+"/cancel", "", nil)
			assert.Equal(t, http.StatusConflict, notSending.Code, "only a sending Broadcast is cancelled: %s", notSending.Body.String())
		})
	}
}

// A Sending Broadcast is cancelled at its Channel's address with the write scope alone.
func TestExternalSendingBroadcastIsCancelledAtItsChannelsAddress(t *testing.T) {
	env := testhelper.Setup(t)
	bearer := env.ScopedBearer(t, authorScopes...)
	id := strconv.FormatInt(fixtures.BroadcastSendingID, 10)

	cancelled := send(t, env, bearer, http.MethodPost, "/api/email-broadcasts/"+id+"/cancel", "", nil)

	require.Equal(t, http.StatusOK, cancelled.Code, cancelled.Body.String())
	cancelledBody := bodyOf(t, cancelled)
	assert.Equal(t, "cancelled", cancelledBody["sendState"])
}

// A Broadcast addressed through another Channel's resource is a 404 for every action, as one that does
// not exist, and is left as it was.
func TestExternalBroadcastLifecycleOfAnotherChannelIsNotFound(t *testing.T) {
	env := testhelper.Setup(t)
	bearer := env.ScopedBearer(t, broadcastWrite...)
	drafts := channelDrafts(t, env, bearer)
	schedule := `{"schedule":{"kind":"moment","at":"` + time.Now().Add(time.Hour).UTC().Format(time.RFC3339) + `"}}`

	for channel, draft := range drafts {
		for _, other := range otherChannels(channel) {
			for _, action := range []string{"schedule", "unschedule", "cancel", "archive", "unarchive"} {
				rec := send(t, env, bearer, http.MethodPost, "/api/"+other+"-broadcasts/"+draft[0]+"/"+action, schedule,
					map[string]string{"Content-Type": jsonType, "If-Match": draft[1]})
				assert.Equal(t, http.StatusNotFound, rec.Code, "%s Broadcast, %s at /%s-broadcasts: %s", channel, action, other, rec.Body.String())
			}
			read := send(t, env, bearer, http.MethodGet, "/api/"+other+"-broadcasts/"+draft[0], "", nil)
			assert.Equal(t, http.StatusNotFound, read.Code, "%s Broadcast read at /%s-broadcasts", channel, other)
		}
		after := send(t, env, bearer, http.MethodGet, "/api/"+channel+"-broadcasts/"+draft[0], "", nil)
		require.Equal(t, http.StatusOK, after.Code, after.Body.String())
		assert.Equal(t, draft[1], after.Header().Get("ETag"), "no refused call changed the Broadcast")
		afterBody := bodyOf(t, after)
		assert.Equal(t, "draft", afterBody["sendState"])
	}
}

// Schedule and Unschedule at a Channel's address are send-class, as the flat ones are: broadcasts:write
// alone is a 403 naming broadcasts:send.
func TestExternalBroadcastLifecycleScheduleNeedsTheSendScope(t *testing.T) {
	env := testhelper.Setup(t)
	drafts := channelDrafts(t, env, env.ScopedBearer(t, broadcastWrite...))
	authoring := env.ScopedBearer(t, authorScopes...)

	for channel, draft := range drafts {
		for _, action := range []string{"schedule", "unschedule"} {
			rec := send(t, env, authoring, http.MethodPost, "/api/"+channel+"-broadcasts/"+draft[0]+"/"+action, `{"schedule":{"kind":"moment","at":"2099-01-01T00:00:00Z"}}`,
				map[string]string{"Content-Type": jsonType, "If-Match": draft[1]})
			assert.Equal(t, http.StatusForbidden, rec.Code, "%s %s: %s", channel, action, rec.Body.String())
			assert.Contains(t, rec.Body.String(), "broadcasts:send")
		}
	}
}
