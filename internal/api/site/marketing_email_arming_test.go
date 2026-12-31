package site_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
)

func TestSchedulingMarketingEmailLocksTheTwoFactorRequirement(t *testing.T) {
	at := time.Now().UTC().Truncate(time.Second)
	env := requirementEnv(t, at)
	owner := env.SiteActor(t, fixtures.UnstatedConfirmingOwnerEmail)
	workspaceID := testhelper.EID[siteapi.EntityID](fixtures.UnstatedConfirmingID)
	before := workspaceOf(t, owner, workspaceID)
	require.True(t, before.SecondFactorRequiredAt.Null)

	// test writes: scheduling the fixture Broadcast is the operation that locks the policy
	scheduleConfirmingEmail(t, env, at)

	ws := workspaceOf(t, owner, workspaceID)
	assert.True(t, at.Equal(time.Time(ws.MarketingEmailArmedAt.Value)))
	assert.True(t, at.Equal(time.Time(ws.SecondFactorRequiredAt.Value)))
	assert.True(t, at.Add(7*24*time.Hour).Equal(time.Time(ws.SecondFactorRequirementGraceEndsAt.Value)))

	// test writes: unscheduling the Broadcast leaves the requirement permanently locked
	_, err := testhelper.Module[*broadcasts.Module](env).Unschedule(t.Context(),
		env.DB.Scoped(fixtures.UnstatedConfirmingID), fixtures.BroadcastUnstatedConfirmingDraftID)
	require.NoError(t, err)

	_, err = tryLiftRequirement(t, owner, workspaceID)
	testhelper.SiteRefusal(t, err, http.StatusConflict)

	assertMarketingArmingNoticeAndAudit(t, env, true)
}

func TestConcurrentMarketingArmingStartsOneGraceAndNotifiesOnce(t *testing.T) {
	at := time.Now().UTC().Truncate(time.Second)
	clock := testhelper.NewClock(at)
	env := testhelper.Setup(t, testhelper.Committed(), testhelper.WithClock(clock.Now))
	owner := env.SiteActor(t, fixtures.UnstatedConfirmingOwnerEmail)
	workspaceID := testhelper.EID[siteapi.EntityID](fixtures.UnstatedConfirmingID)
	before := workspaceOf(t, owner, workspaceID)
	require.True(t, before.SecondFactorRequiredAt.Null)
	_, err := stateConsent(t, owner, fixtures.UnstatedConfirmingID)
	require.NoError(t, err)

	s := env.Bus.Act(env.DB.Scoped(fixtures.UnstatedConfirmingID), events.SessionActor(fixtures.UnstatedConfirmingOwnerID, "Owner"))
	broadcastID := int64(fixtures.BroadcastUnstatedConfirmingDraftID)
	automationID := int64(fixtures.AutomationUnstatedConfirmingInactiveID)
	revision := env.BroadcastRevision(t.Context(), t, broadcastID)
	automationRevision := env.AutomationRevision(t.Context(), t, automationID)
	broadcastsModule := testhelper.Module[*broadcasts.Module](env)
	automationsModule := testhelper.Module[*automations.Module](env)
	results := env.QueueBehindWorkspaceLock(t, s,
		testhelper.Writer{Name: "send", Run: func() error {
			// test writes: Send races with Activate for the one arming
			_, err := broadcastsModule.Send(t.Context(), s, broadcastID, revision)
			return err
		}},
		testhelper.Writer{Name: "activate", Run: func() error {
			// test writes: Activate races with Send for the one arming
			_, err := automationsModule.Publish(t.Context(), s, automationID, automationRevision)
			return err
		}},
	)
	require.NoError(t, results["send"])
	require.NoError(t, results["activate"])

	after := workspaceOf(t, owner, workspaceID)
	assert.Equal(t, at, time.Time(after.SecondFactorRequiredAt.Value).UTC())
	assert.Equal(t, at.Add(7*24*time.Hour), time.Time(after.SecondFactorRequirementGraceEndsAt.Value).UTC())
	assert.True(t, clock.Now().Equal(time.Time(after.MarketingEmailArmedAt.Value)))
	assertMarketingArmingNoticeAndAudit(t, env, true)
}

func assertMarketingArmingNoticeAndAudit(t *testing.T, env *testhelper.TestEnv, wantDeadline bool) {
	t.Helper()
	var recipients []string
	messages := env.SystemMail.Messages()
	for i := range messages {
		notice := &messages[i]
		if notice.Subject != "Two-factor authentication is required for UnstatedConfirming" {
			continue
		}
		recipients = append(recipients, notice.To)
		assert.Contains(t, notice.Text, "marketing email")
		if wantDeadline {
			assert.Contains(t, notice.Text, "Your grace period ends")
		} else {
			assert.NotContains(t, notice.Text, "Your grace period ends")
		}
	}
	assert.Equal(t, []string{fixtures.UnstatedConfirmingOwnerEmail}, recipients)

	var targets []string
	for _, entry := range testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry) {
		if entry.WorkspaceID == fixtures.UnstatedConfirmingID && entry.Action == auditaction.WorkspaceMarketingEmailArmed {
			targets = append(targets, entry.TargetID)
		}
	}
	assert.Equal(t, []string{testhelper.ID(fixtures.UnstatedConfirmingID)}, targets)
}

// scheduleConfirmingEmail states the Workspace's consent and arms the fixture email Broadcast through
// the ordinary Site operations.
func scheduleConfirmingEmail(t *testing.T, env *testhelper.TestEnv, at time.Time) {
	t.Helper()
	owner := env.SiteActor(t, fixtures.UnstatedConfirmingOwnerEmail)
	id := int64(fixtures.BroadcastUnstatedConfirmingDraftID)
	_, err := stateConsent(t, owner, fixtures.UnstatedConfirmingID)
	require.NoError(t, err)
	// test writes: this schedules the fixture Broadcast to observe the arming policy and Audit
	_, err = owner.SiteBroadcastsSchedule(t.Context(), &siteapi.SiteScheduleBroadcastInput{
		Revision: siteapi.Revision(env.BroadcastRevision(t.Context(), t, id)),
		Schedule: testhelper.SiteMoment(at.Add(time.Hour)),
	}, siteapi.SiteBroadcastsScheduleParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.UnstatedConfirmingID), BroadcastID: idStr(id),
	})
	require.NoError(t, err)
}
