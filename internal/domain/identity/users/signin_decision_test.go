package users_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"pgregory.net/rapid"

	"github.com/getsphericon/sphericon/internal/domain/identity/signinprovider"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
)

func TestDecideSigninAKnownIdentitySignsInWhateverElseIsTrue(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		facts := drawFacts(t)
		facts.KnownIdentity = true

		got := users.DecideSignin(facts)

		require.Equal(t, users.SigninKnown, got.Outcome)
	})
}

func TestDecideSigninAnUntrustedEmailCreatesAndLinksNothing(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		facts := drawFacts(t)
		facts.KnownIdentity = false
		facts.TrustFailure = rapid.SampledFrom([]signinprovider.Reason{signinprovider.ReasonEmailUnverified, signinprovider.ReasonEmailNotTrusted}).Draw(t, "failure")

		got := users.DecideSignin(facts)

		require.Equal(t, users.SigninDecision{Outcome: users.SigninRefuse, Reason: facts.TrustFailure}, got)
	})
}

func TestDecideSigninATrustedEmailOfAVerifiedUserLinks(t *testing.T) {
	facts := users.SigninFacts{EmailHolder: &users.EmailHolder{Verified: true, Proven: true}}

	got := users.DecideSignin(facts)

	assert.Equal(t, users.SigninLink, got.Outcome)
}

func TestDecideSigninATrustedEmailOfAnUnprovenVerifiedUserStillLinksAndIsTheLinkersToClear(t *testing.T) {
	facts := users.SigninFacts{EmailHolder: &users.EmailHolder{Verified: true, Proven: false}}

	got := users.DecideSignin(facts)

	assert.Equal(t, users.SigninLink, got.Outcome)
}

func TestDecideSigninATrustedEmailOfAnUnverifiedUserTakesItOver(t *testing.T) {
	facts := users.SigninFacts{EmailHolder: &users.EmailHolder{}}

	got := users.DecideSignin(facts)

	assert.Equal(t, users.SigninTakeOver, got.Outcome)
}

// ADR 0237: on an Instance whose sign-up is open, an address nobody holds creates a User.
func TestDecideSigninAnAddressNobodyHoldsCreatesWhileSignupIsOpen(t *testing.T) {
	got := users.DecideSignin(users.SigninFacts{SignupOpen: true})

	assert.Equal(t, users.SigninDecision{Outcome: users.SigninCreate}, got)
}

// ADR 0237: a closed sign-up still creates the User of an address on a verified Join domain whose
// Workspace has Domain join on.
func TestDecideSigninAnAddressNobodyHoldsCreatesOnAClosedInstanceWhenAJoinDomainAdmitsIt(t *testing.T) {
	got := users.DecideSignin(users.SigninFacts{JoinDomainAdmits: true})

	assert.Equal(t, users.SigninDecision{Outcome: users.SigninCreate}, got)
}

// ADR 0237: any other address nobody holds is refused on a closed Instance, with signup_closed.
func TestDecideSigninAnAddressNobodyHoldsIsRefusedOnAClosedInstance(t *testing.T) {
	got := users.DecideSignin(users.SigninFacts{})

	assert.Equal(t, users.SigninDecision{Outcome: users.SigninRefuse, Reason: signinprovider.ReasonSignupClosed}, got)
}

// A closed sign-up holds pending, as an open one does, only what a Join domain admits.
func TestDecideSigninAClosedInstanceHoldsPendingOnlyAJoinDomainAddress(t *testing.T) {
	admitted := users.DecideSignin(users.SigninFacts{SignupItemsInEffect: true, JoinDomainAdmits: true})
	other := users.DecideSignin(users.SigninFacts{SignupItemsInEffect: true})

	assert.Equal(t, users.SigninPending, admitted.Outcome)
	assert.Equal(t, users.SigninDecision{Outcome: users.SigninRefuse, Reason: signinprovider.ReasonSignupClosed}, other)
}

// Existing Users, links and take-overs do not depend on the switch or the Join domain.
func TestDecideSigninTheSwitchAndTheJoinDomainNeverChangeWhatAnExistingUserGets(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		facts := drawFacts(t)
		facts.EmailHolder = rapid.SampledFrom([]*users.EmailHolder{{}, {Verified: true}, {Verified: true, Proven: true}}).Draw(t, "existing holder")
		facts.SignupOpen, facts.JoinDomainAdmits = true, false
		open := users.DecideSignin(facts)
		facts.SignupOpen = false
		closed := users.DecideSignin(facts)

		require.Equal(t, open, closed)
	})
}

// A closed Instance refuses exactly the address nobody holds that no Join domain admits.
func TestDecideSigninRefusesWithSignupClosedExactlyAnAddressNobodyHoldsOutsideEveryJoinDomain(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		facts := drawFacts(t)
		facts.KnownIdentity = false
		facts.TrustFailure = ""

		got := users.DecideSignin(facts)

		closedOut := facts.EmailHolder == nil && !facts.SignupOpen && !facts.JoinDomainAdmits
		require.Equal(t, closedOut, got.Reason == signinprovider.ReasonSignupClosed)
	})
}

// Only a provider whose proof of the email is not accepted is refused, and only for a subject
// that is no Linked identity.
func TestDecideSigninRefusesExactlyAnUntrustedEmailOfAnUnknownSubject(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		facts := drawFacts(t)
		facts.SignupOpen = true

		got := users.DecideSignin(facts)

		refused := !facts.KnownIdentity && facts.TrustFailure != ""
		require.Equal(t, refused, got.Outcome == users.SigninRefuse)
	})
}

func TestDecideSigninATrustedEmailOfAnUnknownSubjectCreatesOnlyWhenNobodyHoldsItAndNoItemsAreAsked(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		facts := drawFacts(t)
		facts.KnownIdentity = false
		facts.TrustFailure = ""
		facts.SignupOpen = true

		got := users.DecideSignin(facts)

		require.Equal(t, facts.EmailHolder == nil && !facts.SignupItemsInEffect, got.Outcome == users.SigninCreate)
	})
}

// ADR 0062: a Sign-in provider creates no User before the Sign-up items are answered.
func TestDecideSigninAnAddressNobodyHoldsIsHeldPendingWhileSignupItemsAreInEffect(t *testing.T) {
	got := users.DecideSignin(users.SigninFacts{SignupItemsInEffect: true, SignupOpen: true})

	assert.Equal(t, users.SigninDecision{Outcome: users.SigninPending}, got)
}

// ADR 0062: taking over an Unverified User makes it a Verified User of the Instance, so the person
// answers the Sign-up items first, as a new User does.
func TestDecideSigninATakeoverIsHeldPendingWhileSignupItemsAreInEffect(t *testing.T) {
	got := users.DecideSignin(users.SigninFacts{EmailHolder: &users.EmailHolder{}, SignupItemsInEffect: true})

	assert.Equal(t, users.SigninDecision{Outcome: users.SigninPending}, got)
}

// A sign-up is held pending exactly where it would create a User or take an Unverified one over:
// the items never stop a Linked identity or a link, and never turn a refusal into a pending
// sign-up.
func TestDecideSigninHoldsPendingExactlyWhatWouldBeCreatedOrTakenOverWhileItemsAreInEffect(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		facts := drawFacts(t)
		facts.SignupOpen = true
		without := facts
		without.SignupItemsInEffect = false

		got := users.DecideSignin(facts)

		makesAUser := lo.Contains([]users.SigninOutcome{users.SigninCreate, users.SigninTakeOver}, users.DecideSignin(without).Outcome)
		require.Equal(t, makesAUser && facts.SignupItemsInEffect, got.Outcome == users.SigninPending)
	})
}

// While the Sign-up items are in effect no provider sign-in makes a Verified User of an address on
// its own: it neither creates one nor takes one over.
func TestDecideSigninNeitherCreatesNorTakesOverWhileItemsAreInEffect(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		facts := drawFacts(t)
		facts.SignupItemsInEffect = true

		got := users.DecideSignin(facts)

		require.NotContains(t, []users.SigninOutcome{users.SigninCreate, users.SigninTakeOver}, got.Outcome)
	})
}

func drawFacts(t *rapid.T) users.SigninFacts {
	facts := users.SigninFacts{
		KnownIdentity: rapid.Bool().Draw(t, "known"),
		TrustFailure:  rapid.SampledFrom([]signinprovider.Reason{"", signinprovider.ReasonEmailUnverified, signinprovider.ReasonEmailNotTrusted}).Draw(t, "trust"),

		SignupItemsInEffect: rapid.Bool().Draw(t, "items"),
		SignupOpen:          rapid.Bool().Draw(t, "open"),
		JoinDomainAdmits:    rapid.Bool().Draw(t, "join"),
	}
	facts.EmailHolder = rapid.SampledFrom([]*users.EmailHolder{nil, {}, {Verified: true}, {Verified: true, Proven: true}}).Draw(t, "holder")
	return facts
}
