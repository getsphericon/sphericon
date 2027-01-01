using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;

namespace Sphericon;

// The Site addresses the Sending domain defined in its transport contract under the Workspace.
@@parentResource(SendingDomainResource, SiteWorkspaceResource);

/** Change a Sending domain's default `Reply-To` (ADR 0257). Verification is untouched. */
@example(#{ defaultReplyTo: "help@example.com" })
model UpdateSiteSendingDomainInput {
  /** The default `Reply-To`: one bare address; `null` clears it */
  defaultReplyTo?: EmailAddress | null;
}

/** A Sending domain and guidance based on its recent email traffic. */
model SiteSendingDomainDetail {
  ...SendingDomainResource;

  /** Whether to recommend a separate domain for marketing (ADR 0280): more than 50,000 emails sent in the last 30 days, including both marketing and Transactional email. */
  recommendSeparateMarketingDomain: boolean;
}

@tag("Site Sending Domains")
interface SiteSendingDomains {
  /** List sending domains for the site UI */
  @listsResource(SendingDomainResource)
  @list
  @get
  @autoRoute
  @requiresPermissions(#[])
  list(
    ...ResourceCollectionParameters<SendingDomainResource>,
    ...PageQuery,

    /** Domain contains this text, ignoring case. */
    @query search?: string,

    /** Match one exact domain, ignoring case. */
    @query domain?: string,

    /** Filter by current verification status. */
    @query verified?: boolean,
  ): Page<SendingDomainResource> | SiteErrorResponse;

  /** Add a sending domain; mints the DKIM keypair and returns the DNS records. Owners and admins only. */
  @createsResource(SendingDomainResource)
  @post
  @autoRoute
  @requiresPermissions(#[Permission.sendingDomainsManage])
  create(
    ...ResourceCollectionParameters<SendingDomainResource>,
    @body body: CreateSendingDomainInput,
  ):
    | {
        @statusCode statusCode: 201;
        @body body: SendingDomainResource;
      }
    | SiteErrorResponse;

  /** Get a sending domain by ID for the site UI, deleted or not */
  @readsResource(SendingDomainResource)
  @get
  @autoRoute
  @requiresPermissions(#[])
  get(...ResourceParameters<SendingDomainResource>):
    | SiteSendingDomainDetail
    | SiteErrorResponse;

  /** Change a sending domain's default `Reply-To` (`null` clears it, omitted keeps it, ADR 0206). It takes only that field and never touches verification. A deleted domain answers 404. Owners and admins only. */
  @updatesResource(SendingDomainResource)
  @put
  @autoRoute
  @requiresPermissions(#[Permission.sendingDomainsManage])
  update(
    ...ResourceParameters<SendingDomainResource>,
    @body body: UpdateSiteSendingDomainInput,
  ): SendingDomainResource | SiteErrorResponse;

  /**
   * Delete a sending domain for good: it leaves the list and is never restored; what it sent keeps its history.
   * Refused with 409 while a scheduled or sending broadcast or an active automation sends from it, or a live on-site form sends the confirmation email from it. Owners and admins only.
   */
  @deletesResource(SendingDomainResource)
  @delete
  @autoRoute
  @requiresPermissions(#[Permission.sendingDomainsManage])
  delete(...ResourceParameters<SendingDomainResource>):
    | NoContentResponse
    | SiteErrorResponse;

  /**
   * Re-check the DNS now and answer once the check is done: `verified` and `lastCheckedAt` of
   * the returned domain are the outcome; a deleted domain is never checked again (404). Owners and
   * admins only.
   */
  @action("verify")
  @autoRoute
  @requiresPermissions(#[Permission.sendingDomainsManage])
  verify(...ResourceParameters<SendingDomainResource>):
    | SendingDomainResource
    | SiteErrorResponse;
}
