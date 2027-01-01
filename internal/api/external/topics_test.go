package external_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/topic"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/apilinks"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
)

// topicNames are the names of the Topics in the Workspace's rows, kept or archived.
func topicNames(t *testing.T, env *testhelper.TestEnv, archived bool) []string {
	t.Helper()
	rows, err := scoped.New(env.DB, fixtures.AcmeID).Topic().QueryWithArchived().Where(lo.Ternary(archived, topic.ArchivedAtNotNil(), topic.ArchivedAtIsNil())).All(t.Context())
	require.NoError(t, err)
	return lo.Map(rows, func(r *ent.Topic, _ int) string { return r.Name })
}

// topicsWriter is a client that reads and writes Acme's Topics.
func topicsWriter(t *testing.T, env *testhelper.TestEnv) *externalapi.Client {
	t.Helper()
	return env.ExternalScoped(t, apitokens.ScopeTopicsRead, apitokens.ScopeTopicsWrite)
}

func TestExternalTopicsCreate(t *testing.T) {
	env := testhelper.Setup(t)
	c := topicsWriter(t, env)

	created, err := c.TopicsCreate(t.Context(), &externalapi.CreateTopicInput{Name: "Receipts"}, externalapi.TopicsCreateParams{})

	require.NoError(t, err)
	assert.Equal(t, "Receipts", created.Response.Name)
	assert.Equal(t, testhelper.ETag(int64(created.Response.Revision)), created.ETag)
	row, err := scoped.New(env.DB, fixtures.AcmeID).Topic().Get(t.Context(), testhelper.Key(created.Response.ID))
	require.NoError(t, err)
	assert.Equal(t, "Receipts", row.Name)
	assert.Equal(t, int64(created.Response.Revision), row.Revision)
}

func TestExternalTopicsGet(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeTopicsRead)

	read, err := c.TopicsGet(t.Context(), externalapi.TopicsGetParams{TopicID: entityIDString(fixtures.TopicPromotionsID)})

	require.NoError(t, err)
	assert.Equal(t, fixtures.TopicPromotionsName, read.Response.Name)
	assert.Equal(t, testhelper.ETag(int64(read.Response.Revision)), read.ETag)
}

// The list holds the Workspace's Topics, kept or archived, oldest first, and no other Workspace's.
func TestExternalTopicsList(t *testing.T) {
	for name, tc := range map[string]struct {
		archived bool
		want     []externalapi.EntityID
	}{
		"kept": {false, []externalapi.EntityID{
			entityIDString(fixtures.TopicOptlineOffersID), entityIDString(fixtures.TopicOptlineDigestID), entityIDString(fixtures.TopicOptlineTwiceNamedID),
		}},
		"archived": {true, []externalapi.EntityID{
			entityIDString(fixtures.TopicOptlineArchivedID), entityIDString(fixtures.TopicOptlineRenamedAwayID),
		}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.OptlineID, apitokens.ScopeTopicsRead))

			list, err := c.TopicsList(t.Context(), externalapi.TopicsListParams{
				PageSize: externalapi.NewOptInt32(100), Archived: externalapi.NewOptBool(tc.archived),
			})

			require.NoError(t, err)
			ids := lo.Map(list.Items, func(s externalapi.TopicResource, _ int) externalapi.EntityID { return s.ID })
			assert.Equal(t, tc.want, ids)
		})
	}
}

// A rename is taken on the current revision only.
func TestExternalTopicsRename(t *testing.T) {
	env := testhelper.Setup(t)
	c := topicsWriter(t, env)

	renamed, err := c.TopicsUpdate(t.Context(), &externalapi.UpdateTopicInput{Name: externalapi.NewOptName("Invoices")},
		externalapi.TopicsUpdateParams{TopicID: entityIDString(fixtures.TopicPromotionsID), IfMatch: testhelper.ETag(1)})

	require.NoError(t, err)
	assert.Equal(t, "Invoices", renamed.Response.Name)
	row, err := scoped.New(env.DB, fixtures.AcmeID).Topic().Get(t.Context(), fixtures.TopicPromotionsID)
	require.NoError(t, err)
	assert.Equal(t, "Invoices", row.Name)
	assert.Equal(t, int64(renamed.Response.Revision), row.Revision)
}

func TestExternalTopicsRenameOnAStaleRevisionIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.OptlineID, apitokens.ScopeTopicsWrite))

	_, err := c.TopicsUpdate(t.Context(), &externalapi.UpdateTopicInput{Name: externalapi.NewOptName("Stale")},
		externalapi.TopicsUpdateParams{TopicID: entityIDString(fixtures.TopicOptlineTwiceNamedID), IfMatch: testhelper.ETag(1)})

	testhelper.ExternalRefusal(t, err, http.StatusPreconditionFailed)
	row, err := scoped.New(env.DB, fixtures.OptlineID).Topic().Get(t.Context(), fixtures.TopicOptlineTwiceNamedID)
	require.NoError(t, err)
	assert.Equal(t, fixtures.TopicOptlineTwiceNamedName, row.Name)
}

func TestExternalTopicsArchive(t *testing.T) {
	env := testhelper.Setup(t)
	c := topicsWriter(t, env)

	archived, err := c.TopicsArchive(t.Context(), externalapi.TopicsArchiveParams{TopicID: entityIDString(fixtures.TopicPromotionsID)})

	require.NoError(t, err)
	row, err := scoped.New(env.DB, fixtures.AcmeID).Topic().QueryWithArchived().Where(topic.ID(fixtures.TopicPromotionsID)).Only(t.Context())
	require.NoError(t, err)
	require.NotNil(t, row.ArchivedAt)
	assert.Equal(t, row.ArchivedAt.UTC().Truncate(time.Second), time.Time(archived.Response.ArchivedAt.Value).UTC(), "the answer is in whole seconds")
	kept := topicNames(t, env, false)
	assert.NotContains(t, kept, fixtures.TopicPromotionsName)
}

func TestExternalTopicsRestore(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.OptlineID, apitokens.ScopeTopicsWrite))

	restored, err := c.TopicsUnarchive(t.Context(), externalapi.TopicsUnarchiveParams{TopicID: entityIDString(fixtures.TopicOptlineArchivedID)})

	require.NoError(t, err)
	assert.True(t, restored.Response.ArchivedAt.IsNull())
	row, err := scoped.New(env.DB, fixtures.OptlineID).Topic().Get(t.Context(), fixtures.TopicOptlineArchivedID)
	require.NoError(t, err)
	assert.Nil(t, row.ArchivedAt)
}

// A name is unique among the Topics that are not archived.
func TestExternalATopicNameIsUniqueAmongTheTopicsThatAreNotArchived(t *testing.T) {
	env := testhelper.Setup(t)
	c := topicsWriter(t, env)
	before := topicNames(t, env, false)

	_, err := c.TopicsCreate(t.Context(), &externalapi.CreateTopicInput{Name: fixtures.TopicPromotionsName}, externalapi.TopicsCreateParams{})

	conflict := testhelper.ExternalRefusal(t, err, http.StatusConflict)
	assert.Contains(t, conflict.Detail.Value, fixtures.TopicPromotionsName)
	after := topicNames(t, env, false)
	assert.ElementsMatch(t, before, after)
}

// An archived Topic leaves its name free.
func TestExternalAnArchivedTopicsNameIsFree(t *testing.T) {
	env := testhelper.Setup(t)
	c := topicsWriter(t, env)

	created, err := c.TopicsCreate(t.Context(), &externalapi.CreateTopicInput{Name: fixtures.TopicArchivedName}, externalapi.TopicsCreateParams{})

	require.NoError(t, err)
	row := env.Unscoped.Topic.GetX(t.Context(), testhelper.Key(created.Response.ID))
	assert.Equal(t, fixtures.TopicArchivedName, row.Name)
	assert.Nil(t, row.ArchivedAt)
	archived := env.Unscoped.Topic.GetX(t.Context(), fixtures.TopicArchivedID)
	assert.NotEqual(t, archived.ID, row.ID, "a Topic of its own, not the archived one restored")
	assert.NotNil(t, archived.ArchivedAt)
}

// The restore of an archived Topic is refused once another Topic has its name, naming the name.
// Optline's archived Topic takes the name of its kept one.
func TestExternalARestoreIsRefusedWhenTheNameIsTaken(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.OptlineID, apitokens.ScopeTopicsWrite))

	_, err := c.TopicsUnarchive(t.Context(), externalapi.TopicsUnarchiveParams{TopicID: entityIDString(fixtures.TopicOptlineRenamedAwayID)})

	conflict := testhelper.ExternalRefusal(t, err, http.StatusConflict)
	assert.Contains(t, conflict.Detail.Value, fixtures.TopicOptlineOffersName)
	row, err := scoped.New(env.DB, fixtures.OptlineID).Topic().QueryWithArchived().Where(topic.ID(fixtures.TopicOptlineRenamedAwayID)).Only(t.Context())
	require.NoError(t, err)
	assert.NotNil(t, row.ArchivedAt)
}

// No surface deletes a Topic: the route answers that it does not take the method, and the Topic stays.
func TestExternalNoRouteDeletesATopic(t *testing.T) {
	env := testhelper.Setup(t)
	bearer := env.ScopedBearer(t, apitokens.ScopeTopicsRead, apitokens.ScopeTopicsWrite)

	rec := send(t, env, bearer, http.MethodDelete, apilinks.TopicsGet(string(entityIDString(fixtures.TopicPromotionsID))).String(), "", nil)

	assert.Contains(t, []int{http.StatusNotFound, http.StatusMethodNotAllowed}, rec.Code)
	kept := topicNames(t, env, false)
	assert.Contains(t, kept, fixtures.TopicPromotionsName)
}

// Another Workspace's Topic is not found: not read, renamed, archived or restored.
func TestExternalATopicOfAnotherWorkspaceIsNotFound(t *testing.T) {
	id := entityIDString(fixtures.TopicGlobexID)
	for name, call := range map[string]func(c *externalapi.Client) error{
		"read": func(c *externalapi.Client) error {
			_, err := c.TopicsGet(t.Context(), externalapi.TopicsGetParams{TopicID: id})
			return err
		},
		"rename": func(c *externalapi.Client) error {
			_, err := c.TopicsUpdate(t.Context(), &externalapi.UpdateTopicInput{Name: externalapi.NewOptName("pwned")}, externalapi.TopicsUpdateParams{TopicID: id, IfMatch: testhelper.ETag(1)})
			return err
		},
		"archive": func(c *externalapi.Client) error {
			_, err := c.TopicsArchive(t.Context(), externalapi.TopicsArchiveParams{TopicID: id})
			return err
		},
		"restore": func(c *externalapi.Client) error {
			_, err := c.TopicsUnarchive(t.Context(), externalapi.TopicsUnarchiveParams{TopicID: id})
			return err
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := topicsWriter(t, env)
			before, err := env.Unscoped.Topic.Get(t.Context(), fixtures.TopicGlobexID)
			require.NoError(t, err)

			err = call(c)

			testhelper.ExternalRefusal(t, err, http.StatusNotFound)
			after, err := env.Unscoped.Topic.Get(t.Context(), fixtures.TopicGlobexID)
			require.NoError(t, err)
			assert.Equal(t, before.String(), after.String())
		})
	}
}

// Each write is audited under the token.
func TestExternalEachTopicWriteIsAuditedUnderTheToken(t *testing.T) {
	promotions := entityIDString(fixtures.TopicPromotionsID)
	for name, tc := range map[string]struct {
		action auditaction.Action
		target string
		write  func(c *externalapi.Client) error
	}{
		"create": {"topic.create", "Receipts", func(c *externalapi.Client) error {
			_, err := c.TopicsCreate(t.Context(), &externalapi.CreateTopicInput{Name: "Receipts"}, externalapi.TopicsCreateParams{})
			return err
		}},
		"rename": {"topic.update", "Invoices", func(c *externalapi.Client) error {
			_, err := c.TopicsUpdate(t.Context(), &externalapi.UpdateTopicInput{Name: externalapi.NewOptName("Invoices")}, externalapi.TopicsUpdateParams{TopicID: promotions, IfMatch: testhelper.ETag(1)})
			return err
		}},
		"archive": {"topic.archive", fixtures.TopicPromotionsName, func(c *externalapi.Client) error {
			_, err := c.TopicsArchive(t.Context(), externalapi.TopicsArchiveParams{TopicID: promotions})
			return err
		}},
		"restore": {"topic.unarchive", fixtures.TopicArchivedName, func(c *externalapi.Client) error {
			_, err := c.TopicsUnarchive(t.Context(), externalapi.TopicsUnarchiveParams{TopicID: entityIDString(fixtures.TopicArchivedID)})
			return err
		}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := topicsWriter(t, env)

			err := tc.write(c)

			require.NoError(t, err)
			got := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
			type audited struct {
				action auditaction.Action
				actor  string
				target string
			}
			assert.Equal(t, []audited{{tc.action, events.ActorAPIToken, tc.target}},
				lo.Map(got, func(e *events.AuditEntry, _ int) audited { return audited{e.Action, e.Actor.Kind, e.TargetName} }))
		})
	}
}
