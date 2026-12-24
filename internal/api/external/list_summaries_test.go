package external_test

import (
	"encoding/json"
	"maps"
	"net/http"
	"slices"
	"strconv"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A list of definitions answers summaries (ADR 0344): every field of the read but the documents,
// which the read by id alone answers. The answers are compared as written on the wire, where a
// generated client would skip a key its type does not know.

func TestExternalTemplatesListAnswersSummaries(t *testing.T) {
	env := testhelper.Setup(t)
	bearer := env.ScopedBearer(t, apitokens.ScopeTemplatesRead)

	listed := listedAsWritten(t, env, bearer, "/api/templates")
	read := readAsWritten(t, env, bearer, "/api/templates", fixtures.TemplateWelcomeID)

	welcome := listed[strconv.FormatInt(fixtures.TemplateWelcomeID, 10)]
	assertSummaryOf(t, welcome, read, []string{"doc", "body", "style"})
}

func TestExternalAutomationsListAnswersSummaries(t *testing.T) {
	env := testhelper.Setup(t)
	bearer := env.ScopedBearer(t, apitokens.ScopeAutomationsRead)

	assertVersionedSummaries(t, env, bearer, "/api/automations", []versionedSummary{
		{id: fixtures.AutomationWinBackID, hasLive: false, hasDraft: true},
		{id: fixtures.AutomationTagOnEngagementID, hasLive: true, hasDraft: false},
		{id: fixtures.AutomationWelcomeSeriesID, hasLive: true, hasDraft: true},
	})
}

func TestExternalRulesListAnswersSummaries(t *testing.T) {
	env := testhelper.Setup(t)
	bearer := env.ScopedBearer(t, apitokens.ScopeAutomationsRead)

	assertVersionedSummaries(t, env, bearer, "/api/rules", []versionedSummary{
		{id: fixtures.RuleInactiveID, hasLive: false, hasDraft: true},
		{id: fixtures.RuleVipOnlyID, hasLive: true, hasDraft: false},
		{id: fixtures.RuleTagClickedID, hasLive: true, hasDraft: true},
	})
}

func TestExternalSegmentsListAnswersSummaries(t *testing.T) {
	env := testhelper.Setup(t)
	bearer := env.ScopedBearer(t, apitokens.ScopeSegmentsRead)

	listed := listedAsWritten(t, env, bearer, "/api/segments")
	read := readAsWritten(t, env, bearer, "/api/segments", fixtures.SegmentActiveID)

	active := listed[strconv.FormatInt(fixtures.SegmentActiveID, 10)]
	assertSummaryOf(t, active, read, []string{"condition"})
}

// versionedSummary is a fixture definition and which of its two versions it holds.
type versionedSummary struct {
	id                int64
	hasLive, hasDraft bool
}

// assertVersionedSummaries holds that the list at path answers each of want without its versions,
// saying which of them it has.
func assertVersionedSummaries(t *testing.T, env *testhelper.TestEnv, bearer, path string, want []versionedSummary) {
	t.Helper()
	listed := listedAsWritten(t, env, bearer, path)
	for _, w := range want {
		summary := listed[strconv.FormatInt(w.id, 10)]
		read := readAsWritten(t, env, bearer, path, w.id)
		// contractcopy-ignore-next-line -- the names of two fields, not the version a path preview reads
		assertSummaryOf(t, summary, read, []string{"live", "draft"}, "hasLive", "hasDraft")
		hasLive, hasDraft := string(summary["hasLive"]), string(summary["hasDraft"])
		assert.Equal(t, strconv.FormatBool(w.hasLive), hasLive, "hasLive of %d", w.id)
		assert.Equal(t, strconv.FormatBool(w.hasDraft), hasDraft, "hasDraft of %d", w.id)
	}
}

// listedAsWritten is the first page of the list at path, its items by id.
func listedAsWritten(t *testing.T, env *testhelper.TestEnv, bearer, path string) map[string]map[string]json.RawMessage {
	t.Helper()
	answer := send(t, env, bearer, http.MethodGet, path+"?pageSize=100", "", nil)
	require.Equal(t, http.StatusOK, answer.Code, answer.Body.String())
	var page struct {
		Items []map[string]json.RawMessage `json:"items"`
	}
	require.NoError(t, json.Unmarshal(answer.Body.Bytes(), &page))
	return lo.KeyBy(page.Items, func(item map[string]json.RawMessage) string {
		var id string
		require.NoError(t, json.Unmarshal(item["id"], &id))
		return id
	})
}

// readAsWritten is the read by id of the resource of the list at path.
func readAsWritten(t *testing.T, env *testhelper.TestEnv, bearer, path string, id int64) map[string]json.RawMessage {
	t.Helper()
	answer := send(t, env, bearer, http.MethodGet, path+"/"+strconv.FormatInt(id, 10), "", nil)
	require.Equal(t, http.StatusOK, answer.Code, answer.Body.String())
	return testhelper.JSONFieldsOf(t, answer.Body.String())
}

// assertSummaryOf holds that a listed item is the read one without the dropped keys: the same keys
// otherwise, each with the same value, and the added ones beside them.
func assertSummaryOf(t *testing.T, listed, read map[string]json.RawMessage, dropped []string, added ...string) {
	t.Helper()
	readKeys := slices.Collect(maps.Keys(read))
	for _, key := range dropped {
		assert.Contains(t, readKeys, key, "the read answers it")
	}
	kept := lo.Without(readKeys, dropped...)
	want := append(slices.Clone(kept), added...)
	got := slices.Collect(maps.Keys(listed))
	assert.ElementsMatch(t, want, got, "the keys of the summary")
	for _, key := range kept {
		value := string(listed[key])
		assert.JSONEq(t, string(read[key]), value, key)
	}
}
