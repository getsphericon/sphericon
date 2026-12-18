package external_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// test writes: create a Segment-triggered Automation to verify its contract and the scope selecting it requires.
func TestExternalSegmentTriggerChecksSegmentReadAndReturnsTheReviewedCopy(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	// Only a Tag audience has a Segment entry rule (an Attribute Condition is refused at save).
	author := env.ExternalScoped(t, apitokens.ScopeSegmentsWrite)
	source, err := author.SegmentsCreate(ctx, &externalapi.CreateSegmentInput{
		Name: "Reviewed audience source",
		Condition: testhelper.ConditionInput[externalapi.SegmentConditionInput](t,
			`{"kind":"group","combinator":"and","entries":[{"kind":"tag","name":"vip","operator":"has"}]}`),
	}, externalapi.SegmentsCreateParams{})
	require.NoError(t, err)
	in := &externalapi.CreateAutomationInput{
		Name: "Reviewed audience",
		Trigger: testhelper.ConditionInput[externalapi.AutomationTriggerInput](t,
			fmt.Sprintf(`{"kind":"segment","segmentId":%q,"entryPolicy":"again","cooldownHours":24}`, source.Response.ID)),
	}
	noSegmentAccess := env.ExternalScoped(t, apitokens.ScopeAutomationsWrite)
	_, err = noSegmentAccess.AutomationsCreate(ctx, in, externalapi.AutomationsCreateParams{})
	refused := testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	assert.Contains(t, refused.Detail.Value, "segments:read")

	c := env.ExternalScoped(t, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite, apitokens.ScopeSegmentsRead, apitokens.ScopeSegmentsWrite)
	created, err := c.AutomationsCreate(ctx, in, externalapi.AutomationsCreateParams{})
	require.NoError(t, err)
	snapshot := created.Response.Draft.Value.Trigger.OneOf.SegmentTrigger
	assert.Equal(t, source.Response.ID, snapshot.SegmentId)
	assert.Equal(t, "Reviewed audience source", string(snapshot.SegmentName))
	assert.EqualValues(t, 24, snapshot.CooldownHours)
	assert.Equal(t, externalapi.EntryPolicyAgain, snapshot.EntryPolicy)
}
