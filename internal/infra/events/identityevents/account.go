package identityevents

import "time"

// The events of a User's account. They belong to the Instance, not to a Workspace: a Sign-up, a
// password reset or a Passkey is the User's, whatever Workspaces they hold. None is Projected,
// so none has an Event row or reaches a Webhook endpoint; the consumers that ask for them (the
// Notices) read them from their jobs.
const (
	NameUserEmailChanged    = "user.email_changed"
	NameUserPasswordChanged = "user.password_changed"
	// NameUserPersonalTokenCreated and NameUserAgentConnectionCreated: a credential that acts as the
	// User is made (CredentialCreated).
	NameUserPersonalTokenCreated   = "user.personal_token_created"
	NameUserAgentConnectionCreated = "user.agent_connection_created"
	// NameUserVerificationRequested: the verification link of an Unverified User is asked for, by
	// a Sign-up or by a request to send it again (ADR 0030).
	NameUserVerificationRequested = "user.verification_requested"
	// NameUserPasswordResetRequested: a password reset link is asked for (forgot-password).
	NameUserPasswordResetRequested = "user.password_reset_requested"
	// NameUserEmailChangeRequested: a change of the login address is asked for; the link goes to
	// the new address.
	NameUserEmailChangeRequested = "user.email_change_requested"
	// NameUserDeletionRequested: the one-time deletion link of a User with no password is asked
	// for (ADR 0050).
	NameUserDeletionRequested = "user.deletion_requested"
	// NameUserAddressClaimed: a Sign-up or an email change asked for an address a Verified User
	// holds (ADR 0031).
	NameUserAddressClaimed = "user.address_claimed"
	// NameUserSignUpStarted: a Sign-up created an Unverified User.
	NameUserSignUpStarted = "user.signup_started"
	// NameUserSignedUp: a Sign-up completed: the User is Verified.
	NameUserSignedUp = "user.signed_up"
	// NameUserEmailConfirmed: the User proved their address, by a Sign-up link or a Sign-in
	// provider's proof.
	NameUserEmailConfirmed = "user.email_confirmed"
	// NameUserOptionalConsentChanged: the User gave or withdrew an optional consent.
	NameUserOptionalConsentChanged = "user.optional_consent_changed"
	// NameUserNameChanged: a Verified User changed the name of their account.
	NameUserNameChanged = "user.name_changed"
	// NameUserAddressProven: the address of an account that stood already was proved to be the
	// User's, with no Sign-up to complete and no change of it to confirm.
	NameUserAddressProven = "user.address_proven"
	// NameUserIdentityLinked: a Sign-in provider was linked to the account, at a sign-in or by the
	// User (ADR 0048, ADR 0176).
	NameUserIdentityLinked = "user.identity_linked"
	// NameUserSigninConfirmationRequested: a Sign-in provider's sign-in waits for the link mailed to
	// the address (ADR 0048).
	NameUserSigninConfirmationRequested = "user.signin_confirmation_requested"
	// NameUserDeleted: a User was deleted (ADR 0050).
	NameUserDeleted = "user.deleted"
	// NameUserPasskeyAdded and NameUserPasskeyRemoved: a Passkey of the User was added or removed
	// (ADR 0052).
	NameUserPasskeyAdded   = "user.passkey_added"
	NameUserPasskeyRemoved = "user.passkey_removed"
	// NameUserSecondFactorReset: the Second factor, Recovery codes and Passkeys of the User were
	// cleared by a Second factor reset, of an Owner or Admin or of a Staff member (ADR 0177).
	NameUserSecondFactorReset = "user.second_factor_reset"
	// NameBillingInvitationCreated: an Invitation to be a Billing member of an Organization was made
	// or renewed. It admits to no Workspace, so it is the Instance's.
	NameBillingInvitationCreated = "invitation.billing_created"
	// NameOrganizationHandedOver: an Organization Owner handed their Organization over to a User
	// (ADR 0411).
	NameOrganizationHandedOver = "organization.handed_over"
)

// OrganizationHandedOver is an Organization handed over to the User UserID by the Organization
// Owner named From (ADR 0411): the User is an Organization Owner of it now and is told.
type OrganizationHandedOver struct {
	OrganizationID int64  `json:"organizationId"`
	UserID         int64  `json:"userId"`
	From           string `json:"from"`
}

func (*OrganizationHandedOver) EventName() string { return NameOrganizationHandedOver }
func (*OrganizationHandedOver) EventVersion() int { return 1 }

// LinkRequested is a request for a one-time link to the address Email: a verification, a
// password reset, an email change (to the new address) or a User deletion, by Action. A request
// that must not reveal whether the address holds a User, or whether its mail budget is spent,
// publishes it all the same, with Deliver false: the request does the same work either way, and
// only a delivered one is mailed. UserID is the User the link is for, 0 when the address holds
// none. The link is minted when it is mailed, bound to the User as they are then, so the event
// carries no token.
type LinkRequested struct {
	Action string `json:"action"`
	UserID int64  `json:"userId,omitempty"`
	Email  string `json:"email"`
	// SessionEpoch is the generation at which a verification request was made or the
	// password authorized an email change.
	SessionEpoch int64 `json:"sessionEpoch,omitempty"`
	Deliver      bool  `json:"deliver"`
}

func (e *LinkRequested) EventName() string { return e.Action }
func (*LinkRequested) EventVersion() int   { return 1 }

// AddressClaimed is a Sign-up or an email change that asked for the address Email, which a
// Verified User holds. Like LinkRequested, it is published whether or not the address's mail
// budget allows a mail, and Deliver says which.
type AddressClaimed struct {
	Email   string `json:"email"`
	Deliver bool   `json:"deliver"`
}

func (*AddressClaimed) EventName() string { return NameUserAddressClaimed }
func (*AddressClaimed) EventVersion() int { return 1 }

// UserSignUpStarted is a Sign-up creating the Unverified User UserID at OccurredAt. It is published
// in the transaction that creates the User, so the fact is never lost with a mail request.
type UserSignUpStarted struct {
	UserID     int64     `json:"userId"`
	OccurredAt time.Time `json:"occurredAt"`
}

func (*UserSignUpStarted) EventName() string { return NameUserSignUpStarted }
func (*UserSignUpStarted) EventVersion() int { return 1 }

// UserSignedUp is a completed Sign-up: the User at Email is Verified.
type UserSignedUp struct {
	UserID int64  `json:"userId"`
	Email  string `json:"email"`
	Name   string `json:"name"`
}

func (*UserSignedUp) EventName() string { return NameUserSignedUp }
func (*UserSignedUp) EventVersion() int { return 1 }

// IdentityLinked is the Sign-in provider Provider (its registry name) linked to the account of the
// User at Email, at a sign-in or by the User; IdentityID is the linked identity, which the "this
// was not me" link undoes.
type IdentityLinked struct {
	UserID     int64  `json:"userId"`
	Email      string `json:"email"`
	Provider   string `json:"provider"`
	IdentityID int64  `json:"identityId"`
}

func (*IdentityLinked) EventName() string { return NameUserIdentityLinked }
func (*IdentityLinked) EventVersion() int { return 1 }

// SigninConfirmationRequested is the pending sign-up PendingSignupID waiting for its mailed link.
// The address and the link are read and minted when it is mailed, so the event carries neither.
type SigninConfirmationRequested struct {
	PendingSignupID int64 `json:"pendingSignupId"`
}

func (*SigninConfirmationRequested) EventName() string { return NameUserSigninConfirmationRequested }
func (*SigninConfirmationRequested) EventVersion() int { return 1 }

// UserDeleted is the deletion of the User who held the address Email.
type UserDeleted struct {
	UserID int64  `json:"userId"`
	Email  string `json:"email"`
}

func (*UserDeleted) EventName() string { return NameUserDeleted }
func (*UserDeleted) EventVersion() int { return 1 }

// PasskeyChange is a Passkey named Name added to or removed from the account of the User at
// Email, by Action.
type PasskeyChange struct {
	Action string `json:"action"`
	UserID int64  `json:"userId"`
	Email  string `json:"email"`
	Name   string `json:"name"`
}

func (e *PasskeyChange) EventName() string { return e.Action }
func (*PasskeyChange) EventVersion() int   { return 1 }

// CredentialCreated is a Personal token or an Agent connection named Name made at CreatedAt, by
// Action, in the Workspace for the User at Email, or, for an agent connected to an Organization, in
// the Organization (ADR 0412): one of WorkspaceID and OrganizationID is set.
type CredentialCreated struct {
	Action      string `json:"action"`
	UserID      int64  `json:"userId"`
	Email       string `json:"email"`
	Name        string `json:"name"`
	WorkspaceID int64  `json:"workspaceId"`
	// OrganizationID is the Organization of an agent connection made to one, 0 otherwise.
	OrganizationID int64     `json:"organizationId,omitempty"`
	CreatedAt      time.Time `json:"createdAt"`
}

func (e *CredentialCreated) EventName() string { return e.Action }
func (*CredentialCreated) EventVersion() int   { return 1 }

// SecondFactorReset is a Second factor reset of the User at Email: their Second factor, Recovery
// codes and Passkeys are gone and every session of theirs ended (ADR 0177).
type SecondFactorReset struct {
	UserID int64  `json:"userId"`
	Email  string `json:"email"`
}

func (*SecondFactorReset) EventName() string { return NameUserSecondFactorReset }
func (*SecondFactorReset) EventVersion() int { return 1 }

// PasswordChanged records a password change through the profile or by a reset link.
type PasswordChanged struct {
	UserID int64  `json:"userId"`
	Email  string `json:"email"`
}

func (*PasswordChanged) EventName() string { return NameUserPasswordChanged }
func (*PasswordChanged) EventVersion() int { return 1 }

// EmailChanged names the previous mailbox and the confirmed replacement. A recovery id
// is present only when the previous mailbox had proven ownership.
type EmailChanged struct {
	UserID     int64  `json:"userId"`
	Email      string `json:"email"`
	NewEmail   string `json:"newEmail"`
	RecoveryID int64  `json:"recoveryId,omitempty"`
}

func (*EmailChanged) EventName() string { return NameUserEmailChanged }
func (*EmailChanged) EventVersion() int { return 1 }

// UserEmailConfirmed is the User UserID proving their address at OccurredAt, whichever way: the
// Sign-up link, a reset link or a Sign-in provider. Unlike UserSignedUp it welcomes no one.
type UserEmailConfirmed struct {
	UserID     int64     `json:"userId"`
	OccurredAt time.Time `json:"occurredAt"`
}

func (*UserEmailConfirmed) EventName() string { return NameUserEmailConfirmed }
func (*UserEmailConfirmed) EventVersion() int { return 1 }

// OptionalConsentChanged is the User UserID giving or withdrawing an optional consent in account
// settings (ADR 0062). It carries no answer: a consumer reads the current one.
type OptionalConsentChanged struct {
	UserID int64 `json:"userId"`
}

func (*OptionalConsentChanged) EventName() string { return NameUserOptionalConsentChanged }
func (*OptionalConsentChanged) EventVersion() int { return 1 }

// UserNameChanged is the User UserID changing the name of their account.
type UserNameChanged struct {
	UserID int64 `json:"userId"`
}

func (*UserNameChanged) EventName() string { return NameUserNameChanged }
func (*UserNameChanged) EventVersion() int { return 1 }

// UserAddressProven is the address of the User UserID proved to be theirs after the account stood:
// the first proof by a reset link or a Sign-in provider of a User who was let in without one (ADR
// 0158), or a former address restored by the link its mailbox received. Unlike UserEmailConfirmed
// it completes no Sign-up.
type UserAddressProven struct {
	UserID int64 `json:"userId"`
}

func (*UserAddressProven) EventName() string { return NameUserAddressProven }
func (*UserAddressProven) EventVersion() int { return 1 }

// BillingInvitationCreated is an Invitation of Email to be a Billing member by the User InvitedBy,
// with the one-time Token of its link: the token is stored hashed, so the event is the one place it
// is kept until it is mailed.
type BillingInvitationCreated struct {
	InvitationID int64  `json:"invitationId"`
	Email        string `json:"email"`
	Token        string `json:"token"`
	InvitedBy    int64  `json:"invitedBy"`
}

func (*BillingInvitationCreated) EventName() string { return NameBillingInvitationCreated }
func (*BillingInvitationCreated) EventVersion() int { return 1 }
