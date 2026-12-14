package site_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// shownList is a list of authors as a read shows them, without their moments and token ids.
func shownList(authors []siteapi.Author) []shown {
	return lo.Map(authors, func(a siteapi.Author, _ int) shown {
		return shown{
			Kind: a.Kind, UserID: a.User.Value.ID, UserName: a.User.Value.Name, TokenName: a.Token.Value.Name,
			ClientName: a.Client.Value.Name, ClientHost: a.Client.Value.Host,
		}
	})
}

// segmentOf reads the Acme Segment id through /site, as its Owner.
func segmentOf(t *testing.T, env *testhelper.TestEnv, id int64) *siteapi.SiteSegmentResource {
	t.Helper()
	s, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteSegmentsGet(t.Context(),
		siteapi.SiteSegmentsGetParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: testhelper.EID[siteapi.EntityId](id)})
	require.NoError(t, err)
	return s
}

// renameSegmentOverAPI renames the Acme Segment id through /api with the bearer.
func renameSegmentOverAPI(t *testing.T, env *testhelper.TestEnv, bearer string, id int64, name string) {
	t.Helper()
	revision := segmentOf(t, env, id).Revision
	// test writes: callers assert the authors the rename adds, or that the review names only the last writer of the Segment after it
	_, err := env.ExternalWithToken(t, bearer).SegmentsUpdate(t.Context(),
		&externalapi.UpdateSegmentInput{Name: externalapi.NewOptName(externalapi.Name(name))},
		externalapi.SegmentsUpdateParams{ID: testhelper.EID[externalapi.EntityId](id), IfMatch: testhelper.ETag(int64(revision))})
	require.NoError(t, err)
}

// renameSegmentInApp renames the Acme Segment id in the app, as the User with email.
func renameSegmentInApp(t *testing.T, env *testhelper.TestEnv, email string, id int64, name string) *siteapi.SiteSegmentResource {
	t.Helper()
	// test writes: the edit whose author the Segment lists
	res, err := env.SiteActor(t, email).SiteSegmentsUpdate(t.Context(),
		&siteapi.SiteUpdateSegmentInput{Name: siteapi.NewOptName(siteapi.Name(name))},
		siteapi.SiteSegmentsUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: testhelper.EID[siteapi.EntityId](id)})
	require.NoError(t, err)
	return res
}

// An Agent connection makes a Segment and edits it, then a User edits it in the app: every read lists
// both, the Agent connection with its User and client, each with its first and last write (ADR 0132).
func TestASegmentListsTheAgentConnectionAndTheUserThatWroteIt(t *testing.T) {
	env := testhelper.Setup(t)
	agent := env.MetadataClientBearer(t, fixtures.MemberMaryEmail, apitokens.ScopeSegmentsRead, apitokens.ScopeSegmentsWrite)
	// test writes: the agent's create over the external API is the Segment whose author is listed
	created, err := env.ExternalWithToken(t, agent).SegmentsCreate(t.Context(), &externalapi.CreateSegmentInput{
		Name:      "Agent's audience",
		Condition: testhelper.ConditionInput[externalapi.SegmentConditionInput](t, `{"kind":"group","combinator":"and","entries":[]}`),
	}, externalapi.SegmentsCreateParams{})
	require.NoError(t, err)
	id := testhelper.Key(created.Response.ID)
	firstWrite := segmentOf(t, env, id).Authors[0].FirstWriteAt
	renameSegmentOverAPI(t, env, agent, id, "Agent's audience, again")

	updated := renameSegmentInApp(t, env, fixtures.OwnerJohnEmail, id, "John's audience")

	want := []shown{
		{Kind: siteapi.AuthorKindAgentConnection, UserID: siteapi.NewOptEntityId(testhelper.EID[siteapi.EntityId](fixtures.MemberMaryID)), UserName: fixtures.MemberMaryName,
			TokenName: "Example Agent", ClientName: "Example Agent", ClientHost: siteapi.NewNilString("agent.example")},
		{Kind: siteapi.AuthorKindUser, UserID: siteapi.NewOptEntityId(testhelper.EID[siteapi.EntityId](fixtures.OwnerJohnID)), UserName: fixtures.OwnerJohnName},
	}
	read := segmentOf(t, env, id)
	assert.Equal(t, want, shownList(read.Authors))
	assert.Equal(t, want, shownList(updated.Authors), "the update's answer lists them too")
	agentConnection, john := read.Authors[0], read.Authors[1]
	// The API shows whole seconds, so two writes in one second read alike: the second write keeps
	// the first write's moment and never puts the last one before it.
	assert.Equal(t, firstWrite, agentConnection.FirstWriteAt, "the Agent connection's second write kept its first write")
	assert.False(t, time.Time(agentConnection.LastWriteAt).Before(time.Time(agentConnection.FirstWriteAt)), "the last write is not before the first")
	assert.False(t, time.Time(john.FirstWriteAt).Before(time.Time(agentConnection.LastWriteAt)), "John wrote after the Agent connection")

	page, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteSegmentsList(t.Context(), siteapi.SiteSegmentsListParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), PageSize: siteapi.NewOptInt32(100),
	})
	require.NoError(t, err)
	listed, found := lo.Find(page.Items, func(s siteapi.SiteSegmentResource) bool { return testhelper.Key(s.ID) == id })
	require.True(t, found)
	assert.Equal(t, want, shownList(listed.Authors), "the list shows them too")

	api, err := env.ExternalWithToken(t, agent).SegmentsGet(t.Context(), externalapi.SegmentsGetParams{ID: testhelper.EID[externalapi.EntityId](id)})
	require.NoError(t, err)
	apiKinds := lo.Map(api.Response.Authors, func(a externalapi.Author, _ int) externalapi.AuthorKind { return a.Kind })
	assert.Equal(t, []externalapi.AuthorKind{externalapi.AuthorKindAgentConnection, externalapi.AuthorKindUser}, apiKinds, "/api reads the same")
}

// The answer of a create names its author.
func TestASegmentsCreateAnswersWithItsAuthor(t *testing.T) {
	env := testhelper.Setup(t)

	created, err := env.SiteActor(t, fixtures.MemberMaryEmail).SiteSegmentsCreate(t.Context(), &siteapi.CreateSegmentInput{
		Name:      "Mary's audience",
		Condition: testhelper.ConditionInput[siteapi.SegmentConditionInput](t, `{"kind":"group","combinator":"and","entries":[]}`),
	}, siteapi.SiteSegmentsCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})

	require.NoError(t, err)
	assert.Equal(t, []shown{{Kind: siteapi.AuthorKindUser, UserID: siteapi.NewOptEntityId(testhelper.EID[siteapi.EntityId](fixtures.MemberMaryID)), UserName: fixtures.MemberMaryName}},
		shownList(created.Authors))
}

// Archiving and unarchiving a Segment is no author's write: only its name and Condition are.
func TestArchivingASegmentIsNoAuthorsWrite(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	renameSegmentInApp(t, env, fixtures.MemberMaryEmail, fixtures.SegmentNewsletterID, "Renamed by Mary")
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)

	archived, err := john.SiteSegmentsArchive(ctx, siteapi.SiteSegmentsArchiveParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: testhelper.EID[siteapi.EntityId](fixtures.SegmentNewsletterID)})
	require.NoError(t, err)
	_, err = john.SiteSegmentsUnarchive(ctx, siteapi.SiteSegmentsUnarchiveParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: testhelper.EID[siteapi.EntityId](fixtures.SegmentNewsletterID)})
	require.NoError(t, err)

	mary := []shown{{Kind: siteapi.AuthorKindUser, UserID: siteapi.NewOptEntityId(testhelper.EID[siteapi.EntityId](fixtures.MemberMaryID)), UserName: fixtures.MemberMaryName}}
	assert.Equal(t, mary, shownList(archived.Authors), "the archive's answer lists the authors")
	newsletter := segmentOf(t, env, fixtures.SegmentNewsletterID)
	assert.Equal(t, mary, shownList(newsletter.Authors))
}

// The review of a Broadcast sent to a Segment names who last changed the Segment: a User, then an
// Agent connection, then another User wrote it, and the last of them is named (ADR 0132).
func TestTheReviewNamesTheSegmentsLastAuthor(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	agent := env.MetadataClientBearer(t, fixtures.MemberMaryEmail, apitokens.ScopeSegmentsRead, apitokens.ScopeSegmentsWrite)
	renameSegmentInApp(t, env, fixtures.MemberMaryEmail, fixtures.SegmentNewsletterID, "by Mary")
	renameSegmentOverAPI(t, env, agent, fixtures.SegmentNewsletterID, "by an agent")
	renameSegmentInApp(t, env, fixtures.AdminAliceEmail, fixtures.SegmentNewsletterID, "by Alice")
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	_, err := john.SiteEmailBroadcastsUpdate(ctx, testhelper.SiteEmailEdit(ctx, t, john, fixtures.AcmeID, fixtures.BroadcastDraftID, func(in *siteapi.SiteUpdateEmailBroadcastInput) {
		in.SegmentId = siteapi.NewNilEntityId(testhelper.EID[siteapi.EntityId](fixtures.SegmentNewsletterID))
	}), siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: testhelper.EID[siteapi.EntityId](fixtures.BroadcastDraftID)})
	require.NoError(t, err)

	got := reviewOf(t, env, fixtures.BroadcastDraftID)

	require.True(t, got.SegmentAuthor.Set)
	assert.Equal(t, []shown{{Kind: siteapi.AuthorKindUser, UserID: siteapi.NewOptEntityId(testhelper.EID[siteapi.EntityId](fixtures.AdminAliceID)), UserName: fixtures.AdminAliceName}},
		shownList([]siteapi.Author{got.SegmentAuthor.Value}))
}

// A Broadcast sent to every Contact has no Segment author in its review.
func TestTheReviewOfABroadcastToEveryContactNamesNoSegmentAuthor(t *testing.T) {
	env := testhelper.Setup(t)
	renameSegmentInApp(t, env, fixtures.MemberMaryEmail, fixtures.SegmentNewsletterID, "by Mary")

	got := reviewOf(t, env, fixtures.BroadcastDraftID)

	assert.False(t, got.SegmentAuthor.Set)
}
