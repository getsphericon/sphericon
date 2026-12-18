package external_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// test writes: create a Segment-triggered Automation to verify its contract and the scope selecting it requires.
func TestExternalSegmentTriggerChecksSegmentReadAndReturnsTheReviewedCopy(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	in := &externalapi.CreateAutomationInput{
		Name: "Reviewed audience",
		Trigger: testhelper.ConditionInput[externalapi.AutomationTriggerInput](t,
			fmt.Sprintf(`{"kind":"segment","segmentId":%q,"entryPolicy":"again","cooldownHours":24}`, entityIDString(fixtures.SegmentActiveID))),
	}
	noSegmentAccess := env.ExternalScoped(t, apitokens.ScopeAutomationsWrite)
	_, err := noSegmentAccess.AutomationsCreate(ctx, in, externalapi.AutomationsCreateParams{})
	refused := testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	assert.Contains(t, refused.Detail.Value, "segments:read")

	c := env.ExternalScoped(t, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite, apitokens.ScopeSegmentsRead, apitokens.ScopeSegmentsWrite)
	created, err := c.AutomationsCreate(ctx, in, externalapi.AutomationsCreateParams{})
	require.NoError(t, err)
	snapshot := created.Response.Draft.Value.Trigger.OneOf.SegmentTrigger
	assert.Equal(t, entityIDString(fixtures.SegmentActiveID), snapshot.SegmentId)
	assert.Equal(t, fixtures.SegmentActiveName, string(snapshot.SegmentName))
	assert.EqualValues(t, 24, snapshot.CooldownHours)
	assert.Equal(t, externalapi.EntryPolicyAgain, snapshot.EntryPolicy)
}
