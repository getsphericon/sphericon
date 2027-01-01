package external_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcast"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/applink"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// What every Channel shares of a Broadcast is listed on /broadcasts (ADR 0222, ADR 0344): the list answers a summary
// that names the Channel, carries the figures every Channel reports and no content, the read at the Channel's own
// address answers the Broadcast with its content, and the Segment, Schedule, Unschedule, the review and
// archiving work on a Broadcast of every Channel alike, each at its Channel's address.

// summaryChannelDrafts are one draft of Acme on each Channel.
var summaryChannelDrafts = []int64{fixtures.BroadcastDraftID, fixtures.BroadcastTelegramDraftID, fixtures.BroadcastSmsDraftID, fixtures.BroadcastWhatsAppDraftID}

func TestExternalBroadcastListNamesTheChannelWithoutContent(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, authorScopes...)
	params := externalapi.BroadcastsListParams{PageSize: externalapi.NewOptInt32(100)}
	stored := env.Unscoped.Broadcast.Query().Where(broadcast.IDIn(summaryChannelDrafts...)).AllX(t.Context())

	listed, err := c.BroadcastsList(t.Context(), params)

	require.NoError(t, err)
	inList := lo.KeyBy(listed.Items, func(b externalapi.BroadcastSummary) int64 { return testhelper.Key(b.ID) })
	want := lo.SliceToMap(stored, func(b *ent.Broadcast) (int64, string) { return b.ID, string(b.Channel) })
	got := lo.SliceToMap(summaryChannelDrafts, func(id int64) (int64, string) { return id, string(inList[id].Channel) })
	assert.Equal(t, want, got)
	for _, id := range summaryChannelDrafts {
		keys := testhelper.JSONFields(t, new(inList[id]))
		assert.Contains(t, keys, "channel", "broadcast %d", id)
		assert.Contains(t, keys, "holdReason", "broadcast %d", id)
		assert.Contains(t, keys, "stats", "broadcast %d", id)
		assert.NotContains(t, keys, "variants", "broadcast %d", id)
	}
}

// summaryAddress is the address of the Broadcast id at its Channel's resource, at action.
func summaryAddress(t *testing.T, env *testhelper.TestEnv, id int64, action ...string) string {
	t.Helper()
	channel := string(storedBroadcast(t, env, id).Channel)
	return applink.At(paths.API, append([]string{channel + "-broadcasts", testhelper.ID(id)}, action...)...).String()
}

// The read at the Channel's own address has the content and names the Channel.
func TestExternalBroadcastReadAtItsChannelsAddressHasTheContent(t *testing.T) {
	for _, id := range summaryChannelDrafts {
		t.Run(testhelper.ID(id), func(t *testing.T) {
			env := testhelper.Setup(t)
			bearer := env.ScopedBearer(t, authorScopes...)
			url := summaryAddress(t, env, id)

			rec := send(t, env, bearer, http.MethodGet, url, "", nil)

			require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
			body := bodyOf(t, rec)
			stored := storedBroadcast(t, env, id)
			assert.Equal(t, string(stored.Channel), body["channel"])
			assert.NotEmpty(t, body["variants"])
		})
	}
}

// The review and the Segment work on a Broadcast of every Channel, each at its Channel's own address
// (ADR 0344).
func TestExternalBroadcastSegmentIsSetOnEveryChannel(t *testing.T) {
	for _, id := range summaryChannelDrafts {
		t.Run(testhelper.ID(id), func(t *testing.T) {
			env := testhelper.Setup(t)
			bearer := env.ScopedBearer(t, authorScopes...)
			url := summaryAddress(t, env, id, "segment")
			body := testhelper.JSONOf(t, &externalapi.SetBroadcastSegmentInput{SegmentID: proSegment})
			headers := map[string]string{"Content-Type": jsonType, "If-Match": testhelper.ETag(1)}

			rec := send(t, env, bearer, http.MethodPut, url, body, headers)

			require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
			stored := storedBroadcast(t, env, id)
			assert.Equal(t, new(int64(fixtures.SegmentProPlanID)), stored.SegmentID)
			assert.Equal(t, testhelper.ETag(stored.Revision), rec.Header().Get("ETag"))
		})
	}
}

func TestExternalBroadcastIsReviewedOnEveryChannel(t *testing.T) {
	for _, id := range summaryChannelDrafts {
		t.Run(testhelper.ID(id), func(t *testing.T) {
			env := testhelper.Setup(t)
			bearer := env.ScopedBearer(t, authorScopes...)
			url := summaryAddress(t, env, id, "review")

			rec := send(t, env, bearer, http.MethodGet, url, "", nil)

			require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
			body := bodyOf(t, rec)
			stored := storedBroadcast(t, env, id)
			assert.InDelta(t, stored.Revision, body["revision"], 0)
		})
	}
}

// The summary names the audience (ADR 0316): the list carries each Broadcast's Segment as its id, its
// current name and its archive time, and null for a draft whose audience is not chosen.
func TestExternalBroadcastListNamesTheAudience(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, authorScopes...)

	listed, err := c.BroadcastsList(ctx, externalapi.BroadcastsListParams{PageSize: externalapi.NewOptInt32(100)})
	require.NoError(t, err)
	byID := lo.KeyBy(listed.Items, func(b externalapi.BroadcastSummary) externalapi.EntityID { return b.ID })
	targeted, ok := byID[entityIDString(fixtures.BroadcastProSegmentID)]
	require.True(t, ok, "the Pro segment draft is listed")

	assert.Equal(t, entityIDString(fixtures.SegmentProPlanID), targeted.Segment.Value.ID)
	assert.Equal(t, int64(1), int64(targeted.Segment.Value.Version), "a Segment's first version is 1")
	assert.Equal(t, fixtures.SegmentProPlanName, string(targeted.Segment.Value.Name))
	assert.True(t, targeted.Segment.Value.ArchivedAt.Null, "a live Segment is not archived")
}
