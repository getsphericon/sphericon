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

func acme() siteapi.EntityId { return testhelper.EID[siteapi.EntityId](fixtures.AcmeID) }

// issueKey is the first connect of a platform and a regeneration alike.
func issueKey(t *testing.T, c *siteapi.Client, platform string) *siteapi.SiteEventSourceKeyResponse {
	t.Helper()
	// test writes: issuing the key is the operation under test: every caller asserts the key shown once, the refusal or its audit entry
	res, err := c.SiteEventSourcesIssueKey(t.Context(), siteapi.SiteEventSourcesIssueKeyParams{WorkspaceId: acme(), Platform: platform})
	require.NoError(t, err)
	return res
}

func revokeKey(t *testing.T, c *siteapi.Client, platform string) {
	t.Helper()
	// test writes: revoking the key is the operation under test: both callers assert the audit entry or that the Event source is disconnected
	require.NoError(t, c.SiteEventSourcesRevokeKey(t.Context(), siteapi.SiteEventSourcesRevokeKeyParams{WorkspaceId: acme(), Platform: platform}))
}

func listEventSources(t *testing.T, c *siteapi.Client) []siteapi.SiteEventSourceResource {
	t.Helper()
	list, err := c.SiteEventSourcesList(t.Context(), siteapi.SiteEventSourcesListParams{WorkspaceId: acme()})
	require.NoError(t, err)
	return list
}

// segmentSource is the Segment Event source of the Workspace's list, which must be there.
func segmentSource(t *testing.T, c *siteapi.Client) siteapi.SiteEventSourceResource {
	t.Helper()
	segment, found := lo.Find(listEventSources(t, c), func(it siteapi.SiteEventSourceResource) bool {
		return it.Platform == "segment"
	})
	require.True(t, found, "the Event source is in the list")
	return segment
}

func TestAnOwnerAndAnAdminIssueAKeyAndReadItOnce(t *testing.T) {
	env := testhelper.Setup(t)
	for platform, email := range map[string]string{
		"segment":     fixtures.OwnerJohnEmail,
		"rudderstack": fixtures.AdminAliceEmail,
	} {
		issued := issueKey(t, env.SiteActor(t, email), platform)
		parsed := credentials.EventSourceKey.Parse(issued.Key)
		require.NotNil(t, parsed, "the Key is a well-formed value")
		assert.Equal(t, parsed.Prefix, issued.Resource.KeyPrefix.Value)
		assert.False(t, issued.Resource.KeyIssuedAt.Null)
		assert.Equal(t, platform, issued.Resource.Platform)
	}

	list := listEventSources(t, env.SiteActor(t, fixtures.OwnerJohnEmail))
	platforms := lo.Map(list, func(it siteapi.SiteEventSourceResource, _ int) string { return it.Platform })
	assert.ElementsMatch(t, []string{"segment", "rudderstack"}, platforms)
	raw, err := json.Marshal(list)
	require.NoError(t, err)
	assert.NotContains(t, string(raw), "omes_", "a list shows the prefix only")
}

func TestIssuingAKeyAgainReplacesItAndKeepsTheEventSource(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	sources := testhelper.Module[*eventsources.Module](env)
	first := issueKey(t, c, "segment")

	got, err := sources.Resolve(t.Context(), first.Key)
	require.NoError(t, err)
	assert.Equal(t, testhelper.Key(first.Resource.ID), got.ID)
	assert.Equal(t, int64(fixtures.AcmeID), got.WorkspaceID)

	second := issueKey(t, c, "segment")
	assert.NotEqual(t, first.Key, second.Key)
	assert.NotEqual(t, first.Resource.KeyPrefix, second.Resource.KeyPrefix)
	assert.Equal(t, first.Resource.ID, second.Resource.ID)

	_, err = sources.Resolve(t.Context(), first.Key)
	require.ErrorIs(t, err, eventsources.ErrKeyInvalid)
	_, err = sources.Resolve(t.Context(), second.Key)
	require.NoError(t, err)
	segments := lo.Filter(listEventSources(t, c), func(it siteapi.SiteEventSourceResource, _ int) bool {
		return it.Platform == "segment"
	})
	assert.Equal(t, []siteapi.EntityId{first.Resource.ID}, lo.Map(segments, func(it siteapi.SiteEventSourceResource, _ int) siteapi.EntityId { return it.ID }))
}

func TestRevokingTheKeyDisconnectsTheEventSourceAndIssuingOneReopensIt(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	sources := testhelper.Module[*eventsources.Module](env)
	issued := issueKey(t, c, "segment")
	_, err := declareServerOnly(t, c, "segment", true)
	require.NoError(t, err)

	revokeKey(t, c, "segment")

	_, err = sources.Resolve(t.Context(), issued.Key)
	require.ErrorIs(t, err, eventsources.ErrKeyInvalid, "a revoked Key opens no door")
	segment := segmentSource(t, c)
	assert.True(t, segment.KeyPrefix.Null)
	assert.True(t, segment.KeyIssuedAt.Null)
	assert.True(t, segment.ServerOnly, "its declaration survives the revoke")
	assert.Equal(t, issued.Resource.ID, segment.ID)

	again := issueKey(t, c, "segment")
	assert.Equal(t, issued.Resource.ID, again.Resource.ID)
	_, err = sources.Resolve(t.Context(), again.Key)
	require.NoError(t, err)
}

func TestRevokingTheKeyOfAPlatformThatNeverConnectedIs404(t *testing.T) {
	env := testhelper.Setup(t)

	err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteEventSourcesRevokeKey(t.Context(),
		siteapi.SiteEventSourcesRevokeKeyParams{WorkspaceId: acme(), Platform: "segment"})

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

func TestAMemberIsRefusedEveryEventSourceOperation(t *testing.T) {
	env := testhelper.Setup(t)
	issueKey(t, env.SiteActor(t, fixtures.OwnerJohnEmail), "segment")
	c := env.SiteActor(t, fixtures.MemberMaryEmail)
	ctx := t.Context()

	_, err := c.SiteEventSourcesList(ctx, siteapi.SiteEventSourcesListParams{WorkspaceId: acme()})
	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	_, err = c.SiteEventSourcesIssueKey(ctx, siteapi.SiteEventSourcesIssueKeyParams{WorkspaceId: acme(), Platform: "rudderstack"})
	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	err = c.SiteEventSourcesRevokeKey(ctx, siteapi.SiteEventSourcesRevokeKeyParams{WorkspaceId: acme(), Platform: "segment"})
	testhelper.SiteRefusal(t, err, http.StatusForbidden)
}

func TestEventSourceChangesAreAuditedWithTheirActorAndWithoutTheKey(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	created := issueKey(t, c, "segment")
	regenerated := issueKey(t, c, "segment")
	revokeKey(t, c, "segment")

	got := entriesNamed(t, env, fixtures.OwnerJohnEmail, acme(), "event_source.create")
	require.Equal(t, []string{string(created.Resource.ID)}, auditTargetIDs(got))
	updates := entriesNamed(t, env, fixtures.OwnerJohnEmail, acme(), "event_source.update")
	require.Equal(t, []string{string(created.Resource.ID), string(created.Resource.ID)}, auditTargetIDs(updates), "the regeneration and the revoke")
	for _, entry := range append(got, updates...) {
		assert.Equal(t, siteapi.AuditActorKindUser, entry.Actor.Kind)
		assert.Equal(t, "John", entry.Actor.Name.Value)
		assert.Equal(t, "event_source", entry.Target.Type)
		assert.Equal(t, string(created.Resource.ID), entry.Target.ID.Value)
		diff, err := json.Marshal(entry.Diff.Value)
		require.NoError(t, err)
		assert.Contains(t, string(diff), "key_hash", "the entry says the Key changed")
		for _, secret := range []string{created.Key, regenerated.Key} {
			assert.NotContains(t, string(diff), secret)
		}
	}
}

// Live Events knows the sources of both platforms (ADR 0236): a message through an Event source is an
// attempt under its platform, found by the source and the outcome filters.
func TestLiveEventsFilterByTheSourceOfEachPlatformAndTheIgnoredOutcome(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	message := `{"type":"group","userId":"u-1","groupId":"g-1","messageId":"m-1"}`
	for platform, path := range map[string]string{
		"segment":     "/sources/segment",
		"rudderstack": "/sources/rudderstack",
	} {
		key := issueKey(t, owner, platform).Key
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, path, strings.NewReader(message))
		req.Header.Set("Authorization", "Bearer "+key)
		require.Equal(t, http.StatusOK, env.Serve(req).Code)
	}

	segment, err := owner.SiteLiveEventsList(t.Context(), siteapi.SiteLiveEventsListParams{
		WorkspaceId: acme(), Source: siteapi.NewOptString("segment")})
	require.NoError(t, err)
	rudder, err := owner.SiteLiveEventsList(t.Context(), siteapi.SiteLiveEventsListParams{
		WorkspaceId: acme(), Source: siteapi.NewOptString("rudderstack"),
		Outcome: siteapi.NewOptSiteTrackingOutcome(siteapi.SiteTrackingOutcomeIgnored)})
	require.NoError(t, err)

	assert.Equal(t, []string{"ignored"}, attemptOutcomes(segment.Items))
	assert.Equal(t, []string{"ignored"}, attemptOutcomes(rudder.Items))
}

func declareServerOnly(t *testing.T, c *siteapi.Client, platform string, serverOnly bool) (*siteapi.SiteEventSourceResource, error) {
	t.Helper()
	// test writes: the server-only declaration is the operation under test: every caller asserts what it sets, its refusal or its audit entry
	return c.SiteEventSourcesUpdate(t.Context(), &siteapi.SiteUpdateEventSourceInput{ServerOnly: serverOnly},
		siteapi.SiteEventSourcesUpdateParams{WorkspaceId: acme(), Platform: platform})
}

func TestAnOwnerAndAnAdminDeclareAnEventSourceServerOnlyAndItIsOffByDefault(t *testing.T) {
	env := testhelper.Setup(t)
	created := issueKey(t, env.SiteActor(t, fixtures.OwnerJohnEmail), "segment")
	assert.False(t, created.Resource.ServerOnly, "a new Event source is a claim")

	for _, email := range []string{fixtures.OwnerJohnEmail, fixtures.AdminAliceEmail} {
		c := env.SiteActor(t, email)
		on, err := declareServerOnly(t, c, "segment", true)
		require.NoError(t, err)
		assert.True(t, on.ServerOnly)
		segment := segmentSource(t, c)
		assert.True(t, segment.ServerOnly)
		off, err := declareServerOnly(t, c, "segment", false)
		require.NoError(t, err)
		assert.False(t, off.ServerOnly)
	}
}

func TestAMemberCannotDeclareAnEventSourceServerOnly(t *testing.T) {
	env := testhelper.Setup(t)
	issueKey(t, env.SiteActor(t, fixtures.OwnerJohnEmail), "segment")

	_, err := declareServerOnly(t, env.SiteActor(t, fixtures.MemberMaryEmail), "segment", true)

	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	segment := segmentSource(t, env.SiteActor(t, fixtures.OwnerJohnEmail))
	assert.False(t, segment.ServerOnly)
}

func TestDeclaringAPlatformThatNeverConnectedIs404(t *testing.T) {
	env := testhelper.Setup(t)

	_, err := declareServerOnly(t, env.SiteActor(t, fixtures.OwnerJohnEmail), "segment", true)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

func TestTheServerOnlyDeclarationIsAuditedWithItsActor(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	issueKey(t, owner, "segment")
	_, err := declareServerOnly(t, owner, "segment", true)
	require.NoError(t, err)
	_, err = declareServerOnly(t, env.SiteActor(t, fixtures.AdminAliceEmail), "segment", false)
	require.NoError(t, err)

	got := entriesNamed(t, env, fixtures.OwnerJohnEmail, acme(), "event_source.update")

	actors := lo.Map(got, func(e siteapi.AuditEntryResource, _ int) string { return e.Actor.Name.Value })
	require.ElementsMatch(t, []string{"John", "Alice"}, actors)
	for _, e := range got {
		diff, err := json.Marshal(e.Diff.Value)
		require.NoError(t, err)
		assert.Contains(t, string(diff), "server_only")
	}
}
