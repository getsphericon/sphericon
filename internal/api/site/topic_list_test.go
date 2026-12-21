package site_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestSiteTopicsListPagesTheWorkspaceAndItsSenders(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.BcTopicOwnerEmail)
	ctx := t.Context()
	params := siteapi.SiteTopicsListParams{WorkspaceID: idStr(fixtures.BcTopicID)}

	kept, err := c.SiteTopicsList(ctx, params)
	require.NoError(t, err)
	assert.Equal(t, int32(25), kept.PageSize)
	assert.Equal(t, int32(1), kept.Page)
	require.Equal(t, []siteapi.EntityID{idStr(fixtures.TopicBcTopicPromotionsID), idStr(fixtures.TopicBcTopicOtherID)}, topicListIDs(kept.Items))

	promotions := kept.Items[0]
	assert.Equal(t, []siteapi.SiteTopicAutomation{{
		ID: idStr(fixtures.AutomationBcTopicID), Name: fixtures.AutomationBcTopicName, ActivityState: siteapi.AutomationActivityStateActive,
	}}, promotions.Automations)
	broadcastIDs := lo.Map(promotions.Broadcasts, func(b siteapi.SiteTopicBroadcast, _ int) siteapi.EntityID { return b.ID })
	assert.ElementsMatch(t, []siteapi.EntityID{
		idStr(fixtures.BroadcastBcTopicDraftInTopicID),
		idStr(fixtures.BroadcastBcTopicScheduledInTopicID),
		idStr(fixtures.BroadcastBcTopicSendingInTopicID),
	}, broadcastIDs)

	next, err := c.SiteTopicsList(ctx, siteapi.SiteTopicsListParams{
		WorkspaceID: params.WorkspaceID, Page: siteapi.NewOptInt32(2), PageSize: siteapi.NewOptInt32(1),
	})
	require.NoError(t, err)
	assert.Equal(t, int32(2), next.Page)
	assert.Equal(t, int32(2), next.TotalPages)
	require.Equal(t, []siteapi.EntityID{idStr(fixtures.TopicBcTopicOtherID)}, topicListIDs(next.Items))
	assert.Empty(t, next.Items[0].Automations)
	assert.Equal(t, []siteapi.SiteTopicBroadcast{{
		ID: idStr(fixtures.BroadcastBcTopicDraftOtherTopicID), Name: fixtures.BroadcastBcTopicDraftOtherTopicName,
		Channel: siteapi.BroadcastChannelEmail, SendState: siteapi.BroadcastSendStateDraft,
	}}, next.Items[0].Broadcasts)

	archived, err := c.SiteTopicsList(ctx, siteapi.SiteTopicsListParams{
		WorkspaceID: params.WorkspaceID, Archived: siteapi.NewOptBool(true), Search: siteapi.NewOptString("ANNOUNCE"),
	})
	require.NoError(t, err)
	assert.Equal(t, []siteapi.EntityID{idStr(fixtures.TopicBcTopicArchivedID)}, topicListIDs(archived.Items))

	other := env.SiteActor(t, fixtures.MemberMaryEmail)
	_, err = other.SiteTopicsList(ctx, params)
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

func topicListIDs(items []siteapi.SiteTopicResource) []siteapi.EntityID {
	return lo.Map(items, func(topic siteapi.SiteTopicResource, _ int) siteapi.EntityID { return topic.ID })
}
