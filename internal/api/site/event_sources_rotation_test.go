package site_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestRotatingAnEventSourceKeyKeepsBothWorkingUntilTheDeadline(t *testing.T) {
	clock, env := setupWithClock(t)
	clock.Set(env.FixturesNow().UTC().Truncate(time.Second))
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	first := issueKey(t, owner, "segment")
	params := siteapi.SiteEventSourcesCreateKeyRotationParams{WorkspaceID: acme(), InputID: first.Resource.InputID}

	clock.Advance(time.Hour)
	replacement, err := owner.SiteEventSourcesCreateKeyRotation(t.Context(), params)
	require.NoError(t, err)
	previous := replacement.Resource.PreviousKey
	require.True(t, previous.Set)
	assert.Equal(t, first.Resource.KeyPrefix.Value, previous.Value.Prefix)
	assert.True(t, time.Time(first.Resource.KeyIssuedAt.Value).Equal(time.Time(previous.Value.IssuedAt)))
	assert.True(t, clock.Now().Add(24*time.Hour).Equal(time.Time(previous.Value.ExpiresAt)))
	assert.True(t, replacement.Resource.KeyExpiresAt.Null)
	_, err = owner.SiteEventSourcesCreateKeyRotation(t.Context(), params)
	testhelper.SiteRefusal(t, err, http.StatusConflict)

	clock.Advance(24*time.Hour - time.Millisecond)
	postRotationMessage(t, env, first.Key, http.StatusOK)
	read := segmentSource(t, owner)
	require.True(t, read.PreviousKey.Set)
	assert.False(t, read.PreviousKey.Value.LastUsedAt.Null)
	assert.True(t, read.KeyLastUsedAt.Null)
	assert.NotEmpty(t, replacement.Key)
	postRotationMessage(t, env, replacement.Key, http.StatusOK)
	attempts, err := owner.SiteLiveEventsList(t.Context(), siteapi.SiteLiveEventsListParams{
		WorkspaceID: acme(), Source: siteapi.NewOptString("segment"),
	})
	require.NoError(t, err)
	assert.ElementsMatch(t, []string{"accepted", "duplicate"}, attemptOutcomes(attempts.Items))
	used := segmentSource(t, owner)
	assert.False(t, used.KeyLastUsedAt.Null)
	assert.Equal(t, read.LastDeliveredAt, used.LastDeliveredAt)
	raw, err := json.Marshal(used)
	require.NoError(t, err)
	assert.NotContains(t, string(raw), first.Key)
	assert.NotContains(t, string(raw), replacement.Key)

	clock.Advance(time.Millisecond)
	postRotationMessage(t, env, first.Key, http.StatusUnauthorized)
	postRotationMessage(t, env, replacement.Key, http.StatusOK)
	read = segmentSource(t, owner)
	assert.False(t, read.PreviousKey.Set)
	_, err = owner.SiteEventSourcesCreateKeyRotation(t.Context(), params)
	require.NoError(t, err)
}

func postRotationMessage(t *testing.T, env *testhelper.TestEnv, key string, status int) {
	t.Helper()
	// test writes: intake through each Key is the behavior under test, including retries and refusals.
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/sources/segment",
		strings.NewReader(`{"type":"track","anonymousId":"rotation","event":"Viewed pricing","messageId":"rotate-repeat"}`))
	req.Header.Set("Authorization", "Bearer "+key)
	require.Equal(t, status, env.Serve(req).Code)
}

func TestRetiringAndRevokingEventSourceKeys(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	member := env.SiteActor(t, fixtures.MemberMaryEmail)
	first := issueKey(t, owner, "segment")
	params := siteapi.SiteEventSourcesCreateKeyRotationParams{WorkspaceID: acme(), InputID: first.Resource.InputID}

	_, err := member.SiteEventSourcesCreateKeyRotation(t.Context(), params)
	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	second, err := owner.SiteEventSourcesCreateKeyRotation(t.Context(), params)
	require.NoError(t, err)
	keys, err := owner.SiteEventSourcesListKeys(t.Context(), siteapi.SiteEventSourcesListKeysParams{WorkspaceID: acme(), InputID: first.Resource.InputID})
	require.NoError(t, err)
	prefixes := lo.Map(keys, func(key siteapi.SiteEventSourceKeyResource, _ int) string { return key.Prefix })
	require.Equal(t, []string{second.Resource.KeyPrefix.Value, first.Resource.KeyPrefix.Value}, prefixes,
		"the previous Key is listed during its overlap, after the current one")
	assert.True(t, keys[0].ExpiresAt.Null)
	assert.False(t, keys[1].ExpiresAt.Null, "the previous Key is listed with the end of its overlap")
	retirement := siteapi.SiteEventSourcesRetireKeyParams{WorkspaceID: acme(), InputID: first.Resource.InputID, KeyID: keys[1].ID}
	err = member.SiteEventSourcesRetireKey(t.Context(), retirement)
	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	postRotationMessage(t, env, first.Key, http.StatusOK)

	require.NoError(t, owner.SiteEventSourcesRetireKey(t.Context(), retirement))
	testhelper.SiteRefusal(t, owner.SiteEventSourcesRetireKey(t.Context(), retirement), http.StatusNotFound)
	postRotationMessage(t, env, first.Key, http.StatusUnauthorized)
	postRotationMessage(t, env, second.Key, http.StatusOK)
	third, err := owner.SiteEventSourcesCreateKeyRotation(t.Context(), params)
	require.NoError(t, err)

	revokeKey(t, owner, first.Resource.InputID)
	postRotationMessage(t, env, second.Key, http.StatusUnauthorized)
	postRotationMessage(t, env, third.Key, http.StatusUnauthorized)
}

func TestChangingTrustDuringKeyRotation(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	first := issueKey(t, owner, "segment")
	params := siteapi.SiteEventSourcesCreateKeyRotationParams{WorkspaceID: acme(), InputID: first.Resource.InputID}

	second, err := owner.SiteEventSourcesCreateKeyRotation(t.Context(), params)
	require.NoError(t, err)
	raised, err := declareServerOnly(t, owner, first.Resource.InputID, true)
	require.NoError(t, err)
	assert.False(t, raised.Resource.PreviousKey.Set)
	postRotationMessage(t, env, first.Key, http.StatusUnauthorized)
	postRotationMessage(t, env, second.Key, http.StatusUnauthorized)
	postRotationMessage(t, env, raised.Key.Value, http.StatusOK)

	rotated, err := owner.SiteEventSourcesCreateKeyRotation(t.Context(), params)
	require.NoError(t, err)
	lowered, err := declareServerOnly(t, owner, first.Resource.InputID, false)
	require.NoError(t, err)
	assert.False(t, lowered.Key.Set)
	require.True(t, lowered.Resource.PreviousKey.Set)
	assert.Equal(t, rotated.Resource.PreviousKey.Value.ExpiresAt, lowered.Resource.PreviousKey.Value.ExpiresAt)
	postRotationMessage(t, env, raised.Key.Value, http.StatusOK)
	postRotationMessage(t, env, rotated.Key, http.StatusOK)
}

func TestOnlyOneCompetingEventSourceKeyRotationWins(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	first := issueKey(t, owner, "segment")
	params := siteapi.SiteEventSourcesCreateKeyRotationParams{WorkspaceID: acme(), InputID: first.Resource.InputID}
	var replacement *siteapi.SiteEventSourceKeyResponse

	outcomes := env.QueueBehindWorkspaceLock(t, env.DB.Scoped(fixtures.AcmeID),
		testhelper.Writer{Name: "first", Run: func() error {
			var err error
			replacement, err = owner.SiteEventSourcesCreateKeyRotation(t.Context(), params)
			return err
		}},
		testhelper.Writer{Name: "second", Run: func() error {
			_, err := owner.SiteEventSourcesCreateKeyRotation(t.Context(), params)
			return err
		}},
	)
	require.NoError(t, outcomes["first"])
	testhelper.SiteRefusal(t, outcomes["second"], http.StatusConflict)
	postRotationMessage(t, env, first.Key, http.StatusOK)
	postRotationMessage(t, env, replacement.Key, http.StatusOK)
}

func TestEventSourceDisableDoesNotExtendRotation(t *testing.T) {
	clock, env := setupWithClock(t)
	clock.Set(env.FixturesNow().UTC().Truncate(time.Second))
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	first := issueKey(t, owner, "segment")
	params := siteapi.SiteEventSourcesCreateKeyRotationParams{WorkspaceID: acme(), InputID: first.Resource.InputID}
	next, err := owner.SiteEventSourcesCreateKeyRotation(t.Context(), params)
	require.NoError(t, err)

	err = owner.SiteEventSourcesDisable(t.Context(), siteapi.SiteEventSourcesDisableParams(params))
	require.NoError(t, err)
	postRotationMessage(t, env, first.Key, http.StatusForbidden)
	postRotationMessage(t, env, next.Key, http.StatusForbidden)
	clock.Advance(24 * time.Hour)
	postRotationMessage(t, env, first.Key, http.StatusUnauthorized)
	postRotationMessage(t, env, next.Key, http.StatusForbidden)
	err = owner.SiteEventSourcesEnable(t.Context(), siteapi.SiteEventSourcesEnableParams(params))
	require.NoError(t, err)
	postRotationMessage(t, env, first.Key, http.StatusUnauthorized)
	postRotationMessage(t, env, next.Key, http.StatusOK)
}

func TestEventSourceArchiveRevokesBothKeysDuringRotation(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	first := issueKey(t, owner, "segment")
	params := siteapi.SiteEventSourcesCreateKeyRotationParams{WorkspaceID: acme(), InputID: first.Resource.InputID}
	next, err := owner.SiteEventSourcesCreateKeyRotation(t.Context(), params)
	require.NoError(t, err)

	err = owner.SiteEventSourcesArchive(t.Context(), siteapi.SiteEventSourcesArchiveParams(params))
	require.NoError(t, err)
	postRotationMessage(t, env, first.Key, http.StatusUnauthorized)
	postRotationMessage(t, env, next.Key, http.StatusUnauthorized)
	err = owner.SiteEventSourcesUnarchive(t.Context(), siteapi.SiteEventSourcesUnarchiveParams(params))
	require.NoError(t, err)
	postRotationMessage(t, env, first.Key, http.StatusUnauthorized)
	postRotationMessage(t, env, next.Key, http.StatusUnauthorized)
}
