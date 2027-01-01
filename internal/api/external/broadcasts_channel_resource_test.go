package external_test

import (
	"net/http"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/applink"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A Broadcast's report, review and Segment are read and written at its Channel's own resource,
// /api/<channel>-broadcasts/{broadcastId} (ADR 0344), with the scopes and the If-Match rules the flat
// operations have, and a Broadcast addressed through another Channel's resource is a 404.
func TestExternalBroadcastReportReviewAndSegmentAreAtEachChannelsResource(t *testing.T) {
	env := testhelper.Setup(t)
	env.AcmeTelegram(t)
	bearer := env.ScopedBearer(t, broadcastWrite...)
	readOnly := env.ScopedBearer(t, apitokens.ScopeBroadcastsRead)
	segment := strconv.FormatInt(fixtures.SegmentAllContactsAcmeID, 10)
	for _, channel := range broadcastChannels() {
		tc := struct{ channel, other string }{string(channel), otherChannels(string(channel))[0]}
		t.Run(tc.channel, func(t *testing.T) {
			id := strconv.FormatInt(channelDraftFixtures[channel], 10)
			at := applink.At(paths.API, tc.channel+"-broadcasts", id).String()
			elsewhere := applink.At(paths.API, tc.other+"-broadcasts", id).String()

			for _, suffix := range []string{"report", "review", "segment"} {
				ok := send(t, env, readOnly, http.MethodGet, applink.At(at, suffix).String(), "", nil)
				assert.Equal(t, http.StatusOK, ok.Code, suffix+": "+ok.Body.String())
				missing := send(t, env, readOnly, http.MethodGet, applink.At(elsewhere, suffix).String(), "", nil)
				assert.Equal(t, http.StatusNotFound, missing.Code, suffix+" through another Channel: "+missing.Body.String())
			}

			etag := send(t, env, bearer, http.MethodGet, applink.At(at, "segment").String(), "", nil).Header().Get("ETag")
			set := testhelper.JSONOf(t, &externalapi.SetBroadcastSegmentInput{SegmentID: externalapi.EntityID(segment)})
			assertPreconditions(t, env, bearer, http.MethodPut, applink.At(at, "segment").String(), set, map[string]string{"Content-Type": jsonType}, `"999999"`)
			denied := send(t, env, readOnly, http.MethodPut, applink.At(at, "segment").String(), set, map[string]string{"Content-Type": jsonType, "If-Match": etag})
			assert.Equal(t, http.StatusForbidden, denied.Code, denied.Body.String())
			wrong := send(t, env, bearer, http.MethodPut, applink.At(elsewhere, "segment").String(), set, map[string]string{"Content-Type": jsonType, "If-Match": etag})
			assert.Equal(t, http.StatusNotFound, wrong.Code, wrong.Body.String())

			put := send(t, env, bearer, http.MethodPut, applink.At(at, "segment").String(), set, map[string]string{"Content-Type": jsonType, "If-Match": etag})
			require.Equal(t, http.StatusOK, put.Code, put.Body.String())
			chosen := bodyOf(t, put)
			assert.NotNil(t, chosen["segment"])

			assertPreconditions(t, env, bearer, http.MethodDelete, applink.At(at, "segment").String(), "", nil, `"999999"`)
			wrongDelete := send(t, env, bearer, http.MethodDelete, applink.At(elsewhere, "segment").String(), "", map[string]string{"If-Match": put.Header().Get("ETag")})
			assert.Equal(t, http.StatusNotFound, wrongDelete.Code, wrongDelete.Body.String())
			deleted := send(t, env, bearer, http.MethodDelete, applink.At(at, "segment").String(), "", map[string]string{"If-Match": put.Header().Get("ETag")})
			assert.Equal(t, http.StatusNoContent, deleted.Code, deleted.Body.String())
		})
	}
}
