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
	workspaceID, inputID := acme(), issued.Resource.InputID
	// test writes: a second feed must continue accepting deliveries while the first is disabled.
	sibling, err := admin.SiteEventSourcesAddInput(ctx, &siteapi.SiteCreateEventSourceInput{Name: "Backend"},
		siteapi.SiteEventSourcesAddInputParams{WorkspaceID: workspaceID, Platform: "segment"})
	require.NoError(t, err)
	readInput := func() siteapi.SiteEventSourceResource {
		t.Helper()
		found, ok := lo.Find(listEventSources(t, member), func(input siteapi.SiteEventSourceResource) bool {
			return input.InputID == inputID
		})
		require.True(t, ok)
		return found
	}
	disable := siteapi.SiteEventSourcesDisableParams{WorkspaceID: workspaceID, InputID: inputID}
	testhelper.SiteRefusal(t, member.SiteEventSourcesDisable(ctx, disable), http.StatusForbidden)
	require.NoError(t, admin.SiteEventSourcesDisable(ctx, disable))
	live := siteapi.SiteLiveEventsListParams{WorkspaceID: workspaceID, InputID: siteapi.NewOptEntityID(inputID)}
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
	assert.Equal(t, siteapi.SiteEventSourceInputStateDisabled, disabled.State)
	assert.Equal(t, issued.Resource.KeyPrefix, disabled.KeyPrefix)
	assert.Equal(t, issued.Resource.KeyExpiresAt, disabled.KeyExpiresAt)
	assert.True(t, disabled.LastDeliveredAt.Null)

	enable := siteapi.SiteEventSourcesEnableParams{WorkspaceID: workspaceID, InputID: inputID}
	testhelper.SiteRefusal(t, member.SiteEventSourcesEnable(ctx, enable), http.StatusForbidden)
	require.NoError(t, admin.SiteEventSourcesEnable(ctx, enable))
	enabled := readInput()
	assert.Equal(t, siteapi.SiteEventSourceInputStateActive, enabled.State)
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
	workspaceID, inputID := acme(), issued.Resource.InputID
	const first = `{"type":"track","anonymousId":"a","event":"Viewed pricing","messageId":"first"}`
	postEventSourceInput(t, env, issued.Key, first, http.StatusOK)
	before := segmentSource(t, member)
	archive := siteapi.SiteEventSourcesArchiveParams{WorkspaceID: workspaceID, InputID: inputID}
	testhelper.SiteRefusal(t, member.SiteEventSourcesArchive(ctx, archive), http.StatusForbidden)
	require.NoError(t, admin.SiteEventSourcesArchive(ctx, archive))
	archived := segmentSource(t, member)
	assert.Equal(t, siteapi.SiteEventSourceInputStateArchived, archived.State)
	assert.Equal(t, before.LastDeliveredAt, archived.LastDeliveredAt)
	assert.True(t, archived.KeyPrefix.Null)

	const later = `{"type":"track","anonymousId":"a","event":"Viewed pricing","messageId":"later"}`
	postEventSourceInput(t, env, issued.Key, later, http.StatusUnauthorized)
	reissue := siteapi.SiteEventSourcesCreateKeyParams{WorkspaceID: workspaceID, InputID: inputID}
	_, err := admin.SiteEventSourcesCreateKey(ctx, reissue)
	refusal := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.NotEmpty(t, testhelper.SiteMessage(refusal))
	unarchive := siteapi.SiteEventSourcesUnarchiveParams{WorkspaceID: workspaceID, InputID: inputID}
	testhelper.SiteRefusal(t, member.SiteEventSourcesUnarchive(ctx, unarchive), http.StatusForbidden)
	testhelper.SiteRefusal(t, admin.SiteEventSourcesUnarchive(ctx, siteapi.SiteEventSourcesUnarchiveParams{
		WorkspaceID: workspaceID, InputID: testhelper.EID[siteapi.EntityID](999999),
	}), http.StatusNotFound)
	require.NoError(t, admin.SiteEventSourcesUnarchive(ctx, unarchive))
	restored := segmentSource(t, member)
	assert.Equal(t, siteapi.SiteEventSourceInputStateActive, restored.State)
	assert.True(t, restored.KeyPrefix.Null)
	assert.Equal(t, before.ID, restored.ID)
	assert.Equal(t, before.InputID, restored.InputID)
	assert.Equal(t, before.LastDeliveredAt, restored.LastDeliveredAt)
	postEventSourceInput(t, env, issued.Key, later, http.StatusUnauthorized)
	fresh, err := admin.SiteEventSourcesCreateKey(ctx, reissue)
	require.NoError(t, err)
	postEventSourceInput(t, env, fresh.Key, later, http.StatusOK)
}

func TestAnArchivedEventSourceInputThatWasDisabledIsRestoredDisabled(t *testing.T) {
	env := testhelper.Setup(t)
	admin := env.SiteActor(t, fixtures.AdminAliceEmail)
	ctx := t.Context()
	workspaceID, inputID := acme(), testhelper.EID[siteapi.EntityID](fixtures.EventSourceAcmeRudderStackDefaultID)
	state := func() siteapi.SiteEventSourceInputState {
		t.Helper()
		found, ok := lo.Find(listEventSources(t, admin), func(input siteapi.SiteEventSourceResource) bool {
			return input.InputID == inputID
		})
		require.True(t, ok)
		return found.State
	}
	require.NoError(t, admin.SiteEventSourcesDisable(ctx, siteapi.SiteEventSourcesDisableParams{WorkspaceID: workspaceID, InputID: inputID}))
	require.NoError(t, admin.SiteEventSourcesArchive(ctx, siteapi.SiteEventSourcesArchiveParams{WorkspaceID: workspaceID, InputID: inputID}))
	archived := state()
	assert.Equal(t, siteapi.SiteEventSourceInputStateArchived, archived)

	require.NoError(t, admin.SiteEventSourcesUnarchive(ctx, siteapi.SiteEventSourcesUnarchiveParams{WorkspaceID: workspaceID, InputID: inputID}))

	restored := state()
	assert.Equal(t, siteapi.SiteEventSourceInputStateDisabled, restored)
}

func postEventSourceInput(t *testing.T, env *testhelper.TestEnv, key, message string, wantStatus int) {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/sources/segment", strings.NewReader(message))
	req.Header.Set("Authorization", "Bearer "+key)
	rec := env.Serve(req)
	require.Equal(t, wantStatus, rec.Code, rec.Body.String())
}
