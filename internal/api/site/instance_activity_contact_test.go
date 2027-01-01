package site_test

import (
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/unsubscribe"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events/orchestrationevents"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/unverifieduserprune"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/createdvia"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailverifiedvia"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

// proveSignUp follows the verification link of the fixtures' Unverified User in another browser than
// the Sign-up's.
func proveSignUp(t *testing.T, env *testhelper.TestEnv, userID int64) {
	t.Helper()
	form := fakeJoinerVerificationForm(gofakeit.New(1), verificationLinkOf(t, env, userID))
	// test writes: the proof of the address is the operation under test: every caller asserts the Contact it writes
	_, err := env.SiteAnonymous(t).SiteAuthEmailVerificationsCreate(t.Context(), form, siteapi.SiteAuthEmailVerificationsCreateParams{})
	require.NoError(t, err)
}

// recordFactOf records one fact of the User, as the job of what they did in Acme does.
func recordFactOf(t *testing.T, env *testhelper.TestEnv, userID int64) {
	t.Helper()
	// test writes: the fact is what each caller asserts the Contact of
	err := env.Bus.Publish(t.Context(), &orchestrationevents.AutomationCreated{
		WorkspaceID: fixtures.AcmeID, OrganizationID: fixtures.AcmeOrganizationID, AutomationID: 1, UserID: userID, OccurredAt: time.Now(),
	})
	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, jobs.InstanceActivityEventArgs{})
}

func TestASubscriberWhoSignsUpAndProvesTheAddressIsTheSameContact(t *testing.T) {
	env, clock := activityEnv(t)

	proveSignUp(t, env, fixtures.ActivitySignerID)

	recorded := recordedActivity(t, env)
	assert.Equal(t, []activityFact{{
		Action: "instance_activity.email_confirmed", UserID: fixtures.ActivitySignerID,
		SubjectID: userSubjectID(fixtures.ActivitySignerID), Email: fixtures.ActivitySignerEmail, At: clock.Now(),
	}}, recorded)
	contact := userContact(t, env, fixtures.ActivityDestinationID, fixtures.ActivitySignerID)
	assert.Equal(t, int64(fixtures.ContactActivitySignerID), contact.ID)
	assert.Equal(t, new(emailverifiedvia.Server), contact.EmailVerifiedVia)
	assert.Equal(t, new(fixtures.ActivitySignerName), contact.FirstName)
	assert.Equal(t, new("Signer"), contact.LastName, "the User has no last name to write, so the Contact keeps its own")
	assert.Equal(t, createdvia.OnsiteForm, contact.CreatedVia, "a Contact that existed keeps its own")
}

func TestASignUpThatIsNeverProvedLeavesTheSubscriberAsItWas(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	before := storedContact(t, env, fixtures.ContactActivitySubscriberID)

	signUpLink(t, env, "Somebody Else", fixtures.ContactActivitySubscriberEmail)
	usr := userByEmail(t, env, fixtures.ContactActivitySubscriberEmail)
	recorded := recordedActivity(t, env)

	assert.Equal(t, []activityFact{{Action: "instance_activity.signup_started", At: usr.CreatedAt.UTC().Truncate(time.Microsecond)}}, recorded)
	signedUp := storedContact(t, env, fixtures.ContactActivitySubscriberID)
	assert.Equal(t, before.String(), signedUp.String())

	clock.Advance(8 * 24 * time.Hour)
	// test writes: the prune is the operation under test: it leaves the subscriber's Contact alone
	_, err := testhelper.Module[*unverifieduserprune.UseCase](env).Prune(t.Context(), 7*24*time.Hour, 100)
	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, jobs.InstanceActivityEventArgs{})

	pruned := storedContact(t, env, fixtures.ContactActivitySubscriberID)
	assert.Equal(t, before.String(), pruned.String())
}

func TestAnInvitedUserHasAContactWithoutAnEmail(t *testing.T) {
	env := testhelper.Setup(t)
	form := fakeInvitedAccountForm(gofakeit.New(1))
	params := siteapi.SitePublicInvitationsAcceptParams{Token: fixtures.InvitationAcmeNewcomerToken}

	err := env.SiteAnonymous(t).SitePublicInvitationsAccept(t.Context(), form, params)

	require.NoError(t, err)
	usr := userByEmail(t, env, fixtures.InvitationAcmeNewcomerEmail)
	recordFactOf(t, env, usr.ID)
	contact := userContact(t, env, fixtures.ActivityDestinationID, usr.ID)
	assert.Nil(t, contact.Email)
	assert.Equal(t, new(string(form.Name.Value)), contact.FirstName)
}

func TestKeysThatNameTwoContactsTakeNoKeyFromEither(t *testing.T) {
	t.Run("a Contact holds the User's subject id", func(t *testing.T) {
		env := testhelper.Setup(t)
		before := storedContact(t, env, fixtures.ContactActivityTwoKeysAddressID)

		proveSignUp(t, env, fixtures.ActivityTwoKeysID)

		env.PerformEnqueuedJobs(t, jobs.InstanceActivityEventArgs{})
		contact := userContact(t, env, fixtures.ActivityDestinationID, fixtures.ActivityTwoKeysID)
		assert.Equal(t, int64(fixtures.ContactActivityTwoKeysSubjectID), contact.ID)
		assert.Nil(t, contact.Email)
		subscriber := storedContact(t, env, fixtures.ContactActivityTwoKeysAddressID)
		assert.Equal(t, before.String(), subscriber.String())
	})

	t.Run("another identity holds the address", func(t *testing.T) {
		env := testhelper.Setup(t)
		before := storedContact(t, env, fixtures.ContactActivityCrmHeldID)

		proveSignUp(t, env, fixtures.ActivityHeldID)

		env.PerformEnqueuedJobs(t, jobs.InstanceActivityEventArgs{})
		contact := userContact(t, env, fixtures.ActivityDestinationID, fixtures.ActivityHeldID)
		assert.NotEqual(t, int64(fixtures.ContactActivityCrmHeldID), contact.ID)
		assert.Nil(t, contact.Email)
		kept := storedContact(t, env, fixtures.ContactActivityCrmHeldID)
		assert.Equal(t, before.String(), kept.String())
	})
}

// optOut is what an opt-out of an address stops, and the Contact it names, 0 for none.
type optOut struct {
	Channel   channels.Channel
	Source    sendingsource.Source
	ContactID int64
}

// outOfEverything is the one opt-out of an address whose mail is refused whole, naming the Contact.
func outOfEverything(contactID int64) []optOut {
	return []optOut{{Channel: channels.Email, Source: sendingsource.Everything(), ContactID: contactID}}
}

// optOutsOf are the opt-outs of the address in the Activity Workspace.
func optOutsOf(t *testing.T, env *testhelper.TestEnv, address string) []optOut {
	t.Helper()
	rows, err := env.Unscoped.Unsubscribe.Query().
		Where(unsubscribe.WorkspaceID(fixtures.ActivityDestinationID), unsubscribe.Destination(address)).
		Order(ent.Asc(unsubscribe.FieldID)).All(t.Context())
	require.NoError(t, err)
	return lo.Map(rows, func(row *ent.Unsubscribe, _ int) optOut {
		source, err := unsubscribes.SourceOf(row)
		require.NoError(t, err)
		return optOut{Channel: row.Channel, Source: source, ContactID: lo.FromPtr(row.ContactID)}
	})
}

func TestDeletingAUserErasesTheContactThatExistedBeforeTheSignUpAndKeepsTheOptOut(t *testing.T) {
	env := testhelper.Setup(t)
	perry := env.SiteActorProven(t, fixtures.ActivityPerryEmail)
	before := optOutsOf(t, env, fixtures.ActivityPerryEmail)
	require.Equal(t, outOfEverything(fixtures.ContactActivityPerryID), before)

	_, err := perry.SiteUserDeleteMe(t.Context())

	require.NoError(t, err)
	contacts := contactsOfUser(t, env, fixtures.ActivityPerryID)
	assert.Empty(t, contacts)
	_, err = env.Unscoped.Contact.Get(t.Context(), fixtures.ContactActivityPerryID)
	assert.True(t, ent.IsNotFound(err), "the Contact is erased: %v", err)
	after := optOutsOf(t, env, fixtures.ActivityPerryEmail)
	assert.Equal(t, outOfEverything(0), after)
}

func TestAMemberEditsAUsersContactAsAnyOther(t *testing.T) {
	env := testhelper.Setup(t)
	external := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.ActivityDestinationID, apitokens.ScopeContactsWrite))

	// test writes: the edit of the subject id of a User's Contact is the operation under test
	_, err := external.ContactsUpdate(t.Context(), &externalapi.UpdateContactInput{SubjectID: externalapi.NewOptNilString("crm-43")},
		externalapi.ContactsUpdateParams{
			ContactID: testhelper.EID[externalapi.EntityID](fixtures.ContactActivityAveryID),
			IfMatch:   testhelper.ETag(env.ContactRevision(t.Context(), t, fixtures.ContactActivityAveryID)),
		})

	require.NoError(t, err)
	edited := storedContact(t, env, fixtures.ContactActivityAveryID)
	assert.Equal(t, new("crm-43"), edited.SubjectID)
}

// The next fact of the User goes to the Contact that refers to them, whatever its keys are now.
func TestAFactGoesToAUsersContactWhoseSubjectIdWasEdited(t *testing.T) {
	env := testhelper.Setup(t)

	recordFactOf(t, env, fixtures.ActivityEdithID)

	contact := userContact(t, env, fixtures.ActivityDestinationID, fixtures.ActivityEdithID)
	assert.Equal(t, int64(fixtures.ContactActivityEdithID), contact.ID)
	assert.Equal(t, new("crm-42"), contact.SubjectID)
}
