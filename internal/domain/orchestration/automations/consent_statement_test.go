package automations_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent/automation"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func publishPostlessWinBack(t *testing.T, env *testhelper.TestEnv) error {
	t.Helper()
	s := env.DB.Scoped(fixtures.PostlessID)
	m := testhelper.Module[*automations.Module](env)
	// test writes: arming marketing email is the operation under test: each caller asserts whether the Consent statement refuses it
	_, err := m.Publish(t.Context(), s, fixtures.AutomationPostlessWinBackID, testhelper.AutomationRevisionIn(t.Context(), t, s, fixtures.AutomationPostlessWinBackID))
	return err
}

// Publish arms an email send step: on a saas Instance it is refused until the Workspace has stated
// that its list consented (ADR 0268), and resuming an inactive Automation is refused as well.
func TestPublishOfAnEmailStepIsRefusedWithoutAConsentStatement(t *testing.T) {
	env := testhelper.Setup(t)
	// test writes: the Workspace's postal address is the precondition of the Consent statement gate under test
	env.PostlessWithAnAddress(t)

	err := publishPostlessWinBack(t, env)
	require.ErrorIs(t, err, outboundmessages.ErrConsentStatementRequired)

	s := env.DB.Scoped(fixtures.PostlessID)
	m := testhelper.Module[*automations.Module](env)
	// test writes: arming marketing email is the operation under test: each caller asserts whether the Consent statement refuses it
	_, err = m.Publish(t.Context(), s, fixtures.AutomationPostlessInactiveID, testhelper.AutomationRevisionIn(t.Context(), t, s, fixtures.AutomationPostlessInactiveID))
	require.ErrorIs(t, err, outboundmessages.ErrConsentStatementRequired)
	assert.Equal(t, automation.ActivityStateInactive, env.Unscoped.Automation.GetX(t.Context(), fixtures.AutomationPostlessInactiveID).ActivityState)
}

// After the statement Publish and the resume of an inactive Automation really go through. Acme's
// fixtures send from a verified From, so it stands in for Postless here: its statement is taken away
// first, as the Workspace had it before it was stated.
func TestPublishAndResumeOfAnEmailAutomationGoThroughAfterTheConsentStatement(t *testing.T) {
	env := testhelper.Setup(t)
	acme := env.DB.Scoped(fixtures.AcmeID)
	m := testhelper.Module[*automations.Module](env)
	_, err := m.Deactivate(t.Context(), acme, fixtures.AutomationWelcomeSeriesID)
	require.NoError(t, err)
	// test writes: the Workspace has no statement yet is the precondition: the fixture Workspaces carry one
	env.DB.Workspace.UpdateOneID(fixtures.AcmeID).ClearConsentStatedAt().ExecX(t.Context())
	// test writes: arming is the operation under test: each Publish is asserted before and after the statement
	_, refused := m.Publish(t.Context(), acme, fixtures.AutomationWelcomeSeriesID, testhelper.AutomationRevisionIn(t.Context(), t, acme, fixtures.AutomationWelcomeSeriesID))
	require.ErrorIs(t, refused, outboundmessages.ErrConsentStatementRequired)
	// test writes: the statement is the transition under test
	_, err = testhelper.Module[*workspaces.Module](env).StateConsent(t.Context(), acme, fixtures.OwnerJohnID)
	require.NoError(t, err)

	// test writes: arming is the operation under test
	resumed, err := m.Publish(t.Context(), acme, fixtures.AutomationWelcomeSeriesID, testhelper.AutomationRevisionIn(t.Context(), t, acme, fixtures.AutomationWelcomeSeriesID))
	require.NoError(t, err)
	assert.Equal(t, automation.ActivityStateActive, resumed.ActivityState)
	// test writes: arming is the operation under test
	published, err := m.Publish(t.Context(), acme, fixtures.AutomationWinBackID, testhelper.AutomationRevisionIn(t.Context(), t, acme, fixtures.AutomationWinBackID))
	require.NoError(t, err)
	assert.Equal(t, automation.ActivityStateActive, published.ActivityState)
}

// A self-hosted Instance is never asked. The fixture's Integration sends from an unverified From, the
// gate after the statement's, so a Publish that gets past it ends there.
func TestPublishOfAnEmailStepNeedsNoConsentStatementOnASelfHostedInstance(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithMode(config.ModeSelfHosted))
	// test writes: the Workspace's postal address is the precondition of the Consent statement gate under test
	env.PostlessWithAnAddress(t)

	err := publishPostlessWinBack(t, env)

	require.NotErrorIs(t, err, outboundmessages.ErrConsentStatementRequired)
}

// A Workspace that requires confirmed opt-in is not asked.
func TestPublishOfAnEmailStepNeedsNoConsentStatementUnderConfirmedOptIn(t *testing.T) {
	env := testhelper.Setup(t)
	// test writes: the Workspace's postal address is the precondition of the Consent statement gate under test
	env.PostlessWithAnAddress(t)
	// test writes: the policy is the precondition of the gate under test: a Workspace that requires confirmed opt-in is not asked for a statement
	env.DB.Workspace.UpdateOneID(fixtures.PostlessID).SetRequireConfirmedOptIn(true).ExecX(t.Context())

	err := publishPostlessWinBack(t, env)

	require.NotErrorIs(t, err, outboundmessages.ErrConsentStatementRequired)
}
