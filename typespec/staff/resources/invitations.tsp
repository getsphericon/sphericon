using TypeSpec.Http;

namespace Sphericon;

/** Delivery state for the current invitation link. */
enum StaffInvitationDeliveryState {
  copy,
  queued,
  sent,
  failed,
}

/** A pending Staff invitation, including invitations that expired before activation. */
model StaffInvitationResource {
  id: EntityId;
  email: EmailAddress;
  permissions: StaffPermission[];
  expiresAt: Timestamp;
  deliveryState: StaffInvitationDeliveryState;
}

model StaffInvitationList {
  items: StaffInvitationResource[];
}

/** An email address and the initial Staff permissions to grant after activation. */
model StaffInvitationInput {
  email: EmailAddress;
  permissions: StaffPermission[];
}

/** How the invitation link reaches its intended recipient. */
enum StaffInvitationDelivery {
  copy,
  email,
}

model StaffInvitationIssued {
  invitation: StaffInvitationResource;
  delivery: StaffInvitationDelivery;

  /** Available only in this response when Staff must deliver the link directly. */
  @secret
  activationUrl?: string;
}

model StaffInvitationLinkInput {
  @secret
  token: string;
}

model StaffInvitationRecipient {
  email: EmailAddress;
}

model StaffActivationStartInput {
  @secret
  token: string;

  @secret
  password: string;
}

model StaffActivationStartResult {
  @secret
  challenge: string;

  enrolment: StaffEnrolment;
}

model StaffActivationConfirmInput {
  @secret
  challenge: string;

  /** A current TOTP code from the authenticator app being enrolled */
  @minLength(1)
  @secret
  code: string;
}

// The Staff surface has no resource model with a `@key`: its nouns are hand-written (ADR 0330).  The routes of its operations extend it.
@route("/invitations")
@tag("Staff Invitations")
namespace StaffInvitations {
  /** List pending invitations without their activation links. */
  @get
  @requiresStaffPermissions(#[StaffPermission.staffInvitationsRead])
  op list(): StaffInvitationList | Problem;

  /** Invite a Staff member. An active invitation for this address must be reissued or canceled. */
  @post
  @requiresStaffPermissions(#[StaffPermission.staffInvitationsCreate])
  op create(@body body: StaffInvitationInput):
    | {
        @statusCode statusCode: 201;
        @body body: StaffInvitationIssued;
      }
    | Problem;

  /** Invalidate an invitation and any activation in progress. */
  @delete
  @route("/{invitationId}")
  @requiresStaffPermissions(#[StaffPermission.staffInvitationsCancel])
  op cancel(@path invitationId: EntityId): NoContentResponse | Problem;

  /** Replace an unconsumed invitation's link, keeping the address and initial permissions. */
  @post
  @route("/{invitationId}/reissue")
  @requiresStaffPermissions(#[StaffPermission.staffInvitationsCreate])
  op reissue(@path invitationId: EntityId): StaffInvitationIssued | Problem;
}

// The paths are hand-written: a lookup and a confirmation are nouns of their own, and an
// activation is created (ADR 0330).
@tag("StaffMember Auth")
namespace StaffActivation {
  /** Identify the fixed recipient of a valid invitation link. */
  @post
  // The Staff surface has no resource model with a `@key`: its nouns are hand-written (ADR 0330).
  @effect("read")
  @route("/activation-lookups")
  @useAuth(NoAuth)
  @rateLimited("login")
  op lookupCreate(@body body: StaffInvitationLinkInput):
    | StaffInvitationRecipient
    | Problem;

  /** Choose a password and receive the authenticator key to confirm. */
  @post
  // The Staff surface has no resource model with a `@key`: its nouns are hand-written (ADR 0330).
  @route("/activations")
  @useAuth(NoAuth)
  @rateLimited("login")
  op create(@body body: StaffActivationStartInput):
    | StaffActivationStartResult
    | Problem;

  /** Confirm a current authenticator code and start a Staff session. */
  @post
  // The Staff surface has no resource model with a `@key`: its nouns are hand-written (ADR 0330).
  @route("/activation-confirmations")
  @useAuth(NoAuth)
  @rateLimited("login")
  op confirmationCreate(@body body: StaffActivationConfirmInput):
    | {
        @statusCode statusCode: 200;
        @header("Set-Cookie") @secret setCookie: string;
        @body body: StaffResource;
      }
    | Problem;
}
