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
	"github.com/getsphericon/sphericon/internal/domain/identity/consentrecords"
	"github.com/getsphericon/sphericon/internal/domain/identity/signup"
	"github.com/getsphericon/sphericon/internal/domain/identity/signupitems"
	"github.com/getsphericon/sphericon/internal/domain/identity/stateless/consentanswers"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/unverifieduserprune"
	"github.com/getsphericon/sphericon/internal/usecase/userdeletion"
	"github.com/getsphericon/sphericon/internal/vocabulary/consentdecision"
)

// controlPlane is a client of the operator's control plane: a Service credential that reads the
// Users feed.
func controlPlane(t *testing.T, h *harness) *serviceapi.Client {
	t.Helper()
	return eetest.ServiceClient(t, h.env, usersOnly)
}

func userPage(t *testing.T, c *serviceapi.Client, cursor string, limit int32) *serviceapi.ServiceUserFeedPage {
	t.Helper()
	params := serviceapi.ServiceUserFeedListParams{}
	if cursor != "" {
		params.Cursor = serviceapi.NewOptString(cursor)
	}
	if limit > 0 {
		params.Limit = serviceapi.NewOptInt32(limit)
	}
	page, err := c.ServiceUserFeedList(t.Context(), params)
	require.NoError(t, err)
	return page
}

// usersFrom reads every page from cursor and returns the entries and the cursor to save.
func usersFrom(t *testing.T, c *serviceapi.Client, cursor string) (items []serviceapi.ServiceUserResource, next string) {
	t.Helper()
	var all []serviceapi.ServiceUserResource
	for {
		page := userPage(t, c, cursor, 5)
		all = append(all, page.Items...)
		cursor = page.NextCursor
		if !page.HasMore {
			return all, cursor
		}
	}
}

func userIDs(entries []serviceapi.ServiceUserResource) []int64 {
	return lo.Map(entries, func(e serviceapi.ServiceUserResource, _ int) int64 { return testhelper.Key(e.ID) })
}

func userEntry(t *testing.T, entries []serviceapi.ServiceUserResource, id int64) serviceapi.ServiceUserResource {
	t.Helper()
	found, ok := lo.Find(entries, func(e serviceapi.ServiceUserResource) bool { return testhelper.Key(e.ID) == id })
	require.Truef(t, ok, "no User %d in %v", id, userIDs(entries))
	return found
}

// decide records the User's decision on the mailings item, as account settings do.
func decide(t *testing.T, h *harness, userID int64, decision consentdecision.Decision) {
	t.Helper()
	err := h.env.Bus.WithinTx(t.Context(), func(tx *ent.Client, _ events.Publisher) error {
		// test writes: the consent decision is the change the feed under test must report or ignore
		return testhelper.Module[*consentrecords.Module](h.env).Write(t.Context(), tx, userID, consentrecords.Consents{
			Source:  consentdecision.AccountSettings,
			Entries: []consentanswers.Entry{{VersionID: fixtures.OperatorNewsCurrentID, Decision: decision}},
		})
	})
	require.NoError(t, err)
}

func TestTheUserFeedFromAnEmptyCursorListsCurrentAndDeletedUsers(t *testing.T) {
	h := newHarness(t)

	entries, _ := usersFrom(t, controlPlane(t, h), "")

	tombstone := h.env.DB.UserTombstone.GetX(t.Context(), fixtures.DeletedUserTombstoneID)
	got := userIDs(entries)
	assert.Subset(t, got, []int64{fixtures.OwnerJohnID, fixtures.OwnerJaneID, fixtures.MemberMaryID, tombstone.UserID}, "current and deleted Users are listed")
	deleted := userEntry(t, entries, tombstone.UserID)
	deletedAt, ok := deleted.DeletedAt.Get()
	require.True(t, ok)
	assert.WithinDuration(t, tombstone.CreatedAt, time.Time(deletedAt), 0)
	john := userEntry(t, entries, fixtures.OwnerJohnID)
	assert.Equal(t, fixtures.OwnerJohnEmail, string(john.Email.Value))
	assert.NotEmpty(t, john.Name.Value)
	assert.True(t, john.DeletedAt.IsNull())
	assert.False(t, john.MailingsConsent, "John has not answered the mailings item")
	assert.True(t, john.MailingsConsentChangedAt.IsNull())
}

func TestReplayingAUserFeedCursorReturnsTheSamePage(t *testing.T) {
	h := newHarness(t)
	c := controlPlane(t, h)
	first := userPage(t, c, "", 2)
	// The fixture Users that never changed come first, lowest ids first.
	require.Equal(t, []int64{fixtures.OwnerJohnID, fixtures.OwnerJaneID}, userIDs(first.Items))
	require.True(t, first.HasMore)

	again := userPage(t, c, "", 2)
	assert.Equal(t, first, again, "a page read twice from the same cursor is the same page")

	_, end := usersFrom(t, c, first.NextCursor)
	empty := userPage(t, c, end, 50)
	assert.Empty(t, empty.Items, "nothing changed since the saved cursor")
	assert.Equal(t, end, empty.NextCursor, "an empty page keeps the cursor")
}

func TestANewRenamedOrReaddressedUserIsANewEntry(t *testing.T) {
	h := newHarness(t)
	c := controlPlane(t, h)
	acc := testhelper.Module[*users.Module](h.env)
	_, saved := usersFrom(t, c, "")

	// test writes: the verified sign-up is the change that makes the User a new feed entry
	created, err := testhelper.Module[*signup.Registration](h.env).SignUpVerified(t.Context(), users.NewUser{Name: "Nora New", Email: "nora@new.test", PasswordHash: "!"})
	require.NoError(t, err)
	got, saved := usersFrom(t, c, saved)
	require.Equal(t, []int64{created.ID}, userIDs(got))
	assert.Equal(t, "Nora New", got[0].Name.Value)
	assert.Equal(t, "nora@new.test", string(got[0].Email.Value))

	name := "Nora Renamed"
	// test writes: the profile change is the operation under test: the feed must show the User as a new entry
	_, err = testhelper.Module[*users.Profile](h.env).ChangeProfile(t.Context(), created, users.ProfileChange{Name: patch.Set(name)})
	require.NoError(t, err)
	got, saved = usersFrom(t, c, saved)
	require.Equal(t, []int64{created.ID}, userIDs(got))
	assert.Equal(t, name, got[0].Name.Value)

	// test writes: the email change is the operation under test: the feed must show the User as a new entry
	_, err = acc.ChangeEmail(t.Context(), created, "nora@moved.test")
	require.NoError(t, err)
	got, _ = usersFrom(t, c, saved)
	require.Equal(t, []int64{created.ID}, userIDs(got))
	assert.Equal(t, "nora@moved.test", string(got[0].Email.Value))
}

func TestEndingTheSessionsIsNotAnEntry(t *testing.T) {
	h := newHarness(t)
	c := controlPlane(t, h)
	acc := testhelper.Module[*users.Module](h.env)
	_, saved := usersFrom(t, c, "")

	// test writes: ending the sessions is the operation under test: it must not make a feed entry
	require.NoError(t, acc.EndSessions(t.Context(), fixtures.OwnerJohnID))

	got, _ := usersFrom(t, c, saved)
	assert.Empty(t, got)
}

func TestAMailingsDecisionIsANewEntryWithTheConsentAndItsTime(t *testing.T) {
	h := newHarness(t)
	c := controlPlane(t, h)
	_, saved := usersFrom(t, c, "")

	decide(t, h, fixtures.OwnerJohnID, consentdecision.Accepted)
	got, saved := usersFrom(t, c, saved)
	require.Equal(t, []int64{fixtures.OwnerJohnID}, userIDs(got))
	assert.True(t, got[0].MailingsConsent)
	at, ok := got[0].MailingsConsentChangedAt.Get()
	require.True(t, ok)
	assert.WithinDuration(t, time.Now(), time.Time(at), time.Minute)

	decide(t, h, fixtures.OwnerJohnID, consentdecision.Withdrawn)
	got, _ = usersFrom(t, c, saved)
	require.Equal(t, []int64{fixtures.OwnerJohnID}, userIDs(got))
	assert.False(t, got[0].MailingsConsent, "a withdrawal ends the consent")
	assert.False(t, got[0].MailingsConsentChangedAt.IsNull())
}

func TestASignUpThatAcceptsTheMailingsIsOneEntryWithTheConsent(t *testing.T) {
	h := newHarness(t)
	c := controlPlane(t, h)
	_, saved := usersFrom(t, c, "")
	consents, err := testhelper.Module[*consentrecords.Module](h.env).Check(t.Context(),
		append(testhelper.RequiredAnswers(), consentanswers.Answer{Key: fixtures.OperatorNewsKey, Version: fixtures.OperatorNewsCurrentLabel, Accepted: true}),
		consentdecision.SignUpForm)
	require.NoError(t, err)

	// test writes: the sign-up that accepts the mailings is the operation under test: one feed entry with the consent
	created, err := testhelper.Module[*signup.Registration](h.env).
		SignUpVerified(t.Context(), users.NewUser{Name: "Nora New", Email: "nora@new.test", PasswordHash: "!", Consents: consents})
	require.NoError(t, err)

	got, _ := usersFrom(t, c, saved)
	require.Equal(t, []int64{created.ID}, userIDs(got))
	assert.True(t, got[0].MailingsConsent)
	assert.False(t, got[0].MailingsConsentChangedAt.IsNull())
}

func TestADecisionOnAnotherItemIsNotAnEntry(t *testing.T) {
	h := newHarness(t)
	c := controlPlane(t, h)
	_, saved := usersFrom(t, c, "")

	err := h.env.Bus.WithinTx(t.Context(), func(tx *ent.Client, _ events.Publisher) error {
		// test writes: the decision on another item is the operation under test: it must not make a feed entry
		return testhelper.Module[*consentrecords.Module](h.env).Write(t.Context(), tx, fixtures.OwnerJohnID, consentrecords.Consents{
			Source:  consentdecision.AccountSettings,
			Entries: []consentanswers.Entry{{VersionID: fixtures.ServiceTermsCurrentID, Decision: consentdecision.Accepted}},
		})
	})
	require.NoError(t, err)

	got, _ := usersFrom(t, c, saved)
	assert.Empty(t, got)
}

func TestMarkingOrUnmarkingTheMailingsItemPutsItsAnswerersBackInTheFeed(t *testing.T) {
	h := newHarness(t)
	c := controlPlane(t, h)
	items := testhelper.Module[*signupitems.Module](h.env)
	_, saved := usersFrom(t, c, "")

	// MemberMary declined OperatorNews, the mailings item of the fixtures, at sign-up.
	// test writes: unmarking the item is the transition under test, which puts its answerers back in the feed
	_, err := items.Update(t.Context(), fixtures.StaffEnrolledID, signupitems.UpdateInput{ID: fixtures.OperatorNewsID, MailingsConsent: new(false)})
	require.NoError(t, err)
	got, saved := usersFrom(t, c, saved)
	require.Equal(t, []int64{fixtures.MemberMaryID}, userIDs(got))
	assert.True(t, got[0].MailingsConsentChangedAt.IsNull(), "no item stands for the mailings consent any more")

	// test writes: marking the item is the transition under test: once it stands for the mailings consent again, her decline is her consent
	_, err = items.Update(t.Context(), fixtures.StaffEnrolledID, signupitems.UpdateInput{ID: fixtures.OperatorNewsID, MailingsConsent: new(true)})
	require.NoError(t, err)
	got, _ = usersFrom(t, c, saved)
	require.Equal(t, []int64{fixtures.MemberMaryID}, userIDs(got))
	assert.False(t, got[0].MailingsConsent)
	assert.False(t, got[0].MailingsConsentChangedAt.IsNull(), "she has answered the item")
}

func TestADeletedUserIsATombstone(t *testing.T) {
	h := newHarness(t)
	c := controlPlane(t, h)
	_, saved := usersFrom(t, c, "")

	// test writes: the User deletion is the operation under test: the feed must carry a tombstone for it
	err := testhelper.Module[*userdeletion.UseCase](h.env).Delete(t.Context(), fixtures.MemberMaryID, users.IdentityProof{ProofAt: h.clock.Now()})
	require.NoError(t, err)

	got, saved := usersFrom(t, c, saved)
	require.Equal(t, []int64{fixtures.MemberMaryID}, userIDs(got))
	deletedAt, ok := got[0].DeletedAt.Get()
	require.True(t, ok)
	assert.WithinDuration(t, time.Now(), time.Time(deletedAt), time.Minute)
	assert.False(t, got[0].Name.IsSet(), "nothing of the User is kept")
	assert.False(t, got[0].Email.IsSet())
	assert.False(t, got[0].MailingsConsent)

	again, _ := usersFrom(t, c, "")
	assert.Contains(t, userIDs(again), int64(fixtures.MemberMaryID), "the tombstone stays in the feed from the beginning")
	later, _ := usersFrom(t, c, saved)
	assert.Empty(t, later)
}

// pageOf is the one-entry page that holds the User's entry or their tombstone, reached by paging the
// feed from the beginning, as a caller whose saved cursor stands just before it would read it.
func pageOf(t *testing.T, c *serviceapi.Client, userID int64) *serviceapi.ServiceUserFeedPage {
	t.Helper()
	cursor := ""
	for {
		page := userPage(t, c, cursor, 50)
		if lo.Contains(userIDs(page.Items), userID) {
			break
		}
		require.Truef(t, page.HasMore, "no entry of User %d in the feed", userID)
		cursor = page.NextCursor
	}
	for {
		page := userPage(t, c, cursor, 1)
		require.NotEmpty(t, page.Items, "no entry of User %d in the feed", userID)
		if userIDs(page.Items)[0] == userID {
			return page
		}
		cursor = page.NextCursor
	}
}

func TestTheFeedPagesFromATombstoneOnToTheUsersChangedAfterIt(t *testing.T) {
	h := newHarness(t)
	c := controlPlane(t, h)
	tombstone := h.env.DB.UserTombstone.GetX(t.Context(), fixtures.UserFeedTombstoneID)

	first := pageOf(t, c, tombstone.UserID)
	assert.False(t, first.Items[0].DeletedAt.IsNull())
	assert.True(t, first.HasMore)

	second := userPage(t, c, first.NextCursor, 1)
	require.Equal(t, []int64{fixtures.UserFeedChangedLastID}, userIDs(second.Items))
	assert.Equal(t, fixtures.UserFeedChangedLastName, second.Items[0].Name.Value)
	assert.False(t, second.HasMore)
}

func TestAPrunedUnverifiedUserIsATombstone(t *testing.T) {
	h := newHarness(t)
	c := controlPlane(t, h)
	_, saved := usersFrom(t, c, "")

	// test writes: the prune is the operation under test: the feed must carry a tombstone for the pruned User
	_, err := testhelper.Module[*unverifieduserprune.UseCase](h.env).Prune(t.Context(), 7*24*time.Hour, 10)
	require.NoError(t, err)

	got, _ := usersFrom(t, c, saved)
	assert.Contains(t, userIDs(got), int64(fixtures.StaleUnverifiedUserID))
	tombstone := userEntry(t, got, fixtures.StaleUnverifiedUserID)
	assert.False(t, tombstone.DeletedAt.IsNull())
}

func TestTheUserFeedNeedsTheReadUsersScope(t *testing.T) {
	h := newHarness(t)

	_, err := eetest.ServiceClient(t, h.env, primary).ServiceUserFeedList(t.Context(), serviceapi.ServiceUserFeedListParams{})

	eetest.ServiceRefusal(t, err, http.StatusForbidden, "a credential for Workspaces does not read Users")
}

func TestAMalformedUserFeedCursorIsRefused(t *testing.T) {
	h := newHarness(t)

	_, err := controlPlane(t, h).ServiceUserFeedList(t.Context(),
		serviceapi.ServiceUserFeedListParams{Cursor: serviceapi.NewOptString("not-a-cursor")})

	eetest.ServiceRefusal(t, err, http.StatusBadRequest)
}
