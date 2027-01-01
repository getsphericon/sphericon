package site_test

import (
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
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

var (
	shownJohn  = shown{Kind: siteapi.AuthorKindUser, UserID: siteapi.NewOptEntityID(eid(fixtures.OwnerJohnID)), UserName: fixtures.OwnerJohnName}
	shownMary  = shown{Kind: siteapi.AuthorKindUser, UserID: siteapi.NewOptEntityID(eid(fixtures.MemberMaryID)), UserName: fixtures.MemberMaryName}
	shownAlice = shown{Kind: siteapi.AuthorKindUser, UserID: siteapi.NewOptEntityID(eid(fixtures.AdminAliceID)), UserName: fixtures.AdminAliceName}

	// The authors of SegmentStatesAuthored, in the order of their first writes.
	shownSam       = shown{Kind: siteapi.AuthorKindUser, UserID: siteapi.NewOptEntityID(eid(fixtures.SegStatesOwnerID)), UserName: fixtures.SegStatesOwnerName}
	shownMiasAgent = shown{
		Kind: siteapi.AuthorKindAgentConnection, UserID: siteapi.NewOptEntityID(eid(fixtures.SegStatesMemberID)), UserName: fixtures.SegStatesMemberName,
		TokenName: "Example Agent", ClientName: "Example Agent", ClientHost: siteapi.NewNilString("agent.example"),
	}
	shownAlan = shown{Kind: siteapi.AuthorKindUser, UserID: siteapi.NewOptEntityID(eid(fixtures.SegStatesAdminID)), UserName: fixtures.SegStatesAdminName}
)

func TestASegmentsCreateAnswersWithItsAuthor(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	params := siteapi.SiteSegmentsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeNewSegmentForm(t, gofakeit.New(1))

	created, err := mary.SiteSegmentsCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, []shown{shownMary}, shownList(created.Authors))
}

// Another person's save adds them after the authors the Segment has (ADR 0132).
func TestASegmentsUpdateAddsItsAuthor(t *testing.T) {
	env := testhelper.Setup(t)
	alice := env.SiteActor(t, fixtures.AdminAliceEmail)
	params := siteapi.SiteSegmentsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), SegmentID: eid(fixtures.SegmentCompletedCourseID)}
	form := fakeSegmentForm(t, gofakeit.New(1))

	updated, err := alice.SiteSegmentsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, []shown{shownJohn, shownAlice}, shownList(updated.Authors))
}

// An author who saves again is listed once: their first write stays, their last one moves (ADR 0132).
func TestASegmentsAuthorWhoSavesAgainKeepsTheirFirstWrite(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteSegmentsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), SegmentID: eid(fixtures.SegmentCompletedCourseID)}
	form := fakeSegmentForm(t, gofakeit.New(1))

	updated, err := john.SiteSegmentsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	require.Equal(t, []shown{shownJohn}, shownList(updated.Authors))
	author := updated.Authors[0]
	assert.WithinDuration(t, time.Now().AddDate(0, 0, -20), time.Time(author.FirstWriteAt), 26*time.Hour, "John's first write is 20 days old")
	assert.WithinDuration(t, time.Now(), time.Time(author.LastWriteAt), time.Minute)
}

// An Agent connection's save over the external API lists it with its User and client (ADR 0132).
func TestASegmentListsTheAgentConnectionThatWroteIt(t *testing.T) {
	env := testhelper.Setup(t)
	agent := env.ExternalOverMCP(t, env.MetadataClientBearer(t, fixtures.MemberMaryEmail, apitokens.ScopeSegmentsRead, apitokens.ScopeSegmentsWrite))
	params := externalapi.SegmentsUpdateParams{SegmentID: testhelper.EID[externalapi.EntityID](fixtures.SegmentCompletedCourseID), IfMatch: testhelper.ETag(1)}
	form := &externalapi.UpdateSegmentInput{Name: externalapi.NewOptName("Agent's audience")}

	// test writes: the agent's save is the operation under test: its answer lists the Agent connection
	updated, err := agent.SegmentsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	kinds := lo.Map(updated.Response.Authors, func(a externalapi.Author, _ int) externalapi.AuthorKind { return a.Kind })
	require.Equal(t, []externalapi.AuthorKind{externalapi.AuthorKindUser, externalapi.AuthorKindAgentConnection}, kinds)
	added := updated.Response.Authors[1]
	assert.Equal(t, fixtures.MemberMaryName, added.User.Value.Name)
	assert.Equal(t, "Example Agent", added.Client.Value.Name)
	assert.Equal(t, externalapi.NewNilString("agent.example"), added.Client.Value.Host)
}

// Every read of a Segment lists its authors in the order of their first writes (ADR 0132).
func TestTheReadsOfASegmentListItsAuthors(t *testing.T) {
	env := testhelper.Setup(t)
	sam := env.SiteActor(t, fixtures.SegStatesOwnerEmail)

	t.Run("the Segment", func(t *testing.T) {
		params := siteapi.SiteSegmentsGetParams{WorkspaceID: eid(fixtures.SegStatesID), SegmentID: eid(fixtures.SegmentStatesAuthoredID)}

		segment, err := sam.SiteSegmentsGet(t.Context(), params)

		require.NoError(t, err)
		assert.Equal(t, []shown{shownSam, shownMiasAgent, shownAlan}, shownList(segment.Authors))
	})

	t.Run("the list", func(t *testing.T) {
		params := siteapi.SiteSegmentsListParams{WorkspaceID: eid(fixtures.SegStatesID), Search: siteapi.NewOptString(fixtures.SegmentStatesAuthoredName)}

		page, err := sam.SiteSegmentsList(t.Context(), params)

		require.NoError(t, err)
		authors := lo.Map(page.Items, func(s siteapi.SiteSegmentListItem, _ int) []shown { return shownList(s.Authors) })
		assert.Equal(t, [][]shown{{shownSam, shownMiasAgent, shownAlan}}, authors)
	})
}

func TestTheExternalReadOfASegmentListsItsAuthors(t *testing.T) {
	env := testhelper.Setup(t)
	agent := env.ExternalOverMCP(t, env.MetadataClientBearer(t, fixtures.MemberMaryEmail, apitokens.ScopeSegmentsRead, apitokens.ScopeSegmentsWrite))
	params := externalapi.SegmentsGetParams{SegmentID: testhelper.EID[externalapi.EntityID](fixtures.SegmentCompletedCourseID)}

	segment, err := agent.SegmentsGet(t.Context(), params)

	require.NoError(t, err)
	names := lo.Map(segment.Response.Authors, func(a externalapi.Author, _ int) string { return a.User.Value.Name })
	assert.Equal(t, []string{fixtures.OwnerJohnName}, names)
}

// Archiving a Segment is no author's write: only its name and Condition are.
func TestArchivingASegmentIsNoAuthorsWrite(t *testing.T) {
	env := testhelper.Setup(t)
	alice := env.SiteActor(t, fixtures.AdminAliceEmail)
	params := siteapi.SiteSegmentsArchiveParams{WorkspaceID: eid(fixtures.AcmeID), SegmentID: eid(fixtures.SegmentCompletedCourseID)}

	archived, err := alice.SiteSegmentsArchive(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, []shown{shownJohn}, shownList(archived.Authors))
}

func TestUnarchivingASegmentIsNoAuthorsWrite(t *testing.T) {
	env := testhelper.Setup(t)
	rita := env.SiteActor(t, fixtures.RereadOwnerEmail)
	params := siteapi.SiteSegmentsUnarchiveParams{WorkspaceID: eid(fixtures.RereadID), SegmentID: eid(fixtures.SegmentRereadArchivedID)}

	restored, err := rita.SiteSegmentsUnarchive(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, []shown{shownJohn}, shownList(restored.Authors))
}

// The review of a Broadcast sent to a Segment names who last changed the Segment: a User, then an
// Agent connection, then another User wrote it, and the last of them is named (ADR 0132).
func TestTheReviewNamesTheSegmentsLastAuthor(t *testing.T) {
	env := testhelper.Setup(t)
	sam := env.SiteActor(t, fixtures.SegStatesOwnerEmail)
	params := siteapi.SiteBroadcastsReviewParams{WorkspaceID: eid(fixtures.SegStatesID), BroadcastID: eid(fixtures.BroadcastStatesDraftOfAuthoredID)}

	review, err := sam.SiteBroadcastsReview(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, []shown{shownAlan}, shownList([]siteapi.Author{review.SegmentAuthor.Value}))
}

// A Broadcast sent to every Contact has no Segment author in its review, though Acme has a Segment
// with one (SegmentCompletedCourse).
func TestTheReviewOfABroadcastToEveryContactNamesNoSegmentAuthor(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteBroadcastsReviewParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastDraftID)}

	review, err := john.SiteBroadcastsReview(t.Context(), params)

	require.NoError(t, err)
	assert.False(t, review.SegmentAuthor.Set)
}
