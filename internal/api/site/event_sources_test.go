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

// issueKey opens access to a Website input.
func issueKey(t *testing.T, c *siteapi.Client, platform string) *siteapi.SiteEventSourceKeyResponse {
	t.Helper()
	listed := listEventSources(t, c)
	for i := range listed {
		source := &listed[i]
		if source.Platform == platform && source.InputName == "Website" {
			// test writes: reissuing is the operation under test and callers check the Key or resulting access.
			res, err := c.SiteEventSourcesIssueKey(t.Context(), siteapi.SiteEventSourcesIssueKeyParams{WorkspaceId: acme(), InputId: source.InputId})
			require.NoError(t, err)
			return res
		}
	}
	// test writes: first connection is the operation under test and callers check the Key or resulting access.
	res, err := c.SiteEventSourcesAddInput(t.Context(), &siteapi.SiteCreateEventSourceInput{Name: "Website"},
		siteapi.SiteEventSourcesAddInputParams{WorkspaceId: acme(), Platform: platform})
	require.NoError(t, err)
	return res
}

func revokeKey(t *testing.T, c *siteapi.Client, platform string, inputID siteapi.EntityId) {
	t.Helper()
	// test writes: revoking the key is the operation under test: both callers assert the audit entry or that the Event source is disconnected
	require.NoError(t, c.SiteEventSourcesRevokeKeys(t.Context(), siteapi.SiteEventSourcesRevokeKeysParams{WorkspaceId: acme(), InputId: inputID}))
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
	issuedPrefixes := make(map[siteapi.EntityId]string)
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
		assert.Equal(t, "Website", issued.Resource.InputName)
		assert.True(t, issued.Resource.KeyExpiresAt.Null)
		assert.True(t, issued.Resource.KeyLastUsedAt.Null)
		issuedPrefixes[issued.Resource.InputId] = parsed.Prefix
	}

	list := listEventSources(t, env.SiteActor(t, fixtures.OwnerJohnEmail))
	connected := lo.Filter(list, func(input siteapi.SiteEventSourceResource, _ int) bool {
		return !input.KeyPrefix.Null
	})
	assert.Equal(t, issuedPrefixes, lo.SliceToMap(connected, func(input siteapi.SiteEventSourceResource) (siteapi.EntityId, string) {
		return input.InputId, input.KeyPrefix.Value
	}))
	raw, err := json.Marshal(list)
	require.NoError(t, err)
	assert.NotContains(t, string(raw), "omes_", "a list shows the prefix only")
}

func TestIssuingAKeyAgainCannotReplaceTheActiveKey(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	sources := testhelper.Module[*eventsources.Module](env)
	first := issueKey(t, c, "segment")

	got, err := sources.Resolve(t.Context(), first.Key)
	require.NoError(t, err)
	assert.Equal(t, testhelper.Key(first.Resource.ID), got.ID)
	assert.Equal(t, int64(fixtures.AcmeID), got.WorkspaceID)

	_, err = c.SiteEventSourcesIssueKey(t.Context(), siteapi.SiteEventSourcesIssueKeyParams{WorkspaceId: acme(), InputId: first.Resource.InputId})
	testhelper.SiteRefusal(t, err, http.StatusConflict)
	_, err = sources.Resolve(t.Context(), first.Key)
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
	_, err := declareServerOnly(t, c, "segment", issued.Resource.InputId, true)
	require.NoError(t, err)

	revokeKey(t, c, "segment", issued.Resource.InputId)

	_, err = sources.Resolve(t.Context(), issued.Key)
	require.ErrorIs(t, err, eventsources.ErrKeyInvalid, "a revoked Key opens no door")
	segment := segmentSource(t, c)
	assert.True(t, segment.KeyPrefix.Null)
	assert.True(t, segment.KeyIssuedAt.Null)
	assert.True(t, segment.ServerOnly, "its declaration survives the revoke")
	assert.Equal(t, issued.Resource.ID, segment.ID)

	again := issueKey(t, c, "segment")
	assert.Equal(t, issued.Resource.ID, again.Resource.ID)
	assert.Equal(t, issued.Resource.InputId, again.Resource.InputId)
	_, err = sources.Resolve(t.Context(), again.Key)
	require.NoError(t, err)
}

func TestRevokingTheKeyOfAnUnknownInputIs404(t *testing.T) {
	env := testhelper.Setup(t)
	err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteEventSourcesRevokeKeys(t.Context(),
		siteapi.SiteEventSourcesRevokeKeysParams{WorkspaceId: acme(), InputId: testhelper.EID[siteapi.EntityId](1)})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

func TestAMemberCanReadEventSourcesAndCannotManageThem(t *testing.T) {
	env := testhelper.Setup(t)
	issued := issueKey(t, env.SiteActor(t, fixtures.OwnerJohnEmail), "segment")
	c := env.SiteActor(t, fixtures.MemberMaryEmail)
	ctx := t.Context()

	read := segmentSource(t, c)
	assert.Equal(t, issued.Resource, read)
	_, err := c.SiteEventSourcesAddInput(ctx, &siteapi.SiteCreateEventSourceInput{Name: "Website"},
		siteapi.SiteEventSourcesAddInputParams{WorkspaceId: acme(), Platform: "rudderstack"})
	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	err = c.SiteEventSourcesRevokeKeys(ctx, siteapi.SiteEventSourcesRevokeKeysParams{WorkspaceId: acme(), InputId: issued.Resource.InputId})
	testhelper.SiteRefusal(t, err, http.StatusForbidden)

	outsider := env.SiteActor(t, fixtures.OwnerJaneEmail)
	_, err = outsider.SiteEventSourcesList(ctx, siteapi.SiteEventSourcesListParams{WorkspaceId: acme()})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

func TestEventSourceKeyChangesAreAuditedWithoutTheSecret(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	created := issueKey(t, c, "segment")
	revokeKey(t, c, "segment", created.Resource.InputId)
	reissued := issueKey(t, c, "segment")
	assert.Equal(t, created.Resource.InputId, reissued.Resource.InputId)

	got := entriesNamed(t, env, fixtures.OwnerJohnEmail, acme(), "event_source_key.create")
	createdPrefixes := lo.Map(got, func(entry siteapi.AuditEntryResource, _ int) string { return entry.Target.Name.Value })
	require.ElementsMatch(t, []string{created.Resource.KeyPrefix.Value, reissued.Resource.KeyPrefix.Value}, createdPrefixes)
	revoked := entriesNamed(t, env, fixtures.OwnerJohnEmail, acme(), "event_source_key.delete")
	revokedPrefixes := lo.Map(revoked, func(entry siteapi.AuditEntryResource, _ int) string { return entry.Target.Name.Value })
	require.Equal(t, []string{created.Resource.KeyPrefix.Value}, revokedPrefixes)
	for _, entry := range append(got, revoked...) {
		assert.Equal(t, siteapi.AuditActorKindUser, entry.Actor.Kind)
		assert.Equal(t, "John", entry.Actor.Name.Value)
		diff, err := json.Marshal(entry.Diff.Value)
		require.NoError(t, err)
		for _, secret := range []string{created.Key, reissued.Key} {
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

func declareServerOnly(t *testing.T, c *siteapi.Client, platform string, inputID siteapi.EntityId, serverOnly bool) (*siteapi.SiteEventSourceTrustResponse, error) {
	t.Helper()
	// test writes: the server-only declaration is the operation under test: every caller asserts what it sets, its refusal or its audit entry
	listed := listEventSources(t, c)
	name := "Website"
	if input, found := lo.Find(listed, func(it siteapi.SiteEventSourceResource) bool { return it.InputId == inputID }); found {
		name = input.InputName
	}
	return c.SiteEventSourcesUpdate(t.Context(), &siteapi.SiteUpdateEventSourceInput{Name: siteapi.EventSourceInputLabel(name), ServerOnly: serverOnly},
		siteapi.SiteEventSourcesUpdateParams{WorkspaceId: acme(), InputId: inputID})
}

func TestAnOwnerAndAnAdminDeclareAnEventSourceServerOnlyAndItIsOffByDefault(t *testing.T) {
	env := testhelper.Setup(t)
	created := issueKey(t, env.SiteActor(t, fixtures.OwnerJohnEmail), "segment")
	assert.False(t, created.Resource.ServerOnly, "a new Event source is a claim")

	for _, email := range []string{fixtures.OwnerJohnEmail, fixtures.AdminAliceEmail} {
		c := env.SiteActor(t, email)
		on, err := declareServerOnly(t, c, "segment", created.Resource.InputId, true)
		require.NoError(t, err)
		assert.True(t, on.Resource.ServerOnly)
		require.NotEmpty(t, on.Key.Value)
		segment := segmentSource(t, c)
		assert.True(t, segment.ServerOnly)
		off, err := declareServerOnly(t, c, "segment", created.Resource.InputId, false)
		require.NoError(t, err)
		assert.False(t, off.Resource.ServerOnly)
		assert.False(t, off.Key.Set)
		assert.Equal(t, on.Resource.KeyPrefix, off.Resource.KeyPrefix)
	}
}

func TestAMemberCannotDeclareAnEventSourceServerOnly(t *testing.T) {
	env := testhelper.Setup(t)
	issued := issueKey(t, env.SiteActor(t, fixtures.OwnerJohnEmail), "segment")

	_, err := declareServerOnly(t, env.SiteActor(t, fixtures.MemberMaryEmail), "segment", issued.Resource.InputId, true)

	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	segment := segmentSource(t, env.SiteActor(t, fixtures.OwnerJohnEmail))
	assert.False(t, segment.ServerOnly)
}

func TestDeclaringAPlatformThatNeverConnectedIs404(t *testing.T) {
	env := testhelper.Setup(t)

	_, err := declareServerOnly(t, env.SiteActor(t, fixtures.OwnerJohnEmail), "segment", testhelper.EID[siteapi.EntityId](1), true)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

func TestTheServerOnlyDeclarationIsAuditedWithItsActor(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	issued := issueKey(t, owner, "segment")
	_, err := declareServerOnly(t, owner, "segment", issued.Resource.InputId, true)
	require.NoError(t, err)
	_, err = declareServerOnly(t, env.SiteActor(t, fixtures.AdminAliceEmail), "segment", issued.Resource.InputId, false)
	require.NoError(t, err)

	got := entriesNamed(t, env, fixtures.OwnerJohnEmail, acme(), "event_source_input.update")

	actors := lo.Map(got, func(e siteapi.AuditEntryResource, _ int) string { return e.Actor.Name.Value })
	require.ElementsMatch(t, []string{"John", "Alice"}, actors)
	for _, e := range got {
		assert.Equal(t, "event_source_input", e.Target.Type)
		assert.Equal(t, string(issued.Resource.InputId), e.Target.ID.Value)
		diff, err := json.Marshal(e.Diff.Value)
		require.NoError(t, err)
		assert.Contains(t, string(diff), "trust_state")
	}
}

func TestKeyUseAndDeliveryAreReadIndependently(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	member := env.SiteActor(t, fixtures.MemberMaryEmail)
	issued := issueKey(t, owner, "segment")
	post := func(key, payload string, status int) {
		t.Helper()
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/sources/segment", strings.NewReader(payload))
		req.Header.Set("Authorization", "Bearer "+key)
		require.Equal(t, status, env.Serve(req).Code)
	}
	post(issued.Key, `{"type":"group","userId":"u","groupId":"g","messageId":"group"}`, http.StatusOK)
	used := segmentSource(t, member)
	assert.False(t, used.KeyLastUsedAt.Null)
	assert.True(t, used.LastDeliveredAt.Null)
	const track = `{"type":"track","anonymousId":"a","event":"Viewed pricing","messageId":"track"}`
	post(issued.Key, track, http.StatusOK)
	delivered := segmentSource(t, member)
	assert.False(t, delivered.LastDeliveredAt.Null)

	elevated, err := declareServerOnly(t, owner, "segment", issued.Resource.InputId, true)
	require.NoError(t, err)
	require.NotEmpty(t, elevated.Key.Value)
	post(issued.Key, track, http.StatusUnauthorized)
	assert.True(t, elevated.Resource.KeyLastUsedAt.Null)
	assert.Equal(t, delivered.LastDeliveredAt, elevated.Resource.LastDeliveredAt)
	post(elevated.Key.Value, track, http.StatusOK)

	lowered, err := declareServerOnly(t, owner, "segment", issued.Resource.InputId, false)
	require.NoError(t, err)
	assert.False(t, lowered.Resource.ServerOnly)
	assert.False(t, lowered.Key.Set)
	post(elevated.Key.Value, track, http.StatusOK)
}
