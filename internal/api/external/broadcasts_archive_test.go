package external_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func listedBroadcastIDs(t *testing.T, c *externalapi.Client, archived bool) []externalapi.EntityID {
	t.Helper()
	list, err := c.BroadcastsList(t.Context(), externalapi.BroadcastsListParams{
		PageSize: externalapi.NewOptInt32(100),
		Archived: externalapi.NewOptBool(archived),
	})
	require.NoError(t, err)
	return lo.Map(list.Items, func(b externalapi.BroadcastSummary, _ int) externalapi.EntityID { return b.ID })
}

// A sent broadcast is archived and restored through /api; the list hides it by default and
// shows it with archived=true. A draft is archived too; a scheduled one is refused with 409.
func TestExternalBroadcastsArchiveAndRestore(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, authorScopes...)
	ctx := t.Context()

	archived, err := c.EmailBroadcastsArchive(ctx, externalapi.EmailBroadcastsArchiveParams{BroadcastID: sentBroadcast})
	require.NoError(t, err)
	assert.False(t, archived.Response.ArchivedAt.IsNull())

	live := listedBroadcastIDs(t, c, false)
	assert.NotContains(t, live, sentBroadcast)
	archivedIDs := listedBroadcastIDs(t, c, true)
	assert.Contains(t, archivedIDs, sentBroadcast)

	sr, err := c.EmailBroadcastsReport(ctx, externalapi.EmailBroadcastsReportParams{BroadcastID: sentBroadcast})
	require.NoError(t, err)
	assert.EqualValues(t, 11, sr.RecipientsTotal)

	restored, err := c.EmailBroadcastsUnarchive(ctx, externalapi.EmailBroadcastsUnarchiveParams{BroadcastID: sentBroadcast})
	require.NoError(t, err)
	assert.True(t, restored.Response.ArchivedAt.IsNull())
	relisted := listedBroadcastIDs(t, c, false)
	assert.Contains(t, relisted, sentBroadcast)

	_, err = c.EmailBroadcastsArchive(ctx, externalapi.EmailBroadcastsArchiveParams{BroadcastID: draftBroadcast})
	require.NoError(t, err)
	_, err = c.EmailBroadcastsArchive(ctx, externalapi.EmailBroadcastsArchiveParams{BroadcastID: schedBroadcast})
	testhelper.ExternalRefusal(t, err, http.StatusConflict)
}

// A write that answers a broadcast answers its new Revision as the ETag, the one a read of it then
// answers, so the next conditional write names it without a read in between (ADR 0222).
func TestExternalBroadcastWritesAnswerTheirNewRevisionAsTheETag(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, authorScopes...)
	ctx := t.Context()

	archived, err := c.EmailBroadcastsArchive(ctx, externalapi.EmailBroadcastsArchiveParams{BroadcastID: draftBroadcast})
	require.NoError(t, err)
	read, err := c.EmailBroadcastsGet(ctx, externalapi.EmailBroadcastsGetParams{BroadcastID: draftBroadcast})
	require.NoError(t, err)

	assert.Equal(t, read.ETag, archived.ETag)
}

// An archived draft is read-only through /api until it is unarchived: an edit and a change of
// its Segment answer 409.
func TestExternalAnArchivedDraftBroadcastIsReadOnly(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, authorScopes...)
	ctx := t.Context()
	_, err := c.EmailBroadcastsArchive(ctx, externalapi.EmailBroadcastsArchiveParams{BroadcastID: draftBroadcast})
	require.NoError(t, err)

	// test writes: the update over /api is the operation under test: an archived Broadcast refuses the edit
	_, err = testhelper.UpdateEmailBroadcast(ctx, c, &externalapi.UpdateEmailBroadcastInput{Name: externalapi.NewOptName("Renamed")},
		externalapi.EmailBroadcastsUpdateParams{IfMatch: testhelper.ETag(int64(externalapi.Revision(env.BroadcastRevision(ctx, t, testhelper.Key(draftBroadcast))))), BroadcastID: draftBroadcast})
	testhelper.ExternalRefusal(t, err, http.StatusConflict)

	_, err = c.EmailBroadcastsSetSegment(ctx, &externalapi.SetBroadcastSegmentInput{SegmentID: entityIDString(fixtures.SegmentAllContactsAcmeID)},
		externalapi.EmailBroadcastsSetSegmentParams{IfMatch: testhelper.ETag(int64(externalapi.Revision(env.BroadcastRevision(ctx, t, testhelper.Key(draftBroadcast))))), BroadcastID: draftBroadcast})
	testhelper.ExternalRefusal(t, err, http.StatusConflict)
}

func TestExternalBroadcastsArchiveNeedsTheWriteScope(t *testing.T) {
	env := testhelper.Setup(t)
	readOnly := env.ExternalScoped(t, apitokens.ScopeBroadcastsRead)
	ctx := t.Context()
	id := entityIDString(fixtures.BroadcastSentID)

	_, err := readOnly.EmailBroadcastsArchive(ctx, externalapi.EmailBroadcastsArchiveParams{BroadcastID: id})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	_, err = readOnly.EmailBroadcastsUnarchive(ctx, externalapi.EmailBroadcastsUnarchiveParams{BroadcastID: id})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
}
