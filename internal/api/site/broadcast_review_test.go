package site_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// reviewOf reads the review of the Acme Broadcast id through /site, as its Owner.
func reviewOf(t *testing.T, env *testhelper.TestEnv, id int64) *siteapi.BroadcastReview {
	t.Helper()
	r, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteBroadcastsReview(t.Context(),
		siteapi.SiteBroadcastsReviewParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), BroadcastId: testhelper.EID[siteapi.EntityId](id)})
	require.NoError(t, err)
	return r
}

// renameOverAPI renames the Acme email Broadcast id through /api with the bearer.
func renameOverAPI(t *testing.T, env *testhelper.TestEnv, bearer string, id int64, name string) {
	t.Helper()
	// test writes: the rename over the external API is the edit whose author the review lists
	_, err := testhelper.UpdateEmailBroadcast(t.Context(), env.ExternalWithToken(t, bearer),
		&externalapi.UpdateEmailBroadcastInput{Name: externalapi.NewOptName(externalapi.Name(name))},
		externalapi.EmailBroadcastsUpdateParams{IfMatch: testhelper.ETag(env.BroadcastRevision(t.Context(), t, id)), BroadcastId: testhelper.EID[externalapi.EntityId](id)})
	require.NoError(t, err)
}

// renameInApp renames the Acme email Broadcast id in the app, as the User with email.
func renameInApp(t *testing.T, env *testhelper.TestEnv, email string, id int64, name string) {
	t.Helper()
	c := env.SiteActor(t, email)
	// test writes: the Broadcast edit in the app is the operation under test: every caller asserts the authors the review lists after it
	_, err := c.SiteEmailBroadcastsUpdate(t.Context(), testhelper.SiteEmailEdit(t.Context(), t, c, fixtures.AcmeID, id, func(in *siteapi.SiteUpdateEmailBroadcastInput) {
		in.Name = siteapi.Name(name)
	}), siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), BroadcastId: testhelper.EID[siteapi.EntityId](id)})
	require.NoError(t, err)
}

// shown is an author as a review shows it, without its moments and token id.
type shown struct {
	Kind       siteapi.AuthorKind
	UserID     siteapi.OptEntityId
	UserName   string
	TokenName  string
	ClientName string
	ClientHost siteapi.NilString
}

func shownAuthors(r *siteapi.BroadcastReview) []shown {
	return lo.Map(r.Authors, func(a siteapi.Author, _ int) shown {
		return shown{
			Kind: a.Kind, UserID: a.User.Value.ID, UserName: a.User.Value.Name, TokenName: a.Token.Value.Name,
			ClientName: a.Client.Value.Name, ClientHost: a.Client.Value.Host,
		}
	})
}

// An Agent connection drafts a Broadcast, then a User changes one word in the app: the review lists both,
// the Agent connection with the User it acts for and its client's self-declared name and host (ADR 0132).
func TestTheReviewListsTheAgentConnectionThatDraftedAndTheUserWhoEdited(t *testing.T) {
	env := testhelper.Setup(t)
	agent := env.MetadataClientBearer(t, fixtures.MemberMaryEmail, apitokens.ScopeBroadcastsRead, apitokens.ScopeBroadcastsWrite)
	// test writes: the agent's create over the external API is the draft whose author the review lists
	created, err := testhelper.CreateEmailBroadcast(t.Context(), env.ExternalWithToken(t, agent), &externalapi.CreateEmailBroadcastInput{
		Name:      "Agent's draft",
		SegmentId: externalapi.NewOptEntityId(testhelper.EID[externalapi.EntityId](fixtures.SegmentAllContactsAcmeID)),
		Content:   testhelper.ExternalEmailContent(externalapi.EmailBroadcastContentInput{Subject: externalapi.NewOptString("Big news"), Doc: testhelper.Blocks[[]externalapi.EmailBlock](t, testhelper.ParagraphBlocks("Hi"))}),
	})
	require.NoError(t, err)
	id := testhelper.Key(created.Response.ID)

	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	_, err = john.SiteEmailBroadcastsUpdate(t.Context(), testhelper.SiteEmailEdit(t.Context(), t, john, fixtures.AcmeID, id, func(in *siteapi.SiteUpdateEmailBroadcastInput) {
		in.Content.Subject = "Bigger news"
	}), siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), BroadcastId: testhelper.EID[siteapi.EntityId](id)})
	require.NoError(t, err)

	got := shownAuthors(reviewOf(t, env, id))
	assert.Equal(t, []shown{
		{Kind: siteapi.AuthorKindAgentConnection, UserID: siteapi.NewOptEntityId(testhelper.EID[siteapi.EntityId](fixtures.MemberMaryID)), UserName: fixtures.MemberMaryName,
			TokenName: "Example Agent", ClientName: "Example Agent", ClientHost: siteapi.NewNilString("agent.example")},
		{Kind: siteapi.AuthorKindUser, UserID: siteapi.NewOptEntityId(testhelper.EID[siteapi.EntityId](fixtures.OwnerJohnID)), UserName: fixtures.OwnerJohnName},
	}, got)
}

// A Personal token and an Agent connection each show as their own kind with their User, and the
// Workspace's API token with its name and no User. One author writing twice is one author.
func TestEachCredentialShowsAsItsOwnAuthor(t *testing.T) {
	env := testhelper.Setup(t)
	scopes := []apitokens.Scope{apitokens.ScopeBroadcastsRead, apitokens.ScopeBroadcastsWrite}
	personal := env.PersonalBearer(t, fixtures.MemberMaryEmail, scopes...)
	agentConnection := env.AgentConnectionBearer(t, fixtures.MemberMaryEmail, scopes...)
	workspaceToken := env.ScopedBearer(t, scopes...)

	renameOverAPI(t, env, personal, fixtures.BroadcastDraftID, "by a script")
	renameOverAPI(t, env, agentConnection, fixtures.BroadcastDraftID, "by an agent")
	renameOverAPI(t, env, workspaceToken, fixtures.BroadcastDraftID, "by an integration")
	renameOverAPI(t, env, personal, fixtures.BroadcastDraftID, "by a script again")

	got := shownAuthors(reviewOf(t, env, fixtures.BroadcastDraftID))
	workspaceTokenName := env.ScopedToken(t, fixtures.AcmeID, scopes...).Name
	mary := siteapi.NewOptEntityId(testhelper.EID[siteapi.EntityId](fixtures.MemberMaryID))
	assert.Equal(t, []shown{
		{Kind: siteapi.AuthorKindAPIToken, UserID: mary, UserName: fixtures.MemberMaryName, TokenName: "personal script"},
		{Kind: siteapi.AuthorKindAgentConnection, UserID: mary, UserName: fixtures.MemberMaryName, TokenName: "Fixture Connector",
			ClientName: "Fixture Connector", ClientHost: siteapi.NilString{Null: true}},
		{Kind: siteapi.AuthorKindAPIToken, TokenName: workspaceTokenName},
	}, got)
}

// Schedule approves the authors: the review after it is empty, and after Unschedule and an edit by
// another author it lists only that author. Neither Schedule nor Unschedule is an author's write.
func TestScheduleApprovesTheAuthorsSoFar(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	id := int64(fixtures.BroadcastDraftID)
	renameInApp(t, env, fixtures.AdminAliceEmail, id, "Before the schedule")

	_, err := john.SiteBroadcastsSchedule(ctx, &siteapi.SiteScheduleBroadcastInput{Revision: siteapi.Revision(env.BroadcastRevision(ctx, t, id)), Schedule: testhelper.SiteMoment(time.Now().Add(time.Hour))},
		siteapi.SiteBroadcastsScheduleParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), BroadcastId: testhelper.EID[siteapi.EntityId](id)})
	require.NoError(t, err)
	afterSchedule := reviewOf(t, env, id)
	assert.Empty(t, afterSchedule.Authors)

	// test writes: the unschedule is the step the schedule's approval of the authors is checked against
	_, err = env.ExternalScoped(t, apitokens.ScopeBroadcastsSend).BroadcastsUnschedule(ctx, externalapi.BroadcastsUnscheduleParams{BroadcastId: testhelper.EID[externalapi.EntityId](id)})
	require.NoError(t, err)
	afterUnschedule := reviewOf(t, env, id)
	assert.Empty(t, afterUnschedule.Authors)

	renameInApp(t, env, fixtures.MemberMaryEmail, id, "After the schedule")
	got := shownAuthors(reviewOf(t, env, id))
	assert.Equal(t, []shown{{Kind: siteapi.AuthorKindUser, UserID: siteapi.NewOptEntityId(testhelper.EID[siteapi.EntityId](fixtures.MemberMaryID)), UserName: fixtures.MemberMaryName}}, got)
}

// The review holds the revision it was computed on.
func TestTheReviewHoldsItsRevision(t *testing.T) {
	env := testhelper.Setup(t)
	renameInApp(t, env, fixtures.MemberMaryEmail, fixtures.BroadcastDraftID, "Renamed")
	revision := env.BroadcastRevision(t.Context(), t, fixtures.BroadcastDraftID)

	got := reviewOf(t, env, fixtures.BroadcastDraftID)

	assert.Equal(t, siteapi.Revision(revision), got.Revision)
}

// Archiving is no author's write, and neither is a change the system or a Staff member makes.
func TestOnlyAUsersOrATokensContentChangeIsAnAuthor(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	_, err := john.SiteBroadcastsArchive(ctx, siteapi.SiteBroadcastsArchiveParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), BroadcastId: testhelper.EID[siteapi.EntityId](fixtures.BroadcastDraftID)})
	require.NoError(t, err)
	_, err = john.SiteBroadcastsUnarchive(ctx, siteapi.SiteBroadcastsUnarchiveParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), BroadcastId: testhelper.EID[siteapi.EntityId](fixtures.BroadcastDraftID)})
	require.NoError(t, err)

	renameAs(t, env, events.Actor{Kind: events.ActorSystem}, "Renamed by the system")
	renameAs(t, env, events.CLIStaff(), "Renamed by Staff")

	got := reviewOf(t, env, fixtures.BroadcastDraftID)
	assert.Empty(t, got.Authors)
}

// renameAs renames the Acme draft Broadcast through its module, as the actor.
func renameAs(t *testing.T, env *testhelper.TestEnv, actor events.Actor, name string) {
	t.Helper()
	s := env.DB.Scoped(fixtures.AcmeID).As(actor, env.Bus)
	// test writes: a System or Staff rename lists no author
	_, err := testhelper.Module[*broadcasts.Module](env).UpdateOn(t.Context(), s, broadcasts.OnChannel{Channel: channels.Email, ID: fixtures.BroadcastDraftID}, broadcasts.UpdateInput{
		Revision: new(env.BroadcastRevision(t.Context(), t, fixtures.BroadcastDraftID)), Name: patch.Set(name),
	})
	require.NoError(t, err)
}

// deleteSelf deletes the User with email and password, as themself.
func deleteSelf(t *testing.T, env *testhelper.TestEnv, email, password string) {
	t.Helper()
	// test writes: the user deletion is the operation under test: the caller asserts the review still shows the author who is gone
	_, err := env.SiteActor(t, email).SiteUserDeleteUser(t.Context(), &siteapi.SiteDeleteUserInput{Email: siteapi.EmailAddress(email), CurrentPassword: siteapi.NewOptString(password)})
	require.NoError(t, err)
}

// A deleted User and a revoked token still show in the review, by the names they had. Two authors
// whose Users were deleted stay two authors.
func TestAGoneUserAndARevokedTokenStillShow(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	personal := env.PersonalBearer(t, fixtures.OwnerJohnEmail, apitokens.ScopeBroadcastsRead, apitokens.ScopeBroadcastsWrite)
	renameOverAPI(t, env, personal, fixtures.BroadcastDraftID, "by John's script")
	renameInApp(t, env, fixtures.MemberMaryEmail, fixtures.BroadcastDraftID, "by Mary")
	renameInApp(t, env, fixtures.AdminAliceEmail, fixtures.BroadcastDraftID, "by Alice")

	tokens, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SitePersonalTokensList(ctx, siteapi.SitePersonalTokensListParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	require.NoError(t, err)
	script, found := lo.Find(tokens, func(tk siteapi.SitePersonalTokenResource) bool { return tk.Name == "personal script" })
	require.True(t, found)
	err = env.SiteActor(t, fixtures.OwnerJohnEmail).SitePersonalTokensDelete(ctx, siteapi.SitePersonalTokensDeleteParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), PersonalTokenId: script.ID})
	require.NoError(t, err)
	deleteSelf(t, env, fixtures.MemberMaryEmail, fixtures.MemberMaryPassword)
	deleteSelf(t, env, fixtures.AdminAliceEmail, fixtures.AdminAlicePassword)

	got := shownAuthors(reviewOf(t, env, fixtures.BroadcastDraftID))
	assert.Equal(t, []shown{
		{Kind: siteapi.AuthorKindAPIToken, UserID: siteapi.NewOptEntityId(testhelper.EID[siteapi.EntityId](fixtures.OwnerJohnID)), UserName: fixtures.OwnerJohnName, TokenName: "personal script"},
		{Kind: siteapi.AuthorKindUser, UserName: fixtures.MemberMaryName},
		{Kind: siteapi.AuthorKindUser, UserName: fixtures.AdminAliceName},
	}, got)
}

// A draft with no audience and a From on no verified Sending domain is reviewed with both refusals,
// the same ones over /site and /api, which a token that only reads Broadcasts may read; Schedule
// still refuses it by itself (ADR 0272).
func TestTheReviewListsEveryRefusalTheSameOnBothSurfaces(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	id := int64(fixtures.BroadcastDraftFromLostDomainID)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	// test writes: the unchosen audience is the draft whose refusals both surfaces list
	_, err := john.SiteEmailBroadcastsUpdate(ctx, testhelper.SiteEmailEdit(ctx, t, john, fixtures.AcmeID, id, func(in *siteapi.SiteUpdateEmailBroadcastInput) {
		in.SegmentId = siteapi.NilEntityId{Null: true}
	}), siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), BroadcastId: testhelper.EID[siteapi.EntityId](id)})
	require.NoError(t, err)

	site := reviewOf(t, env, id)
	api, err := env.ExternalScoped(t, apitokens.ScopeBroadcastsRead).BroadcastsReview(ctx, externalapi.BroadcastsReviewParams{BroadcastId: testhelper.EID[externalapi.EntityId](id)})
	require.NoError(t, err)
	_, scheduleErr := john.SiteBroadcastsSchedule(ctx, &siteapi.SiteScheduleBroadcastInput{Revision: site.Revision, Schedule: testhelper.SiteMoment(time.Now().Add(time.Hour))},
		siteapi.SiteBroadcastsScheduleParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), BroadcastId: testhelper.EID[siteapi.EntityId](id)})

	type listed struct{ Code, Field string }
	want := []listed{{string(validation.CodeInvalidRequest), "/segmentId"}, {string(validation.CodeInvalidRequest), "/content/fromEmail"}}
	assert.Equal(t, want, lo.Map(site.Refusals, func(r siteapi.ReviewRefusal, _ int) listed { return listed{string(r.Code), r.Field.Value} }))
	assert.Equal(t, want, lo.Map(api.Refusals, func(r externalapi.ReviewRefusal, _ int) listed { return listed{string(r.Code), r.Field.Value} }))
	assert.False(t, site.Recipients.Set)
	assert.False(t, api.Recipients.Set)
	testhelper.SiteRefusal(t, scheduleErr, http.StatusBadRequest)
}

// A ready draft's review has no refusal and the count of Recipients Schedule answers.
func TestAReadyDraftsReviewCarriesTheCountScheduleAnswers(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	review := reviewOf(t, env, fixtures.BroadcastDraftID)

	scheduled, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteBroadcastsSchedule(ctx, &siteapi.SiteScheduleBroadcastInput{Revision: review.Revision, Schedule: testhelper.SiteMoment(time.Now().Add(time.Hour))},
		siteapi.SiteBroadcastsScheduleParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), BroadcastId: testhelper.EID[siteapi.EntityId](fixtures.BroadcastDraftID)})

	require.NoError(t, err)
	assert.Empty(t, review.Refusals)
	assert.Equal(t, scheduled.Recipients, review.Recipients)
}
