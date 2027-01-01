package external_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/applink"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// channelResource is the address of Acme's draft on the Channel, or of the same id at the resource of
// another Channel, at suffix.
func channelResource(resource, draft externalapi.BroadcastChannel, suffix string) string {
	return applink.At(paths.API, string(resource)+"-broadcasts", testhelper.ID(channelDraftFixtures[draft]), suffix).String()
}

// elsewhereOf is a Channel other than the given one.
func elsewhereOf(channel externalapi.BroadcastChannel) externalapi.BroadcastChannel {
	return externalapi.BroadcastChannel(otherChannels(string(channel))[0])
}

// A Broadcast's report, review and Segment are read and written at its Channel's own resource,
// /api/<channel>-broadcasts/{broadcastId} (ADR 0344), with the scopes the flat operations have.
func TestExternalBroadcastReportReviewAndSegmentAreReadAtEachChannelsResource(t *testing.T) {
	for _, channel := range broadcastChannels() {
		for _, suffix := range []string{"report", "review", "segment"} {
			t.Run(suffix+" of "+string(channel), func(t *testing.T) {
				env := testhelper.Setup(t)
				readOnly := env.ScopedBearer(t, apitokens.ScopeBroadcastsRead)
				url := channelResource(channel, channel, suffix)

				rec := send(t, env, readOnly, http.MethodGet, url, "", nil)

				assert.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
			})
		}
	}
}

// A Broadcast addressed through another Channel's resource is a 404, and is left as it was.
func TestExternalBroadcastReportReviewAndSegmentAreNotFoundAtAnotherChannelsResource(t *testing.T) {
	requests := map[string]struct{ method, suffix, body string }{
		"report read":    {http.MethodGet, "report", ""},
		"review read":    {http.MethodGet, "review", ""},
		"segment read":   {http.MethodGet, "segment", ""},
		"segment set":    {http.MethodPut, "segment", testhelper.JSONOf(t, &externalapi.SetBroadcastSegmentInput{SegmentID: proSegment})},
		"segment remove": {http.MethodDelete, "segment", ""},
	}
	for _, channel := range broadcastChannels() {
		for name, request := range requests {
			t.Run(name+" of "+string(channel), func(t *testing.T) {
				env := testhelper.Setup(t)
				bearer := env.ScopedBearer(t, broadcastWrite...)
				url := channelResource(elsewhereOf(channel), channel, request.suffix)
				headers := map[string]string{"Content-Type": jsonType, "If-Match": testhelper.ETag(1)}
				before := storedBroadcast(t, env, channelDraftFixtures[channel]).String()

				rec := send(t, env, bearer, request.method, url, request.body, headers)

				assert.Equal(t, http.StatusNotFound, rec.Code, rec.Body.String())
				after := storedBroadcast(t, env, channelDraftFixtures[channel]).String()
				assert.Equal(t, before, after)
			})
		}
	}
}

func TestExternalBroadcastSegmentIsRemovedAtEachChannelsResource(t *testing.T) {
	for _, channel := range broadcastChannels() {
		t.Run(string(channel), func(t *testing.T) {
			env := testhelper.Setup(t)
			bearer := env.ScopedBearer(t, broadcastWrite...)
			url := channelResource(channel, channel, "segment")

			rec := send(t, env, bearer, http.MethodDelete, url, "", map[string]string{"If-Match": testhelper.ETag(1)})

			assert.Equal(t, http.StatusNoContent, rec.Code, rec.Body.String())
			stored := storedBroadcast(t, env, channelDraftFixtures[channel])
			assert.Nil(t, stored.SegmentID)
		})
	}
}

// The Segment writes take the If-Match rules of the flat operations, and the write scope.
func TestExternalBroadcastSegmentWriteIsRefusedAtEachChannelsResource(t *testing.T) {
	set := testhelper.JSONOf(t, &externalapi.SetBroadcastSegmentInput{SegmentID: proSegment})
	refusals := map[string]struct {
		method, body string
		scopes       []apitokens.Scope
		ifMatch      map[string]string
		status       int
	}{
		"set without If-Match":     {http.MethodPut, set, broadcastWrite, nil, http.StatusPreconditionRequired},
		"set with the read scope":  {http.MethodPut, set, []apitokens.Scope{apitokens.ScopeBroadcastsRead}, map[string]string{"If-Match": testhelper.ETag(1)}, http.StatusForbidden},
		"removal without If-Match": {http.MethodDelete, "", broadcastWrite, nil, http.StatusPreconditionRequired},
	}
	for _, channel := range broadcastChannels() {
		for name, tc := range refusals {
			t.Run(name+" of "+string(channel), func(t *testing.T) {
				env := testhelper.Setup(t)
				bearer := env.ScopedBearer(t, tc.scopes...)
				url := channelResource(channel, channel, "segment")
				headers := lo.Assign(map[string]string{"Content-Type": jsonType}, tc.ifMatch)
				before := storedBroadcast(t, env, channelDraftFixtures[channel]).String()

				rec := send(t, env, bearer, tc.method, url, tc.body, headers)

				assert.Equal(t, tc.status, rec.Code, rec.Body.String())
				after := storedBroadcast(t, env, channelDraftFixtures[channel]).String()
				assert.Equal(t, before, after)
			})
		}
	}
}

// A Segment write names a former Revision in vain: each of Staged's saved drafts was at Revision 1
// before its one save.
func TestExternalBroadcastSegmentWriteOnAFormerRevisionIsRefusedAtEachChannelsResource(t *testing.T) {
	segment := externalapi.EntityID(testhelper.ID(fixtures.SegmentStagedAllID))
	writes := map[string]struct{ method, body string }{
		"set":     {http.MethodPut, testhelper.JSONOf(t, &externalapi.SetBroadcastSegmentInput{SegmentID: segment})},
		"removal": {http.MethodDelete, ""},
	}
	saved := map[string]struct {
		path string
		id   int64
	}{
		"an email Broadcast":   {"email-broadcasts", fixtures.BroadcastStagedDraftSavedID},
		"an SMS Broadcast":     {"sms-broadcasts", fixtures.BroadcastStagedSmsDraftSavedID},
		"a Telegram post":      {"telegram-broadcasts", fixtures.BroadcastStagedTelegramDraftSavedID},
		"a WhatsApp Broadcast": {"whatsapp-broadcasts", fixtures.BroadcastStagedWhatsAppDraftSavedID},
	}
	for lane, broadcast := range saved {
		for name, write := range writes {
			t.Run(name+" of "+lane, func(t *testing.T) {
				env := testhelper.Setup(t)
				bearer := env.ScopedBearerFor(t, fixtures.StagedID, broadcastWrite...)
				url := applink.At(paths.API, broadcast.path, testhelper.ID(broadcast.id), "segment").String()
				headers := map[string]string{"Content-Type": jsonType, "If-Match": testhelper.ETag(1)}
				before := storedBroadcast(t, env, broadcast.id).String()

				rec := send(t, env, bearer, write.method, url, write.body, headers)

				assert.Equal(t, http.StatusPreconditionFailed, rec.Code, rec.Body.String())
				after := storedBroadcast(t, env, broadcast.id).String()
				assert.Equal(t, before, after)
			})
		}
	}
}
