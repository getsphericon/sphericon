package site_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestEventSourceTestDeliveryReportsParsingWithoutConsumingTheLiveMessage(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	member := env.SiteActor(t, fixtures.MemberMaryEmail)
	// test writes: issue access for the test and verify that a first live delivery succeeds.
	issued := issueKey(t, owner, "segment")
	send := func(path, key, body string, expected int) {
		t.Helper()
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, path, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+key)
		req.Header.Set("Content-Type", "application/json")
		answer := env.Serve(req)
		require.Equal(t, expected, answer.Code, answer.Body.String())
		assert.NotContains(t, answer.Body.String(), issued.Key)
	}
	report := func() []siteapi.SiteTrackingAttempt {
		t.Helper()
		list, err := member.SiteLiveEventsList(t.Context(), siteapi.SiteLiveEventsListParams{
			WorkspaceID: acme(), InputID: siteapi.NewOptEntityID(issued.Resource.InputID),
		})
		require.NoError(t, err)
		raw, err := json.Marshal(list.Items)
		require.NoError(t, err)
		assert.NotContains(t, string(raw), issued.Key)
		assert.NotContains(t, string(raw), "opaque-private-data")
		return list.Items
	}
	const live = "/sources/segment"
	const sampleEmail = "test-delivery-person@example.com"
	const identify = `{"type":"identify","userId":"test-delivery-person","anonymousId":"test-delivery-visitor","messageId":"test-delivery-identify","traits":{"email":"` + sampleEmail + `"}}`
	const track = `{"type":"track","event":"Sample signup","anonymousId":"test-delivery-visitor","messageId":"test-delivery-track"}`
	ignored := `{"type":"group","userId":"sample-user","groupId":"sample-group","messageId":"sample-group"}`
	invalid := `{"type":"unknown","messageId":"` + issued.Key + `"}`

	send(live+"/test-auth", "invalid", "", http.StatusUnauthorized)
	send("/sources/rudderstack/test-auth", issued.Key, "", http.StatusUnauthorized)
	send(live+"/test-auth", issued.Key, "", http.StatusOK)
	send(live+"/test", issued.Key, `{"batch":[`+track+`,`+identify+`,`+ignored+`,`+invalid+`]}`, http.StatusOK)
	send(live+"/test", issued.Key, `{`, http.StatusBadRequest)
	send(live+"/test", issued.Key, strings.TrimSuffix(track, "}")+`,"arbitrary":"opaque-private-data"}`, http.StatusOK)
	tested := segmentSource(t, member)
	assert.Equal(t, issued.Resource.KeyLastUsedAt, tested.KeyLastUsedAt)
	assert.Equal(t, issued.Resource.LastDeliveredAt, tested.LastDeliveredAt)
	sampleOutcomes := []string{
		string(siteapi.SiteTrackingOutcomeTestParsed), string(siteapi.SiteTrackingOutcomeTestParsed), string(siteapi.SiteTrackingOutcomeTestParsed),
		string(siteapi.SiteTrackingOutcomeTestIgnored),
		string(siteapi.SiteTrackingOutcomeTestRejected), string(siteapi.SiteTrackingOutcomeTestRejected),
	}
	assert.ElementsMatch(t, sampleOutcomes, attemptOutcomes(report()))

	contacts, err := member.SiteContactsList(t.Context(), siteapi.SiteContactsListParams{
		WorkspaceID: acme(), Search: siteapi.NewOptString(sampleEmail),
	})
	require.NoError(t, err)
	assert.Empty(t, contacts.Items)

	send(live, issued.Key, strings.TrimSuffix(track, "}")+`,"arbitrary":"opaque-private-data"}`, http.StatusOK)
	send(live, issued.Key, track, http.StatusOK)
	allOutcomes := slices.Concat(sampleOutcomes, []string{string(siteapi.SiteTrackingOutcomeAccepted), string(siteapi.SiteTrackingOutcomeDuplicate)})
	assert.ElementsMatch(t, allOutcomes, attemptOutcomes(report()))
	delivered := segmentSource(t, member)
	assert.False(t, delivered.LastDeliveredAt.Null)

	// test writes: exercise the disabled input through both test endpoints.
	require.NoError(t, owner.SiteEventSourcesDisable(t.Context(), siteapi.SiteEventSourcesDisableParams{
		WorkspaceID: acme(), InputID: issued.Resource.InputID,
	}))
	send(live+"/test-auth", issued.Key, "", http.StatusForbidden)
	send(live+"/test", issued.Key, track, http.StatusForbidden)
}

func TestEventSourceTestDeliveryKeepsTheQuietWarning(t *testing.T) {
	env, _, last := setupQuiet(t)
	for path, body := range map[string]string{
		"/sources/segment/test-auth": "",
		"/sources/segment/test":      `{"type":"track","event":"Course Started","userId":"quiet-1","messageId":"sample-only"}`,
	} {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, path, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+hushedKey)
		req.Header.Set("Content-Type", "application/json")
		answer := env.Serve(req)
		require.Equal(t, http.StatusOK, answer.Code, answer.Body.String())
	}
	report := quietSources(t, env)
	assert.Equal(t, []quietItem{quietSegment(last)}, report)
}
