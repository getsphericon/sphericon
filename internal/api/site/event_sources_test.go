package site_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventsources"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func createEventSource(t *testing.T, c *siteapi.Client, platform siteapi.EventSourcePlatform) *siteapi.SiteEventSourceKeyResponse {
	t.Helper()
	res, err := c.SiteEventSourcesCreate(t.Context(), &siteapi.SiteCreateEventSourceInput{Platform: platform},
		siteapi.SiteEventSourcesCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	require.NoError(t, err)
	return res
}

func listEventSources(t *testing.T, c *siteapi.Client) []siteapi.SiteEventSourceResource {
	t.Helper()
	list, err := c.SiteEventSourcesList(t.Context(), siteapi.SiteEventSourcesListParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	require.NoError(t, err)
	return list
}

func TestAnOwnerAndAnAdminCreateAnEventSourceAndReadItsKeyOnce(t *testing.T) {
	env := testhelper.Setup(t)
	for platform, email := range map[siteapi.EventSourcePlatform]string{
		siteapi.EventSourcePlatformSegment:     fixtures.OwnerJohnEmail,
		siteapi.EventSourcePlatformRudderstack: fixtures.AdminAliceEmail,
	} {
		created := createEventSource(t, env.SiteActor(t, email), platform)
		parsed := credentials.EventSourceKey.Parse(created.Key)
		require.NotNil(t, parsed, "the Key is a well-formed value")
		assert.Equal(t, parsed.Prefix, created.Resource.KeyPrefix)
		assert.Equal(t, platform, created.Resource.Platform)
	}

	list := listEventSources(t, env.SiteActor(t, fixtures.OwnerJohnEmail))
	platforms := lo.Map(list, func(it siteapi.SiteEventSourceResource, _ int) siteapi.EventSourcePlatform { return it.Platform })
	assert.ElementsMatch(t, []siteapi.EventSourcePlatform{siteapi.EventSourcePlatformSegment, siteapi.EventSourcePlatformRudderstack}, platforms)
	raw, err := json.Marshal(list)
	require.NoError(t, err)
	assert.NotContains(t, string(raw), "omes_", "a list shows the prefix only")
}

func TestAPlatformHasOneEventSource(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	createEventSource(t, c, siteapi.EventSourcePlatformSegment)

	_, err := c.SiteEventSourcesCreate(t.Context(),
		&siteapi.SiteCreateEventSourceInput{Platform: siteapi.EventSourcePlatformSegment},
		siteapi.SiteEventSourcesCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	testhelper.SiteRefusal(t, err, http.StatusConflict)

	createEventSource(t, c, siteapi.EventSourcePlatformRudderstack)
}

func TestRegeneratingTheKeyRefusesTheOldOne(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	sources := testhelper.Module[*eventsources.Module](env)
	created := createEventSource(t, c, siteapi.EventSourcePlatformSegment)

	got, err := sources.Resolve(t.Context(), created.Key)
	require.NoError(t, err)
	assert.Equal(t, testhelper.Key(created.Resource.ID), got.ID)
	assert.Equal(t, int64(fixtures.AcmeID), got.WorkspaceID)

	regenerated, err := c.SiteEventSourcesRegenerate(t.Context(),
		siteapi.SiteEventSourcesRegenerateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: created.Resource.ID})
	require.NoError(t, err)
	assert.NotEqual(t, created.Key, regenerated.Key)
	assert.NotEqual(t, created.Resource.KeyPrefix, regenerated.Resource.KeyPrefix)
	assert.Equal(t, created.Resource.ID, regenerated.Resource.ID)
	assert.False(t, regenerated.Resource.RegeneratedAt.Null)

	_, err = sources.Resolve(t.Context(), created.Key)
	require.ErrorIs(t, err, eventsources.ErrKeyInvalid)
	_, err = sources.Resolve(t.Context(), regenerated.Key)
	require.NoError(t, err)
}

func TestRemovingAnEventSourceAndCreatingItAgainKeepsItsIdentity(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	sources := testhelper.Module[*eventsources.Module](env)
	created := createEventSource(t, c, siteapi.EventSourcePlatformSegment)

	archived, err := c.SiteEventSourcesArchive(t.Context(),
		siteapi.SiteEventSourcesArchiveParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: created.Resource.ID})
	require.NoError(t, err)
	assert.False(t, archived.ArchivedAt.Null, "the archived Event source says when")
	remaining := listEventSources(t, c)
	assert.Empty(t, remaining)
	_, err = sources.Resolve(t.Context(), created.Key)
	require.ErrorIs(t, err, eventsources.ErrKeyInvalid, "a removed Event source takes no Key")

	_, err = c.SiteEventSourcesArchive(t.Context(),
		siteapi.SiteEventSourcesArchiveParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: created.Resource.ID})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)

	again := createEventSource(t, c, siteapi.EventSourcePlatformSegment)
	assert.Equal(t, created.Resource.ID, again.Resource.ID)
	assert.NotEqual(t, created.Key, again.Key)
	_, err = sources.Resolve(t.Context(), created.Key)
	require.ErrorIs(t, err, eventsources.ErrKeyInvalid)
	_, err = sources.Resolve(t.Context(), again.Key)
	require.NoError(t, err)
}

func TestAMemberIsRefusedEveryEventSourceOperation(t *testing.T) {
	env := testhelper.Setup(t)
	created := createEventSource(t, env.SiteActor(t, fixtures.OwnerJohnEmail), siteapi.EventSourcePlatformSegment)
	c := env.SiteActor(t, fixtures.MemberMaryEmail)
	ctx := t.Context()
	ws := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)

	_, err := c.SiteEventSourcesList(ctx, siteapi.SiteEventSourcesListParams{WorkspaceId: ws})
	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	_, err = c.SiteEventSourcesCreate(ctx, &siteapi.SiteCreateEventSourceInput{Platform: siteapi.EventSourcePlatformRudderstack},
		siteapi.SiteEventSourcesCreateParams{WorkspaceId: ws})
	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	_, err = c.SiteEventSourcesRegenerate(ctx, siteapi.SiteEventSourcesRegenerateParams{WorkspaceId: ws, ID: created.Resource.ID})
	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	_, err = c.SiteEventSourcesArchive(ctx, siteapi.SiteEventSourcesArchiveParams{WorkspaceId: ws, ID: created.Resource.ID})
	testhelper.SiteRefusal(t, err, http.StatusForbidden)
}

func TestEventSourceChangesAreAuditedWithTheirActorAndWithoutTheKey(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	created := createEventSource(t, c, siteapi.EventSourcePlatformSegment)
	regenerated, err := c.SiteEventSourcesRegenerate(t.Context(),
		siteapi.SiteEventSourcesRegenerateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: created.Resource.ID})
	require.NoError(t, err)
	_, err = c.SiteEventSourcesArchive(t.Context(),
		siteapi.SiteEventSourcesArchiveParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: created.Resource.ID})
	require.NoError(t, err)

	for _, action := range []string{"event_source.create", "event_source.update", "event_source.archive"} {
		got := entriesNamed(t, env, fixtures.OwnerJohnEmail, testhelper.EID[siteapi.EntityId](fixtures.AcmeID), action)
		targets := auditTargetIDs(got)
		require.Equal(t, []string{string(created.Resource.ID)}, targets, action)
		assert.Equal(t, siteapi.AuditActorKindUser, got[0].Actor.Kind)
		assert.Equal(t, "John", got[0].Actor.Name.Value)
		assert.Equal(t, "event_source", got[0].Target.Type)
		assert.Equal(t, string(created.Resource.ID), got[0].Target.ID.Value)
		diff, err := json.Marshal(got[0].Diff.Value)
		require.NoError(t, err)
		for _, secret := range []string{created.Key, regenerated.Key} {
			assert.NotContains(t, string(diff), secret, action)
		}
	}
}

// Live Events knows the sources of both platforms (ADR 0236): a message through an Event source is an
// attempt under its platform, found by the source and the outcome filters.
func TestLiveEventsFilterByTheSourceOfEachPlatformAndTheIgnoredOutcome(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	message := `{"type":"group","userId":"u-1","groupId":"g-1","messageId":"m-1"}`
	for platform, path := range map[siteapi.EventSourcePlatform]string{
		siteapi.EventSourcePlatformSegment:     "/sources/segment",
		siteapi.EventSourcePlatformRudderstack: "/sources/rudderstack",
	} {
		key := createEventSource(t, owner, platform).Key
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, path, strings.NewReader(message))
		req.Header.Set("Authorization", "Bearer "+key)
		require.Equal(t, http.StatusOK, env.Serve(req).Code)
	}

	segment, err := owner.SiteLiveEventsList(t.Context(), siteapi.SiteLiveEventsListParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), Source: siteapi.NewOptSiteTrackingSource(siteapi.SiteTrackingSourceSegment)})
	require.NoError(t, err)
	rudder, err := owner.SiteLiveEventsList(t.Context(), siteapi.SiteLiveEventsListParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), Source: siteapi.NewOptSiteTrackingSource(siteapi.SiteTrackingSourceRudderstack),
		Outcome: siteapi.NewOptSiteTrackingOutcome(siteapi.SiteTrackingOutcomeIgnored)})
	require.NoError(t, err)

	assert.Equal(t, []string{"ignored"}, attemptOutcomes(segment.Items))
	assert.Equal(t, []string{"ignored"}, attemptOutcomes(rudder.Items))
}

func declareServerOnly(t *testing.T, c *siteapi.Client, id siteapi.EntityId, serverOnly bool) (*siteapi.SiteEventSourceResource, error) {
	t.Helper()
	return c.SiteEventSourcesUpdate(t.Context(), &siteapi.SiteUpdateEventSourceInput{ServerOnly: serverOnly},
		siteapi.SiteEventSourcesUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: id})
}

func TestAnOwnerAndAnAdminDeclareAnEventSourceServerOnlyAndItIsOffByDefault(t *testing.T) {
	env := testhelper.Setup(t)
	created := createEventSource(t, env.SiteActor(t, fixtures.OwnerJohnEmail), siteapi.EventSourcePlatformSegment)
	assert.False(t, created.Resource.ServerOnly, "a new Event source is a claim")

	for _, email := range []string{fixtures.OwnerJohnEmail, fixtures.AdminAliceEmail} {
		c := env.SiteActor(t, email)
		on, err := declareServerOnly(t, c, created.Resource.ID, true)
		require.NoError(t, err)
		assert.True(t, on.ServerOnly)
		listed := listEventSources(t, c)
		serverOnly := lo.Map(listed, func(it siteapi.SiteEventSourceResource, _ int) bool { return it.ServerOnly })
		assert.Equal(t, []bool{true}, serverOnly)
		off, err := declareServerOnly(t, c, created.Resource.ID, false)
		require.NoError(t, err)
		assert.False(t, off.ServerOnly)
	}
}

func TestAMemberCannotDeclareAnEventSourceServerOnly(t *testing.T) {
	env := testhelper.Setup(t)
	created := createEventSource(t, env.SiteActor(t, fixtures.OwnerJohnEmail), siteapi.EventSourcePlatformSegment)

	_, err := declareServerOnly(t, env.SiteActor(t, fixtures.MemberMaryEmail), created.Resource.ID, true)

	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	listed := listEventSources(t, env.SiteActor(t, fixtures.OwnerJohnEmail))
	serverOnly := lo.Map(listed, func(it siteapi.SiteEventSourceResource, _ int) bool { return it.ServerOnly })
	assert.Equal(t, []bool{false}, serverOnly)
}

func TestDeclaringAnUnknownEventSourceIs404(t *testing.T) {
	env := testhelper.Setup(t)

	_, err := declareServerOnly(t, env.SiteActor(t, fixtures.OwnerJohnEmail), testhelper.EID[siteapi.EntityId](999999), true)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

func TestTheServerOnlyDeclarationIsAuditedWithItsActor(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	created := createEventSource(t, owner, siteapi.EventSourcePlatformSegment)
	_, err := declareServerOnly(t, owner, created.Resource.ID, true)
	require.NoError(t, err)
	_, err = declareServerOnly(t, env.SiteActor(t, fixtures.AdminAliceEmail), created.Resource.ID, false)
	require.NoError(t, err)

	got := entriesNamed(t, env, fixtures.OwnerJohnEmail, testhelper.EID[siteapi.EntityId](fixtures.AcmeID), "event_source.update")

	actors := lo.Map(got, func(e siteapi.AuditEntryResource, _ int) string { return e.Actor.Name.Value })
	require.ElementsMatch(t, []string{"John", "Alice"}, actors)
	for _, e := range got {
		diff, err := json.Marshal(e.Diff.Value)
		require.NoError(t, err)
		assert.Contains(t, string(diff), "server_only")
	}
}
