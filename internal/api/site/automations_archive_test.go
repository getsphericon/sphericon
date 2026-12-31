package site_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/ent/automationversion"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/definitionstate"
)

func archiveAutomation(c *siteapi.Client, id int64) (*siteapi.SiteAutomationResource, error) {
	// test writes: archiving through the site API is the operation under test: every caller asserts its result, its refusal, its audit entry or the state it leaves
	return c.SiteAutomationsArchive(context.Background(), siteapi.SiteAutomationsArchiveParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), AutomationID: testhelper.EID[siteapi.EntityID](id)})
}

// An Automation with active Enrollments is refused with 409 and their count. The Welcome series holds
// three active Enrollments in the fixtures: the two waiting runs and Alice's on its first step.
func TestSiteAutomationsArchiveRefusedWithActiveEnrollments(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteAutomationsArchiveParams{WorkspaceID: eid(fixtures.AcmeID), AutomationID: eid(fixtures.AutomationWelcomeSeriesID)}

	_, err := john.SiteAutomationsArchive(t.Context(), params)

	refused := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Equal(t, []siteapi.SiteErrorUsedBy{{
		Kind: siteapi.SiteErrorUsedByKindEnrollment, ID: eid(fixtures.AutomationWelcomeSeriesID),
		Name: fixtures.AutomationWelcomeSeriesName, Count: siteapi.NewOptInt32(3),
	}}, refused.UsedBy)
	kept := env.Unscoped.Automation.GetX(t.Context(), fixtures.AutomationWelcomeSeriesID)
	assert.Empty(t, kept.ArchivedAt)
}

// An Automation is archived, never deleted (ADR 0100), whether it was ever published or has sent mail,
// and archiving deactivates it. The Slack one's only Enrollment has failed.
func TestSiteAutomationsArchive(t *testing.T) {
	for name, id := range map[string]int64{
		"active with no Enrollment": fixtures.AutomationHoldDemoID,
		"failed Enrollment":         fixtures.AutomationNotifySlackID,
		"never published":           fixtures.AutomationWinBackID,
		"has sent mail":             fixtures.AutomationOnOpenID,
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteAutomationsArchiveParams{WorkspaceID: eid(fixtures.AcmeID), AutomationID: eid(id)}

			archived, err := john.SiteAutomationsArchive(t.Context(), params)

			require.NoError(t, err)
			assert.False(t, archived.ArchivedAt.Null)
			assert.Equal(t, siteapi.AutomationActivityStateInactive, archived.ActivityState)
		})
	}
}

// An unarchived Automation is inactive: only Publish makes it enroll again.
func TestSiteAutomationsUnarchive(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteAutomationsUnarchiveParams{WorkspaceID: eid(fixtures.AcmeID), AutomationID: eid(fixtures.AutomationArchivedID)}

	restored, err := john.SiteAutomationsUnarchive(t.Context(), params)

	require.NoError(t, err)
	assert.True(t, restored.ArchivedAt.Null)
	assert.Equal(t, siteapi.AutomationActivityStateInactive, restored.ActivityState)
}

// An archived Automation can still be opened by its id.
func TestSiteAutomationsGetReadsAnArchivedOne(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteAutomationsGetParams{WorkspaceID: eid(fixtures.AcmeID), AutomationID: eid(fixtures.AutomationArchivedID)}

	archived, err := john.SiteAutomationsGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, eid(fixtures.AutomationArchivedID), archived.ID)
	assert.False(t, archived.ArchivedAt.Null)
}

// The list shows the Automations that are not archived, or the archived ones alone.
func TestSiteAutomationsListSeparatesTheArchived(t *testing.T) {
	for name, tc := range map[string]struct {
		archived siteapi.OptBool
		want     []siteapi.EntityID
	}{
		"default":  {siteapi.OptBool{}, []siteapi.EntityID{eid(fixtures.AutomationDuffDraftID), eid(fixtures.AutomationDuffActiveID), eid(fixtures.AutomationDuffInactiveID)}},
		"archived": {siteapi.NewOptBool(true), []siteapi.EntityID{eid(fixtures.AutomationDuffArchivedID)}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			dan := env.SiteActor(t, fixtures.DuffOwnerDanEmail)
			params := siteapi.SiteAutomationsListParams{WorkspaceID: eid(fixtures.DuffID), Archived: tc.archived}

			list, err := dan.SiteAutomationsList(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, tc.want, automationIDs(list.Items))
		})
	}
}

// An archived Automation enrolls nobody on its Trigger's Event, whatever activity it was archived with.
func TestArchivedAutomationEnrollsNobody(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	// test writes: the Event is part of the rule under test: its record is what the evaluation then reads, and it must enroll nobody
	occurrence := testhelper.PublishedAutomationOccurrence(ctx, t, env, fixtures.AcmeID, automations.OnEventInput{
		ContactID: fixtures.ContactAliceID,
		Event:     automations.Event{Action: "job_archived", OccurredAt: time.Now()},
	})

	// test writes: the Event's evaluation is the operation under test: it enrolls nobody in the archived Automation
	err := testhelper.Module[*automations.StepExecution](env).OnEvent(ctx, env.DB.Scoped(fixtures.AcmeID), occurrence)

	require.NoError(t, err)
	enrollments := env.Unscoped.AutomationRun.Query().Where(automationrun.AutomationID(fixtures.AutomationJobsArchivedID)).IDsX(ctx)
	assert.Empty(t, enrollments)
}

// An archived Automation is read-only until it is unarchived (ADR 0100): an edit is refused, and its
// name and draft stay as they were.
func TestSiteAutomationsUpdateRefusesAnArchivedOne(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteAutomationsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), AutomationID: eid(fixtures.AutomationArchivedID)}
	form := fakeAutomationForm(gofakeit.New(1))

	_, err := john.SiteAutomationsUpdate(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusConflict)
	kept := env.Unscoped.Automation.GetX(t.Context(), fixtures.AutomationArchivedID)
	assert.Equal(t, fixtures.AutomationArchivedName, kept.Name)
	assert.Empty(t, kept.PublicName)
	versions := env.Unscoped.AutomationVersion.Query().Where(automationversion.AutomationID(fixtures.AutomationArchivedID)).AllX(t.Context())
	require.Equal(t, []string{"referral_nudge"}, lo.Map(versions, func(v *ent.AutomationVersion, _ int) string { return v.TriggerAction }))
	steps := testhelper.Document(t, versions[0].Steps)
	assert.JSONEq(t, `{"id":"09ac617a-95f5-536a-b025-6ed4a06c41a2","steps":[{"id":"32abca1c-072b-5c15-ac28-d6b3a8113edf","type":"wait","seconds":3600}]}`, steps)
}

func TestSiteAutomationsTransitionsRefuseAnArchivedOne(t *testing.T) {
	workspaceID, automationID := eid(fixtures.AcmeID), eid(fixtures.AutomationArchivedID)
	for name, send := range map[string]func(ctx context.Context, john *siteapi.Client) error{
		"publish": func(ctx context.Context, john *siteapi.Client) error {
			_, err := john.SiteAutomationsPublish(ctx, &siteapi.RevisionInput{Revision: 1}, siteapi.SiteAutomationsPublishParams{WorkspaceID: workspaceID, AutomationID: automationID})
			return err
		},
		"revert": func(ctx context.Context, john *siteapi.Client) error {
			_, err := john.SiteAutomationsRevert(ctx, siteapi.SiteAutomationsRevertParams{WorkspaceID: workspaceID, AutomationID: automationID})
			return err
		},
		"deactivate": func(ctx context.Context, john *siteapi.Client) error {
			_, err := john.SiteAutomationsDeactivate(ctx, siteapi.SiteAutomationsDeactivateParams{WorkspaceID: workspaceID, AutomationID: automationID})
			return err
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)

			err := send(t.Context(), john)

			testhelper.SiteRefusal(t, err, http.StatusConflict)
			draft := env.Unscoped.AutomationVersion.GetX(t.Context(), fixtures.AutomationArchivedVersionID)
			assert.Equal(t, definitionstate.PublicationStateDraft, draft.PublicationState)
		})
	}
}

// Archive and unarchive are recorded in the Audit log with their actor, by their own names.
func TestSiteAutomationsArchiveIsAudited(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteAutomationsArchiveParams{WorkspaceID: eid(fixtures.AcmeID), AutomationID: eid(fixtures.AutomationNotifySlackID)}

	_, err := john.SiteAutomationsArchive(t.Context(), params)

	require.NoError(t, err)
	entries := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	require.Equal(t, []auditaction.Action{"automation.archive"}, lo.Map(entries, func(e *events.AuditEntry, _ int) auditaction.Action { return e.Action }))
	assert.Equal(t, events.ActorUser, entries[0].Actor.Kind)
	assert.Equal(t, "Notify Slack on signup", entries[0].TargetName)
}

func TestSiteAutomationsUnarchiveIsAudited(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteAutomationsUnarchiveParams{WorkspaceID: eid(fixtures.AcmeID), AutomationID: eid(fixtures.AutomationArchivedID)}

	_, err := john.SiteAutomationsUnarchive(t.Context(), params)

	require.NoError(t, err)
	entries := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	require.Equal(t, []auditaction.Action{"automation.unarchive"}, lo.Map(entries, func(e *events.AuditEntry, _ int) auditaction.Action { return e.Action }))
	assert.Equal(t, events.ActorUser, entries[0].Actor.Kind)
}

// An archived Automation no Enrollment stands on is not live work: it does not hold the default
// Integration. Fixture: Archiving, whose Automation is archived and whose one Broadcast is sent.
func TestArchivedAutomationDoesNotUseTheDefaultIntegration(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.ArchivingOwnerEmail)
	params := siteapi.SiteIntegrationsDeleteParams{WorkspaceID: eid(fixtures.ArchivingID), IntegrationID: eid(fixtures.IntegrationArchivingDefaultID)}

	err := owner.SiteIntegrationsDelete(t.Context(), params)

	require.NoError(t, err)
	deleted := env.Unscoped.Integration.GetX(t.Context(), fixtures.IntegrationArchivingDefaultID)
	assert.NotEmpty(t, deleted.DiscardedAt)
}
