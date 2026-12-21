package external_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func listedTopicNames(t *testing.T, c *externalapi.Client, archived bool) []string {
	t.Helper()
	list, err := c.TopicsList(t.Context(), externalapi.TopicsListParams{
		Limit:    externalapi.NewOptInt32(100),
		Archived: externalapi.NewOptBool(archived),
	})
	require.NoError(t, err)
	return lo.Map(list.Items, func(s externalapi.TopicResource, _ int) string { return s.Name })
}

// assertListed asserts that the list of kept Topics, or with archived of the archived ones, holds the
// name; assertNotListed that it does not.
func assertListed(t *testing.T, c *externalapi.Client, archived bool, name string, msgAndArgs ...any) {
	t.Helper()
	names := listedTopicNames(t, c, archived)
	assert.Contains(t, names, name, msgAndArgs...)
}

func assertNotListed(t *testing.T, c *externalapi.Client, archived bool, name string, msgAndArgs ...any) {
	t.Helper()
	names := listedTopicNames(t, c, archived)
	assert.NotContains(t, names, name, msgAndArgs...)
}

// /api creates, reads, renames on its revision, archives and restores a Topic, and lists the kept
// ones or the archived ones.
func TestExternalTopicsAreCreatedRenamedArchivedAndRestored(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeTopicsRead, apitokens.ScopeTopicsWrite)
	ctx := t.Context()

	created, err := c.TopicsCreate(ctx, &externalapi.CreateTopicInput{Name: "Receipts"}, externalapi.TopicsCreateParams{})
	require.NoError(t, err)
	assert.Equal(t, "Receipts", created.Response.Name)
	assert.Equal(t, testhelper.ETag(int64(created.Response.Revision)), created.ETag)
	assertListed(t, c, false, "Receipts")

	read, err := c.TopicsGet(ctx, externalapi.TopicsGetParams{TopicID: created.Response.ID})
	require.NoError(t, err)
	assert.Equal(t, "Receipts", read.Response.Name)

	renamed, err := c.TopicsUpdate(ctx, &externalapi.UpdateTopicInput{Name: externalapi.NewOptName("Invoices")},
		externalapi.TopicsUpdateParams{TopicID: created.Response.ID, IfMatch: read.ETag})
	require.NoError(t, err)
	assert.Equal(t, "Invoices", renamed.Response.Name)

	_, err = c.TopicsUpdate(ctx, &externalapi.UpdateTopicInput{Name: externalapi.NewOptName("Stale")},
		externalapi.TopicsUpdateParams{TopicID: created.Response.ID, IfMatch: read.ETag})
	testhelper.ExternalRefusal(t, err, http.StatusPreconditionFailed)

	archived, err := c.TopicsArchive(ctx, externalapi.TopicsArchiveParams{TopicID: created.Response.ID})
	require.NoError(t, err)
	assert.False(t, archived.Response.ArchivedAt.IsNull())
	assertNotListed(t, c, false, "Invoices")
	assertListed(t, c, true, "Invoices")

	restored, err := c.TopicsUnarchive(ctx, externalapi.TopicsUnarchiveParams{TopicID: created.Response.ID})
	require.NoError(t, err)
	assert.True(t, restored.Response.ArchivedAt.IsNull())
	assertListed(t, c, false, "Invoices")
}

// A name is unique among the Topics that are not archived; an archived Topic's name is free, and its
// restore is refused once another Topic has it, naming the name.
func TestExternalATopicNameIsUniqueAmongTheTopicsThatAreNotArchived(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeTopicsRead, apitokens.ScopeTopicsWrite)
	ctx := t.Context()

	_, err := c.TopicsCreate(ctx, &externalapi.CreateTopicInput{Name: fixtures.TopicPromotionsName}, externalapi.TopicsCreateParams{})
	conflict := testhelper.ExternalRefusal(t, err, http.StatusConflict)
	assert.Contains(t, conflict.Detail.Value, fixtures.TopicPromotionsName)

	_, err = c.TopicsCreate(ctx, &externalapi.CreateTopicInput{Name: fixtures.TopicArchivedName}, externalapi.TopicsCreateParams{})
	require.NoError(t, err, "an archived Topic leaves its name free")

	_, err = c.TopicsUnarchive(ctx, externalapi.TopicsUnarchiveParams{TopicID: entityIDString(fixtures.TopicArchivedID)})
	conflict = testhelper.ExternalRefusal(t, err, http.StatusConflict)
	assert.Contains(t, conflict.Detail.Value, fixtures.TopicArchivedName)
}

// No surface deletes a Topic: the route answers that it does not take the method, and the Topic stays.
func TestExternalNoRouteDeletesATopic(t *testing.T) {
	env := testhelper.Setup(t)
	bearer := env.ScopedBearer(t, apitokens.ScopeTopicsRead, apitokens.ScopeTopicsWrite)

	rec := send(t, env, bearer, http.MethodDelete, "/api/topics/"+string(entityIDString(fixtures.TopicPromotionsID)), "", nil)

	assert.Contains(t, []int{http.StatusNotFound, http.StatusMethodNotAllowed}, rec.Code)
	c := env.ExternalScoped(t, apitokens.ScopeTopicsRead)
	assertListed(t, c, false, fixtures.TopicPromotionsName)
}

// A token without topics:write cannot write, and one without topics:read cannot read.
func TestExternalTopicsScopes(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	id := entityIDString(fixtures.TopicPromotionsID)

	ro := env.ExternalScoped(t, apitokens.ScopeTopicsRead)
	_, err := ro.TopicsCreate(ctx, &externalapi.CreateTopicInput{Name: "x"}, externalapi.TopicsCreateParams{})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	_, err = ro.TopicsUpdate(ctx, &externalapi.UpdateTopicInput{}, externalapi.TopicsUpdateParams{TopicID: id, IfMatch: testhelper.ETag(1)})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	_, err = ro.TopicsArchive(ctx, externalapi.TopicsArchiveParams{TopicID: id})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	_, err = ro.TopicsUnarchive(ctx, externalapi.TopicsUnarchiveParams{TopicID: id})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)

	wo := env.ExternalScoped(t, apitokens.ScopeTopicsWrite)
	_, err = wo.TopicsList(ctx, externalapi.TopicsListParams{})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	_, err = wo.TopicsGet(ctx, externalapi.TopicsGetParams{TopicID: id})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)

	other := env.ExternalScoped(t, apitokens.ScopeSegmentsRead, apitokens.ScopeSegmentsWrite)
	_, err = other.TopicsList(ctx, externalapi.TopicsListParams{})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
}

// Another Workspace's Topic is not found: not listed, read, renamed, archived or restored.
func TestExternalATopicOfAnotherWorkspaceIsNotFound(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeTopicsRead, apitokens.ScopeTopicsWrite)
	id := entityIDString(fixtures.TopicGlobexID)

	_, err := c.TopicsGet(ctx, externalapi.TopicsGetParams{TopicID: id})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
	_, err = c.TopicsUpdate(ctx, &externalapi.UpdateTopicInput{Name: externalapi.NewOptName("pwned")}, externalapi.TopicsUpdateParams{TopicID: id, IfMatch: testhelper.ETag(1)})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
	_, err = c.TopicsArchive(ctx, externalapi.TopicsArchiveParams{TopicID: id})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
	_, err = c.TopicsUnarchive(ctx, externalapi.TopicsUnarchiveParams{TopicID: id})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
	list, err := c.TopicsList(ctx, externalapi.TopicsListParams{})
	require.NoError(t, err)
	for _, topic := range list.Items {
		assert.NotEqual(t, id, topic.ID, "another tenant's topic leaked")
	}
}

// Each write is audited under the token.
func TestExternalEachTopicWriteIsAuditedUnderTheToken(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeTopicsRead, apitokens.ScopeTopicsWrite)
	ctx := t.Context()

	created, err := c.TopicsCreate(ctx, &externalapi.CreateTopicInput{Name: "Receipts"}, externalapi.TopicsCreateParams{})
	require.NoError(t, err)
	_, err = c.TopicsUpdate(ctx, &externalapi.UpdateTopicInput{Name: externalapi.NewOptName("Invoices")}, externalapi.TopicsUpdateParams{TopicID: created.Response.ID, IfMatch: created.ETag})
	require.NoError(t, err)
	_, err = c.TopicsArchive(ctx, externalapi.TopicsArchiveParams{TopicID: created.Response.ID})
	require.NoError(t, err)
	_, err = c.TopicsUnarchive(ctx, externalapi.TopicsUnarchiveParams{TopicID: created.Response.ID})
	require.NoError(t, err)

	got := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	actions := lo.Map(got, func(e *events.AuditEntry, _ int) string { return e.Action })
	assert.Equal(t, []string{"topic.create", "topic.update", "topic.archive", "topic.unarchive"}, actions)
	assert.Equal(t, events.ActorAPIToken, got[0].Actor.Kind)
	assert.Equal(t, "Receipts", got[0].TargetName)
}
