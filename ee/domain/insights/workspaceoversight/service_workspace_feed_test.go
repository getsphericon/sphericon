package workspaceoversight_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ee/eetest"
	serviceapi "github.com/getsphericon/sphericon/ee/gen/service"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/teammembers"
	"github.com/getsphericon/sphericon/internal/usecase/userdeletion"
	"github.com/getsphericon/sphericon/internal/usecase/workspacedeletion"
	"github.com/getsphericon/sphericon/internal/usecase/workspaceview"
	"github.com/getsphericon/sphericon/internal/vocabulary/memberrole"
	"github.com/getsphericon/sphericon/internal/vocabulary/membershipsource"
)

// feedPage reads one page of the Workspace feed from cursor.
func feedPage(t *testing.T, c *serviceapi.Client, cursor string, limit int32) *serviceapi.ServiceWorkspaceFeedPage {
	t.Helper()
	params := serviceapi.ServiceWorkspaceFeedListParams{}
	if cursor != "" {
		params.Cursor = serviceapi.NewOptString(cursor)
	}
	if limit > 0 {
		params.Limit = serviceapi.NewOptInt32(limit)
	}
	page, err := c.ServiceWorkspaceFeedList(t.Context(), params)
	require.NoError(t, err)
	return page
}

// feedFrom reads every page from cursor and returns the entries and the cursor to save.
func feedFrom(t *testing.T, c *serviceapi.Client, cursor string) (items []serviceapi.ServiceWorkspaceResource, next string) {
	t.Helper()
	var all []serviceapi.ServiceWorkspaceResource
	for {
		page := feedPage(t, c, cursor, 2)
		all = append(all, page.Items...)
		cursor = page.NextCursor
		if !page.HasMore {
			return all, cursor
		}
	}
}

func feedIDs(entries []serviceapi.ServiceWorkspaceResource) []int64 {
	out := make([]int64, len(entries))
	for i := range entries {
		out[i] = testhelper.Key(entries[i].ID)
	}
	return out
}

func ownerIDs(w serviceapi.ServiceWorkspaceResource) []int64 {
	out := make([]int64, len(w.Owners))
	for i, o := range w.Owners {
		out[i] = testhelper.Key(o.UserID)
	}
	return out
}

func entry(t *testing.T, entries []serviceapi.ServiceWorkspaceResource, id int64) serviceapi.ServiceWorkspaceResource {
	t.Helper()
	for i := range entries {
		if testhelper.Key(entries[i].ID) == id {
			return entries[i]
		}
	}
	require.FailNowf(t, "entry missing", "no %q in %v", id, feedIDs(entries))
	return serviceapi.ServiceWorkspaceResource{}
}

func TestTheFeedFromAnEmptyCursorListsEveryWorkspaceWithAllOfItsOwners(t *testing.T) {
	h := newHarness(t)
	c := eetest.ServiceClient(t, h.env, primary)

	entries, _ := feedFrom(t, c, "")

	assert.Subset(t, feedIDs(entries), []int64{fixtures.AcmeID, fixtures.GlobexID, fixtures.InitechID, fixtures.KramericaID}, "these Workspaces are in the feed")
	initech := entry(t, entries, fixtures.InitechID)
	assert.ElementsMatch(t, []int64{fixtures.InitechOwnerOlgaID, fixtures.InitechCoOwnerOwenID}, ownerIDs(initech), "a co-owned Workspace carries both owners")
	emails := map[int64]string{fixtures.InitechOwnerOlgaID: fixtures.InitechOwnerOlgaEmail, fixtures.InitechCoOwnerOwenID: fixtures.InitechCoOwnerOwenEmail}
	for _, o := range initech.Owners {
		assert.Equal(t, emails[testhelper.Key(o.UserID)], string(o.Email))
	}
	acme := entry(t, entries, fixtures.AcmeID)
	assert.Equal(t, []int64{fixtures.OwnerJohnID}, ownerIDs(acme), "only owners, never members")
}

func TestReplayingACursorReturnsTheSameEntriesAndTheCursorOnlyMovesWhenSaved(t *testing.T) {
	h := newHarness(t)
	c := eetest.ServiceClient(t, h.env, primary)
	first := feedPage(t, c, "", 2)
	// No fixture Workspace has changed yet, so the feed starts with the lowest ids.
	require.Equal(t, []int64{fixtures.AcmeID, fixtures.GlobexID}, feedIDs(first.Items))
	require.True(t, first.HasMore)

	again := feedPage(t, c, "", 2)
	assert.Equal(t, first, again, "a page read twice from the same cursor is the same page")

	rest, restCursor := feedFrom(t, c, first.NextCursor)
	assert.NotContains(t, feedIDs(rest), int64(fixtures.AcmeID), "the page after the saved cursor starts after the first page")
	assert.NotContains(t, feedIDs(rest), int64(fixtures.GlobexID))
	assert.Contains(t, feedIDs(rest), int64(fixtures.InitechID))
	restAgain, restAgainCursor := feedFrom(t, c, first.NextCursor)
	assert.Equal(t, rest, restAgain, "and so is the page after a saved cursor")
	assert.Equal(t, restCursor, restAgainCursor)

	end := restCursor
	empty := feedPage(t, c, end, 100)
	assert.Empty(t, empty.Items, "nothing changed since the saved cursor")
	assert.Equal(t, end, empty.NextCursor, "an empty page keeps the cursor")
}

func TestANewWorkspaceEntersTheFeedWithItsOwner(t *testing.T) {
	h := newHarness(t)
	c := eetest.ServiceClient(t, h.env, primary)
	_, saved := feedFrom(t, c, "")

	// test writes: the Workspace creation is what enters the feed with its owner
	created, err := testhelper.Module[*workspaceview.UseCase](h.env).Create(t.Context(), workspaceview.CreateInput{UserID: fixtures.MemberMaryID, Name: "Hooli"})
	require.NoError(t, err)
	ws := created.Summary.Workspace

	got, _ := feedFrom(t, c, saved)
	require.Equal(t, []int64{ws.ID}, feedIDs(got))
	assert.Equal(t, []int64{3}, ownerIDs(got[0]))
	assert.Equal(t, fixtures.MemberMaryEmail, string(got[0].Owners[0].Email))
}

func TestAnOwnerAddedRemovedOrTransferredPutsTheWorkspaceBackInTheFeed(t *testing.T) {
	h := newHarness(t)
	c := eetest.ServiceClient(t, h.env, primary)
	initech := func(write func(s *ent.Scoped) error) {
		h.env.Feed(t, func(tx *ent.Client) error { return write(tx.Scoped(fixtures.InitechID)) })
	}
	_, saved := feedFrom(t, c, "")

	// Added.
	var added *ent.Membership
	initech(func(s *ent.Scoped) (err error) {
		// test writes: the Workspace feed hook fires on this owner Membership
		added, err = s.Membership().Create().SetSource(membershipsource.Invitation).SetUserID(fixtures.MemberMaryID).SetRole(memberrole.Owner).Save(t.Context())
		return err
	})
	got, saved := feedFrom(t, c, saved)
	require.Equal(t, []int64{fixtures.InitechID}, feedIDs(got))
	assert.ElementsMatch(t, []int64{3, 5, 6}, ownerIDs(got[0]))

	// Transferred: the co-owner steps down.
	initech(func(s *ent.Scoped) error {
		// test writes: the Workspace feed hook fires on this role change of an owner
		return s.Membership().UpdateOneID(fixtures.InitechCoOwnerMembershipID).SetRole(memberrole.Admin).Exec(t.Context())
	})
	got, saved = feedFrom(t, c, saved)
	require.Equal(t, []int64{fixtures.InitechID}, feedIDs(got))
	assert.ElementsMatch(t, []int64{3, 5}, ownerIDs(got[0]))

	// Removed.
	initech(func(s *ent.Scoped) error {
		// test writes: the Workspace feed hook fires on this removal of an owner Membership
		return s.Membership().DeleteOneID(added.ID).Exec(t.Context())
	})
	got, _ = feedFrom(t, c, saved)
	require.Equal(t, []int64{fixtures.InitechID}, feedIDs(got))
	assert.Equal(t, []int64{5}, ownerIDs(got[0]))
}

func TestDeactivatingAndReactivatingACoOwnerEachPutTheWorkspaceBackInTheFeed(t *testing.T) {
	h := newHarness(t)
	c := eetest.ServiceClient(t, h.env, primary)
	team := testhelper.Module[*teammembers.UseCase](h.env)
	initech := h.env.DB.Scoped(fixtures.InitechID)
	owner := memberships.Caller{
		Actor:      events.Actor{Kind: events.ActorUser},
		Membership: &ent.Membership{UserID: fixtures.InitechOwnerOlgaID, Role: memberrole.Owner},
	}
	_, saved := feedFrom(t, c, "")

	// test writes: the Workspace feed hook fires on this Deactivation of an Owner
	_, err := team.Deactivate(t.Context(), initech, owner, fixtures.InitechCoOwnerMembershipID)
	require.NoError(t, err)

	got, saved := feedFrom(t, c, saved)
	require.Equal(t, []int64{fixtures.InitechID}, feedIDs(got))
	assert.Equal(t, []int64{fixtures.InitechOwnerOlgaID}, ownerIDs(got[0]))

	// test writes: the Workspace feed hook fires on this Reactivation of an Owner
	_, err = team.Reactivate(t.Context(), initech, owner, fixtures.InitechCoOwnerMembershipID)
	require.NoError(t, err)

	got, _ = feedFrom(t, c, saved)
	require.Equal(t, []int64{fixtures.InitechID}, feedIDs(got))
	assert.ElementsMatch(t, []int64{fixtures.InitechOwnerOlgaID, fixtures.InitechCoOwnerOwenID}, ownerIDs(got[0]))
}

func TestADeletedOwnerLeavesTheFeedAndTheirWorkspaceComesBackWithoutThem(t *testing.T) {
	h := newHarness(t)
	c := eetest.ServiceClient(t, h.env, primary)
	_, saved := feedFrom(t, c, "")

	// test writes: the deletion of the Owner is the operation under test: the feed must drop them and keep the Workspace
	err := testhelper.Module[*userdeletion.UseCase](h.env).Delete(t.Context(), fixtures.InitechCoOwnerOwenID, users.IdentityProof{ProofAt: h.clock.Now()})
	require.NoError(t, err)

	got, _ := feedFrom(t, c, saved)
	require.Equal(t, []int64{fixtures.InitechID}, feedIDs(got))
	assert.Equal(t, []int64{fixtures.InitechOwnerOlgaID}, ownerIDs(got[0]))
}

func TestAMemberJoiningOrLeavingIsNotAChangeOfOwners(t *testing.T) {
	h := newHarness(t)
	c := eetest.ServiceClient(t, h.env, primary)
	_, saved := feedFrom(t, c, "")

	h.env.Feed(t, func(tx *ent.Client) error {
		initech := tx.Scoped(fixtures.InitechID)
		// test writes: the Workspace feed hook fires on this member Membership, which is no change of owners
		m, err := initech.Membership().Create().SetSource(membershipsource.Invitation).SetUserID(fixtures.MemberMaryID).SetRole(memberrole.Member).Save(t.Context())
		if err != nil {
			return err
		}
		// test writes: the Workspace feed hook fires on this removal of a member Membership, which is no change of owners
		return initech.Membership().DeleteOneID(m.ID).Exec(t.Context())
	})

	got, _ := feedFrom(t, c, saved)
	assert.Empty(t, got)
}

func TestAnOwnersEmailOrVerificationChangingPutsEveryTheirWorkspaceBackInTheFeed(t *testing.T) {
	h := newHarness(t)
	c := eetest.ServiceClient(t, h.env, primary)
	// Neither of Virtucon's two owners has verified their email yet.
	_, saved := feedFrom(t, c, "")

	verifiedAt := time.Now().UTC().Truncate(time.Second)
	h.env.Feed(t, func(tx *ent.Client) error {
		// test writes: the Workspace feed hook fires on this owner's email verification
		return tx.User.UpdateOneID(fixtures.VirtuconOwnerVeraID).SetEmailVerifiedAt(verifiedAt).Exec(t.Context())
	})
	got, saved := feedFrom(t, c, saved)
	require.Equal(t, []int64{fixtures.VirtuconID}, feedIDs(got))
	vera, foundVera := lo.Find(got[0].Owners, func(o serviceapi.ServiceWorkspaceOwner) bool {
		return o.UserID == testhelper.EID[serviceapi.EntityID](fixtures.VirtuconOwnerVeraID)
	})
	vic, foundVic := lo.Find(got[0].Owners, func(o serviceapi.ServiceWorkspaceOwner) bool {
		return o.UserID == testhelper.EID[serviceapi.EntityID](fixtures.VirtuconCoOwnerVicID)
	})
	require.True(t, foundVera)
	require.True(t, foundVic)
	at, verified := vera.EmailVerifiedAt.Get()
	require.True(t, verified)
	assert.WithinDuration(t, verifiedAt, time.Time(at), time.Second)
	assert.True(t, vic.EmailVerifiedAt.IsNull(), "the co-owner stays unverified")

	h.env.Feed(t, func(tx *ent.Client) error {
		// test writes: the Workspace feed hook fires on this owner's email change
		return tx.User.UpdateOneID(fixtures.OwnerJohnID).SetEmail("john@acme.test").Exec(t.Context())
	})
	got, saved = feedFrom(t, c, saved)
	require.Equal(t, []int64{fixtures.AcmeID}, feedIDs(got))
	assert.Equal(t, "john@acme.test", string(got[0].Owners[0].Email))

	// A User who owns nothing is nobody's change.
	h.env.Feed(t, func(tx *ent.Client) error {
		// test writes: the Workspace feed hook fires on this email change of a User who owns nothing
		return tx.User.UpdateOneID(fixtures.MemberMaryID).SetEmail("mary@elsewhere.test").Exec(t.Context())
	})
	got, _ = feedFrom(t, c, saved)
	assert.Empty(t, got)
}

func TestTheFeedNeedsTheReadWorkspacesScope(t *testing.T) {
	h := newHarness(t)

	_, err := eetest.ServiceClient(t, h.env, readOnly).ServiceWorkspaceFeedList(t.Context(), serviceapi.ServiceWorkspaceFeedListParams{})

	eetest.ServiceRefusal(t, err, http.StatusForbidden, "a credential without workspaces:read is refused")
}

func TestAMalformedCursorIsRefused(t *testing.T) {
	h := newHarness(t)

	_, err := eetest.ServiceClient(t, h.env, primary).ServiceWorkspaceFeedList(t.Context(),
		serviceapi.ServiceWorkspaceFeedListParams{Cursor: serviceapi.NewOptString("not-a-cursor")})

	eetest.ServiceRefusal(t, err, http.StatusBadRequest)
}

func TestDeletingAndRestoringAWorkspaceEachPutItBackInTheFeedInOrder(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	h := newHarness(t, testhelper.WithClock(func() time.Time { return now }))
	c := eetest.ServiceClient(t, h.env, primary)
	actor := events.Actor{Kind: events.ActorUser}
	initech := h.env.DB.Scoped(fixtures.InitechID)
	got, saved := feedFrom(t, c, "")
	live := entry(t, got, fixtures.InitechID)
	assert.True(t, live.DiscardedAt.IsNull())
	assert.True(t, live.ErasedAt.IsNull())

	// test writes: the Workspace deletion is the operation under test: it must put the Workspace back in the feed
	_, err := testhelper.Module[*workspaceview.UseCase](h.env).Delete(t.Context(), initech, actor)
	require.NoError(t, err)
	got, afterDelete := feedFrom(t, c, saved)
	require.Equal(t, []int64{fixtures.InitechID}, feedIDs(got))
	discardedAt, ok := got[0].DiscardedAt.Get()
	require.True(t, ok)
	assert.WithinDuration(t, now, time.Time(discardedAt), time.Second)
	assert.True(t, got[0].ErasedAt.IsNull())
	assert.NotEmpty(t, got[0].Owners)

	// Replaying the cursor returns the same entries.
	again, replayed := feedFrom(t, c, saved)
	assert.Equal(t, got, again)
	assert.Equal(t, afterDelete, replayed)

	// test writes: the Workspace restore is the operation under test: it must put the Workspace back in the feed again
	_, err = testhelper.Module[*workspaceview.UseCase](h.env).Restore(t.Context(), workspaceview.RestoreInput{UserID: 5, WorkspaceID: fixtures.InitechID, Actor: actor})
	require.NoError(t, err)
	got, _ = feedFrom(t, c, afterDelete)
	require.Equal(t, []int64{fixtures.InitechID}, feedIDs(got))
	assert.True(t, got[0].DiscardedAt.IsNull())
}

// An erased Workspace stays in the feed as a tombstone: its id and dates, and nothing about it.
func TestAnErasedWorkspaceIsATombstoneInTheFeed(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	h := newHarness(t, testhelper.WithClock(clock.Now))
	c := eetest.ServiceClient(t, h.env, primary)
	_, saved := feedFrom(t, c, "")
	clock.Set(h.env.AfterDeletion(t, fixtures.RazedID, testhelper.DeletionWindow+time.Hour))

	// test writes: the erase is the operation under test: it must put the tombstone in the feed
	_, err := testhelper.Module[*workspacedeletion.UseCase](h.env).EraseDue(t.Context())

	require.NoError(t, err)
	got, _ := feedFrom(t, c, saved)
	tomb := entry(t, got, fixtures.RazedID)
	assert.False(t, tomb.ErasedAt.IsNull())
	assert.False(t, tomb.DiscardedAt.IsNull())
	assert.Empty(t, tomb.Name)
	assert.Empty(t, tomb.Owners)
}
