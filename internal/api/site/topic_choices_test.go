package site_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The search and the eligibility narrow the Topics before the page is cut, so a page of one is full while
// any Topic is left.
func TestSiteTopicChoicesListNarrowsBeforePaging(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	productUpdates := siteapi.SiteTopicChoice{ID: eid(fixtures.TopicProductUpdatesID), Name: fixtures.TopicProductUpdatesName}
	archived := siteapi.SiteTopicChoice{ID: eid(fixtures.TopicArchivedID), Name: fixtures.TopicArchivedName, Archived: true}
	for name, tc := range map[string]struct {
		params siteapi.SiteTopicChoicesListParams
		want   []siteapi.SiteTopicChoice
	}{
		"search": {siteapi.SiteTopicChoicesListParams{Search: siteapi.NewOptString("product")}, []siteapi.SiteTopicChoice{productUpdates}},
		"without the first Topic": {siteapi.SiteTopicChoicesListParams{
			ExcludeTopic: []siteapi.SiteExcludedTopicID{testhelper.EID[siteapi.SiteExcludedTopicID](fixtures.TopicPromotionsID)},
		}, []siteapi.SiteTopicChoice{productUpdates}},
		"an archived Topic": {siteapi.SiteTopicChoicesListParams{Search: siteapi.NewOptString(fixtures.TopicArchivedName)}, []siteapi.SiteTopicChoice{}},
		"an archived Topic, for a historical opt-out": {siteapi.SiteTopicChoicesListParams{
			Search: siteapi.NewOptString(fixtures.TopicArchivedName), IncludeArchived: siteapi.NewOptBool(true),
		}, []siteapi.SiteTopicChoice{archived}},
		"another Workspace's Topic": {siteapi.SiteTopicChoicesListParams{
			Search: siteapi.NewOptString(fixtures.TopicGlobexName), IncludeArchived: siteapi.NewOptBool(true),
		}, []siteapi.SiteTopicChoice{}},
	} {
		t.Run(name, func(t *testing.T) {
			params := tc.params
			params.WorkspaceID = eid(fixtures.AcmeID)
			params.PageSize = siteapi.NewOptInt32(1)

			choices, err := john.SiteTopicChoicesList(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, tc.want, choices.Items)
		})
	}
}

// An archived Topic is read like a kept one, so a sender that names it can show its name.
func TestSiteTopicsGetReadsAnArchivedTopic(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteTopicsGetParams(topicParams(fixtures.TopicArchivedID))

	topic, err := john.SiteTopicsGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, &siteapi.SiteTopicChoice{ID: eid(fixtures.TopicArchivedID), Name: fixtures.TopicArchivedName, Archived: true}, topic)
}
