using TypeSpec.Http;

namespace Sphericon;

/** The Workspace the token acts in */
@example(#{
  id: "1001",
  name: "Acme",
  postalAddress: #{
    country: "US",
    line1: "1 Market Street",
    locality: "San Francisco",
    region: "CA",
    postalCode: "94105",
  },
  consentStatementRequired: false,
  requireVerifiedAddress: true,
  engagementTrackingDefault: EngagementTrackingDecision.track,
  linkIdentityEnabled: false,
  linkIdentityHosts: #[],
  excludedReferrers: #[],
  timezone: "America/New_York",
  sendCap: #{ perDay: 50000, sentLast24h: 1200 },
  revision: 3,
})
model WorkspaceResource {
  /** The Workspace id: its short opaque public address */
  id: EntityId;

  /** Display name */
  @untrusted
  name: string;

  /** The physical postal address printed in the footer of every marketing email (ADR 0156); null
   * while the Workspace has none, and then Schedule of an email Broadcast and Publish of an
   * Automation with an email send step are a 409 postal_address_required. Read-only: only a person
   * sets it, in the app's Workspace settings. */
  @untrusted
  postalAddress: PostalAddress | null;

  /** Whether a Consent statement (ADR 0268) is still required before marketing email is armed:
   * true while the Instance asks for one and no person has stated, in the app's Workspace settings, that its list agreed to receive its
   * marketing. While true, Schedule and Send of an email Broadcast and Publish of an Automation with
   * an email send step are a 409 consent_statement_required. Read-only: only a person states it. */
  consentStatementRequired: boolean;

  /** Whether marketing email goes only to a Verified address (`emailVerified` of the contact, ADR
   * 0428): an address that is not is skipped with `address_not_verified`. Off, no address is held back
   * for being unverified. On in a new Workspace. Read-only: only a person changes it, in the app's Workspace settings. */
  requireVerifiedAddress: boolean;

  /** The Engagement tracking default (ADR 0120): whether a Destination with no Engagement tracking
   * consent recorded has its opens and clicks tracked. Read-only: only a person changes it, in the
   * app's Workspace settings. */
  engagementTrackingDefault: EngagementTrackingDecision;

  /** Whether the click of a tracked link adds a Link identity token to a destination on one of
   * `linkIdentityHosts` (ADR 0160), so the tracker there binds the anonymous visitor to the
   * recipient's contact. Read-only: only a person changes it, in the app's tracking settings. */
  linkIdentityEnabled: boolean;

  /** The hostnames of the Workspace's own sites: a Link identity token may be added to a link of one, and
   * the tracker, which anyone can read the list from, hands a Visitor over between them (ADR 0431) */
  linkIdentityHosts: string[];

  /** The hostnames that are never a source of a contact, each with its subdomains, beside the common
   * payment and sign-in pages, the visited site's own domain and `linkIdentityHosts` (ADR 0425).
   * Read-only: only a person changes them, in the app's tracking settings. */
  excludedReferrers: string[];

  /** The IANA time zone every analytics report counts its days in (ADR 0057) */
  timezone: TimeZoneName;

  /** The Send cap the platform set on the Workspace, with its sends over the last 24 hours; null
   * when no Send cap applies */
  sendCap: SendCap | null;

  /** The revision of the Workspace this answer shows (ADR 0119) */
  revision: Revision;
}

// A singleton with no id to `@key` (the Instance, the schema, or the Workspace the token acts in), so `@autoRoute` cannot build it. The routes of its operations extend it.
@route("/workspace")
@tag("Workspace")
namespace Workspace {
  /** Read the Workspace the token acts in: its name, postal address, whether marketing email needs a Verified address, Engagement tracking default, Link identity token settings, time zone and Send cap. Read
   * the postal address before arming marketing email: an empty one refuses it, and only a person
   * can set it. Read `consentStatementRequired` too: while true, marketing email is refused until a
   * person states the Consent statement in the app. Read the Send cap to explain a slow send or to plan one: a send larger than what
   * remains of it in the last 24 hours goes out over more than a day. Read
   * `requireVerifiedAddress` to know whether a contact needs `emailVerified` before marketing email reaches it. Read the Engagement tracking
   * default to know whether a Destination with no consent recorded is tracked. Read-only: no
   * operation changes the Send cap, the postal address, `requireVerifiedAddress` or the Engagement tracking
   * default. */
  @summary("Read the Workspace")
  @get
  @requiresScopes(#[])
  op get(): ETagged<WorkspaceResource> | ApiProblem;

  /** Read the Workspace's sending rules (ADR 0134, ADR 0137), to explain a marketing message that
   * waits or is skipped: a Frequency cap limits the marketing messages one Destination receives per
   * period, and a Sending window the hours a marketing text goes out in the recipient's local time.
   * Read-only: only a person changes them, in the app's Workspace settings. */
  @summary("Read the sending rules")
  @get
  @route("/sending-rules")
  @requiresScopes(#[])
  op sendingRules(): RateLimited<SendingRules> | ApiProblem;

  /** Read the Control group report (ADR 0163): per period, the Contacts held back from every
   * marketing message and the rest, their net revenue per Contact, the share of them that ordered,
   * their Orders per Contact and, per Result of the Results list, the share of them with it, with
   * each difference (the rest's minus the Control group's) and its 95% confidence interval. Use it,
   * not credited figures, to tell what the marketing adds: a credited Order or Result may have come
   * anyway. Empty while the Control group was never on; only a person
   * turns it on, resets it or changes its share, in the app. */
  @summary("Read the Control group report")
  @get
  @route("/control-group-report")
  @requiresScopes(#[])
  op controlGroupReport(): RateLimited<ControlGroupReport> | ApiProblem;
}
