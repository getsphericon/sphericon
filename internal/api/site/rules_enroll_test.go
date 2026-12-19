package site_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestSiteRuleRefusesAnEnrollmentTargetArchivedAfterSelection(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspaceID := idStr(fixtures.AcmeID)
	targetID := idStr(fixtures.AutomationNotifySlackID)
	query := siteapi.SiteAutomationEnrollmentTargetsGetParams{WorkspaceId: workspaceID, TargetId: targetID}

	selected, err := c.SiteAutomationEnrollmentTargetsGet(ctx, query)
	require.NoError(t, err)
	assert.Equal(t, targetID, selected.ID)
	assert.True(t, selected.UnavailableReason.IsNull())

	archived, err := archiveAutomation(c, fixtures.AutomationNotifySlackID)
	require.NoError(t, err)
	assert.False(t, archived.ArchivedAt.IsNull())

	saved, err := c.SiteAutomationEnrollmentTargetsGet(ctx, query)
	require.NoError(t, err)
	assert.Equal(t, selected.Name, saved.Name)
	assert.Equal(t, siteapi.EnrollmentTargetUnavailableReason("archived"), saved.UnavailableReason.Value)

	input := ruleEnrollInput(t, targetID)
	_, err = c.SiteRulesCreate(ctx, input, siteapi.SiteRulesCreateParams{WorkspaceId: workspaceID})
	assertRuleEnrollRefusal(t, err, "archived")
}

func TestSiteRuleCanSaveTargetsWithEligibleTriggers(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.DuffOwnerDanEmail)
	workspaceID := idStr(fixtures.EnrollmentTargetWorkspaceID)
	for _, target := range []struct {
		name string
		id   int64
	}{
		{"draft date", fixtures.EnrollmentTargetDraftDateID},
		{"draft Segment with a live Event Trigger", fixtures.EnrollmentTargetDraftSegmentWithLiveID},
	} {
		t.Run(target.name, func(t *testing.T) {
			input := ruleEnrollInput(t, idStr(target.id))
			input.Name = siteapi.NewOptName(siteapi.Name("Enroll for " + target.name))
			created, err := c.SiteRulesCreate(t.Context(), input, siteapi.SiteRulesCreateParams{WorkspaceId: workspaceID})
			require.NoError(t, err)
			targetIDs := lo.Map(created.Actions, func(a siteapi.SiteRuleAction, _ int) siteapi.EntityId {
				return a.AutomationId.Value
			})
			assert.Equal(t, []siteapi.EntityId{idStr(target.id)}, targetIDs)
		})
	}
}

func TestSiteRuleRefusesTargetsWithIneligibleTriggers(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.DuffOwnerDanEmail)
	workspaceID := idStr(fixtures.EnrollmentTargetWorkspaceID)
	for _, target := range []struct {
		name   string
		id     int64
		detail string
	}{
		{"draft Segment", fixtures.EnrollmentTargetDraftSegmentID, "starts on Segment entry"},
		{"live date with a draft Event Trigger", fixtures.EnrollmentTargetLiveDateWithDraftID, "starts on a date"},
	} {
		t.Run(target.name, func(t *testing.T) {
			input := ruleEnrollInput(t, idStr(target.id))
			_, err := c.SiteRulesCreate(t.Context(), input, siteapi.SiteRulesCreateParams{WorkspaceId: workspaceID})
			assertRuleEnrollRefusal(t, err, target.detail)
		})
	}
}

func ruleEnrollInput(t *testing.T, targetID siteapi.EntityId) *siteapi.SiteCreateRuleInput {
	t.Helper()
	return &siteapi.SiteCreateRuleInput{
		Name:          siteapi.NewOptName("Enroll signups"),
		TriggerEvents: testhelper.RuleTriggerInputs[siteapi.RuleTriggerEventInput](t, "signup"),
		Actions: []siteapi.SiteRuleActionInput{{
			Type:         siteapi.RuleActionTypeEnroll,
			AutomationId: siteapi.NewOptNilEntityId(targetID),
		}},
	}
}

func assertRuleEnrollRefusal(t *testing.T, err error, detail string) {
	t.Helper()
	refusal := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	details := testhelper.FieldDetails(refusal.Errors)["/actions/0/automationId"]
	assert.Contains(t, strings.Join(details, "\n"), detail)
}
