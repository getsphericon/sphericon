package site_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
)

func broadcastIDs(items []siteapi.SiteBroadcastSummary) []int64 {
	return lo.Map(items, func(b siteapi.SiteBroadcastSummary, _ int) int64 { return testhelper.Key(b.ID) })
}

// What is not in flight is archived, in the state it is in and with its figures.
func TestSiteBroadcastsArchive(t *testing.T) {
	for name, tc := range map[string]struct {
		id    int64
		state siteapi.BroadcastSendState
	}{
		"draft":  {fixtures.BroadcastDraftID, siteapi.BroadcastSendStateDraft},
		"failed": {fixtures.BroadcastFailedID, siteapi.BroadcastSendStateFailed},
		"sent":   {fixtures.BroadcastSentID, siteapi.BroadcastSendStateSent},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteBroadcastsArchiveParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(tc.id)}

			archived, err := john.SiteBroadcastsArchive(t.Context(), params)

			require.NoError(t, err)
			assert.False(t, archived.ArchivedAt.Null)
			assert.Equal(t, tc.state, archived.SendState)
		})
	}
}

// A scheduled and a sending Broadcast are work in flight.
func TestSiteBroadcastsArchiveRefusesWorkInFlight(t *testing.T) {
	for name, id := range map[string]int64{"scheduled": fixtures.BroadcastScheduledID, "sending": fixtures.BroadcastSendingID} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteBroadcastsArchiveParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(id)}

			_, err := john.SiteBroadcastsArchive(t.Context(), params)

			testhelper.SiteRefusal(t, err, http.StatusConflict)
		})
	}
}

func TestSiteBroadcastsUnarchive(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteBroadcastsUnarchiveParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastArchivedID)}

	restored, err := john.SiteBroadcastsUnarchive(t.Context(), params)

	require.NoError(t, err)
	assert.True(t, restored.ArchivedAt.Null)
	assert.Equal(t, siteapi.BroadcastSendStateSent, restored.SendState)
}

// The list shows the Broadcasts that are not archived, or the archived ones alone.
func TestSiteBroadcastsListSeparatesTheArchived(t *testing.T) {
	for name, tc := range map[string]struct {
		archived siteapi.OptBool
		shown    int64
		hidden   int64
	}{
		"default":  {siteapi.OptBool{}, fixtures.BroadcastDraftID, fixtures.BroadcastArchivedID},
		"archived": {siteapi.NewOptBool(true), fixtures.BroadcastArchivedID, fixtures.BroadcastDraftID},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteBroadcastsListParams{WorkspaceID: eid(fixtures.AcmeID), PageSize: siteapi.NewOptInt32(100), Archived: tc.archived}

			list, err := john.SiteBroadcastsList(t.Context(), params)

			require.NoError(t, err)
			ids := broadcastIDs(list.Items)
			assert.Contains(t, ids, tc.shown)
			assert.NotContains(t, ids, tc.hidden)
		})
	}
}

// archiveDraft archives Acme's draft, which no fixture holds archived.
func archiveDraft(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	// test writes: the archived draft is the input of the operations under test
	_, err := testhelper.Module[*broadcasts.Module](env).Archive(t.Context(), env.DB.Scoped(fixtures.AcmeID), fixtures.BroadcastDraftID)
	require.NoError(t, err)
}

// An archived draft is read-only until it is unarchived.
func TestSiteBroadcastsUpdateRefusesAnArchivedDraft(t *testing.T) {
	env := testhelper.Setup(t)
	archiveDraft(t, env)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastDraftID)}
	form := fakeBroadcastForm(gofakeit.New(1))

	_, err := john.SiteEmailBroadcastsUpdate(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusConflict)
}

func TestSiteBroadcastsScheduleRefusesAnArchivedDraft(t *testing.T) {
	env := testhelper.Setup(t)
	archiveDraft(t, env)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteBroadcastsScheduleParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastDraftID)}
	form := &siteapi.SiteScheduleBroadcastInput{
		Revision: siteapi.Revision(env.BroadcastRevision(t.Context(), t, fixtures.BroadcastDraftID)),
		Schedule: testhelper.SiteMoment(time.Now().Add(time.Hour)),
	}

	_, err := john.SiteBroadcastsSchedule(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusConflict)
}

func TestSiteBroadcastsSendRefusesAnArchivedDraft(t *testing.T) {
	env := testhelper.Setup(t)
	archiveDraft(t, env)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteBroadcastsSendParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastDraftID)}
	form := &siteapi.RevisionInput{Revision: siteapi.Revision(env.BroadcastRevision(t.Context(), t, fixtures.BroadcastDraftID))}

	_, err := john.SiteBroadcastsSend(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusConflict)
}

// Archive and unarchive are recorded in the Audit log with their actor.
func TestSiteBroadcastsArchiveIsAudited(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteBroadcastsArchiveParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastSentID)}

	_, err := john.SiteBroadcastsArchive(t.Context(), params)

	require.NoError(t, err)
	entries := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	require.Equal(t, []auditaction.Action{"broadcast.archive"}, lo.Map(entries, func(e *events.AuditEntry, _ int) auditaction.Action { return e.Action }))
	assert.Equal(t, events.ActorUser, entries[0].Actor.Kind)
	assert.Equal(t, "Python crash course is here", entries[0].TargetName)
}

func TestSiteBroadcastsUnarchiveIsAudited(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteBroadcastsUnarchiveParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastArchivedID)}

	_, err := john.SiteBroadcastsUnarchive(t.Context(), params)

	require.NoError(t, err)
	entries := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	require.Equal(t, []auditaction.Action{"broadcast.unarchive"}, lo.Map(entries, func(e *events.AuditEntry, _ int) auditaction.Action { return e.Action }))
	assert.Equal(t, events.ActorUser, entries[0].Actor.Kind)
}
