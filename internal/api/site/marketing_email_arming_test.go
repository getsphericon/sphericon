package site_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
)

// Arming marketing email locks the Two-factor requirement of a Workspace (ADR 0281). StatedConfirming armed
// none yet; Bouncegate armed it a day ago, and has a draft and a scheduled Broadcast.

// armingNotices are the notices of the Two-factor requirement an arming sends.
func armingNotices(env *testhelper.TestEnv) []messaging.EmailMessage {
	return lo.Filter(env.SystemMail.Messages(), func(m messaging.EmailMessage, _ int) bool {
		return lo.Contains([]string{
			"Two-factor authentication is required for " + fixtures.StatedConfirmingName,
			"Two-factor authentication is required for " + fixtures.BouncegateName,
		}, m.Subject)
	})
}

// armingTargets are the Workspaces the queued Audit entries of an arming name.
func armingTargets(t *testing.T, env *testhelper.TestEnv) []string {
	t.Helper()
	entries := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	return lo.FilterMap(entries, func(e *events.AuditEntry, _ int) (string, bool) {
		return e.TargetID, e.Action == auditaction.WorkspaceMarketingEmailArmed
	})
}

// The first arming requires the second factor from that moment, and tells each Member when their grace of
// seven days ends.
func TestArmingABroadcastLocksTheTwoFactorRequirement(t *testing.T) {
	for name, arm := range map[string]func(context.Context, *siteapi.Client, time.Time) error{
		"scheduled": func(ctx context.Context, owner *siteapi.Client, at time.Time) error {
			params := siteapi.SiteBroadcastsScheduleParams{WorkspaceID: eid(fixtures.StatedConfirmingID), BroadcastID: eid(fixtures.BroadcastStatedConfirmingDraftID)}
			form := &siteapi.SiteScheduleBroadcastInput{Revision: 1, Schedule: testhelper.SiteMoment(at.Add(time.Hour))}
			_, err := owner.SiteBroadcastsSchedule(ctx, form, params)
			return err
		},
		"sent": func(ctx context.Context, owner *siteapi.Client, _ time.Time) error {
			params := siteapi.SiteBroadcastsSendParams{WorkspaceID: eid(fixtures.StatedConfirmingID), BroadcastID: eid(fixtures.BroadcastStatedConfirmingDraftID)}
			_, err := owner.SiteBroadcastsSend(ctx, &siteapi.RevisionInput{Revision: 1}, params)
			return err
		},
	} {
		t.Run(name, func(t *testing.T) {
			at := time.Now().UTC().Truncate(time.Second)
			env := requirementEnv(t, at)
			owner := env.SiteActor(t, fixtures.StatedConfirmingOwnerEmail)

			err := arm(t.Context(), owner, at)

			require.NoError(t, err)
			workspace, err := env.DB.Workspace.Get(t.Context(), fixtures.StatedConfirmingID)
			require.NoError(t, err)
			armedAt, requiredAt := workspace.MarketingEmailArmedAt.UTC(), workspace.SecondFactorRequiredAt.UTC()
			assert.Equal(t, at, armedAt)
			assert.Equal(t, at, requiredAt)
			notices := armingNotices(env)
			recipients := testhelper.MailRecipients(notices)
			require.Equal(t, []string{fixtures.StatedConfirmingOwnerEmail}, recipients)
			assert.Contains(t, notices[0].Text, "marketing email")
			assert.Contains(t, notices[0].Text, "Your grace period ends")
			assert.Contains(t, notices[0].Text, at.Add(7*24*time.Hour).Format("2006-01-02 15:04 MST"))
			targets := armingTargets(t, env)
			assert.Equal(t, []string{testhelper.ID(fixtures.StatedConfirmingID)}, targets)
		})
	}
}

// Publishing an Automation that emails arms it too, whether its draft goes live or its live version is activated.
func TestPublishingAnAutomationThatEmailsLocksTheTwoFactorRequirement(t *testing.T) {
	for name, id := range map[string]int64{
		"a draft":                  fixtures.AutomationStatedConfirmingWinBackID,
		"an inactive live version": fixtures.AutomationStatedConfirmingInactiveID,
	} {
		t.Run(name, func(t *testing.T) {
			at := time.Now().UTC().Truncate(time.Second)
			env := requirementEnv(t, at)
			owner := env.SiteActor(t, fixtures.StatedConfirmingOwnerEmail)
			params := siteapi.SiteAutomationsPublishParams{WorkspaceID: eid(fixtures.StatedConfirmingID), AutomationID: eid(id)}
			form := &siteapi.RevisionInput{Revision: 1}

			_, err := owner.SiteAutomationsPublish(t.Context(), form, params)

			require.NoError(t, err)
			workspace, err := env.DB.Workspace.Get(t.Context(), fixtures.StatedConfirmingID)
			require.NoError(t, err)
			armedAt, requiredAt := workspace.MarketingEmailArmedAt.UTC(), workspace.SecondFactorRequiredAt.UTC()
			assert.Equal(t, at, armedAt)
			assert.Equal(t, at, requiredAt)
			recipients := testhelper.MailRecipients(armingNotices(env))
			assert.Equal(t, []string{fixtures.StatedConfirmingOwnerEmail}, recipients)
			targets := armingTargets(t, env)
			assert.Equal(t, []string{testhelper.ID(fixtures.StatedConfirmingID)}, targets)
		})
	}
}

// A second arming finds the Workspace armed: it starts no other grace, notifies no one and records none.
func TestASecondMarketingArmingStartsNoOtherGraceAndNotifiesNoOne(t *testing.T) {
	env := testhelper.Setup(t)
	fern := env.SiteActor(t, fixtures.ForktonOwnerFernEmail)
	params := siteapi.SiteBroadcastsSendParams{WorkspaceID: eid(fixtures.BouncegateID), BroadcastID: eid(fixtures.BroadcastBouncegateDraftID)}

	_, err := fern.SiteBroadcastsSend(t.Context(), &siteapi.RevisionInput{Revision: 1}, params)

	require.NoError(t, err)
	assertBouncegateArmedADayAgo(t, env)
	notices, targets := armingNotices(env), armingTargets(t, env)
	assert.Empty(t, notices)
	assert.Empty(t, targets)
}

// assertBouncegateArmedADayAgo asserts that the arming and the requirement of Bouncegate are as the fixtures
// have them.
func assertBouncegateArmedADayAgo(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	workspace, err := env.DB.Workspace.Get(t.Context(), fixtures.BouncegateID)
	require.NoError(t, err)
	dayAgo := env.FixturesNow().Add(-24 * time.Hour)
	assert.WithinDuration(t, dayAgo, *workspace.MarketingEmailArmedAt, time.Second)
	assert.WithinDuration(t, dayAgo, *workspace.SecondFactorRequiredAt, time.Second)
}

// Taking the schedule of a Broadcast back disarms nothing: the requirement stays locked.
func TestUnschedulingMarketingEmailKeepsTheTwoFactorRequirementLocked(t *testing.T) {
	env := testhelper.Setup(t)
	fern := env.SiteActor(t, fixtures.ForktonOwnerFernEmail)
	params := siteapi.SiteBroadcastsUnscheduleParams{WorkspaceID: eid(fixtures.BouncegateID), BroadcastID: eid(fixtures.BroadcastBouncegateScheduledID)}

	unscheduled, err := fern.SiteBroadcastsUnschedule(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.BroadcastSendStateDraft, unscheduled.SendState)
	assertBouncegateArmedADayAgo(t, env)
}

// The requirement an arming locked is nobody's to lift.
func TestTheTwoFactorRequirementOfAnArmedWorkspaceIsNotLifted(t *testing.T) {
	env := testhelper.Setup(t)
	fern := env.SiteActor(t, fixtures.ForktonOwnerFernEmail)
	params := siteapi.SiteWorkspacesLiftSecondFactorRequirementParams{WorkspaceID: eid(fixtures.BouncegateID)}

	_, err := fern.SiteWorkspacesLiftSecondFactorRequirement(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusConflict)
	assertBouncegateArmedADayAgo(t, env)
}

// scheduleConfirmingEmail arms the fixture email Broadcast of StatedConfirming through the ordinary Site
// operation.
func scheduleConfirmingEmail(t *testing.T, env *testhelper.TestEnv, at time.Time) {
	t.Helper()
	owner := env.SiteActor(t, fixtures.StatedConfirmingOwnerEmail)
	// test writes: this schedules the fixture Broadcast to observe the arming policy and Audit
	_, err := owner.SiteBroadcastsSchedule(t.Context(), &siteapi.SiteScheduleBroadcastInput{Revision: 1, Schedule: testhelper.SiteMoment(at.Add(time.Hour))},
		siteapi.SiteBroadcastsScheduleParams{WorkspaceID: eid(fixtures.StatedConfirmingID), BroadcastID: eid(fixtures.BroadcastStatedConfirmingDraftID)})
	require.NoError(t, err)
}
