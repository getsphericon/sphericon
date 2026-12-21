package external_test

import (
	"net/http"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A Broadcast's report, review and Segment are read and written at its Channel's own resource,
// /api/<channel>-broadcasts/{broadcastId} (ADR 0344), with the scopes and the If-Match rules the flat
// operations have, and a Broadcast addressed through another Channel's resource is a 404.
func TestExternalBroadcastReportReviewAndSegmentAreAtEachChannelsResource(t *testing.T) {
	env := testhelper.Setup(t)
	bot := env.AcmeTelegram(t)
	sms := env.AcmeTwilio(t)
	bearer := env.ScopedBearer(t, broadcastWrite...)
	readOnly := env.ScopedBearer(t, apitokens.ScopeBroadcastsRead)
	segment := strconv.FormatInt(fixtures.SegmentAllContactsAcmeID, 10)
	cases := []struct{ channel, other, create string }{
		{"email", "sms", `{"name":"Spring","content":{"channel":"email","subject":"Hello"}}`},
		{"sms", "telegram", `{"name":"Flash","integrationId":"` + strconv.FormatInt(testhelper.Key(sms.Integration.ID), 10) + `","content":{"channel":"sms","text":"Hi"}}`},
		{"telegram", "email", `{"name":"News","integrationId":"` + strconv.FormatInt(testhelper.Key(bot.Integration.ID), 10) + `","content":{"channel":"telegram","text":"Hi"}}`},
	}
	for _, tc := range cases {
		t.Run(tc.channel, func(t *testing.T) {
			own := "/api/" + tc.channel + "-broadcasts"
			created := send(t, env, bearer, http.MethodPost, own, tc.create, map[string]string{"Content-Type": jsonType})
			require.Equal(t, http.StatusCreated, created.Code, created.Body.String())
			id := bodyOf(t, created)["id"].(string)
			at := own + "/" + id
			elsewhere := "/api/" + tc.other + "-broadcasts/" + id

			for _, suffix := range []string{"/report", "/review", "/segment"} {
				ok := send(t, env, readOnly, http.MethodGet, at+suffix, "", nil)
				assert.Equal(t, http.StatusOK, ok.Code, suffix+": "+ok.Body.String())
				missing := send(t, env, readOnly, http.MethodGet, elsewhere+suffix, "", nil)
				assert.Equal(t, http.StatusNotFound, missing.Code, suffix+" through another Channel: "+missing.Body.String())
			}

			etag := send(t, env, bearer, http.MethodGet, at+"/segment", "", nil).Header().Get("ETag")
			set := `{"segmentId":"` + segment + `"}`
			assertPreconditions(t, env, bearer, http.MethodPut, at+"/segment", set, map[string]string{"Content-Type": jsonType}, `"0"`)
			denied := send(t, env, readOnly, http.MethodPut, at+"/segment", set, map[string]string{"Content-Type": jsonType, "If-Match": etag})
			assert.Equal(t, http.StatusForbidden, denied.Code, denied.Body.String())
			wrong := send(t, env, bearer, http.MethodPut, elsewhere+"/segment", set, map[string]string{"Content-Type": jsonType, "If-Match": etag})
			assert.Equal(t, http.StatusNotFound, wrong.Code, wrong.Body.String())

			put := send(t, env, bearer, http.MethodPut, at+"/segment", set, map[string]string{"Content-Type": jsonType, "If-Match": etag})
			require.Equal(t, http.StatusOK, put.Code, put.Body.String())
			chosen := bodyOf(t, put)
			assert.NotNil(t, chosen["segment"])

			assertPreconditions(t, env, bearer, http.MethodDelete, at+"/segment", "", nil, etag)
			wrongDelete := send(t, env, bearer, http.MethodDelete, elsewhere+"/segment", "", map[string]string{"If-Match": put.Header().Get("ETag")})
			assert.Equal(t, http.StatusNotFound, wrongDelete.Code, wrongDelete.Body.String())
			deleted := send(t, env, bearer, http.MethodDelete, at+"/segment", "", map[string]string{"If-Match": put.Header().Get("ETag")})
			assert.Equal(t, http.StatusNoContent, deleted.Code, deleted.Body.String())
		})
	}
}
