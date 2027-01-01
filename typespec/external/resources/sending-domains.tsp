using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;

namespace Sphericon;

/**
 * Change a Sending domain. The domain name is immutable; changing the selector moves the DKIM
 * record, so the domain becomes unverified until the new record is published. The app has no
 * such edit yet, so this body is /api's own.
 */
@example(#{ dkimSelector: "s2" })
model UpdateSendingDomainInput {
  /** New DKIM selector */
  dkimSelector?: string;

  /** New default `Reply-To`: one bare address; `null` clears it. Changing it does not unverify the domain (ADR 0257). */
  defaultReplyTo?: EmailAddress | null;
}

/** A page of the Workspace's Sending domains, ascending by id, with the exact totals (ADR 0342) */
@example(#{ items: #[ExampleSendingDomain], totalItems: 1, totalPages: 1 })
model SendingDomainPage is NumberedPage<SendingDomainResource>;

// The by-id operations are routed by hand: `SendingDomainResource` is shared with /ui, whose key is
// renamed by its own change, so `@key` cannot name `sendingDomainId` for /api alone.
@tag("Sending domains")
interface SendingDomains {
  /** List Sending domains, a page at a time */
  @summary("List Sending domains")
  @list
  @listsResource(SendingDomainResource)
  @get
  @autoRoute
  @requiresScopes(#[ApiTokenScope.sendingDomainsRead])
  list(
    ...ResourceCollectionParameters<SendingDomainResource>,
    ...NumberedQuery,
  ): RateLimited<SendingDomainPage> | ApiProblem;

  /** Create a Sending domain. The answer holds the DNS records to publish */
  @summary("Create a Sending domain")
  @createsResource(SendingDomainResource)
  @post
  @autoRoute
  @requiresScopes(#[ApiTokenScope.sendingDomainsWrite])
  @effect(Effect.create)
  create(
    ...IdempotencyKeyHeader,
    ...ResourceCollectionParameters<SendingDomainResource>,
    @body body: CreateSendingDomainInput,
  ): Created<SendingDomainResource> | ApiProblem;

  /** Read a Sending domain by its id */
  @summary("Read a Sending domain")
  @readsResource(SendingDomainResource)
  @get
  // The resource model is shared with another surface, whose key `@key` cannot rename for this one alone, so the path is hand-written.
  @route("/sending-domains/{sendingDomainId}")
  @requiresScopes(#[ApiTokenScope.sendingDomainsRead])
  get(
    /** The Sending domain ID. */
    @path sendingDomainId: EntityId,
  ): RateLimited<SendingDomainResource> | ApiProblem;

  /** Update a Sending domain by JSON Merge Patch (RFC 7396): a field the body leaves out keeps its value and `null` clears it. A deleted one is read-only and answers 404. A Sending domain has no Revision, so the update names none and the answer carries no `ETag` */
  @summary("Update a Sending domain")
  @updatesResource(SendingDomainResource)
  @patch
  // The resource model is shared with another surface, whose key `@key` cannot rename for this one alone, so the path is hand-written.
  @route("/sending-domains/{sendingDomainId}")
  @requiresScopes(#[ApiTokenScope.sendingDomainsWrite])
  @effect(Effect.change)
  update(
    /** The Sending domain ID. */
    @path sendingDomainId: EntityId,

    ...MergePatchBody<UpdateSendingDomainInput>,
  ): RateLimited<SendingDomainResource> | ApiProblem;

  /** Delete a Sending domain for good: it leaves the list and is never restored; what it sent keeps its history. Refused with 409 (`usedBy`) while a scheduled or sending Broadcast or an active Automation sends from it, or a live On-site form sends the confirmation email from it. */
  @summary("Delete a Sending domain")
  @deletesResource(SendingDomainResource)
  @delete
  // The resource model is shared with another surface, whose key `@key` cannot rename for this one alone, so the path is hand-written.
  @route("/sending-domains/{sendingDomainId}")
  @requiresScopes(#[ApiTokenScope.sendingDomainsWrite])
  @effect(Effect.remove)
  delete(
    /** The Sending domain ID. */
    @path sendingDomainId: EntityId,
  ): NoContentRateLimited | ApiProblem;

  /** Run a live DNS check now and answer once it is done: the domain as the check left it (`verified`, `lastCheckedAt`). Verification is never set by the caller, and a deleted domain is never checked again (404). */
  @summary("Verify a Sending domain")
  @post
  // The resource model is shared with another surface, whose key `@key` cannot rename for this one alone, so the path is hand-written.
  @route("/sending-domains/{sendingDomainId}/verify")
  @requiresScopes(#[ApiTokenScope.sendingDomainsWrite])
  @effect(Effect.change)
  verify(
    ...IdempotencyKeyHeader,

    /** The Sending domain ID. */
    @path sendingDomainId: EntityId,
  ): RateLimited<SendingDomainResource> | ApiProblem;
}
