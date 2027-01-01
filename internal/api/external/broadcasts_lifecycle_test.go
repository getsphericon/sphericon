package external_test

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/applink"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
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

// channelLane is one Channel's Broadcasts of the Staged Workspace in the states a lifecycle action starts
// from.
type channelLane struct {
	path                                     string
	draft, scheduled, archivedDraft, sending int64
}

// stagedLanes are the Staged fixtures by Channel.
func stagedLanes() map[string]channelLane {
	return map[string]channelLane{
		"an email Broadcast": {"email-broadcasts", fixtures.BroadcastStagedDraftID, fixtures.BroadcastStagedScheduledID,
			fixtures.BroadcastStagedDraftArchivedID, fixtures.BroadcastStagedEmailSendingID},
		"an SMS Broadcast": {"sms-broadcasts", fixtures.BroadcastStagedSmsDraftID, fixtures.BroadcastStagedSmsScheduledID,
			fixtures.BroadcastStagedSmsDraftArchivedID, fixtures.BroadcastStagedSmsSendingID},
		"a Telegram post": {"telegram-broadcasts", fixtures.BroadcastStagedTelegramDraftID, fixtures.BroadcastStagedTelegramScheduledID,
			fixtures.BroadcastStagedTelegramDraftArchivedID, fixtures.BroadcastStagedTelegramSendingID},
		"a WhatsApp Broadcast": {"whatsapp-broadcasts", fixtures.BroadcastStagedWhatsAppDraftID, fixtures.BroadcastStagedWhatsAppScheduledID,
			fixtures.BroadcastStagedWhatsAppDraftArchivedID, fixtures.BroadcastStagedWhatsAppSendingID},
	}
}

// stagedAt sends one request to the Staged Broadcast id at its Channel's address, at action or, with
// none, to read it.
func stagedAt(t *testing.T, env *testhelper.TestEnv, lane channelLane, id int64, method string, action ...string) *httptest.ResponseRecorder {
	t.Helper()
	bearer := env.ScopedBearerFor(t, fixtures.StagedID, broadcastWrite...)
	url := applink.At(paths.API, append([]string{lane.path, strconv.FormatInt(id, 10)}, action...)...).String()
	return send(t, env, bearer, method, url, "", nil)
}

// assertNoSendJobQueued holds that a refused Schedule queued no send job.
func assertNoSendJobQueued(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	queued := env.JobRowsOf(t, broadcasts.SendArgs{}.Kind())
	assert.Empty(t, queued)
}

// scheduleInAnHour is the body of a Schedule an hour from now.
func scheduleInAnHour(t *testing.T) string {
	t.Helper()
	return testhelper.JSONOf(t, &externalapi.ScheduleBroadcastInput{Schedule: testhelper.ExternalMoment(time.Now().Add(time.Hour))})
}

// scheduleStaged sends a Schedule an hour from now of the Staged draft at its Channel's address, naming
// the Revision.
func scheduleStaged(t *testing.T, env *testhelper.TestEnv, lane channelLane, revision int64) *httptest.ResponseRecorder {
	t.Helper()
	bearer := env.ScopedBearerFor(t, fixtures.StagedID, broadcastWrite...)
	url := applink.At(paths.API, lane.path, strconv.FormatInt(lane.draft, 10), "schedule").String()
	headers := map[string]string{"Content-Type": jsonType, "If-Match": testhelper.ETag(revision)}
	return send(t, env, bearer, http.MethodPost, url, scheduleInAnHour(t), headers)
}

// stagedMeta has the fake Meta serve the account of Staged's WhatsApp sender, with the template its
// WhatsApp draft names.
func stagedMeta(env *testhelper.TestEnv) {
	env.Meta.Account(testhelper.MetaToken)
	env.Meta.SetTemplates("3400000001", marketingTemplate("spring_sale"))
}

func TestExternalBroadcastIsScheduledAtItsChannelsAddress(t *testing.T) {
	for name, lane := range stagedLanes() {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			stagedMeta(env)

			rec := scheduleStaged(t, env, lane, 1)

			require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
			body := bodyOf(t, rec)
			assert.Equal(t, "scheduled", body["sendState"])
			assert.NotNil(t, body["recipients"], "a schedule counts its recipients")
			stored := storedBroadcast(t, env, lane.draft)
			assert.Equal(t, sendstate.Scheduled, stored.SendState)
			assert.Equal(t, testhelper.ETag(stored.Revision), rec.Header().Get("ETag"))
		})
	}
}

// Schedule names the Revision it approves. The scheduled Broadcast was at Revision 1 when it was a
// draft.
func TestExternalBroadcastScheduleAtItsChannelsAddressRefusesAStaleRevision(t *testing.T) {
	for name, lane := range stagedLanes() {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			lane.draft = lane.scheduled
			before := storedBroadcast(t, env, lane.draft).String()

			rec := scheduleStaged(t, env, lane, 1)

			assert.Equal(t, http.StatusPreconditionFailed, rec.Code, rec.Body.String())
			after := storedBroadcast(t, env, lane.draft).String()
			assert.Equal(t, before, after)
			assertNoSendJobQueued(t, env)
		})
	}
}

func TestExternalBroadcastIsUnscheduledAtItsChannelsAddress(t *testing.T) {
	for name, lane := range stagedLanes() {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)

			rec := stagedAt(t, env, lane, lane.scheduled, http.MethodPost, "unschedule")

			require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
			body := bodyOf(t, rec)
			assert.Equal(t, "draft", body["sendState"])
			stored := storedBroadcast(t, env, lane.scheduled)
			assert.Equal(t, sendstate.Draft, stored.SendState)
			assert.Nil(t, stored.ScheduledAt)
			assert.Equal(t, testhelper.ETag(stored.Revision), rec.Header().Get("ETag"))
		})
	}
}

func TestExternalBroadcastIsArchivedAtItsChannelsAddress(t *testing.T) {
	for name, lane := range stagedLanes() {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)

			rec := stagedAt(t, env, lane, lane.draft, http.MethodPost, "archive")

			require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
			body := bodyOf(t, rec)
			assert.NotNil(t, body["archivedAt"])
			stored := storedBroadcast(t, env, lane.draft)
			assert.NotNil(t, stored.ArchivedAt)
		})
	}
}

// An archived Broadcast is still read at its address.
func TestExternalArchivedBroadcastIsReadAtItsChannelsAddress(t *testing.T) {
	for name, lane := range stagedLanes() {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)

			rec := stagedAt(t, env, lane, lane.archivedDraft, http.MethodGet)

			require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
			body := bodyOf(t, rec)
			stored := storedBroadcast(t, env, lane.archivedDraft)
			assert.Equal(t, string(stored.Channel), body["channel"])
			assert.Equal(t, stored.Name, body["name"])
			assert.NotNil(t, body["archivedAt"])
		})
	}
}

func TestExternalBroadcastIsUnarchivedAtItsChannelsAddress(t *testing.T) {
	for name, lane := range stagedLanes() {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)

			rec := stagedAt(t, env, lane, lane.archivedDraft, http.MethodPost, "unarchive")

			require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
			body := bodyOf(t, rec)
			assert.Nil(t, body["archivedAt"])
			assert.Equal(t, "draft", body["sendState"], "the status is kept")
			stored := storedBroadcast(t, env, lane.archivedDraft)
			assert.Nil(t, stored.ArchivedAt)
		})
	}
}

// A Sending Broadcast is cancelled at its Channel's address.
func TestExternalSendingBroadcastIsCancelledAtItsChannelsAddress(t *testing.T) {
	for name, lane := range stagedLanes() {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)

			rec := stagedAt(t, env, lane, lane.sending, http.MethodPost, "cancel")

			require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
			body := bodyOf(t, rec)
			assert.Equal(t, "cancelled", body["sendState"])
			stored := storedBroadcast(t, env, lane.sending)
			assert.Equal(t, sendstate.Cancelled, stored.SendState)
		})
	}
}

// Only a sending Broadcast is cancelled.
func TestExternalADraftIsNotCancelledAtItsChannelsAddress(t *testing.T) {
	for name, lane := range stagedLanes() {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			before := storedBroadcast(t, env, lane.draft).String()

			rec := stagedAt(t, env, lane, lane.draft, http.MethodPost, "cancel")

			assert.Equal(t, http.StatusConflict, rec.Code, rec.Body.String())
			after := storedBroadcast(t, env, lane.draft).String()
			assert.Equal(t, before, after)
		})
	}
}

// A Broadcast addressed through another Channel's resource is a 404 for every action and for the read, as
// one that does not exist, and is left as it was.
func TestExternalBroadcastLifecycleOfAnotherChannelIsNotFound(t *testing.T) {
	requests := []struct{ name, method, action string }{
		{"read", http.MethodGet, ""},
		{"schedule", http.MethodPost, "schedule"},
		{"unschedule", http.MethodPost, "unschedule"},
		{"cancel", http.MethodPost, "cancel"},
		{"archive", http.MethodPost, "archive"},
		{"unarchive", http.MethodPost, "unarchive"},
	}
	for _, channel := range broadcastChannels() {
		for _, other := range otherChannels(string(channel)) {
			for _, request := range requests {
				t.Run(request.name+" of "+string(channel)+" at "+other, func(t *testing.T) {
					env := testhelper.Setup(t)
					bearer := env.ScopedBearer(t, broadcastWrite...)
					id := channelDraftFixtures[channel]
					// The read has no action, and an empty one would add a slash the router does not take.
					url := applink.At(paths.API, lo.Compact([]string{other + "-broadcasts", strconv.FormatInt(id, 10), request.action})...).String()
					headers := map[string]string{"Content-Type": jsonType, "If-Match": testhelper.ETag(1)}
					before := storedBroadcast(t, env, id).String()

					rec := send(t, env, bearer, request.method, url, scheduleInAnHour(t), headers)

					assert.Equal(t, http.StatusNotFound, rec.Code, rec.Body.String())
					after := storedBroadcast(t, env, id).String()
					assert.Equal(t, before, after)
					assertNoSendJobQueued(t, env)
				})
			}
		}
	}
}

// Schedule and Unschedule at a Channel's address are send-class, as the flat ones are: broadcasts:write
// alone is a 403 naming broadcasts:send.
func TestExternalBroadcastLifecycleScheduleNeedsTheSendScope(t *testing.T) {
	for _, channel := range broadcastChannels() {
		for _, action := range []string{"schedule", "unschedule"} {
			t.Run(action+" on "+string(channel), func(t *testing.T) {
				env := testhelper.Setup(t)
				authoring := env.ScopedBearer(t, authorScopes...)
				id := channelDraftFixtures[channel]
				url := applink.At(paths.API, string(channel)+"-broadcasts", strconv.FormatInt(id, 10), action).String()
				headers := map[string]string{"Content-Type": jsonType, "If-Match": testhelper.ETag(1)}
				before := storedBroadcast(t, env, id).String()

				rec := send(t, env, authoring, http.MethodPost, url, scheduleInAnHour(t), headers)

				assert.Equal(t, http.StatusForbidden, rec.Code, rec.Body.String())
				assert.Contains(t, rec.Body.String(), "broadcasts:send")
				after := storedBroadcast(t, env, id).String()
				assert.Equal(t, before, after)
				assertNoSendJobQueued(t, env)
			})
		}
	}
}

// An archived draft is not scheduled: it keeps its state, and no send job is queued for it.
func TestExternalArchivedDraftIsNotScheduled(t *testing.T) {
	env := testhelper.Setup(t)
	lane := stagedLanes()["an email Broadcast"]
	lane.draft = lane.archivedDraft
	before := storedBroadcast(t, env, lane.draft).String()

	rec := scheduleStaged(t, env, lane, 1)

	assert.Equal(t, http.StatusConflict, rec.Code, rec.Body.String())
	body := bodyOf(t, rec)
	assert.Equal(t, "archived", body["code"])
	after := storedBroadcast(t, env, lane.draft).String()
	assert.Equal(t, before, after)
	assertNoSendJobQueued(t, env)
}
