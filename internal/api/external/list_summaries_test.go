package external_test

import (
	"encoding/json"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A list of definitions answers summaries (ADR 0344): every field of the read but the documents,
// which the read by id alone answers. The answers are compared as written on the wire, where a
// generated client would skip a key its type does not know: the keys are written out here, and the
// values are the stored row's.

// summaryOf is the item of the first page of the list at path with the id, as written.
func summaryOf(t *testing.T, rec *httptest.ResponseRecorder, id int64) map[string]json.RawMessage {
	t.Helper()
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var page struct {
		Items []map[string]json.RawMessage `json:"items"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &page))
	want := strconv.Quote(strconv.FormatInt(id, 10))
	found, ok := lo.Find(page.Items, func(item map[string]json.RawMessage) bool { return string(item["id"]) == want })
	require.True(t, ok, "the list holds %s", want)
	return found
}

// assertSummary holds that item has exactly the keys, the name and revision of the row, and its times.
func assertSummary(t *testing.T, item map[string]json.RawMessage, keys []string, name string, revision int64, createdAt, updatedAt time.Time) {
	t.Helper()
	got := slices.Collect(maps.Keys(item))
	assert.ElementsMatch(t, keys, got, "the keys of the summary")
	gotName := testhelper.JSONValue[string](t, item["name"])
	gotRevision := testhelper.JSONValue[int64](t, item["revision"])
	assert.Equal(t, name, gotName)
	assert.Equal(t, revision, gotRevision)
	assertInstant(t, createdAt, item["createdAt"])
	assertInstant(t, updatedAt, item["updatedAt"])
}

// assertInstant holds that raw is the moment at, to the second the API writes.
func assertInstant(t *testing.T, at time.Time, raw json.RawMessage) {
	t.Helper()
	var got time.Time
	require.NoError(t, json.Unmarshal(raw, &got))
	assert.WithinDuration(t, at, got, time.Second)
}

func TestExternalTemplatesListAnswersSummaries(t *testing.T) {
	env := testhelper.Setup(t)
	row := env.Unscoped.EmailTemplate.GetX(t.Context(), fixtures.TemplateWelcomeID)
	bearer := env.ScopedBearer(t, apitokens.ScopeTemplatesRead)

	rec := send(t, env, bearer, http.MethodGet, "/api/templates?pageSize=100", "", nil)

	welcome := summaryOf(t, rec, fixtures.TemplateWelcomeID)
	// contractcopy-ignore-next-line -- the keys as written on the wire (see the top of the file)
	keys := []string{"id", "name", "purpose", "subject", "previewText", "authors", "revision", "createdAt", "updatedAt"}
	assertSummary(t, welcome, keys, row.Name, row.Revision, row.CreatedAt, row.UpdatedAt)
	subject := testhelper.JSONValue[string](t, welcome["subject"])
	previewText := testhelper.JSONValue[string](t, welcome["previewText"])
	purpose := testhelper.JSONValue[string](t, welcome["purpose"])
	authors := testhelper.JSONValue[[]any](t, welcome["authors"])
	assert.Equal(t, row.Subject, subject)
	assert.Equal(t, "Your first course is one click away", previewText)
	assert.Equal(t, "marketing", purpose)
	assert.Empty(t, authors)
}

func TestExternalSegmentsListAnswersSummaries(t *testing.T) {
	env := testhelper.Setup(t)
	row := env.Unscoped.Segment.GetX(t.Context(), fixtures.SegmentActiveID)
	bearer := env.ScopedBearer(t, apitokens.ScopeSegmentsRead)

	rec := send(t, env, bearer, http.MethodGet, "/api/segments?pageSize=100", "", nil)

	active := summaryOf(t, rec, fixtures.SegmentActiveID)
	// contractcopy-ignore-next-line -- the keys as written on the wire (see the top of the file)
	keys := []string{"id", "name", "archivedAt", "version", "authors", "revision", "createdAt", "updatedAt"}
	assertSummary(t, active, keys, row.Name, row.Revision, row.CreatedAt, row.UpdatedAt)
	assert.Equal(t, "null", string(active["archivedAt"]))
}

// versionedSummary is a fixture definition and which of its two versions it holds.
type versionedSummary struct {
	id                int64
	hasLive, hasDraft bool
}

// assertVersions holds which of the two versions item says it has.
func assertVersions(t *testing.T, item map[string]json.RawMessage, want versionedSummary) {
	t.Helper()
	hasLive := testhelper.JSONValue[bool](t, item["hasLive"])
	hasDraft := testhelper.JSONValue[bool](t, item["hasDraft"])
	assert.Equal(t, want.hasLive, hasLive, "hasLive of %d", want.id)
	assert.Equal(t, want.hasDraft, hasDraft, "hasDraft of %d", want.id)
}

func TestExternalAutomationsListAnswersSummaries(t *testing.T) {
	// contractcopy-ignore-next-line -- the keys as written on the wire (see the top of the file)
	keys := []string{"id", "name", "topicId", "publicName", "activityState", "archivedAt", "revision", "createdAt", "updatedAt", "hasLive", "hasDraft"}
	for name, tc := range map[string]versionedSummary{
		"a draft alone":      {id: fixtures.AutomationWinBackID, hasLive: false, hasDraft: true},
		"live alone":         {id: fixtures.AutomationTagOnEngagementID, hasLive: true, hasDraft: false},
		"live and its draft": {id: fixtures.AutomationWelcomeSeriesID, hasLive: true, hasDraft: true},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			row := env.Unscoped.Automation.GetX(t.Context(), tc.id)
			bearer := env.ScopedBearer(t, apitokens.ScopeAutomationsRead)

			rec := send(t, env, bearer, http.MethodGet, "/api/automations?pageSize=100", "", nil)

			listed := summaryOf(t, rec, tc.id)
			assertSummary(t, listed, keys, row.Name, row.Revision, row.CreatedAt, row.UpdatedAt)
			assertVersions(t, listed, tc)
		})
	}
}

func TestExternalRulesListAnswersSummaries(t *testing.T) {
	// contractcopy-ignore-next-line -- the keys as written on the wire (see the top of the file)
	keys := []string{"id", "name", "activityState", "activatedAt", "discardedAt", "revision", "createdAt", "updatedAt", "hasLive", "hasDraft"}
	for name, tc := range map[string]versionedSummary{
		"a draft alone":      {id: fixtures.RuleInactiveID, hasLive: false, hasDraft: true},
		"live alone":         {id: fixtures.RuleVipOnlyID, hasLive: true, hasDraft: false},
		"live and its draft": {id: fixtures.RuleTagClickedID, hasLive: true, hasDraft: true},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			row := env.Unscoped.Rule.GetX(t.Context(), tc.id)
			bearer := env.ScopedBearer(t, apitokens.ScopeAutomationsRead)

			rec := send(t, env, bearer, http.MethodGet, "/api/rules?pageSize=100", "", nil)

			listed := summaryOf(t, rec, tc.id)
			assertSummary(t, listed, keys, row.Name, row.Revision, row.CreatedAt, row.UpdatedAt)
			assertVersions(t, listed, tc)
		})
	}
}
