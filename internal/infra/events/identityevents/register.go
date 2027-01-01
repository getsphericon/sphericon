// Package identityevents holds the identity context's event types: the User's account and a
// Workspace's members and standing (ADR 0263).
package identityevents

import "github.com/getsphericon/sphericon/internal/infra/events"

// Register adds the identity context's event types to r (ADR 0263): the User's account and the
// Workspace's members and standing.
func Register(r *events.Registry) {
	r.Register(NameUserVerificationRequested, func() events.DomainEvent { return &LinkRequested{} })
	r.Register(NameUserPasswordResetRequested, func() events.DomainEvent { return &LinkRequested{} })
	r.Register(NameUserEmailChangeRequested, func() events.DomainEvent { return &LinkRequested{} })
	r.Register(NameUserDeletionRequested, func() events.DomainEvent { return &LinkRequested{} })
	r.Register(NameUserAddressClaimed, func() events.DomainEvent { return &AddressClaimed{} })
	r.Register(NameUserSignUpStarted, func() events.DomainEvent { return &UserSignUpStarted{} })
	r.Register(NameUserSignedUp, func() events.DomainEvent { return &UserSignedUp{} })
	r.Register(NameUserEmailConfirmed, func() events.DomainEvent { return &UserEmailConfirmed{} })
	r.Register(NameUserOptionalConsentChanged, func() events.DomainEvent { return &OptionalConsentChanged{} })
	r.Register(NameUserNameChanged, func() events.DomainEvent { return &UserNameChanged{} })
	r.Register(NameUserAddressProven, func() events.DomainEvent { return &UserAddressProven{} })
	r.Register(NameUserEmailChanged, func() events.DomainEvent { return &EmailChanged{} })
	r.Register(NameUserPasswordChanged, func() events.DomainEvent { return &PasswordChanged{} })
	r.Register(NameUserSigninConfirmationRequested, func() events.DomainEvent { return &SigninConfirmationRequested{} })
	r.Register(NameUserIdentityLinked, func() events.DomainEvent { return &IdentityLinked{} })
	r.Register(NameUserDeleted, func() events.DomainEvent { return &UserDeleted{} })
	r.Register(NameUserPasskeyAdded, func() events.DomainEvent { return &PasskeyChange{} })
	r.Register(NameUserPasskeyRemoved, func() events.DomainEvent { return &PasskeyChange{} })
	r.Register(NameUserPersonalTokenCreated, func() events.DomainEvent { return &CredentialCreated{} })
	r.Register(NameUserAgentConnectionCreated, func() events.DomainEvent { return &CredentialCreated{} })
	r.Register(NameUserSecondFactorReset, func() events.DomainEvent { return &SecondFactorReset{} })
	r.Register(NameBillingInvitationCreated, func() events.DomainEvent { return &BillingInvitationCreated{} })
	r.Register(NameOrganizationHandedOver, func() events.DomainEvent { return &OrganizationHandedOver{} })
	r.Register(NameInvitationCreated, func() events.DomainEvent { return &InvitationCreated{} })
	r.Register(NameWorkspaceSecondFactorRequired, func() events.DomainEvent { return &SecondFactorRequired{} })
	r.Register(NameWorkspaceMarketingEmailArmed, func() events.DomainEvent { return &MarketingEmailArmed{} })
	r.Register(NameMembershipSecondFactorReminderDue, func() events.DomainEvent { return &SecondFactorReminderDue{} })
	r.Register(NameWorkspaceSuspended, func() events.DomainEvent { return &WorkspaceSuspended{} })
	r.Register(NameWorkspaceAbuseWarned, func() events.DomainEvent { return &AbuseWarned{} })
	r.Register(NameJoinDomainLost, func() events.DomainEvent { return &JoinDomainLost{} })
	r.Register(NameWorkspaceCreated, func() events.DomainEvent { return &WorkspaceCreated{} })
}
