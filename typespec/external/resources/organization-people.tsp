using TypeSpec.Http;

namespace Sphericon;

/** A Role a person can be given from the Organization: `owner` is given in the Workspace alone */
enum OrganizationGrantedRole {
  member,
  admin,
}

/** A Role in a Workspace */
enum OrganizationPersonRole {
  member,
  admin,
  owner,
}

/** A role in the Organization itself, which only the console gives and takes */
enum OrganizationPersonOrganizationRole {
  owner,
  billingMember: "billing_member",
}

/** Why an address was not invited to a Workspace */
enum OrganizationInvitationSkipReason {
  alreadyMember: "already_member",
  deactivatedMember: "deactivated_member",
}

/** A Workspace of the Organization, as a person's place names it */
@example(#{ id: "1001", name: "Acme", deletedAt: null })
model OrganizationPersonWorkspace {
  /** The Workspace id */
  id: EntityId;

  /** The Workspace's name */
  @untrusted
  name: string;

  /** When the Workspace was deleted: it stays listed until it is erased; null for a live one */
  deletedAt: Timestamp | null;
}

/** A person's Membership in one Workspace of the Organization */
@example(#{
  id: "1",
  workspace: #{ id: "1001", name: "Acme", deletedAt: null },
  role: OrganizationPersonRole.admin,
  deactivatedAt: null,
})
model OrganizationMembershipResource {
  /** The Membership id, which a Role change names */
  id: EntityId;

  workspace: OrganizationPersonWorkspace;

  /** The person's Role there */
  role: OrganizationPersonRole;

  /** When the person was deactivated there; null while they have access */
  deactivatedAt: Timestamp | null;
}

/** A pending Invitation of a person to one Workspace of the Organization */
@example(#{
  id: "1",
  workspace: #{ id: "1001", name: "Acme", deletedAt: null },
  role: OrganizationGrantedRole.member,
})
model OrganizationPersonInvitation {
  /** The Invitation id */
  id: EntityId;

  workspace: OrganizationPersonWorkspace;

  /** The Role the Invitation gives */
  role: OrganizationGrantedRole;
}

/** One person of the Organization: everything they have in it, and nothing of another. A row with no
 * `userId`, `organizationRole`, `memberships` or `invitations` is an address invited as a Billing
 * member, a role the console alone gives */
@example(#{
  email: "ann@example.com",
  name: "Ann",
  userId: "7",
  organizationRole: null,
  memberships: #[],
  invitations: #[],
})
model OrganizationPersonResource {
  /** The person's address, which tells the rows apart */
  email: EmailAddress;

  /** The person's name; null for an address that is only invited */
  @untrusted
  name: string | null;

  /** The person's User id, which a Deactivation names; null for an address that is only invited */
  userId: EntityId | null;

  /** The person's role in the Organization; null for most people */
  organizationRole: OrganizationPersonOrganizationRole | null;

  /** The Workspaces the person is in, the Deactivated Memberships among them */
  memberships: OrganizationMembershipResource[];

  /** The Workspaces the person is invited to and has not joined */
  invitations: OrganizationPersonInvitation[];
}

/** A page of the Organization's people, by name, with the exact totals (ADR 0342) */
@example(#{
  items: #[
    #{
      email: "ann@example.com",
      name: "Ann",
      userId: "7",
      organizationRole: null,
      memberships: #[],
      invitations: #[],
    }
  ],
  totalItems: 1,
  totalPages: 1,
})
model OrganizationPersonPage is NumberedPage<OrganizationPersonResource>;

/** A Workspace to invite into, and the Role there */
@example(#{ workspaceId: "1001", role: OrganizationGrantedRole.member })
model OrganizationInvitationWorkspaceInput {
  /** The Workspace id */
  workspaceId: EntityId;

  /** The Role the Invitation gives there */
  role: OrganizationGrantedRole;
}

/** Addresses to invite into several Workspaces of the Organization at once */
@example(#{
  emails: #["ann@example.com"],
  workspaces: #[#{ workspaceId: "1001", role: OrganizationGrantedRole.member }],
})
model CreateOrganizationInvitationsInput {
  /** The addresses to invite */
  @minItems(1)
  @maxItems(500)
  emails: EmailAddress[];

  /** The Workspaces, with a Role in each. A Workspace named twice counts once */
  @minItems(1)
  @maxItems(100)
  workspaces: OrganizationInvitationWorkspaceInput[];
}

/** An Invitation created or renewed. Its link goes to the invited address alone */
@example(#{
  id: "1",
  email: "ann@example.com",
  expiresAt: "2026-02-08T08:00:00Z",
})
model OrganizationInvitationResource {
  /** The Invitation id */
  id: EntityId;

  /** The invited address */
  email: EmailAddress;

  /** When it stops working: in 7 days, or earlier when the token that sent it expires earlier */
  expiresAt: Timestamp;
}

/** A Workspace an address was not invited to, and why */
@example(#{
  email: "ann@example.com",
  workspaceId: "1001",
  workspaceName: "Acme",
  reason: OrganizationInvitationSkipReason.alreadyMember,
})
model OrganizationSkippedInvitation {
  /** The address, normalized */
  email: EmailAddress;

  /** The Workspace id */
  workspaceId: EntityId;

  /** The Workspace's name */
  @untrusted
  workspaceName: string;

  reason: OrganizationInvitationSkipReason;
}

/** What an invite came to: one Invitation for each address invited somewhere, and each Workspace an
 * address was skipped for */
@example(#{
  invitations: #[
    #{ id: "1", email: "ann@example.com", expiresAt: "2026-02-08T08:00:00Z" }
  ],
  skipped: #[],
})
model CreatedOrganizationInvitations {
  invitations: OrganizationInvitationResource[];
  skipped: OrganizationSkippedInvitation[];
}

/** The body of a Role change */
@example(#{ role: OrganizationGrantedRole.admin })
model UpdateOrganizationMembershipInput {
  /** The new Role */
  role: OrganizationGrantedRole;
}

@route("/organizations/{organizationId}")
@tag("Organization People")
namespace OrganizationPeople {
  /** List the people of the Organization: everyone with a Membership or a pending Invitation in one of
   * its Workspaces, or a role in it, and every address invited as a Billing member, by name, a page at
   * a time */
  @summary("List the Organization's people")
  @list
  @get
  @route("/people")
  @requiresOrganizationScopes(#[OrganizationTokenScope.peopleRead])
  op list(
    /** The id of the Organization the token belongs to */
    @path organizationId: EntityId,

    ...NumberedQuery,
  ): RateLimited<OrganizationPersonPage> | ApiProblem;

  /** Invite addresses into several Workspaces: each gets one email and one link that admits to all
   * of them. A Workspace the address is already a member of is skipped and named. The Invitations
   * work while this token does. 404 for a Workspace that is not the Organization's; 409 for one that
   * is suspended or deleted, and past the daily limit of invited addresses, which counts an address
   * once however many Workspaces it names. When the answer of a request with an `Idempotency-Key`
   * was lost on the server, a repeat answers what that request invited and sends no email */
  @summary("Invite people")
  @post
  @route("/invitations")
  @requiresOrganizationScopes(#[OrganizationTokenScope.peopleWrite])
  @effect(Effect.create)
  op invite(
    ...IdempotencyKeyHeader,

    /** The id of the Organization the token belongs to */
    @path organizationId: EntityId,

    @body body: CreateOrganizationInvitationsInput,
  ):
    | {
        @statusCode statusCode: 201;
        ...ApiResponseHeaders;
        ...IdempotentReplayHeader;
        @body body: CreatedOrganizationInvitations;
      }
    | ApiProblem;

  /** Change a person's Role in one Workspace between `member` and `admin`. An Owner's Role is not
   * changed here (409), nor a Deactivated member's. Recorded in the Workspace's Audit log */
  @summary("Change a person's Role")
  @patch(#{ implicitOptionality: false })
  @route("/workspaces/{workspaceId}/memberships/{membershipId}")
  @requiresOrganizationScopes(#[OrganizationTokenScope.peopleWrite])
  @effect(Effect.change)
  op changeRole(
    /** The id of the Organization the token belongs to */
    @path organizationId: EntityId,

    /** The id of the Workspace */
    @path workspaceId: EntityId,

    /** The id of the Membership */
    @path membershipId: EntityId,

    ...MergePatchBody<UpdateOrganizationMembershipInput>,
  ): RateLimited<OrganizationMembershipResource> | ApiProblem;

  /** Deactivate the person everywhere (ADR 0411): in every Workspace of the Organization that is not
   * erased, all or nothing, and end their pending Invitations. 404 for a User who is not among the
   * Organization's people; 409 for an Organization Owner and for the only Owner of a Workspace,
   * with the Workspaces named. Their Billing member role ends too, and a pending Invitation to it */
  @summary("Deactivate a person everywhere")
  @post
  @route("/people/{userId}/deactivate")
  @requiresOrganizationScopes(#[OrganizationTokenScope.peopleWrite])
  @effect(Effect.remove)
  op deactivate(
    ...IdempotencyKeyHeader,

    /** The id of the Organization the token belongs to */
    @path organizationId: EntityId,

    /** The User id of the person */
    @path userId: EntityId,
  ): NoContentRateLimited | ApiProblem;
}
