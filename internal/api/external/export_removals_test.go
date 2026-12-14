package external_test

import (
	"net/http"
	"strconv"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/removal"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func readExportRemovals(t *testing.T, c *externalapi.Client, cursor string) exportPage {
	t.Helper()
	return readExportStream(t, c, removalsStream, cursor, 0)
}

// refuseReaderTracking records the reader's refusal of tracking through /api and works the reach-back
// it starts and the consumer of what the reach-back announces (ADR 0246). The reader's one email was
// opened and clicked: two Events.
func refuseReaderTracking(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.ReaderMailID, apitokens.ScopeContactsWrite))
	// test writes: the refusal recorded through /api is the operation whose reach-back the Removals announce
	_, err := c.EngagementTrackingCreate(t.Context(), &externalapi.RecordEngagementTrackingInput{
		Channel: externalapi.EngagementTrackingChannelEmail, Destination: fixtures.ContactReaderMailReaderEmail, State: externalapi.EngagementTrackingStateDenied,
	}, externalapi.EngagementTrackingCreateParams{})
	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, jobs.TrackingWithdrawalArgs{})
	env.PerformEnqueuedJobs(t, testhelper.EditionJobs...)
}

// removedEvents are the ids of the Events a page announces as removed.
func removedEvents(p exportPage) []int64 {
	return lo.FilterMap(p.rows, func(r map[string]any, _ int) (int64, bool) {
		if r["stream"] != "events" {
			return 0, false
		}
		id, err := strconv.ParseInt(r["rowId"].(string), 10, 64)
		if err != nil {
			panic(err)
		}
		return id, true
	})
}

func TestExportRemovalsAnnounceEachEventATrackingRefusalDeletes(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	c := exportClient(t, env, fixtures.ReaderMailID)
	before := readExportRemovals(t, c, "")
	require.Empty(t, before.rows)

	refuseReaderTracking(t, env)

	page := readExportRemovals(t, c, "")
	assert.ElementsMatch(t, []int64{fixtures.EventReaderMailOpenedID, fixtures.EventReaderMailClickedID}, removedEvents(page))
	for _, row := range page.rows {
		assert.NotEmpty(t, row["removedAt"])
	}
}

func TestExportRemovalsRedeliveryStoresNoDuplicate(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	refuseReaderTracking(t, env)

	env.RetryJobs(t, testhelper.EditionJobs...)
	env.PerformEnqueuedJobs(t, testhelper.EditionJobs...)

	page := readExportRemovals(t, exportClient(t, env, fixtures.ReaderMailID), "")
	assert.ElementsMatch(t, []int64{fixtures.EventReaderMailOpenedID, fixtures.EventReaderMailClickedID}, removedEvents(page), "one Removal per Event")
}

func TestExportRemovalsAnErasureAnnouncesNothingHere(t *testing.T) {
	env := testhelper.Setup(t)
	eraseErasable(t, env)

	env.PerformEnqueuedJobs(t, testhelper.EditionJobs...)

	page := readExportRemovals(t, exportClient(t, env, fixtures.InitechID), "")
	assert.Empty(t, page.rows, "the Erasures stream announces an Erasure's deletions")
}

func TestExportRemovalsUnlicensedStoresNothing(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithoutLicense())

	refuseReaderTracking(t, env)

	stored, err := env.Unscoped.Removal.Query().Where(removal.WorkspaceID(fixtures.ReaderMailID)).IDs(t.Context())
	require.NoError(t, err)
	assert.Empty(t, stored)
}

func TestExportRemovalsAnswers404WithoutTheLicense(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithoutLicense())

	_, err := exportClient(t, env, fixtures.InitechID).ExportRemovals(t.Context(), externalapi.ExportRemovalsParams{})

	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
}

func TestExportRemovalsNeedTheExportReadScope(t *testing.T) {
	env := testhelper.Setup(t)
	for _, scopes := range [][]apitokens.Scope{{}, {apitokens.ScopeContactsErase}, {apitokens.ScopeContactsRead, apitokens.ScopeEventsRead, apitokens.ScopeAuditRead}} {
		c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.InitechID, scopes...))
		_, err := c.ExportRemovals(t.Context(), externalapi.ExportRemovalsParams{})
		testhelper.ExternalRefusal(t, err, http.StatusForbidden, "scopes %v are refused", scopes)
	}
}

func TestExportRemovalsKeepAnOldRowAndNeverReadAnotherWorkspace(t *testing.T) {
	env := testhelper.Setup(t)

	acme := readExportRemovals(t, exportClient(t, env, fixtures.AcmeID), "")
	globex := readExportRemovals(t, exportClient(t, env, fixtures.GlobexID), "")

	assert.Equal(t, []int64{fixtures.AcmeOldRemovalID, fixtures.AcmeRecentRemovalID}, acme.ids(), "a Removal is not deleted by age")
	assert.Equal(t, []int64{fixtures.GlobexRemovalID}, globex.ids())
}

// A consumer that applies a Removal and then replays an older page of Events is left as it was:
// the replay is read from the source, which no longer holds the removed Events, so it cannot bring
// them back.
func TestExportRemovalsAReplayOfAnOlderPageResurrectsNothing(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	c := exportClient(t, env, fixtures.ReaderMailID)
	copyOfTheConsumer := map[int64]bool{}
	firstRead := readExportEvents(t, c, "", 0)
	for _, id := range firstRead.ids() {
		copyOfTheConsumer[id] = true
	}
	removed := []int64{fixtures.EventReaderMailOpenedID, fixtures.EventReaderMailClickedID}
	require.Subset(t, firstRead.ids(), removed, "the consumer holds the Events before the refusal")

	refuseReaderTracking(t, env)
	for _, id := range removedEvents(readExportRemovals(t, c, "")) {
		delete(copyOfTheConsumer, id)
	}
	for _, id := range readExportEvents(t, c, "", 0).ids() {
		// the replay of the page the consumer read first
		copyOfTheConsumer[id] = true
	}

	for _, id := range removed {
		assert.NotContains(t, copyOfTheConsumer, id, "the replay does not resurrect a removed Event")
	}
}
