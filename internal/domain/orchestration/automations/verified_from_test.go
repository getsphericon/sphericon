package automations_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/automation"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/holdreason"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// An active Automation whose Integration's From leaves the verified domains is not refused
// anywhere but at a start: it still waits on the unverified_domain hold (ADR 0233). The refusal at
// Publish is the site and external API's tests.
func TestAnActiveAutomationWhoseFromLeavesItsDomainStillWaitsOnTheHold(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.AcmeID)
	m := testhelper.Module[*automations.Module](env)
	published, err := m.Publish(ctx, s, fixtures.AutomationWinBackID, testhelper.AutomationRevisionIn(ctx, t, s, fixtures.AutomationWinBackID))
	require.NoError(t, err)
	require.Equal(t, automation.ActivityStateActive, published.ActivityState)
	env.LoseAcmeDefaultFromDomain(t)

	held := cannotSend(t, env, fixtures.AcmeID)
	_, again := m.Publish(ctx, s, fixtures.AutomationWinBackID, testhelper.AutomationRevisionIn(ctx, t, s, fixtures.AutomationWinBackID))

	assert.Equal(t, holdreason.UnverifiedDomain, held[fixtures.AutomationWinBackID])
	require.NoError(t, again, "a Publish that changes nothing is not checked again")
}
