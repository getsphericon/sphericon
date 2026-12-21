package site_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func listTopicNames(t *testing.T, c *siteapi.Client, archived bool) []string {
	t.Helper()
	list, err := c.SiteTopicsList(t.Context(), siteapi.SiteTopicsListParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID),
		PageSize:    siteapi.NewOptInt32(100),
		Archived:    siteapi.NewOptBool(archived),
	})
	require.NoError(t, err)
	return lo.Map(list.Items, func(s siteapi.SiteTopicResource, _ int) string { return s.Name })
}

// assertListed asserts that the list of kept Topics, or with archived of the archived ones, holds the
// name; assertNotListed that it does not.
func assertListed(t *testing.T, c *siteapi.Client, archived bool, name string, msgAndArgs ...any) {
	t.Helper()
	names := listTopicNames(t, c, archived)
	assert.Contains(t, names, name, msgAndArgs...)
}

func assertNotListed(t *testing.T, c *siteapi.Client, archived bool, name string, msgAndArgs ...any) {
	t.Helper()
	names := listTopicNames(t, c, archived)
	assert.NotContains(t, names, name, msgAndArgs...)
}

func createTopic(t *testing.T, c *siteapi.Client, name string) (*siteapi.SiteTopicResource, error) {
	t.Helper()
	// test writes: the callers check the Topic this creates, or the refusal of its name
	return c.SiteTopicsCreate(t.Context(), &siteapi.CreateTopicInput{Name: siteapi.Name(name)},
		siteapi.SiteTopicsCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
}

func topicParams(id int64) siteapi.SiteTopicsUpdateParams {
	return siteapi.SiteTopicsUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), TopicId: idStr(id)}
}

// Any Member manages Topics in the console: one is created, renamed, archived and restored, and the
// list shows the kept ones, or with the archived filter the archived ones.
func TestSiteAMemberCreatesRenamesArchivesAndRestoresATopic(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.MemberMaryEmail)
	ctx := t.Context()

	created, err := createTopic(t, c, "  Receipts  ")
	require.NoError(t, err)
	assert.Equal(t, "Receipts", created.Name, "the name is trimmed")
	assert.True(t, created.ArchivedAt.IsNull())
	assertListed(t, c, false, "Receipts")

	renamed, err := c.SiteTopicsUpdate(ctx, &siteapi.SiteUpdateTopicInput{Name: siteapi.NewOptName("Receipts and invoices")}, topicParams(testhelper.Key(created.ID)))
	require.NoError(t, err)
	assert.Equal(t, "Receipts and invoices", renamed.Name)
	assert.Equal(t, created.Revision+1, renamed.Revision)

	archived, err := c.SiteTopicsArchive(ctx, siteapi.SiteTopicsArchiveParams(topicParams(testhelper.Key(created.ID))))
	require.NoError(t, err)
	assert.False(t, archived.ArchivedAt.IsNull())
	assertNotListed(t, c, false, "Receipts and invoices")
	assertListed(t, c, true, "Receipts and invoices")

	restored, err := c.SiteTopicsUnarchive(ctx, siteapi.SiteTopicsUnarchiveParams(topicParams(testhelper.Key(created.ID))))
	require.NoError(t, err)
	assert.True(t, restored.ArchivedAt.IsNull())
	assertListed(t, c, false, "Receipts and invoices")
}

// A Topic is unique by name among those not archived: a second one with the name is refused, naming
// it, and a name an archived Topic holds is free.
func TestSiteATopicNameIsUniqueAmongTheTopicsThatAreNotArchived(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	_, err := createTopic(t, c, "Promotions")
	conflict := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Contains(t, testhelper.SiteMessage(conflict), "Promotions")

	taken, err := createTopic(t, c, "Receipts")
	require.NoError(t, err)
	_, err = c.SiteTopicsUpdate(t.Context(), &siteapi.SiteUpdateTopicInput{Name: siteapi.NewOptName("Promotions")}, topicParams(testhelper.Key(taken.ID)))
	conflict = testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Contains(t, testhelper.SiteMessage(conflict), "Promotions")

	free, err := createTopic(t, c, fixtures.TopicArchivedName)
	require.NoError(t, err)
	assert.Equal(t, fixtures.TopicArchivedName, free.Name, "an archived Topic leaves its name free")
}

// Restoring a Topic whose name has been taken since is refused, the problem naming the name, and the
// Topic stays archived; once the other one is renamed it is restored.
func TestSiteRestoringATopicWhoseNameIsTakenIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	taker, err := createTopic(t, c, fixtures.TopicArchivedName)
	require.NoError(t, err)

	_, err = c.SiteTopicsUnarchive(ctx, siteapi.SiteTopicsUnarchiveParams(topicParams(fixtures.TopicArchivedID)))

	conflict := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Contains(t, testhelper.SiteMessage(conflict), fixtures.TopicArchivedName)
	assertListed(t, c, true, fixtures.TopicArchivedName, "the Topic stays archived")

	_, err = c.SiteTopicsUpdate(ctx, &siteapi.SiteUpdateTopicInput{Name: siteapi.NewOptName("Announcements")}, topicParams(testhelper.Key(taker.ID)))
	require.NoError(t, err)
	restored, err := c.SiteTopicsUnarchive(ctx, siteapi.SiteTopicsUnarchiveParams(topicParams(fixtures.TopicArchivedID)))
	require.NoError(t, err)
	assert.True(t, restored.ArchivedAt.IsNull())
}

// An archived Topic is read-only until it is restored (ADR 0100): a rename answers 409.
func TestSiteAnArchivedTopicIsNotRenamed(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	_, err := c.SiteTopicsUpdate(t.Context(), &siteapi.SiteUpdateTopicInput{Name: siteapi.NewOptName("Renamed")}, topicParams(fixtures.TopicArchivedID))

	testhelper.SiteRefusal(t, err, http.StatusConflict)
}

// A blank name is refused.
func TestSiteATopicNeedsAName(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	_, err := createTopic(t, c, "   ")

	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
}

// Another Workspace's Topic is not found, however it is reached.
func TestSiteATopicOfAnotherWorkspaceIsNotFound(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	foreign := topicParams(fixtures.TopicGlobexID)

	_, err := c.SiteTopicsGet(ctx, siteapi.SiteTopicsGetParams(foreign))
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	_, err = c.SiteTopicsUpdate(ctx, &siteapi.SiteUpdateTopicInput{Name: siteapi.NewOptName("Taken")}, foreign)
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	_, err = c.SiteTopicsArchive(ctx, siteapi.SiteTopicsArchiveParams(foreign))
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	_, err = c.SiteTopicsUnarchive(ctx, siteapi.SiteTopicsUnarchiveParams(foreign))
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	names := listTopicNames(t, c, false)
	assert.NotContains(t, names, fixtures.TopicGlobexName, "the list is the Workspace's own, not Globex's too")
}

// Each write is in the Audit log under the User that made it.
func TestSiteEachTopicWriteIsAudited(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()

	created, err := createTopic(t, c, "Receipts")
	require.NoError(t, err)
	id := testhelper.Key(created.ID)
	_, err = c.SiteTopicsUpdate(ctx, &siteapi.SiteUpdateTopicInput{Name: siteapi.NewOptName("Invoices")}, topicParams(id))
	require.NoError(t, err)
	_, err = c.SiteTopicsArchive(ctx, siteapi.SiteTopicsArchiveParams(topicParams(id)))
	require.NoError(t, err)
	_, err = c.SiteTopicsUnarchive(ctx, siteapi.SiteTopicsUnarchiveParams(topicParams(id)))
	require.NoError(t, err)

	got := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	assert.Equal(t, []string{"topic.create", "topic.update", "topic.archive", "topic.unarchive"}, auditActions(got))
	assert.Equal(t, "Receipts", got[0].TargetName)
	assert.Equal(t, events.ActorUser, got[0].Actor.Kind)
}

// The Topic's page lists the Broadcasts that belong to it, with their state (ADR 0276): BcTopic's
// Promotions holds a draft, a scheduled and a sending one.
func TestSiteATopicListsItsBroadcasts(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.BcTopicOwnerEmail)

	list, err := c.SiteTopicsList(t.Context(), siteapi.SiteTopicsListParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.BcTopicID), PageSize: siteapi.NewOptInt32(100),
	})
	require.NoError(t, err)

	promotions, found := lo.Find(list.Items, func(s siteapi.SiteTopicResource) bool { return s.Name == fixtures.TopicBcTopicPromotionsName })
	require.True(t, found)
	listed := lo.Map(promotions.Broadcasts, func(b siteapi.SiteTopicBroadcast, _ int) string { return b.Name + ":" + string(b.SendState) })
	assert.ElementsMatch(t, []string{
		fixtures.BroadcastBcTopicDraftInTopicName + ":draft",
		fixtures.BroadcastBcTopicScheduledInTopicName + ":scheduled",
		fixtures.BroadcastBcTopicSendingInTopicName + ":sending",
	}, listed)
}

// A draft whose Topic was archived since cannot be scheduled or sent now (ADR 0276): the refusal is
// the Topic's, and the draft stays a draft.
func TestSiteADraftOfAnArchivedTopicIsRefusedSchedulingAndSendingNow(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.BcTopicOwnerEmail)
	ctx := t.Context()
	id := testhelper.EID[siteapi.EntityId](fixtures.BroadcastBcTopicDraftArchivedTopicID)
	workspace := testhelper.EID[siteapi.EntityId](fixtures.BcTopicID)
	revision := siteapi.Revision(env.BroadcastRevision(ctx, t, fixtures.BroadcastBcTopicDraftArchivedTopicID))

	_, err := c.SiteBroadcastsSchedule(ctx, &siteapi.SiteScheduleBroadcastInput{Revision: revision, Schedule: testhelper.SiteMoment(time.Now().Add(time.Hour))},
		siteapi.SiteBroadcastsScheduleParams{WorkspaceId: workspace, BroadcastId: id})
	scheduleProblem := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	_, err = c.SiteBroadcastsSend(ctx, &siteapi.RevisionInput{Revision: revision}, siteapi.SiteBroadcastsSendParams{WorkspaceId: workspace, BroadcastId: id})
	sendProblem := testhelper.SiteRefusal(t, err, http.StatusBadRequest)

	assert.Contains(t, map[string]string(scheduleProblem.Fields), "topicId", "the refusal is placed on topicId")
	assert.Contains(t, map[string]string(sendProblem.Fields), "topicId", "the refusal is placed on topicId")
	got, err := c.SiteBroadcastsGet(ctx, siteapi.SiteBroadcastsGetParams{WorkspaceId: workspace, BroadcastId: id})
	require.NoError(t, err)
	assert.Equal(t, siteapi.BroadcastSendStateDraft, got.SendState)
}
