using TypeSpec.Http;
using TypeSpec.OpenAPI;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;

namespace Sphericon;

/** A Join domain: a domain whose Users may join the Workspace once domain join
 * is on, proven by a TXT record. `verified` is a live property: it holds while the record
 * is published, and `verifiedAt` is null whenever it does not (a lost proof is pending again). Any Workspace may claim a domain, and only one holds it verified. */
model SiteJoinDomainResource {
  /** Unique identifier */
  id: EntityId;

  /** The canonical domain: lower case, Unicode as punycode */
  domain: string;

  ...DnsProof;

  /** The TXT record to publish to prove the domain */
  record: DnsRecord;

  /** Creation timestamp */
  createdAt: Timestamp;

  /** Last update timestamp */
  updatedAt: Timestamp;
}

/** Request body for adding a Join domain */
model SiteAddJoinDomainInput {
  /** The domain, e.g. "acme.com"; any case or Unicode, stored canonical */
  domain: string;
}

@tag("Site Join Domains")
namespace SiteJoinDomains {
  /** List the Workspace's Join domains (owner and admin only), pending and verified. */
  @get
  @requiresPermissions(#[Permission.joinDomainsManage])
  @action("join-domains")
  @autoRoute
  op list(...ResourceParameters<SiteWorkspaceResource>):
    | SiteJoinDomainResource[]
    | SiteErrorResponse;

  /** Add a Join domain (owner and admin only). It starts pending, with the TXT record to publish at
   * `_sphericon-join.<domain>`. Another Workspace's claim never blocks it. An invalid
   * hostname is 400, a domain the Workspace already has is 409. */
  @post
  @requiresPermissions(#[Permission.joinDomainsManage])
  @action("join-domains")
  @autoRoute
  op add(
    ...ResourceParameters<SiteWorkspaceResource>,
    @body body: SiteAddJoinDomainInput,
  ):
    | {
        @statusCode statusCode: 201;
        @body body: SiteJoinDomainResource;
      }
    | SiteErrorResponse;

  /** Check the TXT record now (owner and admin only) and verify the domain when it is published. A
   * domain another Workspace has verified is re-checked at that Workspace first: 409 while
   * its record is still published, otherwise the domain moves here. 400 when the record is
   * not found, 409 when a concurrent check changed the domain first. */
  @post
  // The path is hand-written: no resource model with a `@key` names this noun, so `@autoRoute` cannot build it.
  @route("/workspaces/{workspaceId}/join-domains/{joinDomainId}/verify")
  @requiresPermissions(#[Permission.joinDomainsManage])
  op verify(@path workspaceId: EntityId, @path joinDomainId: EntityId):
    | SiteJoinDomainResource
    | SiteErrorResponse;

  /** Remove a Join domain (owner and admin only): only the claim goes, no Membership is touched. */
  @delete
  // The path is hand-written: no resource model with a `@key` names this noun, so `@autoRoute` cannot build it.
  @route("/workspaces/{workspaceId}/join-domains/{joinDomainId}")
  @requiresPermissions(#[Permission.joinDomainsManage])
  op remove(@path workspaceId: EntityId, @path joinDomainId: EntityId):
    | NoContentResponse
    | SiteErrorResponse;
}

/** Whether the Workspace admits Users by Join domain */
model SiteDomainJoinResource {
  /** On: a User who proves an address on one of the Workspace's verified Join domains
   * becomes a member. Off by default. */
  enabled: boolean;

  /** Whether the member who turned it on last is told of each person who joins by domain
   * ("Tell me when someone joins"). */
  notifyMe: boolean;

  /** The Workspace's revision this answer shows (ADR 0119): a change of the switch may carry it, and it is ignored (ADR 0205) */
  revision: Revision;
}

/** Switch domain join on or off */
@takesTheRead(SiteDomainJoinResource)
model SiteSetDomainJoinInput {
  /** Whether to admit Users by Join domain from now on */
  enabled: boolean;

  /** Whether the caller is told of each person who joins by domain, while it stays on their
   * switch. The Workspace keeps it with who turned the switch on last; switching off keeps it. */
  notifyMe: boolean;
}

@tag("Site Join Domains")
namespace SiteDomainJoin {
  /** Read the domain join switch (owner and admin only). */
  @get
  @requiresPermissions(#[Permission.joinDomainsManage])
  @action("domain-join")
  @autoRoute
  op get(...ResourceParameters<SiteWorkspaceResource>):
    | SiteDomainJoinResource
    | SiteErrorResponse;

  /** Switch domain join on or off (owner and admin only). Switching it on adds nobody who is already
   * a User: only an address proven afterwards joins. Recorded as an Audit entry. */
  @put
  @requiresPermissions(#[Permission.joinDomainsManage])
  @action("domain-join")
  @autoRoute
  op set(
    ...ResourceParameters<SiteWorkspaceResource>,
    @body body: SiteSetDomainJoinInput,
  ): SiteDomainJoinResource | SiteErrorResponse;
}
