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

func TestSiteTopicArchiveRefusesLiveSenders(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.BcTopicOwnerEmail)
	ctx := t.Context()
	workspaceID := idStr(fixtures.BcTopicID)
	topicID := idStr(fixtures.TopicBcTopicPromotionsID)

	// test writes: an archive must refuse while live senders still use the Topic
	err := c.SiteTopicsArchive(ctx, siteapi.SiteTopicsArchiveParams{WorkspaceID: workspaceID, TopicID: topicID})
	conflict := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Contains(t, lo.Map(conflict.UsedBy, func(row siteapi.SiteErrorUsedBy, _ int) string { return row.Name }),
		fixtures.BroadcastBcTopicScheduledInTopicName)
	assert.Empty(t, conflict.Fields)

	list, err := c.SiteTopicsList(ctx, siteapi.SiteTopicsListParams{WorkspaceID: workspaceID})
	require.NoError(t, err)
	assert.Contains(t, topicListIDs(list.Items), topicID)
}

func TestSiteTopicArchiveAndRestoreKeepTheContactOptOut(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.MemberMaryEmail)
	ctx := t.Context()
	params := topicParams(fixtures.TopicProductUpdatesID)
	source := siteapi.SendingSourceInput{
		Kind: siteapi.SendingSourceKindTopic, TopicID: siteapi.NewOptEntityID(params.TopicID),
	}

	// test writes: the opt-out is the record both transitions must leave intact
	err := c.SiteContactOptOutsCreate(ctx, &siteapi.ContactOptOutInput{
		Channel: siteapi.ChannelStateChannelEmail, SendingSource: source,
	}, optOutParams(fixtures.AcmeID, fixtures.ContactAliceID))
	require.NoError(t, err)
	before := topicOptOut(t, c, params.TopicID)

	err = c.SiteTopicsArchive(ctx, siteapi.SiteTopicsArchiveParams(params))
	require.NoError(t, err)
	archived := topicOptOut(t, c, params.TopicID)
	assert.Equal(t, before, archived)

	err = c.SiteTopicsUnarchive(ctx, siteapi.SiteTopicsUnarchiveParams(params))
	require.NoError(t, err)
	restored := topicOptOut(t, c, params.TopicID)
	assert.Equal(t, before, restored)
}

func topicOptOut(t *testing.T, c *siteapi.Client, topicID siteapi.EntityID) siteapi.StandingOptOut {
	t.Helper()
	email := acmeChannelOf(t, c, fixtures.ContactAliceID, siteapi.ChannelStateChannelEmail)
	optOut, found := lo.Find(email.OptOuts, func(row siteapi.StandingOptOut) bool {
		return row.SendingSource.Kind == siteapi.SendingSourceKindTopic &&
			row.SendingSource.TopicID == siteapi.NewOptEntityID(topicID)
	})
	require.True(t, found, "the contact is opted out of the Topic")
	return optOut
}
