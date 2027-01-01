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
	"github.com/getsphericon/sphericon/internal/kernel/applink"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A Broadcast's lifecycle runs at its Channel's own address (ADR 0344): the read, Schedule, Unschedule,
// Archive and Unarchive of each Channel's Broadcast answer at /api/<channel>-broadcasts/{broadcastId},
// where it was created, with the Revision as the ETag.

// channelDraftFixtures are Acme's draft Broadcast on each Channel, ready to be scheduled: the fixtures
// `BroadcastDraft`, `BroadcastSmsDraft`, `BroadcastTelegramDraft` and `BroadcastWhatsAppDraft`.
var channelDraftFixtures = map[externalapi.BroadcastChannel]int64{
	externalapi.BroadcastChannelEmail:    fixtures.BroadcastDraftID,
	externalapi.BroadcastChannelSMS:      fixtures.BroadcastSmsDraftID,
	externalapi.BroadcastChannelTelegram: fixtures.BroadcastTelegramDraftID,
	externalapi.BroadcastChannelWhatsapp: fixtures.BroadcastWhatsAppDraftID,
}

// broadcastChannels are the Channels a Broadcast is made on.
func broadcastChannels() []externalapi.BroadcastChannel {
	return externalapi.BroadcastChannel("").AllValues()
}

// channelDrafts is each Channel's path segment with the id and the ETag of Acme's fixture draft on it.
// It adds the fakes the SMS, Telegram and WhatsApp sends go through.
func channelDrafts(t *testing.T, env *testhelper.TestEnv, bearer string) map[string][2]string {
	t.Helper()
	env.AcmeTelegram(t)
	// test writes: connects the Meta app through its API, whose save registers the callbacks.
	env.AcmeWhatsApp(t)
	drafts := map[string][2]string{}
	for _, channel := range broadcastChannels() {
		id := strconv.FormatInt(channelDraftFixtures[channel], 10)
		read := send(t, env, bearer, http.MethodGet, applink.At(paths.API, string(channel)+"-broadcasts", id).String(), "", nil)
		require.Equal(t, http.StatusOK, read.Code, read.Body.String())
		drafts[string(channel)] = [2]string{id, read.Header().Get("ETag")}
	}
	return drafts
}

// otherChannels are the Channels but the given one.
func otherChannels(channel string) []string {
	var others []string
	for _, c := range broadcastChannels() {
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
			own := applink.At(paths.API, channel+"-broadcasts", draft[0]).String()
			state := func(rec *httptest.ResponseRecorder, body map[string]any, want string) {
				t.Helper()
				assert.Equal(t, want, body["sendState"])
				assert.NotEmpty(t, rec.Header().Get("ETag"))
			}

			at := testhelper.JSONOf(t, &externalapi.ScheduleBroadcastInput{Schedule: testhelper.ExternalMoment(time.Now().Add(time.Hour))})
			scheduled := send(t, env, bearer, http.MethodPost, applink.At(own, "schedule").String(), at,
				map[string]string{"Content-Type": jsonType, "If-Match": draft[1]})
			require.Equal(t, http.StatusOK, scheduled.Code, scheduled.Body.String())
			state(scheduled, bodyOf(t, scheduled), "scheduled")

			stale := send(t, env, bearer, http.MethodPost, applink.At(own, "schedule").String(), at,
				map[string]string{"Content-Type": jsonType, "If-Match": draft[1]})
			assert.Equal(t, http.StatusPreconditionFailed, stale.Code, "Schedule names the Revision it approves: %s", stale.Body.String())

			unscheduled := send(t, env, bearer, http.MethodPost, applink.At(own, "unschedule").String(), "", nil)
			require.Equal(t, http.StatusOK, unscheduled.Code, unscheduled.Body.String())
			state(unscheduled, bodyOf(t, unscheduled), "draft")

			archived := send(t, env, bearer, http.MethodPost, applink.At(own, "archive").String(), "", nil)
			require.Equal(t, http.StatusOK, archived.Code, archived.Body.String())
			archivedAt := bodyOf(t, archived)["archivedAt"]
			assert.NotNil(t, archivedAt)

			read := send(t, env, bearer, http.MethodGet, own, "", nil)
			require.Equal(t, http.StatusOK, read.Code, read.Body.String())
			readBody := bodyOf(t, read)
			assert.Equal(t, channel, readBody["channel"])
			assert.NotNil(t, readBody["archivedAt"], "an archived Broadcast is still read at its address")

			unarchived := send(t, env, bearer, http.MethodPost, applink.At(own, "unarchive").String(), "", nil)
			require.Equal(t, http.StatusOK, unarchived.Code, unarchived.Body.String())
			restoredAt := bodyOf(t, unarchived)["archivedAt"]
			assert.Nil(t, restoredAt)

			notSending := send(t, env, bearer, http.MethodPost, applink.At(own, "cancel").String(), "", nil)
			assert.Equal(t, http.StatusConflict, notSending.Code, "only a sending Broadcast is cancelled: %s", notSending.Body.String())
		})
	}
}

// A Sending Broadcast is cancelled at its Channel's address with the write scope alone.
func TestExternalSendingBroadcastIsCancelledAtItsChannelsAddress(t *testing.T) {
	env := testhelper.Setup(t)
	bearer := env.ScopedBearer(t, authorScopes...)
	id := strconv.FormatInt(fixtures.BroadcastSendingID, 10)

	cancelled := send(t, env, bearer, http.MethodPost, applink.At(paths.API, "email-broadcasts", id, "cancel").String(), "", nil)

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
	schedule := testhelper.JSONOf(t, &externalapi.ScheduleBroadcastInput{Schedule: testhelper.ExternalMoment(time.Now().Add(time.Hour))})

	for channel, draft := range drafts {
		for _, other := range otherChannels(channel) {
			for _, action := range []string{"schedule", "unschedule", "cancel", "archive", "unarchive"} {
				rec := send(t, env, bearer, http.MethodPost, applink.At(paths.API, other+"-broadcasts", draft[0], action).String(), schedule,
					map[string]string{"Content-Type": jsonType, "If-Match": draft[1]})
				assert.Equal(t, http.StatusNotFound, rec.Code, "%s Broadcast, %s at /%s-broadcasts: %s", channel, action, other, rec.Body.String())
			}
			read := send(t, env, bearer, http.MethodGet, applink.At(paths.API, other+"-broadcasts", draft[0]).String(), "", nil)
			assert.Equal(t, http.StatusNotFound, read.Code, "%s Broadcast read at /%s-broadcasts", channel, other)
		}
		after := send(t, env, bearer, http.MethodGet, applink.At(paths.API, channel+"-broadcasts", draft[0]).String(), "", nil)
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
			rec := send(t, env, authoring, http.MethodPost, applink.At(paths.API, channel+"-broadcasts", draft[0], action).String(), `{"schedule":{"kind":"moment","at":"2099-01-01T00:00:00Z"}}`,
				map[string]string{"Content-Type": jsonType, "If-Match": draft[1]})
			assert.Equal(t, http.StatusForbidden, rec.Code, "%s %s: %s", channel, action, rec.Body.String())
			assert.Contains(t, rec.Body.String(), "broadcasts:send")
		}
	}
}
