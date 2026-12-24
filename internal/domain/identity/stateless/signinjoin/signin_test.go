package signinjoin_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"pgregory.net/rapid"

	"github.com/getsphericon/sphericon/internal/domain/identity/stateless/signinjoin"
	"github.com/getsphericon/sphericon/internal/vocabulary/signinreason"
)

func TestDecideSigninAKnownIdentitySignsInWhateverElseIsTrue(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		facts := drawFacts(t)
		facts.KnownIdentity = true

		got := signinjoin.DecideSignin(facts)

		require.Equal(t, signinjoin.SigninKnown, got.Outcome)
	})
}

func TestDecideSigninAnUntrustedEmailCreatesAndLinksNothing(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		facts := drawFacts(t)
		facts.KnownIdentity = false
		facts.TrustFailure = rapid.SampledFrom([]signinreason.Reason{signinreason.EmailUnverified, signinreason.EmailNotTrusted}).Draw(t, "failure")

		got := signinjoin.DecideSignin(facts)

		require.Equal(t, signinjoin.SigninDecision{Outcome: signinjoin.SigninRefuse, Reason: facts.TrustFailure}, got)
	})
}

func TestDecideSigninATrustedEmailOfAVerifiedUserLinks(t *testing.T) {
	facts := signinjoin.SigninFacts{MailboxProven: true, EmailHolder: &signinjoin.EmailHolder{Verified: true, Proven: true}}

	got := signinjoin.DecideSignin(facts)

	assert.Equal(t, signinjoin.SigninLink, got.Outcome)
}

func TestDecideSigninATrustedEmailOfAnUnprovenVerifiedUserStillLinksAndIsTheLinkersToClear(t *testing.T) {
	facts := signinjoin.SigninFacts{MailboxProven: true, EmailHolder: &signinjoin.EmailHolder{Verified: true, Proven: false}}

	got := signinjoin.DecideSignin(facts)

	assert.Equal(t, signinjoin.SigninLink, got.Outcome)
}

func TestDecideSigninATrustedEmailOfAnUnverifiedUserTakesItOver(t *testing.T) {
	facts := signinjoin.SigninFacts{EmailHolder: &signinjoin.EmailHolder{}}

	got := signinjoin.DecideSignin(facts)

	assert.Equal(t, signinjoin.SigninTakeOver, got.Outcome)
}

// ADR 0237: on an Instance whose sign-up is open, an address nobody holds creates a User.
func TestDecideSigninAnAddressNobodyHoldsCreatesWhileSignupIsOpen(t *testing.T) {
	got := signinjoin.DecideSignin(signinjoin.SigninFacts{SignupOpen: true})

	assert.Equal(t, signinjoin.SigninDecision{Outcome: signinjoin.SigninCreate}, got)
}

// ADR 0048: a provider that does not run the mailbox links nothing to the holder of the address and
// enters no Join domain by it until a mailed link is followed, whatever else is true.
func TestDecideSigninAnUnprovenMailboxIsConfirmedByMailExactlyWhereTheAddressGrantsSomething(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		facts := drawFacts(t)
		facts.KnownIdentity = false
		facts.TrustFailure = ""

		got := signinjoin.DecideSignin(facts)

		grants := (facts.EmailHolder != nil && facts.EmailHolder.Verified) || facts.JoinDomainAdmits
		require.Equal(t, !facts.MailboxProven && grants, got.Outcome == signinjoin.SigninConfirm)
	})
}

// ADR 0237: a closed sign-up still creates the User of an address on a verified Join domain whose
// Workspace has Domain join on.
func TestDecideSigninAnAddressNobodyHoldsCreatesOnAClosedInstanceWhenAJoinDomainAdmitsIt(t *testing.T) {
	got := signinjoin.DecideSignin(signinjoin.SigninFacts{MailboxProven: true, JoinDomainAdmits: true})

	assert.Equal(t, signinjoin.SigninDecision{Outcome: signinjoin.SigninCreate}, got)
}

// ADR 0237: any other address nobody holds is refused on a closed Instance, with signup_closed.
func TestDecideSigninAnAddressNobodyHoldsIsRefusedOnAClosedInstance(t *testing.T) {
	got := signinjoin.DecideSignin(signinjoin.SigninFacts{})

	assert.Equal(t, signinjoin.SigninDecision{Outcome: signinjoin.SigninRefuse, Reason: signinreason.SignupClosed}, got)
}

// A closed sign-up holds pending, as an open one does, only what a Join domain admits.
func TestDecideSigninAClosedInstanceHoldsPendingOnlyAJoinDomainAddress(t *testing.T) {
	admitted := signinjoin.DecideSignin(signinjoin.SigninFacts{MailboxProven: true, SignupItemsInEffect: true, JoinDomainAdmits: true})
	other := signinjoin.DecideSignin(signinjoin.SigninFacts{SignupItemsInEffect: true})

	assert.Equal(t, signinjoin.SigninPending, admitted.Outcome)
	assert.Equal(t, signinjoin.SigninDecision{Outcome: signinjoin.SigninRefuse, Reason: signinreason.SignupClosed}, other)
}

// Existing Users, links and take-overs do not depend on the switch or the Join domain.
func TestDecideSigninTheSwitchAndTheJoinDomainNeverChangeWhatAnExistingUserGets(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		facts := drawFacts(t)
		facts.EmailHolder = rapid.SampledFrom([]*signinjoin.EmailHolder{{}, {Verified: true}, {Verified: true, Proven: true}}).Draw(t, "existing holder")
		facts.MailboxProven = true
		facts.SignupOpen, facts.JoinDomainAdmits = true, false
		open := signinjoin.DecideSignin(facts)
		facts.SignupOpen = false
		closed := signinjoin.DecideSignin(facts)

		require.Equal(t, open, closed)
	})
}

// A closed Instance refuses exactly the address nobody holds that no Join domain admits.
func TestDecideSigninRefusesWithSignupClosedExactlyAnAddressNobodyHoldsOutsideEveryJoinDomain(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		facts := drawFacts(t)
		facts.KnownIdentity = false
		facts.TrustFailure = ""

		got := signinjoin.DecideSignin(facts)

		closedOut := facts.EmailHolder == nil && !facts.SignupOpen && !facts.JoinDomainAdmits
		require.Equal(t, closedOut, got.Reason == signinreason.SignupClosed)
	})
}

// Only a provider whose proof of the email is not accepted is refused, and only for a subject
// that is no Linked identity.
func TestDecideSigninRefusesExactlyAnUntrustedEmailOfAnUnknownSubject(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		facts := drawFacts(t)
		facts.SignupOpen = true

		got := signinjoin.DecideSignin(facts)

		refused := !facts.KnownIdentity && facts.TrustFailure != ""
		require.Equal(t, refused, got.Outcome == signinjoin.SigninRefuse)
	})
}

func TestDecideSigninATrustedEmailOfAnUnknownSubjectCreatesOnlyWhenNobodyHoldsItAndNoItemsAreAsked(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		facts := drawFacts(t)
		facts.KnownIdentity = false
		facts.TrustFailure = ""
		facts.SignupOpen = true

		got := signinjoin.DecideSignin(facts)

		confirms := !facts.MailboxProven && facts.JoinDomainAdmits
		require.Equal(t, facts.EmailHolder == nil && !facts.SignupItemsInEffect && !confirms, got.Outcome == signinjoin.SigninCreate)
	})
}

// ADR 0062: a Sign-in provider creates no User before the Sign-up items are answered.
func TestDecideSigninAnAddressNobodyHoldsIsHeldPendingWhileSignupItemsAreInEffect(t *testing.T) {
	got := signinjoin.DecideSignin(signinjoin.SigninFacts{SignupItemsInEffect: true, SignupOpen: true})

	assert.Equal(t, signinjoin.SigninDecision{Outcome: signinjoin.SigninPending}, got)
}

// ADR 0062: taking over an Unverified User makes it a Verified User of the Instance, so the person
// answers the Sign-up items first, as a new User does.
func TestDecideSigninATakeoverIsHeldPendingWhileSignupItemsAreInEffect(t *testing.T) {
	got := signinjoin.DecideSignin(signinjoin.SigninFacts{EmailHolder: &signinjoin.EmailHolder{}, SignupItemsInEffect: true})

	assert.Equal(t, signinjoin.SigninDecision{Outcome: signinjoin.SigninPending}, got)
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

		got := signinjoin.DecideSignin(facts)

		makesAUser := lo.Contains([]signinjoin.SigninOutcome{signinjoin.SigninCreate, signinjoin.SigninTakeOver}, signinjoin.DecideSignin(without).Outcome)
		require.Equal(t, makesAUser && facts.SignupItemsInEffect, got.Outcome == signinjoin.SigninPending)
	})
}

// While the Sign-up items are in effect no provider sign-in makes a Verified User of an address on
// its own: it neither creates one nor takes one over.
func TestDecideSigninNeitherCreatesNorTakesOverWhileItemsAreInEffect(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		facts := drawFacts(t)
		facts.SignupItemsInEffect = true

		got := signinjoin.DecideSignin(facts)

		require.NotContains(t, []signinjoin.SigninOutcome{signinjoin.SigninCreate, signinjoin.SigninTakeOver}, got.Outcome)
	})
}

func drawFacts(t *rapid.T) signinjoin.SigninFacts {
	facts := signinjoin.SigninFacts{
		KnownIdentity: rapid.Bool().Draw(t, "known"),
		TrustFailure:  rapid.SampledFrom([]signinreason.Reason{"", signinreason.EmailUnverified, signinreason.EmailNotTrusted}).Draw(t, "trust"),

		MailboxProven:       rapid.Bool().Draw(t, "proven"),
		SignupItemsInEffect: rapid.Bool().Draw(t, "items"),
		SignupOpen:          rapid.Bool().Draw(t, "open"),
		JoinDomainAdmits:    rapid.Bool().Draw(t, "join"),
	}
	facts.EmailHolder = rapid.SampledFrom([]*signinjoin.EmailHolder{nil, {}, {Verified: true}, {Verified: true, Proven: true}}).Draw(t, "holder")
	return facts
}
