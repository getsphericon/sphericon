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
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
)

// No Broadcast holds its Segment from an archive (ADR 0099, ADR 0100): a draft is not Live use, a
// scheduled Broadcast sends from the version it pinned (ADR 0316), and a failed one is history.
func TestSiteSegmentsArchive(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)

	for name, segmentID := range map[string]int64{
		"a Segment a draft names":               fixtures.SegmentProPlanID,
		"a Segment a scheduled Broadcast names": fixtures.SegmentRenewalAudienceID,
		"a Segment a failed Broadcast names":    fixtures.SegmentRetiredID,
	} {
		t.Run(name, func(t *testing.T) {
			params := siteapi.SiteSegmentsArchiveParams{WorkspaceID: eid(fixtures.AcmeID), SegmentID: eid(segmentID)}

			archived, err := john.SiteSegmentsArchive(t.Context(), params)

			require.NoError(t, err)
			assert.False(t, archived.ArchivedAt.Null)
		})
	}
}

func TestSiteSegmentsUnarchive(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteSegmentsUnarchiveParams{WorkspaceID: eid(fixtures.AcmeID), SegmentID: eid(fixtures.SegmentArchivedID)}

	restored, err := john.SiteSegmentsUnarchive(t.Context(), params)

	require.NoError(t, err)
	assert.True(t, restored.ArchivedAt.Null)
}

// A draft whose Segment is archived is not scheduled: the refusal names the Segment, and the draft
// stays a draft (ADR 0099, ADR 0100).
func TestSiteDraftOfAnArchivedSegmentIsNotScheduled(t *testing.T) {
	env := testhelper.Setup(t)
	sam := env.SiteActor(t, fixtures.SegStatesOwnerEmail)
	params := siteapi.SiteBroadcastsScheduleParams{WorkspaceID: eid(fixtures.SegStatesID), BroadcastID: eid(fixtures.BroadcastStatesDraftOfArchivedID)}
	form := &siteapi.SiteScheduleBroadcastInput{Revision: 1, Schedule: testhelper.SiteMoment(time.Now().Add(time.Hour))}

	_, err := sam.SiteBroadcastsSchedule(t.Context(), form, params)

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	message := testhelper.SiteMessage(refused)
	assert.Contains(t, message, fixtures.SegmentStatesArchivedName)
	draft := env.Unscoped.Broadcast.GetX(t.Context(), fixtures.BroadcastStatesDraftOfArchivedID)
	assert.Equal(t, sendstate.Draft, draft.SendState)
}

// An archived Segment is read-only until it is unarchived (ADR 0100): an edit changes nothing.
func TestSiteArchivedSegmentIsReadOnly(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteSegmentsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), SegmentID: eid(fixtures.SegmentArchivedID)}
	form := fakeSegmentForm(t, gofakeit.New(1))
	form.Condition = siteapi.NewOptSegmentConditionInput(testhelper.ConditionInput[siteapi.SegmentConditionInput](t, taggedVip))

	_, err := john.SiteSegmentsUpdate(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusConflict)
	kept := env.Unscoped.Segment.GetX(t.Context(), fixtures.SegmentArchivedID)
	condition := testhelper.Document(t, kept.Condition)
	assert.Equal(t, fixtures.SegmentArchivedName, kept.Name)
	assert.JSONEq(t, everyContact, condition)
}

// A sent Broadcast's report still names the Segment it was sent to, which has been archived since.
func TestSiteSentBroadcastStillNamesItsArchivedSegment(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteBroadcastsGetParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastArchivedID)}

	sent, err := john.SiteBroadcastsGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, eid(fixtures.SegmentArchivedID), sent.Segment.Value.ID)
}

// A scheduled Broadcast stays scheduled when its Segment is archived, and names the version it goes on
// sending from (ADR 0316).
func TestSiteScheduledBroadcastKeepsItsArchivedSegmentsVersion(t *testing.T) {
	env := testhelper.Setup(t)
	sam := env.SiteActor(t, fixtures.SegStatesOwnerEmail)
	params := siteapi.SiteBroadcastsGetParams{WorkspaceID: eid(fixtures.SegStatesID), BroadcastID: eid(fixtures.BroadcastStatesScheduledToArchivedID)}

	scheduled, err := sam.SiteBroadcastsGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.BroadcastSendStateScheduled, scheduled.SendState)
	assert.Equal(t, eid(fixtures.SegmentStatesArchivedID), scheduled.Segment.Value.ID)
	assert.Equal(t, siteapi.NewNilVersionNumber(1), scheduled.SegmentVersion)
}

// A failed Broadcast keeps its reference to a Segment archived after it.
func TestSiteFailedBroadcastStillNamesItsArchivedSegment(t *testing.T) {
	env := testhelper.Setup(t)
	sam := env.SiteActor(t, fixtures.SegStatesOwnerEmail)
	params := siteapi.SiteBroadcastsGetParams{WorkspaceID: eid(fixtures.SegStatesID), BroadcastID: eid(fixtures.BroadcastStatesFailedToArchivedID)}

	failed, err := sam.SiteBroadcastsGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, eid(fixtures.SegmentStatesArchivedID), failed.Segment.Value.ID)
}

// The list leaves the archived Segments out, and shows them alone on request.
func TestSiteSegmentsListShowsTheArchiveApart(t *testing.T) {
	env := testhelper.Setup(t)
	sam := env.SiteActor(t, fixtures.SegStatesOwnerEmail)

	for name, tc := range map[string]struct {
		archived siteapi.OptBool
		names    []string
	}{
		"by default": {names: []string{
			"Written by three", "Sort probe Bravo", "Sort probe Alpha", "Sort probe Charlie",
			"Clicked the promo", "Clicked the old promo", "Became a trial", "Changed plan",
		}},
		"the archived": {archived: siteapi.NewOptBool(true), names: []string{fixtures.SegmentStatesArchivedName}},
	} {
		t.Run(name, func(t *testing.T) {
			params := siteapi.SiteSegmentsListParams{WorkspaceID: eid(fixtures.SegStatesID), Archived: tc.archived}

			page, err := sam.SiteSegmentsList(t.Context(), params)

			require.NoError(t, err)
			names := lo.Map(page.Items, func(s siteapi.SiteSegmentListItem, _ int) string { return s.Name })
			assert.Equal(t, tc.names, names)
		})
	}
}

func TestSiteArchivedSegmentCanStillBeOpened(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteSegmentsGetParams{WorkspaceID: eid(fixtures.AcmeID), SegmentID: eid(fixtures.SegmentArchivedID)}

	archived, err := john.SiteSegmentsGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, fixtures.SegmentArchivedName, archived.Name)
	assert.False(t, archived.ArchivedAt.Null)
}

// An archive does not hold the name: a new Segment may take an archived one's name.
func TestSiteSegmentNameIsFreeAfterArchive(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteSegmentsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeNewSegmentForm(t, gofakeit.New(1))
	form.Name = fixtures.SegmentArchivedName

	created, err := john.SiteSegmentsCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, fixtures.SegmentArchivedName, created.Name)
}

// Archive and Unarchive are recorded in the Audit log with their actor, as the owner names them
// (ADR 0100).
func TestSiteSegmentArchiveIsAudited(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteSegmentsArchiveParams{WorkspaceID: eid(fixtures.AcmeID), SegmentID: eid(fixtures.SegmentRetiredID)}

	_, err := john.SiteSegmentsArchive(t.Context(), params)

	require.NoError(t, err)
	entries := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	actions := lo.Map(entries, func(e *events.AuditEntry, _ int) auditaction.Action { return e.Action })
	require.Equal(t, []auditaction.Action{"segment.archive"}, actions)
	assert.Equal(t, events.ActorUser, entries[0].Actor.Kind)
	assert.Equal(t, fixtures.OwnerJohnName, entries[0].Actor.Name)
	assert.Equal(t, fixtures.SegmentRetiredName, entries[0].TargetName)
}

func TestSiteSegmentUnarchiveIsAudited(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteSegmentsUnarchiveParams{WorkspaceID: eid(fixtures.AcmeID), SegmentID: eid(fixtures.SegmentArchivedID)}

	_, err := john.SiteSegmentsUnarchive(t.Context(), params)

	require.NoError(t, err)
	entries := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	actions := lo.Map(entries, func(e *events.AuditEntry, _ int) auditaction.Action { return e.Action })
	require.Equal(t, []auditaction.Action{"segment.unarchive"}, actions)
	assert.Equal(t, fixtures.OwnerJohnName, entries[0].Actor.Name)
	assert.Equal(t, fixtures.SegmentArchivedName, entries[0].TargetName)
}
