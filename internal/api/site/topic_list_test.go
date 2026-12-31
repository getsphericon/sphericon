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

func topicListIDs(items []siteapi.SiteTopicResource) []siteapi.EntityID {
	return lo.Map(items, func(topic siteapi.SiteTopicResource, _ int) siteapi.EntityID { return topic.ID })
}

// A Topic lists the Automations and the Broadcasts that belong to it, with their state (ADR 0276).
func TestSiteTopicsList(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.BcTopicOwnerEmail)
	params := siteapi.SiteTopicsListParams{WorkspaceID: eid(fixtures.BcTopicID)}

	topics, err := owner.SiteTopicsList(t.Context(), params)

	require.NoError(t, err)
	require.Equal(t, []siteapi.EntityID{eid(fixtures.TopicBcTopicPromotionsID), eid(fixtures.TopicBcTopicOtherID)}, topicListIDs(topics.Items))
	promotions := topics.Items[0]
	assert.Equal(t, fixtures.TopicBcTopicPromotionsName, promotions.Name)
	assert.Equal(t, []siteapi.SiteTopicAutomation{{
		ID: eid(fixtures.AutomationBcTopicID), Name: fixtures.AutomationBcTopicName, ActivityState: siteapi.AutomationActivityStateActive,
	}}, promotions.Automations)
	assert.ElementsMatch(t, []siteapi.SiteTopicBroadcast{
		{ID: eid(fixtures.BroadcastBcTopicDraftInTopicID), Name: fixtures.BroadcastBcTopicDraftInTopicName,
			Channel: siteapi.BroadcastChannelEmail, SendState: siteapi.BroadcastSendStateDraft},
		{ID: eid(fixtures.BroadcastBcTopicScheduledInTopicID), Name: fixtures.BroadcastBcTopicScheduledInTopicName,
			Channel: siteapi.BroadcastChannelEmail, SendState: siteapi.BroadcastSendStateScheduled},
		{ID: eid(fixtures.BroadcastBcTopicSendingInTopicID), Name: fixtures.BroadcastBcTopicSendingInTopicName,
			Channel: siteapi.BroadcastChannelEmail, SendState: siteapi.BroadcastSendStateSending},
	}, promotions.Broadcasts)
}

// Each page lists its own Topics with their own senders.
func TestSiteTopicsListPages(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.BcTopicOwnerEmail)
	params := siteapi.SiteTopicsListParams{WorkspaceID: eid(fixtures.BcTopicID), Page: siteapi.NewOptInt32(2), PageSize: siteapi.NewOptInt32(1)}

	topics, err := owner.SiteTopicsList(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, int32(2), topics.Page)
	assert.Equal(t, int32(2), topics.TotalPages)
	require.Equal(t, []siteapi.EntityID{eid(fixtures.TopicBcTopicOtherID)}, topicListIDs(topics.Items))
	assert.Empty(t, topics.Items[0].Automations)
	assert.Equal(t, []siteapi.SiteTopicBroadcast{{
		ID: eid(fixtures.BroadcastBcTopicDraftOtherTopicID), Name: fixtures.BroadcastBcTopicDraftOtherTopicName,
		Channel: siteapi.BroadcastChannelEmail, SendState: siteapi.BroadcastSendStateDraft,
	}}, topics.Items[0].Broadcasts)
}

func TestSiteTopicsListSearchesTheArchivedTopics(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.BcTopicOwnerEmail)
	params := siteapi.SiteTopicsListParams{
		WorkspaceID: eid(fixtures.BcTopicID), Archived: siteapi.NewOptBool(true), Search: siteapi.NewOptString("ANNOUNCE"),
	}

	topics, err := owner.SiteTopicsList(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, []siteapi.EntityID{eid(fixtures.TopicBcTopicArchivedID)}, topicListIDs(topics.Items))
}

func TestSiteTopicsListIsClosedToAnotherWorkspacesMember(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	params := siteapi.SiteTopicsListParams{WorkspaceID: eid(fixtures.BcTopicID)}

	_, err := mary.SiteTopicsList(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}
