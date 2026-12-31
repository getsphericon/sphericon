package automations_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/definitionstate"
)

// publishWinBack publishes the draft Automation of a Workspace the fixtures leave with a postal address and no
// Consent statement: Unstated, or UnstatedConfirming with the verified address rule on.
func publishWinBack(t *testing.T, env *testhelper.TestEnv, workspaceID, automationID int64) error {
	t.Helper()
	s := env.DB.Scoped(workspaceID)
	m := testhelper.Module[*automations.Module](env)
	// test writes: arming marketing email is the operation under test: each caller asserts whether the Consent statement refuses it
	_, err := m.Publish(t.Context(), s, automationID, testhelper.AutomationRevisionIn(t.Context(), t, s, automationID))
	return err
}

// Publish arms an email send step: on a saas Instance it is refused until the Workspace has stated
// that its list consented (ADR 0268), and resuming an inactive Automation is refused as well.
func TestPublishOfAnEmailStepIsRefusedWithoutAConsentStatement(t *testing.T) {
	env := testhelper.Setup(t)

	err := publishWinBack(t, env, fixtures.UnstatedID, fixtures.AutomationUnstatedWinBackID)
	require.ErrorIs(t, err, outboundmessages.ErrConsentStatementRequired)

	s := env.DB.Scoped(fixtures.UnstatedID)
	m := testhelper.Module[*automations.Module](env)
	// test writes: arming marketing email is the operation under test: each caller asserts whether the Consent statement refuses it
	_, err = m.Publish(t.Context(), s, fixtures.AutomationUnstatedInactiveID, testhelper.AutomationRevisionIn(t.Context(), t, s, fixtures.AutomationUnstatedInactiveID))
	require.ErrorIs(t, err, outboundmessages.ErrConsentStatementRequired)
	assert.Equal(t, definitionstate.ActivityStateInactive, env.Unscoped.Automation.GetX(t.Context(), fixtures.AutomationUnstatedInactiveID).ActivityState)
}

// After the statement Publish and the resume of an inactive Automation really go through. Unstated is
// the Workspace as it was before it stated its consent.
func TestPublishAndResumeOfAnEmailAutomationGoThroughAfterTheConsentStatement(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.DB.Scoped(fixtures.UnstatedID)
	m := testhelper.Module[*automations.Module](env)
	// test writes: arming is the operation under test: each Publish is asserted before and after the statement
	_, refused := m.Publish(t.Context(), s, fixtures.AutomationUnstatedInactiveID, testhelper.AutomationRevisionIn(t.Context(), t, s, fixtures.AutomationUnstatedInactiveID))
	require.ErrorIs(t, refused, outboundmessages.ErrConsentStatementRequired)
	// test writes: the statement is the transition under test
	_, err := testhelper.Module[*workspaces.Module](env).StateConsent(t.Context(), s, fixtures.UnstatedOwnerID)
	require.NoError(t, err)

	// test writes: arming is the operation under test
	resumed, err := m.Publish(t.Context(), s, fixtures.AutomationUnstatedInactiveID, testhelper.AutomationRevisionIn(t.Context(), t, s, fixtures.AutomationUnstatedInactiveID))
	require.NoError(t, err)
	assert.Equal(t, definitionstate.ActivityStateActive, resumed.ActivityState)
	// test writes: arming is the operation under test
	published, err := m.Publish(t.Context(), s, fixtures.AutomationUnstatedWinBackID, testhelper.AutomationRevisionIn(t.Context(), t, s, fixtures.AutomationUnstatedWinBackID))
	require.NoError(t, err)
	assert.Equal(t, definitionstate.ActivityStateActive, published.ActivityState)
}

// A self-hosted Instance is never asked. The fixture's Integration sends from an unverified From, the
// gate after the statement's, so a Publish that gets past it ends there.
func TestPublishOfAnEmailStepNeedsNoConsentStatementOnASelfHostedInstance(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithMode(config.ModeSelfHosted))

	err := publishWinBack(t, env, fixtures.UnstatedID, fixtures.AutomationUnstatedWinBackID)

	require.NotErrorIs(t, err, outboundmessages.ErrConsentStatementRequired)
}

// A Verified address says nothing of consent (ADR 0428): with the rule on the statement is asked for all
// the same.
func TestPublishOfAnEmailStepNeedsTheConsentStatementWithTheVerifiedAddressRuleOn(t *testing.T) {
	env := testhelper.Setup(t)

	err := publishWinBack(t, env, fixtures.UnstatedConfirmingID, fixtures.AutomationUnstatedConfirmingWinBackID)

	require.ErrorIs(t, err, outboundmessages.ErrConsentStatementRequired)
}

func TestPublishingOrActivatingEmailLocksTheTwoFactorRequirement(t *testing.T) {
	for name, id := range map[string]int64{
		"publish draft":         fixtures.AutomationUnstatedConfirmingWinBackID,
		"activate live version": fixtures.AutomationUnstatedConfirmingInactiveID,
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			// test writes: the statement is what lets the email be armed
			_, err := testhelper.Module[*workspaces.Module](env).StateConsent(t.Context(), env.DB.Scoped(fixtures.UnstatedConfirmingID), fixtures.UnstatedConfirmingOwnerID)
			require.NoError(t, err)

			err = publishWinBack(t, env, fixtures.UnstatedConfirmingID, id)
			require.NoError(t, err)

			ws, err := testhelper.Module[*workspaces.Module](env).Get(t.Context(), env.DB.Scoped(fixtures.UnstatedConfirmingID))
			require.NoError(t, err)
			require.NotNil(t, ws.MarketingEmailArmedAt)
			assert.Equal(t, ws.MarketingEmailArmedAt, ws.SecondFactorRequiredAt)
		})
	}
}
