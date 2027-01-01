package site_test

import (
	"net/http"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events/identityevents"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/instanceactivity"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailverifiedvia"
)

// followAccountChanges runs the jobs that write a change of a User to their Contacts.
func followAccountChanges(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	env.PerformEnqueuedJobs(t, jobs.InstanceActivityContactArgs{})
}

func requireVerifiedAddress(t *testing.T, c *ent.Contact, address string) {
	t.Helper()
	require.NotNil(t, c.Email)
	assert.Equal(t, address, c.Email.String())
	assert.Equal(t, new(emailverifiedvia.Server), c.EmailVerifiedVia)
}

// confirmNewAddress follows the link that moves the User's login to next.
func confirmNewAddress(t *testing.T, env *testhelper.TestEnv, userID int64, next string) {
	t.Helper()
	token, err := signinLinks(env).EmailChangeLink(env.User(t, userID), next)
	require.NoError(t, err)
	// test writes: the change of address is the operation under test: every caller asserts which Contacts follow it
	_, err = env.SiteAnonymous(t).SiteAuthEmailChangeConfirmationsCreate(t.Context(),
		&siteapi.SiteConfirmEmailChangeInput{Token: token}, siteapi.SiteAuthEmailChangeConfirmationsCreateParams{})
	require.NoError(t, err)
}

func rename(t *testing.T, env *testhelper.TestEnv, address, name string) {
	t.Helper()
	// test writes: the change of name is the operation under test: every caller asserts which Contacts follow it
	_, err := env.SiteActor(t, address).SiteUserUpdateMe(t.Context(), &siteapi.SiteUpdateMeInput{Name: siteapi.NewOptUserName(siteapi.UserName(name))})
	require.NoError(t, err)
}

// firstNames are the first names of the User's Contacts, in the order of their ids.
func firstNames(t *testing.T, env *testhelper.TestEnv, userID int64) []string {
	t.Helper()
	rows, err := env.Unscoped.Contact.Query().Where(contact.UserID(userID)).Order(ent.Asc(contact.FieldID)).All(t.Context())
	require.NoError(t, err)
	return lo.Map(rows, func(c *ent.Contact, _ int) string { return lo.FromPtr(c.FirstName) })
}

func TestAConfirmedChangeOfAddressReachesTheContactAndKeepsTheOptOut(t *testing.T) {
	env := testhelper.Setup(t)
	const next = "after-change@example.com"

	confirmNewAddress(t, env, fixtures.ActivityPerryID, next)

	followAccountChanges(t, env)
	requireVerifiedAddress(t, storedContact(t, env, fixtures.ContactActivityPerryID), next)
	optOuts := optOutsOf(t, env, next)
	assert.Equal(t, outOfEverything(fixtures.ContactActivityPerryID), optOuts, "an unsubscribed person stays unsubscribed")
}

func TestARestoredAddressReachesTheContact(t *testing.T) {
	env := testhelper.Setup(t)
	const former = "avery.before@activity.test"
	// test writes: a credential minted by the test itself, which no row can hold: the link signs the moment it is issued
	token, err := signinLinks(env).EmailRecoveryLink(t.Context(),
		&identityevents.EmailChanged{UserID: fixtures.ActivityAveryID, RecoveryID: fixtures.AveryEmailChangeID, Email: former})
	require.NoError(t, err)

	err = env.SiteAnonymous(t).SiteAuthEmailChangeReversalsCreate(t.Context(), &siteapi.SiteUndoEmailChangeInput{Token: token})

	require.NoError(t, err)
	followAccountChanges(t, env)
	requireVerifiedAddress(t, storedContact(t, env, fixtures.ContactActivityAveryID), former)
}

// Avery has a Contact where the activity goes now, and in Larch and Alder, which it has left.
func TestAChangeOfNameReachesTheContactOfEveryWorkspace(t *testing.T) {
	env := testhelper.Setup(t)

	rename(t, env, fixtures.ActivityAveryEmail, "Ada After")

	followAccountChanges(t, env)
	names := firstNames(t, env, fixtures.ActivityAveryID)
	assert.Equal(t, []string{"Ada After", "Ada After", "Ada After"}, names)
	requireVerifiedAddress(t, storedContact(t, env, fixtures.ContactActivityAveryID), fixtures.ActivityAveryEmail)
}

// request sequence: the earlier change is delivered after the later one was followed.
func TestChangesHandledOutOfOrderLeaveTheUsersCurrentName(t *testing.T) {
	env := testhelper.Setup(t)
	rename(t, env, fixtures.ActivityAveryEmail, "Ada First")
	earlier := env.QueuedEnvelopes(t, identityevents.NameUserNameChanged)
	require.NotEmpty(t, earlier)
	rename(t, env, fixtures.ActivityAveryEmail, "Ada Last")
	followAccountChanges(t, env)

	// test writes: the late delivery of the earlier change is the operation under test
	err := testhelper.Module[*instanceactivity.UseCase](env).Follow(t.Context(), earlier[0])

	require.NoError(t, err)
	followed := storedContact(t, env, fixtures.ContactActivityAveryID)
	assert.Equal(t, new("Ada Last"), followed.FirstName)
}

// Ivy was let in by an Invitation, so her Contact has no address until she proves it.
func TestAFirstProofAfterTheSignUpGivesTheContactTheAddress(t *testing.T) {
	for label, prove := range map[string]func(*testing.T, *testhelper.TestEnv, *testhelper.FakeSignin){
		"password reset": func(t *testing.T, env *testhelper.TestEnv, _ *testhelper.FakeSignin) {
			t.Helper()
			form := fakeJoinerResetForm(gofakeit.New(1), signinResetToken(t, env, fixtures.ActivityIvyID))
			// test writes: the proof of the address is the operation under test
			err := env.SiteAnonymous(t).SiteAuthPasswordUpdate(t.Context(), form, siteapi.SiteAuthPasswordUpdateParams{})
			require.NoError(t, err)
		},
		"sign-in provider": func(t *testing.T, env *testhelper.TestEnv, fake *testhelper.FakeSignin) {
			t.Helper()
			who := testhelper.SigninIdentity{Subject: "google-subject-of-ivy", Email: fixtures.ActivityIvyEmail, EmailVerified: true, Name: "Ivy"}
			reply := signInWith(t, fake, env.NewRedirectBrowser(t), who, "")
			require.Equal(t, http.StatusFound, reply.StatusCode)
		},
	} {
		t.Run(label, func(t *testing.T) {
			env, fake := signinEnv(t)

			prove(t, env, fake)

			followAccountChanges(t, env)
			requireVerifiedAddress(t, storedContact(t, env, fixtures.ContactActivityIvyID), fixtures.ActivityIvyEmail)
			facts := recordedActivity(t, env)
			assert.Empty(t, facts, "a later proof is no Email confirmed of a Sign-up")
		})
	}
}

func TestAChangeByAUserWithoutAContactCreatesNone(t *testing.T) {
	env := testhelper.Setup(t)

	rename(t, env, fixtures.OwnerJohnEmail, "John Renamed")

	followAccountChanges(t, env)
	contacts := contactsOfUser(t, env, fixtures.OwnerJohnID)
	assert.Empty(t, contacts)
}

// Avery's Contact still has a name she has changed since: what is written beside the address is it.
func TestANewAddressAnotherContactHoldsChangesNeitherEmail(t *testing.T) {
	env := testhelper.Setup(t)

	confirmNewAddress(t, env, fixtures.ActivityAveryID, fixtures.ContactActivityOrdinaryEmail)

	followAccountChanges(t, env)
	own := storedContact(t, env, fixtures.ContactActivityAveryID)
	requireVerifiedAddress(t, own, fixtures.ActivityAveryEmail)
	assert.Equal(t, new(fixtures.ActivityAveryName), own.FirstName, "the rest is written")
	kept := storedContact(t, env, fixtures.ContactActivityOrdinaryID)
	require.NotNil(t, kept.Email)
	assert.Equal(t, fixtures.ContactActivityOrdinaryEmail, kept.Email.String())
}
