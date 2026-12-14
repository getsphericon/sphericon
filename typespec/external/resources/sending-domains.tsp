using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;
using TypeSpec.OpenAPI;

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

/** A page of the Workspace's Sending domains. Newest first with the id as the tiebreaker (ADR 0222); it counts no total: follow `nextCursor` until it is null. */
@example(#{ items: #[ExampleSendingDomain], nextCursor: null })
model SendingDomainList is CursorPage<SendingDomainResource>;

@tag("Sending domains")
interface SendingDomains {
  /** List resources with pagination */
  @list
  @listsResource(SendingDomainResource)
  @get
  @autoRoute
  @requiresScopes(#[ApiTokenScope.sendingDomainsRead])
  list(...ResourceCollectionParameters<SendingDomainResource>, ...CursorQuery):
    | RateLimited<SendingDomainList>
    | ApiProblem;

  /** Create a resource */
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

  /** Get a resource by ID */
  @readsResource(SendingDomainResource)
  @get
  @autoRoute
  @requiresScopes(#[ApiTokenScope.sendingDomainsRead])
  get(...ResourceParameters<SendingDomainResource>):
    | RateLimited<SendingDomainResource>
    | ApiProblem;

  /** Update a Sending domain by JSON Merge Patch (RFC 7396): a field the body leaves out keeps its value and `null` clears it. A deleted one is read-only and answers 404. A Sending domain has no Revision, so the update names none and the answer carries no `ETag` */
  @updatesResource(SendingDomainResource)
  @patch
  @autoRoute
  @requiresScopes(#[ApiTokenScope.sendingDomainsWrite])
  @effect(Effect.change)
  update(
    ...ResourceParameters<SendingDomainResource>,
    ...MergePatchBody<UpdateSendingDomainInput>,
  ): RateLimited<SendingDomainResource> | ApiProblem;

  /** Delete a Sending domain for good: it leaves the list and is never restored; what it sent keeps its history. Refused with 409 (`usedBy`) while a scheduled or sending Broadcast or an active Automation sends from it. */
  @deletesResource(SendingDomainResource)
  @delete
  @autoRoute
  @requiresScopes(#[ApiTokenScope.sendingDomainsWrite])
  @effect(Effect.remove)
  delete(...ResourceParameters<SendingDomainResource>):
    | NoContentRateLimited
    | ApiProblem;

  /** Run a live DNS check now and answer once it is done: the domain as the check left it (`verified`, `lastCheckedAt`). Verification is never set by the caller, and a deleted domain is never checked again (404). */
  @action("verify")
  @autoRoute
  @requiresScopes(#[ApiTokenScope.sendingDomainsWrite])
  @effect(Effect.change)
  verify(
    ...IdempotencyKeyHeader,
    ...ResourceParameters<SendingDomainResource>,
  ): RateLimited<SendingDomainResource> | ApiProblem;
}
