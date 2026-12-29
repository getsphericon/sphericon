package jobs_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
)

// An automation's apply_tag step creating a new Tag is a change made by the `system`
// actor (ADR 0022); the Contact edge itself is not an audited field change.
func TestAutomationApplyTagIsAuditedUnderSystem(t *testing.T) {
	env := testhelper.Setup(t)
	queueStep(t, env, fixtures.AutomationRunJobsSystemTagAliceID)

	stepped := env.RunNextStep(t, stepperOf(env, resolvingTo(acceptingSender())))
	require.True(t, stepped)

	got := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	actions := lo.Map(got, func(e *events.AuditEntry, _ int) auditaction.Action { return e.Action })
	require.Equal(t, []auditaction.Action{"tag.create"}, actions)
	e := got[0]
	assert.Equal(t, events.ActorSystem, e.Actor.Kind)
	assert.Equal(t, "system-made", e.TargetName)
}
