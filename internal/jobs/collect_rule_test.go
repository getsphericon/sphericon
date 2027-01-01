package jobs_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	collectapi "github.com/getsphericon/sphericon/gen/collect"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// What a known visitor does on the site, sent by the tracker, fires the Rule that waits for it.
func TestATrackerEventFiresARuleOnItsContact(t *testing.T) {
	env := testhelper.Setup(t)
	visitor := env.Unscoped.Visitor.GetX(t.Context(), fixtures.VisitorLiamID)

	// test writes: the Event of the tracker is the operation under test
	err := testhelper.CollectEvents(t.Context(), env.CollectAcme(t), &collectapi.CollectEventsInput{
		Events: []collectapi.CollectEventInput{{VisitorID: visitor.VisitorID, Action: "rule_click"}},
	})
	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, jobs.EvaluateRulesArgs{}, rules.ActionsArgs{})

	tags := tagNames(t, env, fixtures.ContactLiamID)
	assert.Contains(t, tags, "rule-clicked")
}
