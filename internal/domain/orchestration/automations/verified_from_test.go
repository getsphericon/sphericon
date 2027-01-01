package automations_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
)

// An active Automation whose Integration's From leaves the verified domains is not refused
// anywhere but at a start: it still waits on the unverified_domain hold (ADR 0233). The refusal at
// Publish is the site and external API's tests. Fixtures: Lapsed is active on a From whose Sending
// domain lost its verification.
func TestAnActiveAutomationWhoseFromLeavesItsDomainStillWaitsOnTheHold(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := scoped.New(env.DB, fixtures.LapsedID)
	m := testhelper.Module[*automations.Module](env)

	held := cannotSend(t, env, fixtures.LapsedID)
	_, again := m.Publish(ctx, s, fixtures.AutomationLapsedActiveID, testhelper.AutomationRevisionIn(ctx, t, s, fixtures.AutomationLapsedActiveID))

	assert.Equal(t, holdreason.UnverifiedDomain, held[fixtures.AutomationLapsedActiveID])
	require.NoError(t, again, "a Publish that changes nothing is not checked again")
}
