package site_test

import (
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/consentrecord"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// When a User's answer on the operator's mailings is applied to their Contact, and when it waits (ADR 0231). The
// Users and their Contacts are described in fixtures/users.yml.

// lastAnswerAt is when the User gave their latest answer.
func lastAnswerAt(t *testing.T, env *testhelper.TestEnv, userID int64) time.Time {
	t.Helper()
	row, err := env.DB.ConsentRecord.Query().Where(consentrecord.UserID(userID)).Order(ent.Desc(consentrecord.FieldID)).First(t.Context())
	require.NoError(t, err)
	return row.CreatedAt
}

// Rhea took her answer back, and returned to her address after that.
func TestAChangeOfAddressDoesNotRepeatAWithdrawalThePersonReturnedFrom(t *testing.T) {
	env := testhelper.Setup(t)
	const next = "rhea.next@activitydestination.test"

	confirmNewAddress(t, env, fixtures.ActivityRheaID, next)

	followAccountChanges(t, env)
	requireVerifiedAddress(t, storedContact(t, env, fixtures.ContactActivityRheaID), next)
	optOuts := optOutsOf(t, env, next)
	assert.Empty(t, optOuts)
}

// Beth agreed in account settings while she had her former address.
func TestAChangeOfAddressDoesNotLiftTheOptOutOfTheNewOne(t *testing.T) {
	env := testhelper.Setup(t)
	const next = "beth.next@activitydestination.test"

	confirmNewAddress(t, env, fixtures.ActivityBethID, next)

	followAccountChanges(t, env)
	requireVerifiedAddress(t, storedContact(t, env, fixtures.ContactActivityBethID), next)
	optOuts := optOutsOf(t, env, next)
	assert.Equal(t, outOfEverything(0), optOuts)
}

func TestAnAnswerAppliedToTheContactIsRememberedByItsTime(t *testing.T) {
	for name, tc := range map[string]struct {
		userID, contactID int64
		accepted          bool
	}{
		"an acceptance": {fixtures.ActivityEdithID, fixtures.ContactActivityEdithID, true},
		"a withdrawal":  {fixtures.ActivityBethID, fixtures.ContactActivityBethID, false},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			user := env.SiteActor(t, env.User(t, tc.userID).Email.String())

			changeMailingsConsent(t, env, user, tc.accepted)

			at := lastAnswerAt(t, env, tc.userID)
			applied := storedContact(t, env, tc.contactID)
			require.NotNil(t, applied.UserConsentAppliedAt)
			assert.True(t, at.Equal(*applied.UserConsentAppliedAt), "%s is not %s", applied.UserConsentAppliedAt, at)
		})
	}
}

// Another Contact holds the address of Hollis and of Dora.
func TestAWithdrawalReachesTheProvenAddressAnotherContactHolds(t *testing.T) {
	t.Run("and the User's Contact has no address", func(t *testing.T) {
		env := testhelper.Setup(t)

		changeMailingsConsent(t, env, env.SiteActor(t, fixtures.ActivityHollisEmail), false)

		optOuts := optOutsOf(t, env, fixtures.ActivityHollisEmail)
		assert.Equal(t, outOfEverything(fixtures.ContactActivityHollisHolderID), optOuts)
		own := storedContact(t, env, fixtures.ContactActivityHollisID)
		assert.Nil(t, own.UserConsentAppliedAt, "the answer is due for the address the Contact is given later")
	})

	t.Run("and the User's Contact has another address", func(t *testing.T) {
		env := testhelper.Setup(t)

		changeMailingsConsent(t, env, env.SiteActor(t, fixtures.ActivityDoraEmail), false)

		proven := optOutsOf(t, env, fixtures.ActivityDoraEmail)
		assert.Equal(t, outOfEverything(fixtures.ContactActivityDoraHolderID), proven)
		own := optOutsOf(t, env, fixtures.ContactActivityDoraEmail)
		assert.Equal(t, outOfEverything(fixtures.ContactActivityDoraID), own)
		contact := storedContact(t, env, fixtures.ContactActivityDoraID)
		assert.NotNil(t, contact.UserConsentAppliedAt)
	})
}

// Owen's withdrawal is still due, and his address was returned to after it.
func TestAWithdrawalStillDueIsNotRepeatedOverALaterReturn(t *testing.T) {
	env := testhelper.Setup(t)

	recordFactOf(t, env, fixtures.ActivityOwenID)

	optOuts := optOutsOf(t, env, fixtures.ActivityOwenEmail)
	assert.Empty(t, optOuts)
	superseded := testhelper.Queued[*contactevents.ConsentSuperseded](t, env, systemevent.ContactConsentSuperseded)
	assert.Empty(t, superseded, "the history of the address's holder takes nothing on each fact")
}

// Of a return and a withdrawal of the same time the refusal stands, whichever was handled first (ADR 0154).
func TestAWithdrawalOfTheTimeOfAReturnOptsTheAddressOut(t *testing.T) {
	env := testhelper.Setup(t)

	recordFactOf(t, env, fixtures.ActivityTaraID)

	optOuts := optOutsOf(t, env, fixtures.ActivityTaraEmail)
	assert.Equal(t, outOfEverything(fixtures.ContactActivityTaraID), optOuts)
	contact := storedContact(t, env, fixtures.ContactActivityTaraID)
	assert.NotNil(t, contact.UserConsentAppliedAt)
}

// Toby's withdrawal is still due, and the opt-out of its time stands.
func TestAWithdrawalStillDueLeavesTheOptOutOfItsTimeAsItIs(t *testing.T) {
	env := testhelper.Setup(t)
	before, err := env.Unscoped.Unsubscribe.Get(t.Context(), fixtures.UnsubscribeActivityTobyID)
	require.NoError(t, err)

	recordFactOf(t, env, fixtures.ActivityTobyID)

	after, err := env.Unscoped.Unsubscribe.Get(t.Context(), fixtures.UnsubscribeActivityTobyID)
	require.NoError(t, err, "the opt-out is not made anew")
	assert.Equal(t, before.String(), after.String())
	superseded := testhelper.Queued[*contactevents.ConsentSuperseded](t, env, systemevent.ContactConsentSuperseded)
	assert.Empty(t, superseded)
}

// Nadia's Contact has an address somebody else gave it.
func TestAWithdrawalWaitsForTheProofOfTheAddress(t *testing.T) {
	t.Run("before it", func(t *testing.T) {
		env := testhelper.Setup(t)

		recordFactOf(t, env, fixtures.ActivityNadiaID)

		strangers := optOutsOf(t, env, fixtures.ContactActivityNadiaEmail)
		assert.Empty(t, strangers)
		contact := storedContact(t, env, fixtures.ContactActivityNadiaID)
		assert.Nil(t, contact.UserConsentAppliedAt)
	})

	t.Run("after it", func(t *testing.T) {
		env := testhelper.Setup(t)
		form := fakeJoinerResetForm(gofakeit.New(1), signinResetToken(t, env, fixtures.ActivityNadiaID))

		// test writes: the proof of the address is the operation under test
		err := env.SiteAnonymous(t).SiteAuthPasswordUpdate(t.Context(), form, siteapi.SiteAuthPasswordUpdateParams{})

		require.NoError(t, err)
		followAccountChanges(t, env)
		optOuts := optOutsOf(t, env, fixtures.ActivityNadiaEmail)
		assert.Equal(t, outOfEverything(fixtures.ContactActivityNadiaID), optOuts)
		strangers := optOutsOf(t, env, fixtures.ContactActivityNadiaEmail)
		assert.Empty(t, strangers)
	})
}

// The survivor takes the User with the answer applied from them, so no later fact applies it again.
func TestAMergeMovesTheTimeOfTheAnswerWithTheUser(t *testing.T) {
	env := testhelper.Setup(t)
	before := storedContact(t, env, fixtures.ContactActivityRheaID)

	mergedInto(t, env, fixtures.ActivityDestinationID, fixtures.ContactActivityCrmHeldID, fixtures.ContactActivityRheaID, fixtures.ActivityDestinationOwnerID)

	merged := userContact(t, env, fixtures.ActivityDestinationID, fixtures.ActivityRheaID)
	assert.Equal(t, int64(fixtures.ContactActivityCrmHeldID), merged.ID)
	assert.Equal(t, before.UserConsentAppliedAt, merged.UserConsentAppliedAt)
}

// A Member gave Rolf's Contact the subject id of Quinn.
func TestAFactOfAUserLeavesTheContactThatRefersToAnotherUser(t *testing.T) {
	env := testhelper.Setup(t)
	before := storedContact(t, env, fixtures.ContactActivityRolfID)

	recordFactOf(t, env, fixtures.ActivityQuinnID)

	quinns := userContact(t, env, fixtures.ActivityDestinationID, fixtures.ActivityQuinnID)
	assert.NotEqual(t, int64(fixtures.ContactActivityRolfID), quinns.ID)
	assert.Nil(t, quinns.SubjectID)
	requireVerifiedAddress(t, quinns, fixtures.ActivityQuinnEmail)
	after := storedContact(t, env, fixtures.ContactActivityRolfID)
	assert.Equal(t, before.String(), after.String())

	recordFactOf(t, env, fixtures.ActivityQuinnID)

	again := userContact(t, env, fixtures.ActivityDestinationID, fixtures.ActivityQuinnID)
	assert.Equal(t, quinns.ID, again.ID)
}

// An Instance that verifies no address lets a User in without a proof (ADR 0030).
func TestASignUpOnAnInstanceThatVerifiesNoAddressGivesAContactWithoutAnEmail(t *testing.T) {
	env := gateOff(t)
	form := fakePeopleSignUpForm(gofakeit.New(1))

	_, err := env.SiteAnonymous(t).SiteAuthSignUpsCreate(t.Context(), form)

	require.NoError(t, err)
	usr := userByEmail(t, env, string(form.Email))
	recordFactOf(t, env, usr.ID)
	contact := userContact(t, env, fixtures.ActivityDestinationID, usr.ID)
	assert.Nil(t, contact.Email)
	assert.Equal(t, new(string(form.Name)), contact.FirstName)
}
