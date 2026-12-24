using TypeSpec.Http;

namespace Sphericon;

/** The Workspace's Tracking domains by role: a bounded set (a current one, a replacement and the few it retired), so every one is in one response, with no cursor and no total. */
@example(#{ items: #[ExampleTrackingDomain] })
model TrackingDomainList is BoundedList<TrackingDomainResource>;

// The resource model is shared with another surface, whose key `@key` cannot rename for this one alone, so the path is hand-written.  The routes of its operations extend it.
@route("/tracking-domains")
@tag("Tracking domains")
namespace TrackingDomains {
  /** List the Workspace's Tracking domains: the current one, the replacement, then the retired ones, every one in one response (ADR 0222). Empty while the Instance offers none. */
  @summary("List Tracking domains")
  @get
  @requiresScopes(#[ApiTokenScope.trackingDomainsRead])
  op list(): RateLimited<TrackingDomainList> | ApiProblem;

  /** Create a Tracking domain of the Workspace. With none it becomes the current one. While the current one serves it becomes the replacement (discarding a pending one) and takes over once it serves. When the current one does not serve, the new one replaces it at once. A host the Workspace already uses is returned as it is; a retired one is brought back. An invalid host or one of the Instance's own is refused; 404 when the Instance offers no Tracking domains. */
  @summary("Create a Tracking domain")
  @post
  @requiresScopes(#[ApiTokenScope.trackingDomainsWrite])
  @effect(Effect.create)
  op create(...IdempotencyKeyHeader, @body body: SetTrackingDomainInput):
    | Created<TrackingDomainResource>
    | ApiProblem;

  /** Read a Tracking domain of the Workspace, with the records to publish */
  @summary("Read a Tracking domain")
  @get
  @route("/{trackingDomainId}")
  @requiresScopes(#[ApiTokenScope.trackingDomainsRead])
  op get(
    /** The id of the Tracking domain */
    @path trackingDomainId: EntityId,
  ): RateLimited<TrackingDomainResource> | ApiProblem;

  /** Check the host now and answer once the check is done: the Tracking domain as it left it. A replacement that reaches `serving` becomes current. Verification is never set by the caller. */
  @summary("Verify a Tracking domain")
  @post
  @route("/{trackingDomainId}/verify")
  @requiresScopes(#[ApiTokenScope.trackingDomainsWrite])
  @effect(Effect.change)
  op verify(
    ...IdempotencyKeyHeader,

    /** The id of the Tracking domain to check */
    @path trackingDomainId: EntityId,
  ): RateLimited<TrackingDomainResource> | ApiProblem;

  /** Remove a Tracking domain by its role. The current one stops being used: it is retired when it served (links already sent on it keep working while its CNAME points at the edge), deleted otherwise, and a replacement becomes current. A replacement is cancelled. A retired one is forgotten: links sent on it stop working. */
  @summary("Remove a Tracking domain")
  @delete
  @route("/{trackingDomainId}")
  @requiresScopes(#[ApiTokenScope.trackingDomainsWrite])
  @effect(Effect.remove)
  op remove(
    /** The id of the Tracking domain to remove */
    @path trackingDomainId: EntityId,
  ): NoContentRateLimited | ApiProblem;
}
