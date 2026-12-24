// Package signinjoin holds the sign-in decision of a provider callback and the domain-join decision of a
// proven address (ADR 0048, ADR 0051). It is a stateless package (ADR 0312): each decision is a pure
// function of the facts the users module gathers, which applies the result.
package signinjoin

import "github.com/getsphericon/sphericon/internal/vocabulary/signinreason"

// SigninFacts is everything the sign-in decision of a provider callback rests on, read
// before it is made (ADR 0048). The decision is a pure function of them, so every branch is
// tested on its inputs alone, and what each branch does to the database is the provider sign-in's
// (signup.ProviderSignIn.SignInWithProvider).
type SigninFacts struct {
	// KnownIdentity: a Linked identity with the provider's subject exists.
	KnownIdentity bool
	// TrustFailure is why the provider's proof of the email is not accepted ("" when it is).
	TrustFailure signinreason.Reason
	// EmailHolder is the User that already holds the provider's email, nil when none does.
	EmailHolder *EmailHolder
	// SignupItemsInEffect: the Instance asks Sign-up items at sign-up (ADR 0062).
	SignupItemsInEffect bool
	// MailboxProven: the person is shown to hold the address now: the provider is authoritative
	// for the mailbox, or a link mailed to it was followed. A provider's record that the address
	// was verified once is not that.
	MailboxProven bool
	// SignupOpen: the Instance's sign-up is open (ADR 0237), or the sign-in accepts an Invitation,
	// which never reads the switch.
	SignupOpen bool
	// JoinDomainAdmits: the address is on a verified Join domain whose Workspace has Domain join
	// on, so proving the address joins that Workspace (ADR 0051).
	JoinDomainAdmits bool
}

// EmailHolder is what the decision needs to know of the User who holds the address.
type EmailHolder struct {
	// Verified: the User's email is Verified (email_verified_at is set).
	Verified bool
	// Proven: the address was proven by a link or a provider (email_proven_at is set), not
	// merely recorded as verified because the install turned verification off.
	Proven bool
}

// SigninOutcome is what a provider callback does with the person.
type SigninOutcome int

const (
	// SigninRefuse: no session; the Reason says why.
	SigninRefuse SigninOutcome = iota
	// SigninKnown: the subject is a Linked identity of a User; sign that User in.
	SigninKnown
	// SigninLink: a trusted email matches a Verified User; link the identity to it.
	SigninLink
	// SigninTakeOver: a trusted email matches an Unverified User; the provider's proof wins.
	SigninTakeOver
	// SigninCreate: a trusted email nobody holds; create a Verified User with the identity.
	SigninCreate
	// SigninPending: a trusted email nobody holds, or held by an Unverified User, while Sign-up
	// items are in effect; keep a pending sign-up, and create the User or take it over once the
	// items are answered (ADR 0062).
	SigninPending
	// SigninConfirm: the address is one that grants something to whoever proves it (a Verified
	// User's, or a Join domain's) and the person is not shown to hold it now: a link mailed to it
	// comes first, and nothing is created, linked, joined or stamped as proven until it is
	// followed (ADR 0048).
	SigninConfirm
)

// SigninDecision is an outcome with the Reason of a refusal.
type SigninDecision struct {
	Outcome SigninOutcome
	Reason  signinreason.Reason
}

// DecideSignin is the one sign-in decision of the provider callback. A Linked identity
// signs its User in whatever the provider says of the email now (a person who changed
// the address at the provider keeps the account); a provider whose email proof is not
// accepted creates and links nothing; a trusted email held by a User links to it (Verified
// holder) or takes it over (Unverified holder); an address nobody holds creates a User while the
// Instance's sign-up is open or a Join domain admits the address, and is refused with
// signinreason.SignupClosed otherwise (ADR 0237, amending ADR 0048 and 0063). The switch
// and the Join domain weigh only on an address nobody holds: existing Users, links and take-overs
// are the same on a closed Instance. Where the person is not shown to hold the address now
// (MailboxProven), a Verified holder and a Join domain that would take the person in each ask for
// the mailed link first, whether sign-up is open or closed. While the Instance has Sign-up items, what would create a User
// or take one over is held pending instead, for the person to answer them first (ADR 0062); the
// completion decides again on the facts it then reads, with the items answered.
func DecideSignin(f SigninFacts) SigninDecision {
	switch {
	case f.KnownIdentity:
		return SigninDecision{Outcome: SigninKnown}
	case f.TrustFailure != "":
		return SigninDecision{Outcome: SigninRefuse, Reason: f.TrustFailure}
	case !f.MailboxProven && ((f.EmailHolder != nil && f.EmailHolder.Verified) || f.JoinDomainAdmits):
		return SigninDecision{Outcome: SigninConfirm}
	case f.EmailHolder != nil && f.EmailHolder.Verified:
		return SigninDecision{Outcome: SigninLink}
	case f.EmailHolder == nil && !f.SignupOpen && !f.JoinDomainAdmits:
		return SigninDecision{Outcome: SigninRefuse, Reason: signinreason.SignupClosed}
	case f.SignupItemsInEffect:
		return SigninDecision{Outcome: SigninPending}
	case f.EmailHolder != nil:
		return SigninDecision{Outcome: SigninTakeOver}
	default:
		return SigninDecision{Outcome: SigninCreate}
	}
}
