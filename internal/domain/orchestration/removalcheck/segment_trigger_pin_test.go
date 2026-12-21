package removalcheck_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/liveuse"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/removalcheck"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A live Segment entry Trigger holds the Tag its pinned Segment version names, though its Segment
// has moved on to another (ADR 0316): the Segment itself holds only what its latest version names.
//
// test writes: a Segment, its Automation published on version 1, and the Segment saved as version 2.
func TestATagThePinnedVersionOfASegmentTriggerNamesIsRefusedNamingTheAutomation(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ws := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	conditionOf := func(tag string) *siteapi.SegmentConditionInput {
		cond := testhelper.ConditionInput[siteapi.SegmentConditionInput](t,
			fmt.Sprintf(`{"kind":"group","combinator":"and","entries":[{"kind":"tag","name":%q,"operator":"has"}]}`, tag))
		return &cond
	}
	// test writes: the Segment is what the Trigger observes
	source, err := c.SiteSegmentsCreate(ctx, &siteapi.CreateSegmentInput{Name: "Pinned audience", Condition: *conditionOf("pinned-before")},
		siteapi.SiteSegmentsCreateParams{WorkspaceID: ws})
	require.NoError(t, err)
	// test writes: the Automation pinning its latest version
	draft, err := c.SiteAutomationsCreate(ctx, &siteapi.CreateAutomationInput{
		Name: "Pinned follow-up",
		Trigger: testhelper.ConditionInput[siteapi.AutomationTriggerInput](t,
			fmt.Sprintf(`{"kind":"segment","segmentId":%q}`, source.ID)),
	}, siteapi.SiteAutomationsCreateParams{WorkspaceID: ws})
	require.NoError(t, err)
	// test writes: publishing is what pins a version
	_, err = c.SiteAutomationsPublish(ctx, &siteapi.RevisionInput{Revision: draft.Revision},
		siteapi.SiteAutomationsPublishParams{WorkspaceID: ws, AutomationID: draft.ID})
	require.NoError(t, err)
	// test writes: saving version 2 moves the Segment past the pin
	_, err = c.SiteSegmentsUpdate(ctx, &siteapi.SiteUpdateSegmentInput{Condition: siteapi.NewOptSegmentConditionInput(*conditionOf("pinned-after"))},
		siteapi.SiteSegmentsUpdateParams{WorkspaceID: ws, SegmentID: source.ID})
	require.NoError(t, err)

	check := func(tag string) error {
		return underLock(t, env, fixtures.AcmeID, func(s *ent.WorkspaceLocked) error {
			return testhelper.Module[*removalcheck.Module](env).Tag(ctx, s, tag)
		})
	}
	segmentUser := liveuse.User{Kind: liveuse.Segment, ID: testhelper.Key(source.ID), Name: "Pinned audience"}
	automationUser := liveuse.User{Kind: liveuse.Automation, ID: testhelper.Key(draft.ID), Name: "Pinned follow-up"}

	assert.Equal(t, &liveuse.Error{What: liveuse.SubjectTag, Users: []liveuse.User{automationUser}}, check("pinned-before"),
		"the live Trigger holds what the version it pinned names")
	assert.Equal(t, &liveuse.Error{What: liveuse.SubjectTag, Users: []liveuse.User{segmentUser}}, check("pinned-after"),
		"the Segment holds its latest version, which the Trigger has not pinned")
}
