package site_test

import (
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/apitoken"
	"github.com/getsphericon/sphericon/ent/membership"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/userdeletion"
	"github.com/getsphericon/sphericon/internal/vocabulary/authorkind"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// The Users of Acme as they act in the app, and its API token.
var (
	johnInApp   = events.SessionActor(fixtures.OwnerJohnID, fixtures.OwnerJohnName)
	aliceInApp  = events.SessionActor(fixtures.AdminAliceID, fixtures.AdminAliceName)
	maryInApp   = events.SessionActor(fixtures.MemberMaryID, fixtures.MemberMaryName)
	anchorToken = events.APITokenActor(events.ActorToken{ID: fixtures.AnchorTokenID, Name: fixtures.AnchorTokenName})
)

// actingAs is Acme's scope as the actor's request has it.
func actingAs(env *testhelper.TestEnv, actor events.Actor) *ent.Scoped {
	return env.DB.Scoped(fixtures.AcmeID).As(actor, env.Bus)
}

// renameAs renames the Acme draft Broadcast through its module, as the actor.
func renameAs(t *testing.T, env *testhelper.TestEnv, actor events.Actor, name string) {
	t.Helper()
	// test writes: the rename is the edit since which the operation under test runs
	_, err := testhelper.Module[*broadcasts.Module](env).UpdateOn(t.Context(), actingAs(env, actor),
		broadcasts.OnChannel{Channel: channels.Email, ID: fixtures.BroadcastDraftID}, broadcasts.UpdateInput{Name: patch.Set(name)})
	require.NoError(t, err)
}

// scheduleAs schedules the Acme Broadcast id through its module, as the actor.
func scheduleAs(t *testing.T, env *testhelper.TestEnv, actor events.Actor, id int64) {
	t.Helper()
	// test writes: the schedule is the state the operation under test starts from
	_, err := testhelper.Module[*broadcasts.Module](env).Schedule(t.Context(), actingAs(env, actor), id, broadcasts.ScheduleInput{
		Revision: env.BroadcastRevision(t.Context(), t, id), Schedule: broadcasts.Moment{At: time.Now().Add(time.Hour)},
	})
	require.NoError(t, err)
}

// unscheduleAs returns the Acme Broadcast id to draft through its module, as the actor.
func unscheduleAs(t *testing.T, env *testhelper.TestEnv, actor events.Actor, id int64) {
	t.Helper()
	// test writes: the unschedule is the state the operation under test starts from
	_, err := testhelper.Module[*broadcasts.Module](env).Unschedule(t.Context(), actingAs(env, actor), id)
	require.NoError(t, err)
}

// reviewOf reads the review of the Acme Broadcast id through /ui, as its Owner.
func reviewOf(t *testing.T, env *testhelper.TestEnv, id int64) *siteapi.SiteBroadcastReview {
	t.Helper()
	r, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteBroadcastsReview(t.Context(),
		siteapi.SiteBroadcastsReviewParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(id)})
	require.NoError(t, err)
	return r
}

// shown is an author as a review shows it, without its moments and token id.
type shown struct {
	Kind       siteapi.AuthorKind
	UserID     siteapi.OptEntityID
	UserName   string
	TokenName  string
	ClientName string
	ClientHost siteapi.NilString
}

func shownAuthors(r *siteapi.SiteBroadcastReview) []shown {
	return lo.Map(r.Authors, func(a siteapi.Author, _ int) shown {
		return shown{
			Kind: a.Kind, UserID: a.User.Value.ID, UserName: a.User.Value.Name, TokenName: a.Token.Value.Name,
			ClientName: a.Client.Value.Name, ClientHost: a.Client.Value.Host,
		}
	})
}

// unapprovedAuthors is who wrote the Acme Broadcast id since it was last scheduled or sent, without their
// token ids: no answer of a write shows it.
func unapprovedAuthors(t *testing.T, env *testhelper.TestEnv, id int64) []ent.Author {
	t.Helper()
	records, err := env.DB.Scoped(fixtures.AcmeID).BroadcastAuthor().Unapproved(t.Context(), id)
	require.NoError(t, err)
	return lo.Map(records, func(r ent.AuthorRecord, _ int) ent.Author {
		r.TokenID = nil
		return r.Author
	})
}

// The review lists every author since the last Schedule, earliest first (ADR 0132): the Agent
// connection with the User it acts for and its client's self-declared name and host, a Personal
// token with its User, the Workspace's API token with its name and no User, and a User in the app.
// One author writing twice is one author.
func TestTheReviewListsEachCredentialAsItsOwnAuthor(t *testing.T) {
	env := testhelper.Setup(t)
	agentToken := env.Unscoped.APIToken.Query().
		Where(apitoken.WorkspaceID(fixtures.AcmeID), apitoken.Name("Example Agent")).Order(ent.Asc(apitoken.FieldID)).FirstX(t.Context())
	personal := events.PersonalTokenActor(fixtures.MemberMaryID, fixtures.MemberMaryName,
		events.ActorToken{ID: fixtures.AcmeMaryPersonalTokenID, Name: fixtures.AcmeMaryPersonalTokenName})
	renameAs(t, env, events.AgentConnectionActor(fixtures.MemberMaryID, fixtures.MemberMaryName,
		events.ActorToken{ID: agentToken.ID, Name: agentToken.Name}, events.AgentConnectionClient{Name: "Example Agent", Host: "agent.example"}), "by an agent")
	renameAs(t, env, personal, "by a script")
	renameAs(t, env, anchorToken, "by an integration")
	renameAs(t, env, johnInApp, "by John")
	renameAs(t, env, personal, "by a script again")
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteBroadcastsReviewParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastDraftID)}

	review, err := john.SiteBroadcastsReview(t.Context(), params)

	require.NoError(t, err)
	mary := siteapi.NewOptEntityID(eid(fixtures.MemberMaryID))
	assert.Equal(t, []shown{
		{Kind: siteapi.AuthorKindAgentConnection, UserID: mary, UserName: fixtures.MemberMaryName, TokenName: "Example Agent",
			ClientName: "Example Agent", ClientHost: siteapi.NewNilString("agent.example")},
		{Kind: siteapi.AuthorKindAPIToken, UserID: mary, UserName: fixtures.MemberMaryName, TokenName: fixtures.AcmeMaryPersonalTokenName},
		{Kind: siteapi.AuthorKindAPIToken, TokenName: fixtures.AnchorTokenName},
		{Kind: siteapi.AuthorKindUser, UserID: siteapi.NewOptEntityID(eid(fixtures.OwnerJohnID)), UserName: fixtures.OwnerJohnName},
	}, shownAuthors(review))
}

// An edit over the external API records its credential as the author, an Agent connection with its
// client's self-declared name, and its host when the client's id is the URL of its metadata.
func TestAnEditByATokenOrAnAgentConnectionRecordsItAsTheAuthor(t *testing.T) {
	scopes := []apitokens.Scope{apitokens.ScopeBroadcastsRead, apitokens.ScopeBroadcastsWrite}
	for name, tc := range map[string]struct {
		bearer func(t *testing.T, env *testhelper.TestEnv) string
		author ent.Author
	}{
		"a personal token": {
			func(t *testing.T, env *testhelper.TestEnv) string {
				t.Helper()
				return env.PersonalBearer(t, fixtures.MemberMaryEmail, scopes...)
			},
			ent.Author{Kind: authorkind.APIToken, UserID: new(int64(fixtures.MemberMaryID)), UserName: fixtures.MemberMaryName, TokenName: "personal script"},
		},
		"an agent connection": {
			func(t *testing.T, env *testhelper.TestEnv) string {
				t.Helper()
				return env.AgentConnectionBearer(t, fixtures.MemberMaryEmail, scopes...)
			},
			ent.Author{Kind: authorkind.AgentConnection, UserID: new(int64(fixtures.MemberMaryID)), UserName: fixtures.MemberMaryName,
				TokenName: "Fixture Connector", ClientName: "Fixture Connector"},
		},
		"an agent connection of a client with a host": {
			func(t *testing.T, env *testhelper.TestEnv) string {
				t.Helper()
				return env.MetadataClientBearer(t, fixtures.MemberMaryEmail, scopes...)
			},
			ent.Author{Kind: authorkind.AgentConnection, UserID: new(int64(fixtures.MemberMaryID)), UserName: fixtures.MemberMaryName,
				TokenName: "Example Agent", ClientName: "Example Agent", ClientHost: "agent.example"},
		},
		"the workspace's api token": {
			func(t *testing.T, env *testhelper.TestEnv) string {
				t.Helper()
				return env.ScopedBearer(t, scopes...)
			},
			ent.Author{Kind: authorkind.APIToken, TokenName: "scoped broadcasts:read,broadcasts:write"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			client := env.ExternalOverMCP(t, tc.bearer(t, env))
			params := externalapi.EmailBroadcastsUpdateParams{IfMatch: testhelper.ETag(1), BroadcastID: testhelper.EID[externalapi.EntityID](fixtures.BroadcastDraftID)}
			form := &externalapi.UpdateEmailBroadcastInput{Name: externalapi.NewOptName("Renamed")}

			// test writes: the edit over the external API is the operation under test: it records its author
			_, err := client.EmailBroadcastsUpdate(t.Context(), form, params)

			require.NoError(t, err)
			authors := unapprovedAuthors(t, env, fixtures.BroadcastDraftID)
			assert.Equal(t, []ent.Author{tc.author}, authors)
		})
	}
}

// An Agent connection that drafts a Broadcast is its first author.
func TestACreateByAnAgentConnectionRecordsItAsTheAuthor(t *testing.T) {
	env := testhelper.Setup(t)
	bearer := env.MetadataClientBearer(t, fixtures.MemberMaryEmail, apitokens.ScopeBroadcastsRead, apitokens.ScopeBroadcastsWrite)
	client := env.ExternalOverMCP(t, bearer)
	form := &externalapi.CreateEmailBroadcastInput{
		Name:      "Agent's draft",
		SegmentID: externalapi.NewOptEntityID(testhelper.EID[externalapi.EntityID](fixtures.SegmentAllContactsAcmeID)),
		Variants: testhelper.ExternalEmailVariants(externalapi.EmailBroadcastVariantInput{
			Subject: externalapi.NewOptString("Big news"), Doc: testhelper.Blocks[[]externalapi.EmailBlock](t, testhelper.ParagraphBlocks("Hi")),
		}),
	}

	// test writes: the create over the external API is the operation under test: it records its author
	created, err := testhelper.CreateEmailBroadcast(t.Context(), client, form)

	require.NoError(t, err)
	authors := unapprovedAuthors(t, env, testhelper.Key(created.Response.ID))
	assert.Equal(t, []ent.Author{{Kind: authorkind.AgentConnection, UserID: new(int64(fixtures.MemberMaryID)), UserName: fixtures.MemberMaryName,
		TokenName: "Example Agent", ClientName: "Example Agent", ClientHost: "agent.example"}}, authors)
}

func TestAnEditInTheAppRecordsItsUserAsTheAuthor(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	params := siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastDraftID)}
	form := fakeBroadcastForm(gofakeit.New(1))

	_, err := mary.SiteEmailBroadcastsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	authors := unapprovedAuthors(t, env, fixtures.BroadcastDraftID)
	assert.Equal(t, []ent.Author{{Kind: authorkind.User, UserID: new(int64(fixtures.MemberMaryID)), UserName: fixtures.MemberMaryName}}, authors)
}

// Schedule approves the authors so far, and is no author's write.
func TestSiteBroadcastsScheduleApprovesTheAuthorsSoFar(t *testing.T) {
	env := testhelper.Setup(t)
	renameAs(t, env, aliceInApp, "Before the schedule")
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteBroadcastsScheduleParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastDraftID)}
	form := scheduleForm(testhelper.SiteLocal(time.Now().Add(time.Hour)))
	form.Revision = 2

	_, err := john.SiteBroadcastsSchedule(t.Context(), form, params)

	require.NoError(t, err)
	authors := unapprovedAuthors(t, env, fixtures.BroadcastDraftID)
	assert.Empty(t, authors)
}

// After a Schedule the review lists only who wrote since. Unschedule is no author's write.
func TestTheReviewListsOnlyTheAuthorsSinceTheSchedule(t *testing.T) {
	for name, tc := range map[string]struct {
		since   func(t *testing.T, env *testhelper.TestEnv)
		authors []shown
	}{
		"scheduled": {func(*testing.T, *testhelper.TestEnv) {}, []shown{}},
		"unscheduled": {func(t *testing.T, env *testhelper.TestEnv) {
			t.Helper()
			unscheduleAs(t, env, anchorToken, fixtures.BroadcastDraftID)
		}, []shown{}},
		"edited after the unschedule": {func(t *testing.T, env *testhelper.TestEnv) {
			t.Helper()
			unscheduleAs(t, env, anchorToken, fixtures.BroadcastDraftID)
			renameAs(t, env, maryInApp, "After the schedule")
		}, []shown{{Kind: siteapi.AuthorKindUser, UserID: siteapi.NewOptEntityID(eid(fixtures.MemberMaryID)), UserName: fixtures.MemberMaryName}}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			renameAs(t, env, aliceInApp, "Before the schedule")
			scheduleAs(t, env, johnInApp, fixtures.BroadcastDraftID)
			tc.since(t, env)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteBroadcastsReviewParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastDraftID)}

			review, err := john.SiteBroadcastsReview(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, tc.authors, shownAuthors(review))
		})
	}
}

// The review holds the revision it was computed on.
func TestTheReviewHoldsItsRevision(t *testing.T) {
	env := testhelper.Setup(t)
	renameAs(t, env, maryInApp, "Renamed")
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteBroadcastsReviewParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastDraftID)}

	review, err := john.SiteBroadcastsReview(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.Revision(2), review.Revision)
}

// Archiving is no author's write, and neither is a change the system or a Staff member makes.
func TestOnlyAUsersOrATokensContentChangeIsAnAuthor(t *testing.T) {
	env := testhelper.Setup(t)
	module := testhelper.Module[*broadcasts.Module](env)
	// test writes: the archive and the unarchive are the changes the review must list no author for
	_, err := module.Archive(t.Context(), actingAs(env, johnInApp), fixtures.BroadcastDraftID)
	require.NoError(t, err)
	// test writes: the archive and the unarchive are the changes the review must list no author for
	_, err = module.Unarchive(t.Context(), actingAs(env, johnInApp), fixtures.BroadcastDraftID)
	require.NoError(t, err)
	renameAs(t, env, events.Actor{Kind: events.ActorSystem}, "Renamed by the system")
	renameAs(t, env, events.CLIStaff(), "Renamed by Staff")
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteBroadcastsReviewParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastDraftID)}

	review, err := john.SiteBroadcastsReview(t.Context(), params)

	require.NoError(t, err)
	assert.Empty(t, review.Authors)
}

// A deleted User and a revoked token still show in the review, by the names they had. Two authors
// whose Users were deleted stay two authors.
func TestAGoneUserAndARevokedTokenStillShow(t *testing.T) {
	env := testhelper.Setup(t)
	renameAs(t, env, anchorToken, "by an integration")
	renameAs(t, env, maryInApp, "by Mary")
	renameAs(t, env, aliceInApp, "by Alice")
	// test writes: the revoked token is an author the review must still show
	err := testhelper.Module[*apitokens.Module](env).Revoke(t.Context(), actingAs(env, johnInApp), fixtures.AnchorTokenID)
	require.NoError(t, err)
	deletion, proof := testhelper.Module[*userdeletion.UseCase](env), users.IdentityProof{ProofAt: time.Now()}
	// test writes: the deleted Users are authors the review must still show
	err = deletion.Delete(t.Context(), fixtures.MemberMaryID, proof)
	require.NoError(t, err)
	// test writes: the deleted Users are authors the review must still show
	err = deletion.Delete(t.Context(), fixtures.AdminAliceID, proof)
	require.NoError(t, err)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteBroadcastsReviewParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastDraftID)}

	review, err := john.SiteBroadcastsReview(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, []shown{
		{Kind: siteapi.AuthorKindAPIToken, TokenName: fixtures.AnchorTokenName},
		{Kind: siteapi.AuthorKindUser, UserName: fixtures.MemberMaryName},
		{Kind: siteapi.AuthorKindUser, UserName: fixtures.AdminAliceName},
	}, shownAuthors(review))
}

// A revoked Personal token still shows with its name and its User.
func TestARevokedPersonalTokenStillShowsWithItsUser(t *testing.T) {
	env := testhelper.Setup(t)
	renameAs(t, env, events.PersonalTokenActor(fixtures.MemberMaryID, fixtures.MemberMaryName,
		events.ActorToken{ID: fixtures.AcmeMaryPersonalTokenID, Name: fixtures.AcmeMaryPersonalTokenName}), "by Mary's script")
	caller := env.Unscoped.Membership.Query().Where(membership.WorkspaceID(fixtures.AcmeID), membership.UserID(fixtures.MemberMaryID)).OnlyX(t.Context())
	// test writes: the revoked Personal token is an author the review must still show
	err := testhelper.Module[*apitokens.Module](env).RevokePersonal(t.Context(), actingAs(env, maryInApp), caller, fixtures.AcmeMaryPersonalTokenID)
	require.NoError(t, err)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteBroadcastsReviewParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastDraftID)}

	review, err := john.SiteBroadcastsReview(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, []shown{{Kind: siteapi.AuthorKindAPIToken, UserID: siteapi.NewOptEntityID(eid(fixtures.MemberMaryID)),
		UserName: fixtures.MemberMaryName, TokenName: fixtures.AcmeMaryPersonalTokenName}}, shownAuthors(review))
}

// A draft with no audience and a From on no verified Sending domain has both refusals in its review
// (ADR 0272). The Site names their form fields.
func TestTheReviewListsEveryRefusalByItsFormField(t *testing.T) {
	env := testhelper.Setup(t)
	unchooseAudience(t, env, fixtures.BroadcastDraftFromLostDomainID)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteBroadcastsReviewParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastDraftFromLostDomainID)}

	review, err := john.SiteBroadcastsReview(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, []string{"segmentId", "fromEmail"}, lo.Map(review.Refusals, func(r siteapi.SiteReviewRefusal, _ int) string { return r.Field.Value }))
	assert.False(t, review.Recipients.Set)
}

// The external API names the same refusals by JSON Pointer, with their codes.
func TestTheExternalReviewListsEveryRefusalByItsJSONPointer(t *testing.T) {
	env := testhelper.Setup(t)
	unchooseAudience(t, env, fixtures.BroadcastDraftFromLostDomainID)
	client := env.ExternalScoped(t, apitokens.ScopeBroadcastsRead)
	params := externalapi.EmailBroadcastsReviewParams{BroadcastID: testhelper.EID[externalapi.EntityID](fixtures.BroadcastDraftFromLostDomainID)}

	review, err := client.EmailBroadcastsReview(t.Context(), params)

	require.NoError(t, err)
	type listed struct {
		Code  externalapi.ProblemCode
		Field string
	}
	assert.Equal(t, []listed{
		{externalapi.ProblemCodeInvalidRequest, "/segmentId"},
		{externalapi.ProblemCodeInvalidRequest, "/fromEmail"},
	}, lo.Map(review.Refusals, func(r externalapi.ReviewRefusal, _ int) listed { return listed{r.Code, r.Field.Value} }))
	assert.False(t, review.Recipients.Set)
}

// A ready draft's review has no refusal and the count of Recipients Schedule answers
// (TestSiteBroadcastsScheduleAnswersTheRecipientsAtThatMoment).
func TestAReadyDraftsReviewCarriesTheCountScheduleAnswers(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.ReachOwnerEmail)
	params := siteapi.SiteBroadcastsReviewParams{WorkspaceID: eid(fixtures.ReachID), BroadcastID: eid(fixtures.BroadcastReachProDraftID)}

	review, err := owner.SiteBroadcastsReview(t.Context(), params)

	require.NoError(t, err)
	assert.Empty(t, review.Refusals)
	assert.Equal(t, siteapi.NewOptInt32(1), review.Recipients)
}
