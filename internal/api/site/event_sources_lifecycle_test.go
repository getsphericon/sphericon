package site_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestEventSourceInputDisablesAndEnablesWithoutChangingItsKey(t *testing.T) {
	env := testhelper.Setup(t)
	admin := env.SiteActor(t, fixtures.AdminAliceEmail)
	member := env.SiteActor(t, fixtures.MemberMaryEmail)
	issued := issueKey(t, admin, "segment")
	ctx := t.Context()
	workspaceID, inputID := acme(), issued.Resource.InputId
	// test writes: a second feed must continue accepting deliveries while the first is disabled.
	sibling, err := admin.SiteEventSourcesAddInput(ctx, &siteapi.SiteCreateEventSourceInput{Name: "Backend"},
		siteapi.SiteEventSourcesAddInputParams{WorkspaceId: workspaceID, Platform: "segment"})
	require.NoError(t, err)
	readInput := func() siteapi.SiteEventSourceResource {
		t.Helper()
		found, ok := lo.Find(listEventSources(t, member), func(input siteapi.SiteEventSourceResource) bool {
			return input.InputId == inputID
		})
		require.True(t, ok)
		return found
	}
	disable := siteapi.SiteEventSourcesDisableParams{WorkspaceId: workspaceID, Platform: "segment", InputId: inputID}
	testhelper.SiteRefusal(t, member.SiteEventSourcesDisable(ctx, disable), http.StatusForbidden)
	require.NoError(t, admin.SiteEventSourcesDisable(ctx, disable))
	live := siteapi.SiteLiveEventsListParams{WorkspaceId: workspaceID, InputId: siteapi.NewOptEntityId(inputID)}
	before, err := admin.SiteLiveEventsList(ctx, live)
	require.NoError(t, err)
	const message = `{"type":"track","anonymousId":"a","event":"Viewed pricing","messageId":"pause"}`
	postEventSourceInput(t, env, "invalid", message, http.StatusUnauthorized)
	postEventSourceInput(t, env, issued.Key, message, http.StatusForbidden)
	postEventSourceInput(t, env, sibling.Key, message, http.StatusOK)
	after, err := admin.SiteLiveEventsList(ctx, live)
	require.NoError(t, err)
	assert.Equal(t, before.Items, after.Items)
	disabled := readInput()
	assert.False(t, disabled.Enabled)
	assert.Equal(t, issued.Resource.KeyPrefix, disabled.KeyPrefix)
	assert.Equal(t, issued.Resource.KeyExpiresAt, disabled.KeyExpiresAt)
	assert.True(t, disabled.LastDeliveredAt.Null)

	enable := siteapi.SiteEventSourcesEnableParams{WorkspaceId: workspaceID, Platform: "segment", InputId: inputID}
	testhelper.SiteRefusal(t, member.SiteEventSourcesEnable(ctx, enable), http.StatusForbidden)
	require.NoError(t, admin.SiteEventSourcesEnable(ctx, enable))
	enabled := readInput()
	assert.True(t, enabled.Enabled)
	assert.True(t, enabled.LastDeliveredAt.Null)
	postEventSourceInput(t, env, issued.Key, message, http.StatusOK)
	delivered := readInput()
	assert.False(t, delivered.LastDeliveredAt.Null)
}

func TestArchivingAndRestoringAnEventSourceInputRequiresAFreshKey(t *testing.T) {
	env := testhelper.Setup(t)
	admin := env.SiteActor(t, fixtures.AdminAliceEmail)
	member := env.SiteActor(t, fixtures.MemberMaryEmail)
	issued := issueKey(t, admin, "segment")
	ctx := t.Context()
	workspaceID, inputID := acme(), issued.Resource.InputId
	const first = `{"type":"track","anonymousId":"a","event":"Viewed pricing","messageId":"first"}`
	postEventSourceInput(t, env, issued.Key, first, http.StatusOK)
	before := segmentSource(t, member)
	archive := siteapi.SiteEventSourcesArchiveParams{WorkspaceId: workspaceID, Platform: "segment", InputId: inputID}
	testhelper.SiteRefusal(t, member.SiteEventSourcesArchive(ctx, archive), http.StatusForbidden)
	require.NoError(t, admin.SiteEventSourcesArchive(ctx, archive))
	archived := segmentSource(t, member)
	assert.False(t, archived.ArchivedAt.Null)
	assert.Equal(t, before.LastDeliveredAt, archived.LastDeliveredAt)
	assert.True(t, archived.KeyPrefix.Null)

	const later = `{"type":"track","anonymousId":"a","event":"Viewed pricing","messageId":"later"}`
	postEventSourceInput(t, env, issued.Key, later, http.StatusUnauthorized)
	reissue := siteapi.SiteEventSourcesReissueKeyParams{WorkspaceId: workspaceID, Platform: "segment", InputId: inputID}
	_, err := admin.SiteEventSourcesReissueKey(ctx, reissue)
	refusal := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Equal(t, siteapi.ProblemCodeArchived, refusal.Code)
	unarchive := siteapi.SiteEventSourcesUnarchiveParams{WorkspaceId: workspaceID, Platform: "segment", InputId: inputID}
	testhelper.SiteRefusal(t, member.SiteEventSourcesUnarchive(ctx, unarchive), http.StatusForbidden)
	testhelper.SiteRefusal(t, admin.SiteEventSourcesUnarchive(ctx, siteapi.SiteEventSourcesUnarchiveParams{
		WorkspaceId: workspaceID, Platform: "rudderstack", InputId: inputID,
	}), http.StatusNotFound)
	require.NoError(t, admin.SiteEventSourcesUnarchive(ctx, unarchive))
	restored := segmentSource(t, member)
	assert.True(t, restored.ArchivedAt.Null)
	assert.True(t, restored.KeyPrefix.Null)
	assert.Equal(t, before.ID, restored.ID)
	assert.Equal(t, before.InputId, restored.InputId)
	assert.Equal(t, before.LastDeliveredAt, restored.LastDeliveredAt)
	postEventSourceInput(t, env, issued.Key, later, http.StatusUnauthorized)
	fresh, err := admin.SiteEventSourcesReissueKey(ctx, reissue)
	require.NoError(t, err)
	postEventSourceInput(t, env, fresh.Key, later, http.StatusOK)
}

func postEventSourceInput(t *testing.T, env *testhelper.TestEnv, key, message string, wantStatus int) {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/sources/segment", strings.NewReader(message))
	req.Header.Set("Authorization", "Bearer "+key)
	rec := env.Serve(req)
	require.Equal(t, wantStatus, rec.Code, rec.Body.String())
}
