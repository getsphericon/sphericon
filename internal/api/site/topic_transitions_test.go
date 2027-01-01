package site_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/topic"
	"github.com/getsphericon/sphericon/ent/unsubscribe"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// keptTopics are the Topics of the Workspace that are not archived.
func keptTopics(t *testing.T, env *testhelper.TestEnv, workspaceID int64) []int64 {
	t.Helper()
	return env.Unscoped.Topic.Query().Where(topic.WorkspaceID(workspaceID), topic.ArchivedAtIsNil()).Order(ent.Asc(topic.FieldID)).IDsX(t.Context())
}

// The opt-outs of an archived Topic stay (ADR 0100).
func TestSiteTopicsArchive(t *testing.T) {
	env := testhelper.Setup(t)
	tess := env.SiteActor(t, fixtures.TopicStatesOwnerEmail)
	params := siteapi.SiteTopicsArchiveParams{WorkspaceID: eid(fixtures.TopicStatesID), TopicID: eid(fixtures.TopicStatesOffersID)}

	err := tess.SiteTopicsArchive(t.Context(), params)

	require.NoError(t, err)
	kept := keptTopics(t, env, fixtures.TopicStatesID)
	assert.Equal(t, []int64{fixtures.TopicStatesNewsID}, kept)
	optOuts := env.Unscoped.Unsubscribe.Query().Where(unsubscribe.TopicID(fixtures.TopicStatesOffersID)).IDsX(t.Context())
	assert.Equal(t, []int64{fixtures.UnsubscribeTopicStatesOffersID}, optOuts)
}

func TestSiteTopicsUnarchive(t *testing.T) {
	env := testhelper.Setup(t)
	tess := env.SiteActor(t, fixtures.TopicStatesOwnerEmail)
	params := siteapi.SiteTopicsUnarchiveParams{WorkspaceID: eid(fixtures.TopicStatesID), TopicID: eid(fixtures.TopicStatesDigestID)}

	err := tess.SiteTopicsUnarchive(t.Context(), params)

	require.NoError(t, err)
	kept := keptTopics(t, env, fixtures.TopicStatesID)
	assert.Equal(t, []int64{fixtures.TopicStatesOffersID, fixtures.TopicStatesDigestID, fixtures.TopicStatesNewsID}, kept)
	optOuts := env.Unscoped.Unsubscribe.Query().Where(unsubscribe.TopicID(fixtures.TopicStatesDigestID)).IDsX(t.Context())
	assert.Equal(t, []int64{fixtures.UnsubscribeTopicStatesDigestID}, optOuts)
}

// An active Automation and a scheduled or sending Broadcast still use the Topic: the refusal names each.
func TestSiteTopicsArchiveRefusesLiveSenders(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.BcTopicOwnerEmail)
	params := siteapi.SiteTopicsArchiveParams{WorkspaceID: eid(fixtures.BcTopicID), TopicID: eid(fixtures.TopicBcTopicPromotionsID)}

	err := owner.SiteTopicsArchive(t.Context(), params)

	conflict := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Empty(t, conflict.Fields)
	users := usedBy(conflict)
	assert.Equal(t, []string{fixtures.AutomationBcTopicName}, users[siteapi.SiteErrorUsedByKindAutomation])
	assert.ElementsMatch(t, []string{fixtures.BroadcastBcTopicScheduledInTopicName, fixtures.BroadcastBcTopicSendingInTopicName},
		users[siteapi.SiteErrorUsedByKindBroadcast])
	kept := keptTopics(t, env, fixtures.BcTopicID)
	assert.Equal(t, []int64{fixtures.TopicBcTopicPromotionsID, fixtures.TopicBcTopicOtherID}, kept)
}

// A Topic whose name has been taken since is not restored, and the refusal names the name.
func TestSiteTopicsUnarchiveRefusesATakenName(t *testing.T) {
	env := testhelper.Setup(t)
	tess := env.SiteActor(t, fixtures.TopicStatesOwnerEmail)
	params := siteapi.SiteTopicsUnarchiveParams{WorkspaceID: eid(fixtures.TopicStatesID), TopicID: eid(fixtures.TopicStatesNewsArchivedID)}

	err := tess.SiteTopicsUnarchive(t.Context(), params)

	conflict := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Contains(t, conflict.Form.Value, fixtures.TopicStatesNewsArchivedName)
	assert.Empty(t, conflict.Fields)
	kept := keptTopics(t, env, fixtures.TopicStatesID)
	assert.Equal(t, []int64{fixtures.TopicStatesOffersID, fixtures.TopicStatesNewsID}, kept)
}
