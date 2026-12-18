package site_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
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

func TestEventSourceInputsKeepTheirIdentityWhenRenamed(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	admin := env.SiteActor(t, fixtures.AdminAliceEmail)
	member := env.SiteActor(t, fixtures.MemberMaryEmail)
	first := issueKey(t, admin, "segment")
	create := siteapi.SiteEventSourcesAddInputParams{WorkspaceId: acme(), Platform: "segment"}
	name := &siteapi.SiteEventSourceInputName{Name: "Backend"}
	_, err := member.SiteEventSourcesAddInput(ctx, name, create)
	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	second, err := admin.SiteEventSourcesAddInput(ctx, name, create)
	require.NoError(t, err)
	assert.Equal(t, first.Resource.ID, second.Resource.ID)
	assert.NotEqual(t, first.Resource.InputId, second.Resource.InputId)
	assert.NotEqual(t, first.Key, second.Key)
	assert.False(t, second.Resource.ServerOnly)

	rename := siteapi.SiteEventSourcesRenameInputParams{WorkspaceId: acme(), Platform: "segment", InputId: first.Resource.InputId}
	_, err = member.SiteEventSourcesRenameInput(ctx, &siteapi.SiteEventSourceInputName{Name: "Website"}, rename)
	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	otherWorkspace := rename
	otherWorkspace.WorkspaceId = testhelper.EID[siteapi.EntityId](fixtures.GlobexID)
	_, err = env.SiteActor(t, fixtures.OwnerJaneEmail).SiteEventSourcesRenameInput(ctx,
		&siteapi.SiteEventSourceInputName{Name: "Website"}, otherWorkspace)
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	website, err := admin.SiteEventSourcesRenameInput(ctx, &siteapi.SiteEventSourceInputName{Name: "Website"}, rename)
	require.NoError(t, err)
	assert.Equal(t, first.Resource.InputId, website.InputId)
	assert.Equal(t, first.Resource.KeyPrefix, website.KeyPrefix)
	listed := listEventSources(t, member)
	segmentInputs := lo.Filter(listed, func(input siteapi.SiteEventSourceResource, _ int) bool {
		return input.Platform == "segment"
	})
	assert.ElementsMatch(t, []siteapi.SiteEventSourceResource{*website, second.Resource}, segmentInputs)
}

func TestEventSourceInputsShareVisitorHistoryAndKeepTheirOwnRetries(t *testing.T) {
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return now }))
	ctx := t.Context()
	admin := env.SiteActor(t, fixtures.AdminAliceEmail)
	first := issueKey(t, admin, "segment")
	backend, err := admin.SiteEventSourcesAddInput(ctx, &siteapi.SiteEventSourceInputName{Name: "Backend"},
		siteapi.SiteEventSourcesAddInputParams{WorkspaceId: acme(), Platform: "segment"})
	require.NoError(t, err)
	trusted, err := declareServerOnly(t, admin, "segment", backend.Resource.InputId, true)
	require.NoError(t, err)

	track := fixtureInputMessage(t, "segment", "track_anonymous", nil)
	sendInputMessage(t, env, "segment", first.Key, track)
	sendInputMessage(t, env, "segment", trusted.Key.Value, track)

	_, err = admin.SiteEventSourcesRenameInput(ctx, &siteapi.SiteEventSourceInputName{Name: "Website"},
		siteapi.SiteEventSourcesRenameInputParams{WorkspaceId: acme(), Platform: "segment", InputId: first.Resource.InputId})
	require.NoError(t, err)
	sendInputMessage(t, env, "segment", first.Key, track)

	// The claim consumes its own Identify ID without binding the Visitor in the recorded Track.
	claim := fixtureInputMessage(t, "segment", "identify_anonymous", map[string]any{
		"anonymousId": "another-browser", "userId": "another-subject",
	})
	proven := fixtureInputMessage(t, "segment", "identify_anonymous", map[string]any{
		"userId": "input-retries-alice", "traits": map[string]string{"email": fixtures.ContactAliceEmail},
	})
	sendInputMessage(t, env, "segment", first.Key, claim)
	sendInputMessage(t, env, "segment", trusted.Key.Value, proven)
	sendInputMessage(t, env, "segment", trusted.Key.Value, proven)

	rudder := issueKey(t, admin, "rudderstack")
	named := fixtureInputMessage(t, "rudderstack", "track_browser", map[string]any{"userId": "input-retries-alice"})
	sendInputMessage(t, env, "rudderstack", rudder.Key, named)
	sendInputMessage(t, env, "rudderstack", rudder.Key, named)

	res, err := admin.SiteContactsExport(ctx, siteapi.SiteContactsExportParams{
		WorkspaceId: acme(),
		ID:          siteapi.NewOptEntityId(testhelper.EID[siteapi.EntityId](fixtures.ContactAliceID)),
	})
	require.NoError(t, err)
	doc := readSiteExport(t, res)
	tracks := lo.Filter(doc.Events, func(e siteapi.ContactExportEvent, _ int) bool {
		return e.Action == "Pricing Viewed" || e.Action == "Lesson Completed"
	})
	type trackView struct{ action, namespace string }
	observed := lo.Map(tracks, func(e siteapi.ContactExportEvent, _ int) trackView {
		return trackView{e.Action, e.VisitorNamespace.Value}
	})
	assert.ElementsMatch(t, []trackView{
		{"Pricing Viewed", "segment"}, {"Pricing Viewed", "segment"}, {"Lesson Completed", ""},
	}, observed, "Track retries take effect once per input while visitors retain their platform namespace")
}

func fixtureInputMessage(t *testing.T, platform, name string, replacements map[string]any) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "sources", "testdata", platform, name+".json"))
	require.NoError(t, err)
	var message map[string]any
	require.NoError(t, json.Unmarshal(raw, &message))
	for key, value := range replacements {
		message[key] = value
	}
	data, err := json.Marshal(message)
	require.NoError(t, err)
	return string(data)
}

// test writes: delivers Track and Identify for the exported Contact history and replay assertions.
func sendInputMessage(t *testing.T, env *testhelper.TestEnv, platform, key, message string) {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/sources/"+platform, strings.NewReader(message))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+key)
	res := env.Serve(req)
	require.Equal(t, http.StatusOK, res.Code, res.Body.String())
}
