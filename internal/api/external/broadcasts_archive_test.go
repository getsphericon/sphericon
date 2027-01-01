package external_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/ent/predicate"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A sent and a draft Broadcast are archived; a scheduled one is refused with 409.
func TestExternalBroadcastIsArchived(t *testing.T) {
	for name, id := range map[string]int64{"a sent one": fixtures.BroadcastSentID, "a draft": fixtures.BroadcastDraftID} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.ExternalScoped(t, authorScopes...)

			archived, err := c.EmailBroadcastsArchive(t.Context(), externalapi.EmailBroadcastsArchiveParams{BroadcastID: entityIDString(id)})

			require.NoError(t, err)
			assert.False(t, archived.Response.ArchivedAt.IsNull())
			stored := storedBroadcast(t, env, id)
			assert.NotNil(t, stored.ArchivedAt)
			// The new Revision is the ETag, so the next conditional write needs no read (ADR 0222).
			assert.Equal(t, testhelper.ETag(stored.Revision), archived.ETag)
		})
	}
}

func TestExternalAScheduledBroadcastIsNotArchived(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, authorScopes...)

	_, err := c.EmailBroadcastsArchive(t.Context(), externalapi.EmailBroadcastsArchiveParams{BroadcastID: schedBroadcast})

	testhelper.ExternalRefusal(t, err, http.StatusConflict)
	stored := storedBroadcast(t, env, fixtures.BroadcastScheduledID)
	assert.Nil(t, stored.ArchivedAt)
}

// The list hides archived Broadcasts by default and shows them alone with archived=true.
func TestExternalBroadcastsListByArchived(t *testing.T) {
	for name, tc := range map[string]struct {
		archived bool
		state    predicate.Broadcast
		listed   int64
	}{
		"live":     {false, broadcast.ArchivedAtIsNil(), fixtures.BroadcastSentID},
		"archived": {true, broadcast.ArchivedAtNotNil(), fixtures.BroadcastArchivedID},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.ExternalScoped(t, authorScopes...)
			params := externalapi.BroadcastsListParams{PageSize: externalapi.NewOptInt32(100), Archived: externalapi.NewOptBool(tc.archived)}
			want := env.Unscoped.Broadcast.Query().Where(broadcast.WorkspaceID(fixtures.AcmeID), tc.state).IDsX(t.Context())

			list, err := c.BroadcastsList(t.Context(), params)

			require.NoError(t, err)
			ids := lo.Map(list.Items, func(b externalapi.BroadcastSummary, _ int) int64 { return testhelper.Key(b.ID) })
			assert.ElementsMatch(t, want, ids)
			assert.Contains(t, ids, tc.listed)
		})
	}
}

// An archived Broadcast keeps its report.
func TestExternalBroadcastReportOfAnArchivedBroadcast(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, authorScopes...)
	params := externalapi.EmailBroadcastsReportParams{BroadcastID: entityIDString(fixtures.BroadcastArchivedID)}

	report, err := c.EmailBroadcastsReport(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, int32(2), report.RecipientsTotal)
}

func TestExternalBroadcastIsUnarchived(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, authorScopes...)
	params := externalapi.EmailBroadcastsUnarchiveParams{BroadcastID: entityIDString(fixtures.BroadcastArchivedID)}

	restored, err := c.EmailBroadcastsUnarchive(t.Context(), params)

	require.NoError(t, err)
	assert.True(t, restored.Response.ArchivedAt.IsNull())
	stored := storedBroadcast(t, env, fixtures.BroadcastArchivedID)
	assert.Nil(t, stored.ArchivedAt)
}

// An archived draft is read-only until it is unarchived.
func TestExternalAnArchivedDraftBroadcastIsNotEdited(t *testing.T) {
	env := testhelper.Setup(t)
	c := rebuyBroadcasts(t, env)
	form := &externalapi.UpdateEmailBroadcastInput{Name: externalapi.NewOptName("Renamed")}
	params := externalapi.EmailBroadcastsUpdateParams{BroadcastID: entityIDString(fixtures.BroadcastRebuyArchivedDraftID), IfMatch: testhelper.ETag(1)}
	before := storedBroadcast(t, env, fixtures.BroadcastRebuyArchivedDraftID).String()

	// test writes: the refusal of the edit is under test
	_, err := testhelper.UpdateEmailBroadcast(t.Context(), c, form, params)

	testhelper.ExternalRefusal(t, err, http.StatusConflict)
	after := storedBroadcast(t, env, fixtures.BroadcastRebuyArchivedDraftID).String()
	assert.Equal(t, before, after)
}

func TestExternalAnArchivedDraftBroadcastGetsNoSegment(t *testing.T) {
	env := testhelper.Setup(t)
	c := rebuyBroadcasts(t, env)
	form := &externalapi.SetBroadcastSegmentInput{SegmentID: entityIDString(fixtures.SegmentRebuyBuyersID)}
	params := externalapi.EmailBroadcastsSetSegmentParams{BroadcastID: entityIDString(fixtures.BroadcastRebuyArchivedDraftID), IfMatch: testhelper.ETag(1)}
	before := storedBroadcast(t, env, fixtures.BroadcastRebuyArchivedDraftID).String()

	_, err := c.EmailBroadcastsSetSegment(t.Context(), form, params)

	testhelper.ExternalRefusal(t, err, http.StatusConflict)
	after := storedBroadcast(t, env, fixtures.BroadcastRebuyArchivedDraftID).String()
	assert.Equal(t, before, after)
}
