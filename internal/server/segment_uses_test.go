package server_test

import (
	"fmt"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A Segment lists exactly the uses armed on one of its versions (ADR 0316), each with the version it
// pinned: a scheduled Broadcast, an Automation whose live version has a Segment entry Trigger and a
// published On-site form. A draft Automation, a draft form and a failed Broadcast are not listed.
func TestSiteSegmentUsesListTheArmedUsesWithTheirPinnedVersions(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	workspace := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	segment := testhelper.EID[siteapi.EntityID](fixtures.SegmentRenewalAudienceID)
	uses := func(id siteapi.EntityID) []siteapi.SegmentUse {
		t.Helper()
		list, err := owner.SiteSegmentUsesList(ctx, siteapi.SiteSegmentUsesListParams{WorkspaceID: workspace, SegmentID: id})
		require.NoError(t, err)
		return list.Items
	}
	brief := func(items []siteapi.SegmentUse) []string {
		return lo.Map(items, func(u siteapi.SegmentUse, _ int) string {
			return fmt.Sprintf("%s %s %s v%d", u.Kind, u.ID, u.Name, u.SegmentVersion)
		})
	}

	// test writes: an Automation armed on the Segment's version 2, and one left a draft.
	trigger := testhelper.ConditionInput[siteapi.AutomationTriggerInput](t, fmt.Sprintf(`{"kind":"segment","segmentId":%q}`, segment))
	// test writes: arming and leaving unarmed the uses that the read lists is the setup of this test.
	armed, err := owner.SiteAutomationsCreate(ctx, &siteapi.CreateAutomationInput{Name: "Renewal follow-up", Trigger: trigger},
		siteapi.SiteAutomationsCreateParams{WorkspaceID: workspace})
	require.NoError(t, err)
	// test writes: arming and leaving unarmed the uses that the read lists is the setup of this test.
	_, err = owner.SiteAutomationsPublish(ctx, &siteapi.RevisionInput{Revision: armed.Revision}, siteapi.SiteAutomationsPublishParams{WorkspaceID: workspace, AutomationID: armed.ID})
	require.NoError(t, err)
	// test writes: arming and leaving unarmed the uses that the read lists is the setup of this test.
	_, err = owner.SiteAutomationsCreate(ctx, &siteapi.CreateAutomationInput{Name: "Unpublished follow-up", Trigger: trigger},
		siteapi.SiteAutomationsCreateParams{WorkspaceID: workspace})
	require.NoError(t, err)

	// test writes: a form published on the Segment's version 2, and one left a draft.
	definition := siteapi.SiteOnsiteFormDefinition{
		Content: signupFormDocument(false, ""), Audience: siteapi.SiteOnsiteFormAudienceInSegment, SegmentID: siteapi.NewOptEntityID(segment),
	}
	// test writes: arming and leaving unarmed the uses that the read lists is the setup of this test.
	published, err := owner.SiteOnsiteFormsCreate(ctx, &siteapi.SiteOnsiteFormCreateInput{Name: "Renewal form", Definition: definition},
		siteapi.SiteOnsiteFormsCreateParams{WorkspaceID: workspace})
	require.NoError(t, err)
	// test writes: arming and leaving unarmed the uses that the read lists is the setup of this test.
	_, err = owner.SiteOnsiteFormsPublish(ctx, &siteapi.RevisionInput{Revision: published.Revision}, siteapi.SiteOnsiteFormsPublishParams{WorkspaceID: workspace, OnsiteFormID: published.ID})
	require.NoError(t, err)
	// test writes: arming and leaving unarmed the uses that the read lists is the setup of this test.
	_, err = owner.SiteOnsiteFormsCreate(ctx, &siteapi.SiteOnsiteFormCreateInput{Name: "Unpublished form", Definition: definition},
		siteapi.SiteOnsiteFormsCreateParams{WorkspaceID: workspace})
	require.NoError(t, err)

	assert.ElementsMatch(t, []string{
		fmt.Sprintf("broadcast %s Renewal reminder v1", testhelper.EID[siteapi.EntityID](fixtures.BroadcastScheduledRenewalID)),
		fmt.Sprintf("automation %s Renewal follow-up v2", armed.ID),
		fmt.Sprintf("onsiteForm %s Renewal form v2", published.ID),
	}, brief(uses(segment)))
	assert.Empty(t, uses(testhelper.EID[siteapi.EntityID](fixtures.SegmentRetiredID)), "a failed Broadcast is not an armed use")
}
