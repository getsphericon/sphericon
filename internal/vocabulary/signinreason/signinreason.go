// Package signinreason names why a provider sign-in did not start a session. Its values are the
// SiteSigninError enum of the /site contract. It is in the vocabulary so that the stateless sign-in
// decision (identity/stateless/signinjoin) and the provider catalogue that trusts an email
// (identity/signinprovider) state one set.
package signinreason

// Reason is why a provider sign-in did not start a session. Its values are the
// SiteSigninError enum of the /site contract: the callback redirects to the login page
// with one as the `error` query parameter.
type Reason string

const (
	Denied              Reason = "denied"
	ProviderError       Reason = "provider_error"
	InvalidState        Reason = "invalid_state"
	ProviderUnavailable Reason = "provider_unavailable"
	EmailUnverified     Reason = "email_unverified"
	EmailNotTrusted     Reason = "email_not_trusted"
	IdentityInUse       Reason = "identity_in_use"
	// InvitationEmailMismatch: accepting an Invitation needs the provider's trusted
	// email to be the invited address. InvitationInvalid: the Invitation is not pending.
	InvitationEmailMismatch Reason = "invitation_email_mismatch"
	InvitationInvalid       Reason = "invitation_invalid"
	// SignupClosed: the Instance's sign-up is closed and the address is on no Join domain
	// that admits it (ADR 0237).
	SignupClosed Reason = "signup_closed"
	// JoinLinkInvalid: the Join link a sign-in began from admits nobody (unknown, revoked, replaced or
	// expired, or of a Workspace that admits nobody). AccessRemoved: the person is a Deactivated
	// member of its Workspace (ADR 0317, ADR 0318).
	JoinLinkInvalid Reason = "join_link_invalid"
	AccessRemoved   Reason = "access_removed"
)

// Reasons lists every Reason, for the test that keeps them equal to the contract's enum.
func Reasons() []Reason {
	return []Reason{
		Denied, ProviderError, InvalidState, ProviderUnavailable,
		EmailUnverified, EmailNotTrusted, IdentityInUse,
		InvitationEmailMismatch, InvitationInvalid, SignupClosed, JoinLinkInvalid, AccessRemoved,
	}
}
