package site_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestSiteTopicChoicesApplySearchAndEligibilityBeforePaging(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspace := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	params := siteapi.SiteTopicChoicesListParams{
		WorkspaceID: workspace,
		PageSize:    siteapi.NewOptInt32(1),
		Search:      siteapi.NewOptString("product"),
	}
	found, err := c.SiteTopicChoicesList(ctx, params)
	require.NoError(t, err)
	assert.Equal(t, []siteapi.SiteTopicChoice{{
		ID: testhelper.EID[siteapi.EntityID](fixtures.TopicProductUpdatesID), Name: "Product updates",
	}}, found.Items)

	// Promotions is the first kept Topic. Excluding it must leave a full first page.
	params.Search = siteapi.OptString{}
	params.ExcludeTopic = []siteapi.SiteExcludedTopicID{testhelper.EID[siteapi.SiteExcludedTopicID](fixtures.TopicPromotionsID)}
	eligible, err := c.SiteTopicChoicesList(ctx, params)
	require.NoError(t, err)
	assert.Equal(t, found.Items, eligible.Items)
	params.ExcludeTopic = nil

	params.Search = siteapi.NewOptString(fixtures.TopicArchivedName)
	kept, err := c.SiteTopicChoicesList(ctx, params)
	require.NoError(t, err)
	assert.Empty(t, kept.Items)

	params.IncludeArchived = siteapi.NewOptBool(true)
	historical, err := c.SiteTopicChoicesList(ctx, params)
	require.NoError(t, err)
	assert.Equal(t, []siteapi.SiteTopicChoice{{
		ID: testhelper.EID[siteapi.EntityID](fixtures.TopicArchivedID), Name: fixtures.TopicArchivedName, Archived: true,
	}}, historical.Items)

	params.Search = siteapi.NewOptString(fixtures.TopicGlobexName)
	isolated, err := c.SiteTopicChoicesList(ctx, params)
	require.NoError(t, err)
	assert.Empty(t, isolated.Items)

	saved, err := c.SiteTopicsGet(ctx, siteapi.SiteTopicsGetParams(topicParams(fixtures.TopicArchivedID)))
	require.NoError(t, err)
	assert.Equal(t, fixtures.TopicArchivedName, saved.Name)
	assert.True(t, saved.Archived)

	_, err = c.SiteTopicsGet(ctx, siteapi.SiteTopicsGetParams(topicParams(fixtures.TopicGlobexID)))
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}
