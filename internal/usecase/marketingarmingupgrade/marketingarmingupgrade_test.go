package marketingarmingupgrade_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/marketingarmingupgrade"
)

func TestMarketingEmailUpgradeLocksCompletedBroadcastWorkspaceOnce(t *testing.T) {
	at := time.Date(2026, time.December, 16, 15, 0, 0, 0, time.UTC)
	clock := testhelper.NewClock(at)
	env := testhelper.Setup(t, testhelper.WithMode(config.ModeSaaS), testhelper.WithClock(clock.Now))
	owner := env.SiteActor(t, fixtures.SqWithdrawOwnerEmail)
	id := testhelper.EID[siteapi.EntityId](fixtures.SqWithdrawID)
	before := workspaceOf(t, owner, id)
	require.True(t, before.SecondFactorRequiredAt.Null)

	upgrade := testhelper.Module[*marketingarmingupgrade.UseCase](env)
	// test writes: the upgrade applies the lock for the archived, sent Broadcast
	require.NoError(t, upgrade.Apply(t.Context()))
	clock.Advance(time.Hour)
	// test writes: retrying the upgrade must leave the requirement and its side effects intact
	require.NoError(t, upgrade.Apply(t.Context()))

	ws := workspaceOf(t, owner, id)
	assert.Equal(t, at, time.Time(ws.MarketingEmailArmedAt.Value).UTC())
	assert.Equal(t, at, time.Time(ws.SecondFactorRequiredAt.Value).UTC())
	assert.Equal(t, time.Date(2026, time.December, 23, 15, 0, 0, 0, time.UTC), time.Time(ws.SecondFactorRequirementGraceEndsAt.Value).UTC())
	// test writes: lifting the upgraded requirement must be refused
	_, err := owner.SiteWorkspacesLiftSecondFactorRequirement(t.Context(), siteapi.SiteWorkspacesLiftSecondFactorRequirementParams{WorkspaceId: id})
	testhelper.SiteRefusal(t, err, http.StatusConflict)

	assertUpgradeNoticeAndAudit(t, env)
}

func assertUpgradeNoticeAndAudit(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	var recipients []string
	messages := env.SystemMail.Messages()
	for i := range messages {
		notice := &messages[i]
		if notice.Subject == "Two-factor authentication is required for SqWithdraw" {
			recipients = append(recipients, notice.To)
			assert.Contains(t, notice.Text, "previously armed marketing email")
			assert.Contains(t, notice.Text, "Your grace period ends")
		}
	}
	assert.Equal(t, []string{fixtures.SqWithdrawOwnerEmail}, recipients)

	var reasons []any
	for _, entry := range testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry) {
		if entry.WorkspaceID == fixtures.SqWithdrawID && entry.Action == events.ActionWorkspaceMarketingEmailArmed {
			assert.Equal(t, events.ActorSystem, entry.Actor.Kind)
			reasons = append(reasons, entry.Diff[workspaces.DiffPriorMarketingArming])
		}
	}
	assert.Equal(t, []any{map[string]any{"to": true}}, reasons)
}

func TestMarketingEmailUpgradeUsesPublishedHistoryAndPreservesTheExistingDeadline(t *testing.T) {
	at := time.Date(2026, time.December, 16, 15, 0, 0, 0, time.UTC)
	clock := testhelper.NewClock(at)
	env := testhelper.Setup(t, testhelper.WithMode(config.ModeSaaS), testhelper.WithClock(clock.Now))
	id := testhelper.EID[siteapi.EntityId](fixtures.PriorArmingID)
	owner := env.SiteActor(t, fixtures.PriorArmingOwnerEmail)
	before := workspaceOf(t, owner, id)
	require.False(t, before.SecondFactorRequiredAt.Null)
	require.True(t, before.MarketingEmailArmedAt.Null)

	// test writes: the published version with a nested email Step is the only proof of prior arming
	require.NoError(t, testhelper.Module[*marketingarmingupgrade.UseCase](env).Apply(t.Context()))

	after := workspaceOf(t, owner, id)
	assert.Equal(t, at, time.Time(after.MarketingEmailArmedAt.Value).UTC())
	assert.Equal(t, before.SecondFactorRequiredAt, after.SecondFactorRequiredAt)
	assert.Equal(t, before.SecondFactorRequirementGraceEndsAt, after.SecondFactorRequirementGraceEndsAt)
	recipients := upgradeNoticeRecipients(env, "PriorArming")
	assert.ElementsMatch(t, []string{fixtures.PriorArmingOwnerEmail, fixtures.PriorArmingMemberEmail}, recipients)
	bodies := upgradeNoticeBodies(env, "PriorArming")
	assert.NotContains(t, bodies[fixtures.PriorArmingOwnerEmail], "Your grace period ends")
	assert.Contains(t, bodies[fixtures.PriorArmingMemberEmail], "Your grace period ends")

	clock.Advance(25 * time.Hour)
	member := env.SiteActor(t, fixtures.PriorArmingMemberEmail)
	withheld := workspaceOf(t, member, id)
	assert.True(t, withheld.SecondFactorWithheld)
}

func TestMarketingEmailUpgradeReadsRetainedUnschedulingAudit(t *testing.T) {
	at := time.Date(2026, time.December, 16, 15, 0, 0, 0, time.UTC)
	env := testhelper.Setup(t, testhelper.WithMode(config.ModeSaaS), testhelper.WithClock(func() time.Time { return at }))
	id := testhelper.EID[siteapi.EntityId](fixtures.UnscheduledArmingID)
	owner := env.SiteActor(t, fixtures.UnscheduledArmingOwnerEmail)
	before := workspaceOf(t, owner, id)
	require.True(t, before.MarketingEmailArmedAt.Null)

	// test writes: the upgrade locks a Workspace whose retained Broadcast was returned to draft
	require.NoError(t, testhelper.Module[*marketingarmingupgrade.UseCase](env).Apply(t.Context()))

	after := workspaceOf(t, owner, id)
	assert.Equal(t, at, time.Time(after.MarketingEmailArmedAt.Value).UTC())
	assert.Equal(t, at, time.Time(after.SecondFactorRequiredAt.Value).UTC())
}

func TestMarketingEmailUpgradeRequiresArmingEvidenceAndSaaS(t *testing.T) {
	for _, tc := range []struct {
		name        string
		mode        config.Mode
		workspaceID int64
		email       string
	}{
		{"Consent and draft only", config.ModeSaaS, fixtures.DraftArmingID, fixtures.DraftArmingOwnerEmail},
		{"Completed Broadcast on a self-hosted Instance", config.ModeSelfHosted, fixtures.SqWithdrawID, fixtures.SqWithdrawOwnerEmail},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env := testhelper.Setup(t, testhelper.WithMode(tc.mode))
			// test writes: upgrade must leave this Workspace's policy alone
			require.NoError(t, testhelper.Module[*marketingarmingupgrade.UseCase](env).Apply(t.Context()))

			ws := workspaceOf(t, env.SiteActor(t, tc.email), testhelper.EID[siteapi.EntityId](tc.workspaceID))
			assert.True(t, ws.MarketingEmailArmedAt.Null)
			assert.True(t, ws.SecondFactorRequiredAt.Null)
			recipients := upgradeNoticeRecipients(env, ws.Name)
			assert.Empty(t, recipients)
		})
	}
}

func upgradeNoticeBodies(env *testhelper.TestEnv, workspaceName string) map[string]string {
	bodies := map[string]string{}
	messages := env.SystemMail.Messages()
	for i := range messages {
		notice := &messages[i]
		if notice.Subject == "Two-factor authentication is required for "+workspaceName {
			bodies[notice.To] = notice.Text
		}
	}
	return bodies
}

func upgradeNoticeRecipients(env *testhelper.TestEnv, workspaceName string) []string {
	var recipients []string
	messages := env.SystemMail.Messages()
	for i := range messages {
		notice := &messages[i]
		if notice.Subject == "Two-factor authentication is required for "+workspaceName {
			recipients = append(recipients, notice.To)
		}
	}
	return recipients
}

func workspaceOf(t *testing.T, c *siteapi.Client, id siteapi.EntityId) siteapi.SiteWorkspaceResource {
	t.Helper()
	list, err := c.SiteWorkspacesList(t.Context())
	require.NoError(t, err)
	for i := range list {
		if list[i].ID == id {
			return list[i]
		}
	}
	require.Failf(t, "workspace not listed", "%s", id)
	return siteapi.SiteWorkspaceResource{}
}
