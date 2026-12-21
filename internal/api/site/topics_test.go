package site_test

import (
	"bytes"
	"context"
	"io"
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
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID),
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

func createTopic(t *testing.T, c *siteapi.Client, name string) (*siteapi.SiteCreatedTopic, error) {
	t.Helper()
	// test writes: the callers check the Topic this creates, or the refusal of its name
	return c.SiteTopicsCreate(t.Context(), &siteapi.SiteCreateTopicInput{Name: siteapi.Name(name)},
		siteapi.SiteTopicsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
}

func topicParams(id int64) siteapi.SiteTopicsUpdateParams {
	return siteapi.SiteTopicsUpdateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), TopicID: idStr(id)}
}

// Any Member manages Topics in the console: one is created, renamed, archived and restored, and the
// list shows the kept ones, or with the archived filter the archived ones.
func TestSiteAMemberCreatesRenamesArchivesAndRestoresATopic(t *testing.T) {
	env := testhelper.Setup(t)
	var method string
	var hasBody bool
	var status int
	var body []byte
	c := env.SiteActorVia(t, fixtures.MemberMaryEmail,
		siteapi.WithRequestEditor(func(_ context.Context, req *http.Request) error {
			method = req.Method
			hasBody = req.Body != nil && req.Body != http.NoBody
			return nil
		}),
		siteapi.WithResponseEditor(func(_ context.Context, res *http.Response) error {
			var err error
			status = res.StatusCode
			body, err = io.ReadAll(res.Body)
			res.Body = io.NopCloser(bytes.NewReader(body))
			return err
		}),
	)
	ctx := t.Context()

	created, err := createTopic(t, c, "  Receipts  ")
	require.NoError(t, err)
	assertListed(t, c, false, "Receipts")

	err = c.SiteTopicsUpdate(ctx, &siteapi.SiteUpdateTopicInput{Name: "  Receipts and invoices  "}, topicParams(testhelper.Key(created.ID)))
	require.NoError(t, err)
	assertListed(t, c, false, "Receipts and invoices")

	err = c.SiteTopicsArchive(ctx, siteapi.SiteTopicsArchiveParams(topicParams(testhelper.Key(created.ID))))
	require.NoError(t, err)
	assert.Equal(t, http.MethodPost, method)
	assert.False(t, hasBody)
	assert.Equal(t, http.StatusNoContent, status)
	assert.Empty(t, body)
	assertNotListed(t, c, false, "Receipts and invoices")
	assertListed(t, c, true, "Receipts and invoices")

	err = c.SiteTopicsUnarchive(ctx, siteapi.SiteTopicsUnarchiveParams(topicParams(testhelper.Key(created.ID))))
	require.NoError(t, err)
	assert.Equal(t, http.MethodPost, method)
	assert.False(t, hasBody)
	assert.Equal(t, http.StatusNoContent, status)
	assert.Empty(t, body)
	assertListed(t, c, false, "Receipts and invoices")
}

// A Topic is unique by name among those not archived: a second one with the name is refused, naming
// it, and a name an archived Topic holds is free.
func TestSiteATopicNameIsUniqueAmongTheTopicsThatAreNotArchived(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	_, err := createTopic(t, c, "Promotions")
	conflict := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Contains(t, conflict.Fields["name"], "Promotions")

	taken, err := createTopic(t, c, "Receipts")
	require.NoError(t, err)
	err = c.SiteTopicsUpdate(t.Context(), &siteapi.SiteUpdateTopicInput{Name: "Promotions"}, topicParams(testhelper.Key(taken.ID)))
	conflict = testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Contains(t, conflict.Fields["name"], "Promotions")

	_, err = createTopic(t, c, fixtures.TopicArchivedName)
	require.NoError(t, err)
	assertListed(t, c, false, fixtures.TopicArchivedName, "an archived Topic leaves its name free")
}

// Restoring a Topic whose name has been taken since is refused, the problem naming the name, and the
// Topic stays archived; once the other one is renamed it is restored.
func TestSiteRestoringATopicWhoseNameIsTakenIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	taker, err := createTopic(t, c, fixtures.TopicArchivedName)
	require.NoError(t, err)

	err = c.SiteTopicsUnarchive(ctx, siteapi.SiteTopicsUnarchiveParams(topicParams(fixtures.TopicArchivedID)))

	conflict := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Contains(t, conflict.Form.Value, fixtures.TopicArchivedName)
	assert.Empty(t, conflict.Fields)
	assertListed(t, c, true, fixtures.TopicArchivedName, "the Topic stays archived")

	err = c.SiteTopicsUpdate(ctx, &siteapi.SiteUpdateTopicInput{Name: "Announcements"}, topicParams(testhelper.Key(taker.ID)))
	require.NoError(t, err)
	err = c.SiteTopicsUnarchive(ctx, siteapi.SiteTopicsUnarchiveParams(topicParams(fixtures.TopicArchivedID)))
	require.NoError(t, err)
	assertListed(t, c, false, fixtures.TopicArchivedName)
	assertNotListed(t, c, true, fixtures.TopicArchivedName)
}

// An archived Topic is read-only until it is restored (ADR 0100): a rename answers 409.
func TestSiteAnArchivedTopicIsNotRenamed(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	err := c.SiteTopicsUpdate(t.Context(), &siteapi.SiteUpdateTopicInput{Name: "Renamed"}, topicParams(fixtures.TopicArchivedID))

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

	err := c.SiteTopicsUpdate(ctx, &siteapi.SiteUpdateTopicInput{Name: "Taken"}, foreign)
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	err = c.SiteTopicsArchive(ctx, siteapi.SiteTopicsArchiveParams(foreign))
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	err = c.SiteTopicsUnarchive(ctx, siteapi.SiteTopicsUnarchiveParams(foreign))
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
	err = c.SiteTopicsUpdate(ctx, &siteapi.SiteUpdateTopicInput{Name: "Invoices"}, topicParams(id))
	require.NoError(t, err)
	err = c.SiteTopicsArchive(ctx, siteapi.SiteTopicsArchiveParams(topicParams(id)))
	require.NoError(t, err)
	err = c.SiteTopicsUnarchive(ctx, siteapi.SiteTopicsUnarchiveParams(topicParams(id)))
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
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.BcTopicID), PageSize: siteapi.NewOptInt32(100),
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
	id := testhelper.EID[siteapi.EntityID](fixtures.BroadcastBcTopicDraftArchivedTopicID)
	workspace := testhelper.EID[siteapi.EntityID](fixtures.BcTopicID)
	revision := siteapi.Revision(env.BroadcastRevision(ctx, t, fixtures.BroadcastBcTopicDraftArchivedTopicID))

	_, err := c.SiteBroadcastsSchedule(ctx, &siteapi.SiteScheduleBroadcastInput{Revision: revision, Schedule: testhelper.SiteMoment(time.Now().Add(time.Hour))},
		siteapi.SiteBroadcastsScheduleParams{WorkspaceID: workspace, BroadcastID: id})
	scheduleProblem := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	_, err = c.SiteBroadcastsSend(ctx, &siteapi.RevisionInput{Revision: revision}, siteapi.SiteBroadcastsSendParams{WorkspaceID: workspace, BroadcastID: id})
	sendProblem := testhelper.SiteRefusal(t, err, http.StatusBadRequest)

	assert.Contains(t, map[string]string(scheduleProblem.Fields), "topicId", "the refusal is placed on topicId")
	assert.Contains(t, map[string]string(sendProblem.Fields), "topicId", "the refusal is placed on topicId")
	got, err := c.SiteBroadcastsGet(ctx, siteapi.SiteBroadcastsGetParams{WorkspaceID: workspace, BroadcastID: id})
	require.NoError(t, err)
	assert.Equal(t, siteapi.BroadcastSendStateDraft, got.SendState)
}
