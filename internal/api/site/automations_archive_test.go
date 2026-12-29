package site_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/automationrun"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
)

func listAutomations(t *testing.T, c *siteapi.Client, archived bool) []int64 {
	t.Helper()
	var ids []int64
	for page := int32(1); ; page++ {
		res, err := c.SiteAutomationsList(t.Context(), siteapi.SiteAutomationsListParams{
			WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID),
			Page:        siteapi.NewOptInt32(page),
			PageSize:    siteapi.NewOptInt32(100),
			Archived:    siteapi.NewOptBool(archived),
		})
		require.NoError(t, err)
		ids = append(ids, lo.Map(res.Items, func(a siteapi.SiteAutomationResource, _ int) int64 { return testhelper.Key(a.ID) })...)
		if len(res.Items) < 100 {
			return ids
		}
	}
}

func archiveAutomation(c *siteapi.Client, id int64) (*siteapi.SiteAutomationResource, error) {
	// test writes: archiving through the site API is the operation under test: every caller asserts its result, its refusal, its audit entry or the state it leaves
	return c.SiteAutomationsArchive(context.Background(), siteapi.SiteAutomationsArchiveParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), AutomationID: testhelper.EID[siteapi.EntityID](id)})
}

// An Automation with active Enrollments is refused with 409 and their count; the Automation
// stays in the list. The Welcome series holds three active Enrollments in the fixtures: the two
// waiting runs and Alice's on its first step (the fence tests of internal/jobs race that one).
func TestSiteAutomationsArchiveRefusedWithActiveEnrollments(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	_, err := archiveAutomation(c, fixtures.AutomationWelcomeSeriesID)
	refused := testhelper.SiteRefusal(t, err, http.StatusConflict)
	usedBy := lo.Map(refused.UsedBy, func(u siteapi.SiteErrorUsedBy, _ int) siteapi.SiteErrorUsedBy {
		return siteapi.SiteErrorUsedBy{Kind: u.Kind, ID: u.ID}
	})
	require.Equal(t, []siteapi.SiteErrorUsedBy{{Kind: siteapi.SiteErrorUsedByKindEnrollment, ID: idStr(fixtures.AutomationWelcomeSeriesID)}}, usedBy)
	assert.Equal(t, fixtures.AutomationWelcomeSeriesName, refused.UsedBy[0].Name)
	assert.EqualValues(t, 3, refused.UsedBy[0].Count.Or(0))

	listed := listAutomations(t, c, false)
	assert.Contains(t, listed, int64(fixtures.AutomationWelcomeSeriesID))
}

// With no active Enrollment the Automation is archived: it leaves the default list, shows with
// archived=true, can still be opened, and comes back when unarchived.
func TestSiteAutomationsArchiveAndUnarchive(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	id := int64(fixtures.AutomationNotifySlackID) // its only Enrollment has failed

	out, err := archiveAutomation(c, id)
	require.NoError(t, err)
	archived := out
	assert.False(t, archived.ArchivedAt.IsNull())

	listed := listAutomations(t, c, false)
	assert.NotContains(t, listed, id)
	shown := listAutomations(t, c, true)
	assert.Contains(t, shown, id)
	assert.Contains(t, shown, int64(fixtures.AutomationArchivedID))
	assert.NotContains(t, shown, int64(fixtures.AutomationWelcomeSeriesID))

	_, err = c.SiteAutomationsGet(ctx, siteapi.SiteAutomationsGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), AutomationID: testhelper.EID[siteapi.EntityID](id)})
	require.NoError(t, err)

	back, err := c.SiteAutomationsUnarchive(ctx, siteapi.SiteAutomationsUnarchiveParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), AutomationID: testhelper.EID[siteapi.EntityID](id)})
	require.NoError(t, err)
	restored := back
	assert.True(t, restored.ArchivedAt.IsNull())
	relisted := listAutomations(t, c, false)
	assert.Contains(t, relisted, id)
}

// An archived Automation enrolls nobody: archiving deactivates it, so restoring it does not re-arm
// it either. Only Publish makes it enroll again.
func TestArchivedAutomationEnrollsNobody(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	acme := env.DB.Scoped(fixtures.AcmeID)
	id := int64(fixtures.AutomationHoldDemoID) // active, trigger hold_demo, no Enrollment

	evaluateHoldDemo := func() {
		t.Helper()
		// test writes: record the Event whose ability to enroll in each Automation state the test asserts.
		occurrence := testhelper.PublishedAutomationOccurrence(ctx, t, env, fixtures.AcmeID, automations.OnEventInput{
			ContactID: fixtures.ContactAliceID,
			Event:     automations.Event{Action: "hold_demo", OccurredAt: time.Now()},
		})
		// test writes: evaluate the trigger in the state the caller is testing.
		require.NoError(t, testhelper.Module[*automations.StepExecution](env).OnEvent(ctx, acme, occurrence))
	}

	_, err := archiveAutomation(c, id)
	require.NoError(t, err)
	evaluateHoldDemo()
	queued := env.JobsOf(t, automations.RunStepArgs{}.Kind())
	assert.Empty(t, queued, "an archived Automation starts no Enrollment")

	_, err = c.SiteAutomationsUnarchive(ctx, siteapi.SiteAutomationsUnarchiveParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), AutomationID: testhelper.EID[siteapi.EntityID](id)})
	require.NoError(t, err)
	evaluateHoldDemo()
	queued = env.JobsOf(t, automations.RunStepArgs{}.Kind())
	assert.Empty(t, queued, "the unarchived Automation is inactive")

	_, err = c.SiteAutomationsPublish(ctx, &siteapi.RevisionInput{Revision: siteapi.Revision(env.AutomationRevision(ctx, t, testhelper.Key(testhelper.EID[siteapi.EntityID](id))))}, siteapi.SiteAutomationsPublishParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), AutomationID: testhelper.EID[siteapi.EntityID](id)})
	require.NoError(t, err)
	evaluateHoldDemo()
	run, err := env.Unscoped.AutomationRun.Query().Where(automationrun.AutomationID(id), automationrun.ContactID(fixtures.ContactAliceID)).Only(ctx)
	require.NoError(t, err)
	queued = env.JobsOf(t, automations.RunStepArgs{}.Kind())
	runIDs := lo.Map(queued, func(args map[string]any, _ int) any { return args["run_id"] })
	assert.Equal(t, []any{float64(run.ID)}, runIDs, "the published Automation enrolls the Contact")
}

// An Automation is archived, never deleted (ADR 0100): one never published and one that has sent
// mail are both archived, and both stay readable by id.
func TestSiteAutomationsArchiveKeepsEveryAutomation(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()

	for _, id := range []int64{fixtures.AutomationWinBackID, fixtures.AutomationOnOpenID} {
		out, err := archiveAutomation(c, id)
		require.NoError(t, err)
		archived := out
		assert.False(t, archived.ArchivedAt.IsNull())

		_, err = c.SiteAutomationsGet(ctx, siteapi.SiteAutomationsGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), AutomationID: testhelper.EID[siteapi.EntityID](id)})
		require.NoError(t, err)
	}
	shown := listAutomations(t, c, true)
	assert.Contains(t, shown, int64(fixtures.AutomationWinBackID))
	assert.Contains(t, shown, int64(fixtures.AutomationOnOpenID))
}

// An archived Automation is read-only until it is unarchived (ADR 0100): an edit, Publish, Revert
// and Deactivate answer 409, and its name and draft stay as they were.
func TestSiteAnArchivedAutomationIsReadOnly(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	params := siteapi.SiteAutomationsGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), AutomationID: testhelper.EID[siteapi.EntityID](fixtures.AutomationArchivedID)}
	before, err := c.SiteAutomationsGet(ctx, params)
	require.NoError(t, err)

	_, edited := c.SiteAutomationsUpdate(ctx, &siteapi.SiteUpdateAutomationInput{Name: siteapi.NewOptName("Renamed")},
		siteapi.SiteAutomationsUpdateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), AutomationID: testhelper.EID[siteapi.EntityID](fixtures.AutomationArchivedID)})
	_, published := c.SiteAutomationsPublish(ctx, &siteapi.RevisionInput{Revision: siteapi.Revision(env.AutomationRevision(ctx, t, testhelper.Key(testhelper.EID[siteapi.EntityID](fixtures.AutomationArchivedID))))}, siteapi.SiteAutomationsPublishParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), AutomationID: testhelper.EID[siteapi.EntityID](fixtures.AutomationArchivedID)})
	_, reverted := c.SiteAutomationsRevert(ctx, siteapi.SiteAutomationsRevertParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), AutomationID: testhelper.EID[siteapi.EntityID](fixtures.AutomationArchivedID)})
	_, deactivated := c.SiteAutomationsDeactivate(ctx, siteapi.SiteAutomationsDeactivateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), AutomationID: testhelper.EID[siteapi.EntityID](fixtures.AutomationArchivedID)})
	after, err := c.SiteAutomationsGet(ctx, params)
	require.NoError(t, err)

	testhelper.SiteRefusal(t, edited, http.StatusConflict)
	testhelper.SiteRefusal(t, published, http.StatusConflict)
	testhelper.SiteRefusal(t, reverted, http.StatusConflict)
	testhelper.SiteRefusal(t, deactivated, http.StatusConflict)
	assert.Equal(t, before, after)
}

// Archive and Unarchive are recorded in the Audit log with their actor, by their own names.
func TestSiteAutomationsArchiveIsAudited(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	_, err := archiveAutomation(c, fixtures.AutomationNotifySlackID)
	require.NoError(t, err)
	_, err = c.SiteAutomationsUnarchive(t.Context(), siteapi.SiteAutomationsUnarchiveParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), AutomationID: testhelper.EID[siteapi.EntityID](fixtures.AutomationNotifySlackID)})
	require.NoError(t, err)

	entries := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	actions := lo.Map(entries, func(e *events.AuditEntry, _ int) auditaction.Action { return e.Action })
	assert.Equal(t, []auditaction.Action{"automation.archive", "automation.unarchive"}, actions)
	assert.Equal(t, events.ActorUser, entries[0].Actor.Kind)
	assert.Equal(t, "Notify Slack on signup", entries[0].TargetName)
}

// An archived Automation no Enrollment stands on is not live work: it no longer holds the default
// Integration. Fixture: Archiving, whose one Broadcast is sent.
func TestArchivedAutomationDoesNotUseTheDefaultIntegration(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.ArchivingOwnerEmail)
	archiving := env.DB.Scoped(fixtures.ArchivingID)
	del := func() error {
		return deleteIntegrationOf(t, c, testhelper.EID[siteapi.EntityID](fixtures.ArchivingID), fixtures.IntegrationArchivingDefaultID)
	}
	refused := testhelper.SiteRefusal(t, del(), http.StatusConflict)
	assert.Equal(t, map[siteapi.SiteErrorUsedByKind][]string{siteapi.SiteErrorUsedByKindAutomation: {fixtures.AutomationArchivingWelcomeName}}, usedBy(refused))

	// test writes: the archive is the transition under test, the Integration is refused before it and deleted after it
	require.NoError(t, archiving.Automation().Archive(t.Context(), fixtures.AutomationArchivingWelcomeID, time.Now()))

	assert.NoError(t, del())
}
