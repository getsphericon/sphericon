using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;

namespace Sphericon;

/** A Staff hold on the Workspace's outbound sending (ADR 0009), as the Workspace's
 * members see it. It is not a suspension: it is set from outside, carries its own
 * message, and lifts by itself at its expiry. */
model SiteWorkspaceHold {
  /** Unique identifier */
  id: EntityId;

  /** The setter's key, unique per Workspace */
  key: string;

  /** Machine reason code the setter gave: lowercase letters, digits and underscores */
  @minLength(1)
  @maxLength(64)
  @pattern("^[a-z0-9_]+$")
  reasonCode: string;

  /** The setter's message for the Owner, to show as given */
  @minLength(1)
  @maxLength(1000)
  message: string;

  /** When the hold was set */
  since: Timestamp;

  /** Where an Owner or Admin can resolve the hold, as the setter gave it; null when none was given */
  actionUrl: SiteHoldActionUrl | null;
}

/** A Staff hold on an Organization (ADR 0411): it holds the outbound sending of every Workspace of
 * it, and stands apart from the Workspaces' own holds. */
model SiteOrganizationHold {
  /** Unique identifier among the Organizations' holds */
  id: EntityId;

  /** The setter's key, unique per Organization */
  key: string;

  /** Machine reason code the setter gave: lowercase letters, digits and underscores */
  @minLength(1)
  @maxLength(64)
  @pattern("^[a-z0-9_]+$")
  reasonCode: string;

  /** The setter's message, to show as given */
  @minLength(1)
  @maxLength(1000)
  message: string;

  /** When the hold was set */
  since: Timestamp;

  /** Where the hold can be resolved, as the setter gave it; null when none was given, and to a
   * person with no role in the Organization */
  actionUrl: SiteHoldActionUrl | null;
}

// A bound of a value that may be null sits on a scalar of its own (ADR 0222).
@maxLength(2048)
@pattern("^https://")
scalar SiteHoldActionUrl extends string;

/** The saved Workspace and any advice about the submitted settings. */
model SiteWorkspaceUpdateResult {
  /** The Workspace after the successful save. */
  workspace: SiteWorkspaceResource;

  /** Localized advisory messages keyed by the submitted field path. */
  warnings: Record<string>;
}

/** A Consent statement (ADR 0268): when it was stated and by whom */
model SiteConsentStatement {
  /** When an Owner or Admin stated it */
  statedAt: Timestamp;

  /** The email address of the User who stated it; null once that User is deleted */
  statedBy: EmailAddress | null;
}

/** The Organization a Workspace belongs to (ADR 0411) */
model SiteWorkspaceOrganization {
  /** The Organization id */
  id: EntityId;

  /** The Organization's name */
  name: string;
}

/** Workspace the current user belongs to */
@resource("workspaces")
@segment("workspaces")
model SiteWorkspaceResource {
  /** The Workspace id: its short opaque public address and the route key for nested
   * workspace resources (ADR 0043) */
  @key("workspaceId")
  id: EntityId;

  /** Display name */
  name: string;

  /** The Organization the Workspace belongs to (ADR 0411); null only for a Workspace made by the
   * release before this one during an Upgrade, until it is placed in one. */
  organization: SiteWorkspaceOrganization | null;

  /** Per-workspace collect write-key (x-collect-key) for the tracking snippet */
  collectKey: string;

  /** Physical postal address printed in the marketing email footer (CAN-SPAM
   * 15 U.S.C. §7704(a)(5)). Null until the workspace sets one; while it is empty, marketing email
   * cannot be scheduled, sent or published (409 postal_address_required, ADR 0156). */
  postalAddress: SitePostalAddress | null;

  /** The Workspace time zone (ADR 0057): the IANA name every analytics report counts its days
   * in. UTC until an Owner or Admin sets it. */
  timezone: TimeZoneName;

  /** The Consent statement (ADR 0268): that the people the Workspace mails agreed to receive its
   * marketing, stated once by an Owner or Admin and never withdrawn. Null until stated. */
  consentStatement: SiteConsentStatement | null;

  /** Whether the Consent statement is still required before marketing email is armed: the Instance
   * asks for it and none is stated. While true,
   * Schedule and Send of an email Broadcast and Publish of an Automation with an email send step
   * are a 409 consent_statement_required. */
  consentStatementRequired: boolean;

  /** Whether marketing email goes only to a Verified address (ADR 0428). On in a new Workspace, until
   * an Owner or Admin turns it off in the frontend. */
  requireVerifiedAddress: boolean;

  /** The Engagement tracking default (ADR 0120): whether a Destination with no Engagement tracking
   * consent recorded has its opens and clicks tracked. `track` until an Owner or Admin changes it. */
  engagementTrackingDefault: EngagementTrackingDecision;

  /** Require an explicit site grant before browser tracking (ADR 0296). */
  requireTrackerConsent: boolean;

  /** Whether the click of a tracked link adds a Link identity token to a destination on one of
   * `linkIdentityHosts` (ADR 0160), so the tracker there binds the anonymous visitor to the
   * recipient's contact. Off until an Owner or Admin turns it on. */
  linkIdentityEnabled: boolean;

  /** The hostnames of the Workspace's own sites, where its tracker runs: only an `https` link to
   * one of them gets a Link identity token. Each is matched exactly, so a subdomain is listed on its
   * own. With their subdomains they are never a source of a contact either (ADR 0425), and the
   * tracker, which anyone can read the list from, hands a Visitor over between them (ADR 0431). */
  linkIdentityHosts: string[];

  /** The authenticated User's role in this Workspace (from their Membership). It
   * rides the Workspace list so role-gated UI is known even while the Workspace's
   * own endpoints are withheld under a Two-factor requirement. */
  role: SiteMembershipRole;

  /** The Permissions the authenticated User's Role holds in this Workspace (ADR 0061):
   * the client asks these whether to offer an action, it never computes them from the
   * Role. */
  permissions: Permission[];

  /** When outbound sending was suspended (ADR 0007); null while the workspace can
   * send. A suspension freezes every send surface but not login, reads or tracking. */
  suspendedAt: Timestamp | null;

  /** Why sending was suspended, shown to the owner; present only while suspended. */
  suspensionReason: string | null;

  /** Where to appeal a suspension by email (SPHERICON_SUPPORT_EMAIL); null when the instance
   * configured none. */
  supportEmail: string | null;

  /** The base URL of the external API, such as `https://app.example.com/api`: SPHERICON_API_URL when
   * the API has its own host, otherwise `/api` on the app origin. */
  apiUrl: string;

  /** The public origin an AI agent connects to as `<mcpUrl>/mcp`: SPHERICON_MCP_URL when MCP has its
   * own host, otherwise the app origin. */
  mcpUrl: string;

  /** The default public origin for `/collect` when the Workspace has no serving Tracking domain:
   * SPHERICON_TRACKER_URL when set, otherwise the app origin. */
  trackerUrl: string;

  /** The public Form origin from which customer sites load the browser SDK at `/t.js`:
   * SPHERICON_FORM_URL when set, otherwise the app origin. */
  formUrl: string;

  /** The edge host a Tracking domain's CNAME points at (ADR 0071); absent when the Instance offers
   * no Tracking domains (SPHERICON_TRACKING_CNAME_TARGET unset). */
  trackingTarget?: string;

  /** The length of a short tracked link of the Workspace (`https://<Tracking domain or app host>/c/<token>`,
   * ADR 0083): the SMS counter counts each link of a tracked text at this length, as the save does. */
  shortLinkLength: int32;

  /** The longest text an SMS goes out as, in characters of each encoding as the SMS counter counts them: the counter flags a text over it, as the save refuses it */
  smsMaxLength: SiteSmsLengthLimit;

  /** The Staff holds active now, oldest key first; empty while nothing holds sending.
   * Any one freezes every send surface, like a suspension, but a lapsed hold is never
   * listed. */
  holds: SiteWorkspaceHold[];

  /** The Staff holds active now on the Workspace's Organization, oldest key first. Each holds the
   * Workspace as its own `holds` do. */
  organizationHolds: SiteOrganizationHold[];

  /** The names of the Organization Owners to turn to while `organizationHolds` is not empty, given
   * to a member whose Role holds `holds:resolve`; empty otherwise */
  organizationHoldContacts: string[];

  /** When an Owner or Admin switched on the Two-factor requirement (ADR 0020);
   * null while every member may work without a Second factor. */
  secondFactorRequiredAt: Timestamp | null;

  /** When arming marketing email locked this Workspace's Two-factor requirement (ADR 0281).
   * Null while the Workspace can switch the requirement off. */
  marketingEmailArmedAt: Timestamp | null;

  /** When the authenticated User's grace under the Two-factor requirement ends:
   * 7 days after the later of the requirement's start and their Membership's
   * creation. Absent without a requirement or once the User has a Second factor.
   * After it, every request to this Workspace answers 403 with code
   * second_factor_required until the User enrolls one. */
  secondFactorGraceEndsAt: Timestamp | null;

  /** Whether the Two-factor requirement withholds the Workspace from the authenticated User now:
   * their grace is over and they have no Second factor, so every request to this Workspace
   * answers 403 with code second_factor_required until they enroll one. The server's clock
   * decides, not the reader's. */
  secondFactorWithheld: boolean;

  /** When the grace of the members the Workspace had when its Two-factor requirement was
   * switched on ends: 7 days after `secondFactorRequiredAt`. A later member's grace counts
   * from their joining. Absent without a requirement. */
  secondFactorRequirementGraceEndsAt: Timestamp | null;

  /** The Send cap the platform set on the Workspace, with its sends over the last 24 hours; null
   * when no Send cap applies. Read-only: no operation lets the Workspace change it. */
  sendCap: SendCap | null;

  /** Whether a picture may be uploaded to the Workspace's image library: false when the instance
   * has no storage for uploads (SPHERICON_BLOB_URL unset), where an upload answers
   * image_storage_not_configured and a picture goes in by its URL only. */
  imageUploadAvailable: boolean;

  /** Creation timestamp */
  createdAt: Timestamp;

  /** The revision of the Workspace this answer shows (ADR 0119): a change of its settings may carry it, and it is ignored (ADR 0205). What the service keeps about it for itself (the service feed's position, the abuse detector's notices, the Setup checklist's completion) lives beside it (ADR 0168) and does not move it */
  revision: Revision;
}

/** The Workspace's postal address as the frontend edits it (ADR 0156, ADR 0206): every field of
 * the layout, a field its country does not use or the Workspace left blank read as `''`. */
model SitePostalAddress {
  /** ISO 3166-1 alpha-2 country code */
  country: string;

  /** First address line */
  line1: string;

  /** Second address line */
  line2: string;

  /** Third address line */
  line3: string;

  /** District or neighborhood */
  sublocality: string;

  /** City or town */
  locality: string;

  /** Region code where the country lists regions, otherwise its name */
  region: string;

  /** Postal code */
  postalCode: string;
}

/** A replacement postal address. Its country determines the required fields; a blank field is
 * none. An address equal to the one stored is kept as it is and not checked again, so a rename
 * saves an address its country's layout now asks more of. */
model PostalAddressInput is OptionalProperties<SitePostalAddress>;

/** Update a workspace. The id is immutable (it is the route key); the display name and the CAN-SPAM postal address can change. */
@takesTheRead(SiteWorkspaceResource)
model SiteUpdateWorkspaceInput {
  /** New display name */
  name: Name;

  /** Omit or send the address as read to keep it, send null to clear it, or replace its fields.
   * Clearing an address while marketing email is armed is refused (ADR 0156). */
  postalAddress?: PostalAddressInput | null;

  /** An IANA time zone name such as `Europe/Berlin` (ADR 0057); the zone database decides what is
   * valid, and omitted or as read keeps it. Another zone than the stored one needs the Permission
   * `workspace:timezone`, which Owner and Admin hold, and is refused with 403 without it. */
  timezone?: TimeZoneName;
}

/** The Workspace's verified address rule (ADR 0428) */
model SiteVerifiedAddressRuleResource {
  /** On: marketing email goes only to a Verified address. Off: no address is held back for being
   * unverified. On in a new Workspace, until an Owner or Admin turns it off. */
  requireVerifiedAddress: boolean;

  /** When an upgrade left the rule off, since a live On-site form asked for an email and no
   * confirmation email was set up on a verified Sending domain. Null once an Owner or Admin sets the rule, on or off. */
  heldBackAt: Timestamp | null;

  /** The Workspace's revision this answer shows (ADR 0119): a change of the rule may carry it, and it is ignored (ADR 0205) */
  revision: Revision;
}

/** Set the verified address rule (ADR 0428) */
@takesTheRead(SiteVerifiedAddressRuleResource)
model SiteSetVerifiedAddressRuleInput {
  /** On: a Broadcast and an Automation skip an email address that is not a Verified address. Off:
   * no address is held back for being unverified. A contact whose consent is required needs it
   * either way. */
  requireVerifiedAddress: boolean;
}

/** The Workspace's Engagement tracking default (ADR 0120) */
model SiteEngagementTrackingDefaultResource {
  /** `track`: a Destination with no consent recorded is tracked; `dont_track`: it is tracked only
   * once it grants its consent. `track` until an Owner or Admin changes it. */
  engagementTrackingDefault: EngagementTrackingDecision;

  /** The Workspace's revision this answer shows (ADR 0119): a change of the default may carry it, and it is ignored (ADR 0205) */
  revision: Revision;
}

/** Set the Engagement tracking default (ADR 0120) */
@takesTheRead(SiteEngagementTrackingDefaultResource)
model SiteSetEngagementTrackingDefaultInput {
  /** `track`: a Destination with no consent recorded is tracked; `dont_track`: it is tracked only
   * once it grants its consent. It decides every message rendered from then on, and every open or
   * click recorded from then on. */
  engagementTrackingDefault: EngagementTrackingDecision;
}

/** Whether the browser tracker requires consent (ADR 0296) */
model SiteTrackerConsentResource {
  /** Require an explicit site grant before browser tracking */
  requireTrackerConsent: boolean;

  /** The Workspace's revision this answer shows (ADR 0119): a change of the policy may carry it, and it is ignored (ADR 0205) */
  revision: Revision;
}

/** Set whether the browser tracker requires consent (ADR 0296). */
@takesTheRead(SiteTrackerConsentResource)
model SiteSetTrackerConsentInput {
  requireTrackerConsent: boolean;
}

/** The Workspace's Link identity token settings (ADR 0160) */
model SiteLinkIdentityResource {
  /** Whether the click of a tracked link adds a Link identity token to a destination on one of
   * `linkIdentityHosts`, so the tracker there binds the anonymous visitor to the recipient's
   * contact. Off until an Owner or Admin turns it on. */
  linkIdentityEnabled: boolean;

  /** The hostnames of the Workspace's own sites, where its tracker runs: only an `https` link to
   * one of them gets a Link identity token. Each is matched exactly, so a subdomain is listed on its
   * own. With their subdomains they are never a source of a contact either (ADR 0425), and the
   * tracker, which anyone can read the list from, hands a Visitor over between them (ADR 0431). */
  linkIdentityHosts: string[];

  /** The Workspace's revision this answer shows (ADR 0119): a change of the settings may carry it, and it is ignored (ADR 0205) */
  revision: Revision;
}

/** Set the Link identity token settings (ADR 0160) */
@takesTheRead(SiteLinkIdentityResource)
model SiteSetLinkIdentityInput {
  /** On: the click of a tracked link adds the recipient's Link identity token to an `https`
   * destination on one of `linkIdentityHosts`. It cannot be on with no host listed (400). */
  linkIdentityEnabled: boolean;

  /** The hostnames of the Workspace's own sites, such as `shop.example.com`: each is normalized as
   * a Sending domain is (lower case, IDN as punycode, no trailing dot), and one that is not a
   * domain name is refused with 400. The list replaces the one stored. */
  @maxItems(25)
  linkIdentityHosts: ListedHostname[];
}

/** A hostname a setting of the Workspace lists */
@minLength(1)
@maxLength(253)
scalar ListedHostname extends string;

/** The hosts of payment and sign-in pages, and of other sites of the Workspace, that are never a source of its contacts (ADR 0425) */
model SiteExcludedReferrersResource {
  /** The hostnames, each standing for its subdomains too: a visit that starts with a return from one
   * of them changes no source. Left out with no setting are the common payment and sign-in pages, the
   * domain of the page the visit enters with its subdomains, and `linkIdentityHosts`; any other site
   * of the Workspace is listed here. */
  excludedReferrers: string[];

  /** The Workspace's revision this answer shows (ADR 0119): a change of the settings may carry it, and it is ignored (ADR 0205) */
  revision: Revision;
}

/** Set the hosts that are never a source of the Workspace's contacts (ADR 0425) */
@takesTheRead(SiteExcludedReferrersResource)
model SiteSetExcludedReferrersInput {
  /** The hostnames, such as `pay.example.com`: each is normalized as a Sending domain is (lower case,
   * IDN as punycode, no trailing dot), and one that is not a domain name is refused with 400. The list
   * replaces the one stored. */
  @maxItems(100)
  excludedReferrers: ListedHostname[];
}

/** How long after its last visit a Visitor nobody identified is kept, in calendar months (ADR 0215) */
enum VisitorRetention {
  `1m`,
  `3m`,
  `6m`,
  `13m`,
  `25m`,
}

/** How long the Workspace keeps a Visitor nobody identified (ADR 0215) */
model SiteVisitorRetentionResource {
  /** A Visitor with no contact last seen longer ago than this is deleted with its events by the next daily
   * run; `13m` until an Owner or Admin sets another */
  visitorRetention: VisitorRetention;

  /** The Workspace's revision this answer shows (ADR 0119): a change of the period may carry it, and it is ignored (ADR 0205) */
  revision: Revision;
}

/** Set how long the Workspace keeps a Visitor nobody identified (ADR 0215) */
@takesTheRead(SiteVisitorRetentionResource)
model SiteSetVisitorRetentionInput {
  visitorRetention: VisitorRetention;
}

/** What a period would delete (ADR 0215) */
model SiteVisitorRetentionPreview {
  /** Visitors with no contact last seen longer ago than the period asked for */
  visitors: int32;
}

/** The texts the confirmation email goes out with while the Workspace sets none of its own: the
 * Instance's defaults naming the Workspace */
model SiteConfirmationEmailDefaults {
  /** The From name: the Workspace's name */
  fromName: string;

  /** The subject */
  subject: string;

  /** The introductory paragraph */
  intro: string;

  /** The label of the Confirm button */
  buttonLabel: string;

  /** The line under the button, for a person who did not ask */
  closing: string;
}

/** The confirmation email of the Workspace (ADR 0013): the email a Confirmation request sends,
 * whose link records a Confirmation and verifies the address when the person presses Confirm. The Workspace sets its From,
 * subject, introductory paragraph, the label of the Confirm button and the closing line; the button
 * itself, the link it carries and the postal address when there is one are fixed. */
model SiteConfirmationEmail {
  /** The From address, on a verified Sending domain when it was saved; `''` until the email is
   * set up, and none can be requested before */
  fromEmail: string;

  /** The From name; `''` while it is the default */
  fromName: string;

  /** The subject; `''` while it is the default */
  subject: string;

  /** The introductory paragraph; `''` while it is the default */
  intro: string;

  /** The label of the Confirm button; `''` while it is the default */
  buttonLabel: string;

  /** The line under the button, for a person who did not ask; `''` while it is the default */
  closing: string;

  /** What a blank name, subject, intro, button label or closing line goes out as */
  defaults: SiteConfirmationEmailDefaults;

  /** The Workspace's revision this answer shows (ADR 0119): a change of the email may carry it, and it is ignored (ADR 0205) */
  revision: Revision;
}

/** Set up the confirmation email */
@takesTheRead(SiteConfirmationEmail)
model SiteUpdateConfirmationEmailInput {
  /** The From address: 400 unless its domain is a verified Sending domain of the Workspace */
  fromEmail: EmailAddress;

  /** The From name, trimmed; omitted or blank, the default */
  fromName?: string;

  /** The subject, trimmed; omitted or blank, the default */
  subject?: string;

  /** The introductory paragraph, trimmed; omitted or blank, the default */
  intro?: string;

  /** The label of the Confirm button, trimmed; omitted or blank, the default */
  buttonLabel?: string;

  /** The line under the button, trimmed; omitted or blank, the default */
  closing?: string;
}

/** Create a Workspace (ADR 0043) */
model SiteCreateWorkspaceInput {
  /** Display name: free text, not unique */
  name: Name;

  /** The Organization it is made in (ADR 0411). On `saas`, one the caller is an Organization
   * Owner of; needed only when they own several. A `selfhosted` Instance has one. */
  organizationId?: EntityId;

  /** The name of the caller's new Organization, on `saas` for a caller who owns none; ignored
   * for one who owns one */
  organizationName?: Name;
}

/** A Workspace in its deletion window, as an Owner of it sees it (ADR 0043): frozen and
 * hidden, restorable until its data is erased. */
model SiteDeletedWorkspaceResource {
  /** The Workspace id */
  id: EntityId;

  /** Display name */
  name: string;

  /** When the Workspace was deleted */
  discardedAt: Timestamp;

  /** When its data will be erased: 30 days after it was deleted */
  eraseAt: Timestamp;

  /** Whether the caller is its only Owner: it then has no one to restore it once the
   * caller's User is deleted (ADR 0050) */
  onlyOwner: boolean;
}

/** A whole number of days the Attribution window lasts: 1 to 90 (ADR 0064) */
@minValue(1)
@maxValue(90)
scalar AttributionWindowDays extends int32;

/** A whole number of days the Ad window lasts: 1 to 90 (ADR 0427) */
@minValue(1)
@maxValue(90)
scalar AdWindowDays extends int32;

/** The intake a Workspace chooses for financial facts from one store. */
enum OrderFeed {
  direct,
  forwarded,
}

/** Select the authoritative feed for one external system and its stable store or account. */
model SiteOrderFeedRule {
  @untrusted
  system: string;

  @untrusted
  store: string;

  feed: OrderFeed;
}

model SiteOrderFeedRuleInput {
  ...SiteOrderFeedRule;
}

/** The Workspace's revenue settings (ADR 0064): the Reporting currency every revenue figure is
 * in, the Attribution window an Order may follow a click by, and the Ad window it may follow a visit
 * by (ADR 0427). Every member reads them. */
model SiteRevenueSettingsResource {
  /** The Reporting currency; the currency of the first Order unless an Owner or Admin
   * chooses one, and null with no figure shown before either */
  reportingCurrency: CurrencyCode | null;

  /** The Attribution window in whole days; its default is a new Workspace's, until set. A change
   * affects only Orders that arrive afterwards. */
  attributionWindowDays: AttributionWindowDays = 5;

  /** The Ad window in whole days: how long before an Order the visit it belongs to may be, in the report
   * of campaigns; its default holds until set. The report is read by it, so a change changes the whole
   * past alike. */
  adWindowDays: AdWindowDays = 30;

  /** The authoritative feeds for new order facts. An empty list lets both feeds submit facts. */
  authoritativeOrderFeeds: SiteOrderFeedRule[];

  /** The Workspace's revision this answer shows (ADR 0119): a change of the revenue settings may carry it, and it is ignored (ADR 0205) */
  revision: Revision;
}

/** Change the revenue settings; a field left out stays as it is */
@takesTheRead(SiteRevenueSettingsResource)
model SiteUpdateRevenueSettingsInput {
  /** The Reporting currency, an ISO 4217 code; null, as a read gives it before one is chosen,
   * keeps it as it is */
  reportingCurrency?: CurrencyCode | null;

  /** The Attribution window in whole days */
  attributionWindowDays?: AttributionWindowDays;

  /** The Ad window in whole days */
  adWindowDays?: AdWindowDays;

  /**
   * Replace the authoritative feeds. For these stores, only the chosen feed records new facts.
   * This does not rewrite accepted orders. An empty list clears all choices.
   */
  authoritativeOrderFeeds?: SiteOrderFeedRuleInput[];
}

/** The Workspace's Control group (ADR 0163): a share of its Contacts, drawn by a hash of the
 * period's salt and each Contact's id, that receives no marketing message on any Channel while it
 * is on. Every member reads it. */
model SiteControlGroupResource {
  /** Whether the Control group is on: off until an Owner or Admin turns it on */
  enabled: boolean;

  /** The percentage of the Contacts it holds back: the running period's, else the last period's,
   * 5 before the first */
  share: ControlGroupShare;

  /** When the running period began; null while the group is off */
  startedAt: Timestamp | null;

  /** The Workspace's revision this answer shows (ADR 0119): a change of the Control group may carry it, and it is ignored (ADR 0205) */
  revision: Revision;
}

/** Change the Control group; a field left out stays as it is. Turning it on starts a period, and
 * turning it off, changing its share or resetting it ends the running one: each period keeps its
 * own figures in the report. */
@takesTheRead(SiteControlGroupResource)
model SiteUpdateControlGroupInput {
  /** Turn the Control group on or off */
  enabled?: boolean;

  /** The percentage of the Contacts it holds back: the share to turn the group on with, or a new share
   * of a group that is on, which starts a new period. A group that stays off takes none. */
  share?: ControlGroupShare;

  /** Draw a new group and start a new period, the share staying as it is; only while the group is on */
  reset?: boolean;
}

/** One day of a Sending window as the frontend edits it (ADR 0206): whether the window opens on the
 * day, and the hours it opens between, in the recipient's local time. Its defaults are a new
 * window's day, the hours a new Workspace's window opens between too; a day it does not open on
 * reads with those hours. */
model SendingWindowDay {
  /** Whether the window opens on the day */
  open: boolean = true;

  /** The local time it opens */
  opens: LocalTime = "08:00";

  /** The local time it closes, after it opens; `00:00` is the end of the day */
  closes: LocalTime = "20:00";
}

/** The days of a Sending window's week, each by its name */
model SendingWindowWeek {
  monday: SendingWindowDay;
  tuesday: SendingWindowDay;
  wednesday: SendingWindowDay;
  thursday: SendingWindowDay;
  friday: SendingWindowDay;
  saturday: SendingWindowDay;
  sunday: SendingWindowDay;
}

/** One of the Workspace's Sending windows (ADR 0134) as the frontend reads and replaces it: each day
 * of the week, open or not, with its hours */
model SiteSendingWindow {
  /** The Channel it holds */
  channel: SendingWindowChannel;

  /** The country of the numbers it is for; null for every number on the Channel */
  country: CountryCode | null;

  /** The days of the week; it opens on at least one */
  days: SendingWindowWeek;
}

/** The Workspace's sending rules as /ui shows them (ADR 0134, ADR 0137), with the Workspace's
 * revision. Every member reads them. */
model SiteSendingRulesResource {
  /** The Frequency caps */
  frequencyCaps: FrequencyCap[];

  /** The Sending windows */
  sendingWindows: SiteSendingWindow[];

  /** The Workspace's revision this answer shows (ADR 0119): a replacement of the rules may carry it, and it is ignored (ADR 0205) */
  revision: Revision;
}

/** A Frequency cap as a replacement of the rules names it */
model FrequencyCapInput is FrequencyCap;

/** A day of a Sending window as a replacement of the rules names it: the hours of a day it does
 * not open on are not read. It takes every field, without the read's defaults, which are a new
 * window's day. */
@withoutDefaultValues
model SendingWindowDayInput is SendingWindowDay;

/** The days of a Sending window's week as a replacement of the rules names them */
model SendingWindowWeekInput {
  monday: SendingWindowDayInput;
  tuesday: SendingWindowDayInput;
  wednesday: SendingWindowDayInput;
  thursday: SendingWindowDayInput;
  friday: SendingWindowDayInput;
  saturday: SendingWindowDayInput;
  sunday: SendingWindowDayInput;
}

/** A Sending window as a replacement of the rules names it */
model SendingWindowInput {
  /** The Channel it holds */
  channel: SendingWindowChannel;

  /** The country of the numbers it is for; null for every number on the Channel */
  country: CountryCode | null;

  /** The days of the week; it must open on at least one */
  days: SendingWindowWeekInput;
}

/** Replace the Workspace's sending rules as a whole: a cap or a window left out is removed */
@takesTheRead(SiteSendingRulesResource)
model SiteReplaceSendingRulesInput {
  /** Every Frequency cap, at most one per Channel and country */
  @maxItems(300)
  frequencyCaps: FrequencyCapInput[];

  /** Every Sending window, at most one per Channel and country */
  @maxItems(300)
  sendingWindows: SendingWindowInput[];
}

/** The Workspace's Two-factor requirement (ADR 0020) */
model SiteSecondFactorRequirementResource {
  /** When an Owner or Admin switched it on; null while every member may work without a Second factor */
  secondFactorRequiredAt: Timestamp | null;

  /** When arming marketing email locked it (ADR 0281). Null while the Workspace can switch the requirement off. */
  marketingEmailArmedAt: Timestamp | null;

  /** When the grace of the members the Workspace had when it was switched on ends: 7 days after
   * `secondFactorRequiredAt`. A later member's grace counts from their joining. Null without a requirement. */
  secondFactorRequirementGraceEndsAt: Timestamp | null;

  /** The Workspace's revision this answer shows (ADR 0119): a change of the requirement may carry it, and it is ignored (ADR 0205) */
  revision: Revision;
}

/** Switch the Two-factor requirement on: the body may be the requirement as read, and nothing in it is read (ADR 0206) */
@takesTheRead(SiteSecondFactorRequirementResource)
model SiteRequireSecondFactorInput {}

@tag("Site Workspaces")
namespace SiteWorkspaces {
  /** List workspaces owned by the authenticated user */
  @get
  @listsResource(SiteWorkspaceResource)
  @autoRoute
  op list(...ResourceCollectionParameters<SiteWorkspaceResource>):
    | {
        @statusCode statusCode: 200;
        @body body: SiteWorkspaceResource[];
      }
    | SiteErrorResponse;

  /** Create a Workspace; the authenticated User becomes its Owner. Names are free text
   * and need not be unique. An Unverified User is refused with 403 and code
   * `email_verification_required`. The creation is recorded as an Audit entry.
   *
   * On `saas` it goes to an Organization the caller is an Organization Owner of (400 naming
   * `organizationId` when they own several and name none; 400 naming `organizationName` when they
   * own none and give no name; 404 for one they have no role in, 403 for a Billing member), and is
   * refused with 409 `workspace_suspended_in_organization` while a live Workspace of that
   * Organization is suspended. */
  @post
  @createsResource(SiteWorkspaceResource)
  @autoRoute
  op create(
    ...ResourceCollectionParameters<SiteWorkspaceResource>,
    @body body: SiteCreateWorkspaceInput,
  ):
    | {
        @statusCode statusCode: 201;
        @body body: SiteWorkspaceResource;
      }
    | SiteErrorResponse;

  /** Delete a Workspace (Owner only). The Workspace is frozen at once and hidden: it answers 404 on
   * its paths and leaves every Member's list; an Owner restores it within 30 days. The name an
   * Owner types to confirm is the frontend's dialog alone (ADR 0330). Recorded as an Audit entry. */
  @delete
  @autoRoute
  @requiresPermissions(#[Permission.workspaceDelete])
  op delete(...ResourceParameters<SiteWorkspaceResource>):
    | SiteDeletedWorkspaceResource
    | SiteErrorResponse;

  /** Leave a Workspace (any Role): the caller's own Membership is removed at once, with no
   * Owner involved (Leaving, ADR 0050). 409 when the caller is the only Owner: another
   * Member must become Owner, or the Workspace be deleted, first. Recorded as an Audit
   * entry with the caller as actor. */
  @delete
  @action("membership")
  @autoRoute
  @requiresPermissions(#[])
  op deleteMembership(...ResourceParameters<SiteWorkspaceResource>):
    | NoContentResponse
    | SiteErrorResponse;

  /** Read one Workspace the caller is a member of, as the list shows it: what its settings pages
   * edit, with its revision (ADR 0119). */
  @get
  @autoRoute
  @requiresPermissions(#[])
  op get(...ResourceParameters<SiteWorkspaceResource>):
    | SiteWorkspaceResource
    | SiteErrorResponse;

  /** Rename a workspace, change its postal address or its time zone (Owner and Admin only; the
   * time zone, the zone of every Report day, ADR 0057, takes the Permission `workspace:timezone`,
   * which they hold too). The id never changes. A name the zone database does not know is
   * refused with 400. A change of the zone is recorded as an Audit entry and applies to all
   * history at once. */
  @put
  @autoRoute
  @requiresPermissions(#[Permission.workspaceUpdate])
  op update(
    ...ResourceParameters<SiteWorkspaceResource>,
    @body body: SiteUpdateWorkspaceInput,
  ): SiteWorkspaceUpdateResult | SiteErrorResponse;

  /** Read whether marketing email goes only to a Verified address (ADR 0428). Open to every member. */
  @get
  @action("verified-address-rule")
  @autoRoute
  @requiresPermissions(#[])
  op getVerifiedAddressRule(...ResourceParameters<SiteWorkspaceResource>):
    | SiteVerifiedAddressRuleResource
    | SiteErrorResponse;

  /** Set whether marketing email goes only to a Verified address (Owner and Admin, ADR 0428). Only a
   * person changes it, here: neither `/api` nor MCP does. It decides every marketing email sent from
   * then on. Turning it on verifies no address and needs no confirmation email, unless a live On-site
   * form asks for an email: 409 `confirmation_email_required` until that email is set up on a Sending
   * domain that is verified now. Setting the value it has changes nothing but `heldBackAt`, which it clears.
   * A change is recorded as an Audit entry. */
  @put
  @action("verified-address-rule")
  @autoRoute
  @requiresPermissions(#[Permission.workspaceUpdate])
  op setVerifiedAddressRule(
    ...ResourceParameters<SiteWorkspaceResource>,
    @body body: SiteSetVerifiedAddressRuleInput,
  ): SiteVerifiedAddressRuleResource | SiteErrorResponse;

  /** Read the confirmation email (Owner and Admin, ADR 0013). */
  @get
  @action("confirmation-email")
  @autoRoute
  @requiresPermissions(#[Permission.workspaceUpdate])
  op getConfirmationEmail(...ResourceParameters<SiteWorkspaceResource>):
    | SiteConfirmationEmail
    | SiteErrorResponse;

  /** Set up the confirmation email (Owner and Admin, ADR 0013): its From an address on a verified
   * Sending domain of the Workspace (400 otherwise), its name, the subject, the introductory
   * paragraph, the Confirm button's label and the closing line. A change is recorded as an Audit
   * entry. */
  @put
  @action("confirmation-email")
  @autoRoute
  @requiresPermissions(#[Permission.workspaceUpdate])
  op setConfirmationEmail(
    ...ResourceParameters<SiteWorkspaceResource>,
    @body body: SiteUpdateConfirmationEmailInput,
  ): SiteConfirmationEmail | SiteErrorResponse;

  /** State that the people the Workspace mails agreed to receive its marketing (Owner and Admin,
   * ADR 0268). Stated once for the Workspace and never withdrawn; the Workspace keeps when and by
   * which User. Only a person states it, here: neither `/api` nor MCP does. Until it is stated, on a
   * `saas` Instance, marketing email is refused with 409 `consent_statement_required`. Stating it again changes nothing, keeps the
   * first record and answers it. The first statement is recorded as an Audit entry. It records no
   * Confirmation and changes no Contact. */
  @post
  @action("consent-statements")
  @autoRoute
  @requiresPermissions(#[Permission.workspaceUpdate])
  op createConsentStatement(...ResourceParameters<SiteWorkspaceResource>):
    | SiteConsentStatement
    | SiteErrorResponse;

  /** Read the Engagement tracking default (ADR 0120): whether a Destination with no Engagement
   * tracking consent recorded is tracked. Open to every member. */
  @get
  @action("engagement-tracking-default")
  @autoRoute
  @requiresPermissions(#[])
  op getEngagementTrackingDefault(
    ...ResourceParameters<SiteWorkspaceResource>,
  ): SiteEngagementTrackingDefaultResource | SiteErrorResponse;

  /** Set the Engagement tracking default (Owner and Admin, ADR 0120): whether a Destination with no
   * Engagement tracking consent recorded is tracked. Only a person changes it, here: neither `/api`
   * nor MCP does. It decides every message rendered from then on and every open or click recorded
   * from then on. Setting the value it has changes nothing. A change is recorded as an Audit entry. */
  @put
  @action("engagement-tracking-default")
  @autoRoute
  @requiresPermissions(#[Permission.workspaceUpdate])
  op setEngagementTrackingDefault(
    ...ResourceParameters<SiteWorkspaceResource>,
    @body body: SiteSetEngagementTrackingDefaultInput,
  ): SiteEngagementTrackingDefaultResource | SiteErrorResponse;

  /** Read whether the browser tracker requires consent (ADR 0296). Open to every member. */
  @get
  @action("tracker-consent")
  @autoRoute
  @requiresPermissions(#[])
  op getTrackerConsent(...ResourceParameters<SiteWorkspaceResource>):
    | SiteTrackerConsentResource
    | SiteErrorResponse;

  /** Set whether the browser tracker requires consent (Owner and Admin, ADR 0296). */
  @put
  @action("tracker-consent")
  @autoRoute
  @requiresPermissions(#[Permission.workspaceUpdate])
  op setTrackerConsent(
    ...ResourceParameters<SiteWorkspaceResource>,
    @body body: SiteSetTrackerConsentInput,
  ): SiteTrackerConsentResource | SiteErrorResponse;

  /** Read the Link identity token settings (ADR 0160). Open to every member. */
  @get
  @action("link-identity")
  @autoRoute
  @requiresPermissions(#[])
  op getLinkIdentity(...ResourceParameters<SiteWorkspaceResource>):
    | SiteLinkIdentityResource
    | SiteErrorResponse;

  /** Set the Link identity token settings (Owner and Admin, ADR 0160): the switch and the
   * hostnames of the Workspace's sites. Only a person changes them, here: neither `/api` nor MCP
   * does. Turning it on with no host is refused with 400. A change is recorded as an Audit entry. */
  @put
  @action("link-identity")
  @autoRoute
  @requiresPermissions(#[Permission.workspaceUpdate])
  op setLinkIdentity(
    ...ResourceParameters<SiteWorkspaceResource>,
    @body body: SiteSetLinkIdentityInput,
  ): SiteLinkIdentityResource | SiteErrorResponse;

  /** Read the hosts that are never a source of the Workspace's contacts (ADR 0425). Open to every member. */
  @get
  @action("excluded-referrers")
  @autoRoute
  @requiresPermissions(#[])
  op getExcludedReferrers(...ResourceParameters<SiteWorkspaceResource>):
    | SiteExcludedReferrersResource
    | SiteErrorResponse;

  /** Set the hosts that are never a source of the Workspace's contacts (Owner and Admin, ADR 0425). A
   * change finds the sources of its contacts again, their earlier visits included, and is recorded as an
   * Audit entry. */
  @put
  @action("excluded-referrers")
  @autoRoute
  @requiresPermissions(#[Permission.workspaceUpdate])
  op setExcludedReferrers(
    ...ResourceParameters<SiteWorkspaceResource>,
    @body body: SiteSetExcludedReferrersInput,
  ): SiteExcludedReferrersResource | SiteErrorResponse;

  /** Read how long the Workspace keeps a Visitor nobody identified (ADR 0215). Open to every member. */
  @get
  @action("visitor-retention")
  @autoRoute
  @requiresPermissions(#[])
  op getVisitorRetention(...ResourceParameters<SiteWorkspaceResource>):
    | SiteVisitorRetentionResource
    | SiteErrorResponse;

  /** Set how long the Workspace keeps a Visitor nobody identified (Owner and Admin, ADR 0215). The next daily
   * run deletes what is past a shorter period, and a longer one brings nothing back. A change is recorded
   * as an Audit entry. */
  @put
  @action("visitor-retention")
  @autoRoute
  @requiresPermissions(#[Permission.workspaceUpdate])
  op setVisitorRetention(
    ...ResourceParameters<SiteWorkspaceResource>,
    @body body: SiteSetVisitorRetentionInput,
  ): SiteVisitorRetentionResource | SiteErrorResponse;

  /** Count the Visitors that are past a period now, to show before it is set (Owner and Admin, ADR 0215) */
  @get
  @action("visitor-retention-preview")
  @autoRoute
  @requiresPermissions(#[Permission.workspaceUpdate])
  op previewVisitorRetention(
    ...ResourceParameters<SiteWorkspaceResource>,

    /** The period to count by */
    @query visitorRetention: VisitorRetention,
  ): SiteVisitorRetentionPreview | SiteErrorResponse;

  /** Read the Two-factor requirement (ADR 0020): when it was switched on and when arming marketing
   * email locked it. Open to every member. */
  @get
  @action("second-factor-requirement")
  @autoRoute
  @requiresPermissions(#[])
  op getSecondFactorRequirement(...ResourceParameters<SiteWorkspaceResource>):
    | SiteSecondFactorRequirementResource
    | SiteErrorResponse;

  /** Switch the Two-factor requirement on (owner and admin only): every User with a
   * Membership must then have a Second factor. Switching it on while it is already on keeps
   * the original start, so no one's grace restarts. A change is recorded as an Audit entry. */
  @put
  @action("second-factor-requirement")
  @autoRoute
  @requiresPermissions(#[Permission.secondFactorManage])
  op requireSecondFactor(
    ...ResourceParameters<SiteWorkspaceResource>,
    @body body: SiteRequireSecondFactorInput,
  ): SiteSecondFactorRequirementResource | SiteErrorResponse;

  /** Switch the Two-factor requirement off (owner and admin only). It is the one operation a
   * User withheld by the requirement may still perform in the Workspace, so an Owner or Admin
   * without a Second factor can lift a voluntary requirement (ADR 0020). If arming marketing email
   * locked the requirement, this operation answers 409 (ADR 0281). A change is recorded as an Audit entry. */
  @delete
  @action("second-factor-requirement")
  @autoRoute
  @allowedWhileWithheld
  @requiresPermissions(#[Permission.secondFactorManage])
  op liftSecondFactorRequirement(...ResourceParameters<SiteWorkspaceResource>):
    | SiteSecondFactorRequirementResource
    | SiteErrorResponse;

  /** Read the Workspace's revenue settings: the Reporting currency (null until set) and the
   * Attribution window. Open to every member. */
  @get
  @action("revenue-settings")
  @autoRoute
  @requiresPermissions(#[])
  op getRevenueSettings(...ResourceParameters<SiteWorkspaceResource>):
    | SiteRevenueSettingsResource
    | SiteErrorResponse;

  /** Change the Reporting currency and the Attribution window (Owner and Admin only, Permission
   * `revenue:configure`, ADR 0061). 400 for a currency code that is not in ISO 4217 or a window
   * outside its bounds. Every change is recorded as an Audit entry naming who changed what. */
  @put
  @action("revenue-settings")
  @autoRoute
  @requiresPermissions(#[Permission.revenueConfigure])
  op updateRevenueSettings(
    ...ResourceParameters<SiteWorkspaceResource>,
    @body body: SiteUpdateRevenueSettingsInput,
  ): SiteRevenueSettingsResource | SiteErrorResponse;

  /** Read the Workspace's Control group (ADR 0163): whether it is on, its share and when its
   * period began. Open to every member. */
  @get
  @action("control-group")
  @autoRoute
  @requiresPermissions(#[])
  op getControlGroup(...ResourceParameters<SiteWorkspaceResource>):
    | SiteControlGroupResource
    | SiteErrorResponse;

  /** Turn the Control group on or off, change its share or reset it (Owner and Admin only,
   * Permission `revenue:configure`). Turning it on, a new share and a reset start a new period with a
   * new group; turning it off ends the period. The frontend advises a period of at least 30 days.
   * 400 for a share outside 1 to 20, or for a reset or a share in the change that turns the group off;
   * 409 for a reset or a share of a group that is off and stays off. A change is recorded as an Audit
   * entry; one that changes nothing records none. */
  @put
  @action("control-group")
  @autoRoute
  @requiresPermissions(#[Permission.revenueConfigure])
  op updateControlGroup(
    ...ResourceParameters<SiteWorkspaceResource>,
    @body body: SiteUpdateControlGroupInput,
  ): SiteControlGroupResource | SiteErrorResponse;

  /** Read the Control group report (ADR 0163): per period, the Contacts of the Control group and of
   * the rest, their revenue per Contact, the share of them that ordered, their Orders per Contact
   * and, per Result of the Results list, the share of them with it, with each difference and its
   * 95% confidence interval. Open to every member. */
  @get
  // The report is a computed noun under the Control group singleton, which has no resource model with a `@key` for `@autoRoute`.
  @route("/workspaces/{workspaceId}/control-group/report")
  @requiresPermissions(#[])
  op getControlGroupReport(@path workspaceId: EntityId):
    | ControlGroupReport
    | SiteErrorResponse;

  /** Read the Workspace's sending rules (ADR 0134, ADR 0137): its Frequency caps and its Sending
   * windows. Open to every member. */
  @get
  @action("sending-rules")
  @autoRoute
  @requiresPermissions(#[])
  op getSendingRules(...ResourceParameters<SiteWorkspaceResource>):
    | SiteSendingRulesResource
    | SiteErrorResponse;

  /** Replace the Workspace's sending rules as a whole (Owner and Admin only): its Frequency caps and
   * its Sending windows. Only a person changes them, here: neither `/api` nor MCP does. 400 for a
   * window that never opens in a week or closes on a day no later than it opens, a window on a
   * Channel that has none, a country on a Channel other than a phone's, a cap with a maximum and no
   * period or the reverse, or two caps or windows for one Channel and country. A change is recorded as an Audit entry; a replacement that changes
   * nothing records none. */
  @put
  @action("sending-rules")
  @autoRoute
  @requiresPermissions(#[Permission.workspaceUpdate])
  op replaceSendingRules(
    ...ResourceParameters<SiteWorkspaceResource>,
    @body body: SiteReplaceSendingRulesInput,
  ): SiteSendingRulesResource | SiteErrorResponse;
}

/** The longest text the SMS provider sends (Twilio: 1,600 characters in GSM-7, 700 in UCS-2) */
model SiteSmsLengthLimit {
  /** The most characters of a text in GSM-7, an extension character counting two */
  gsm7: int32;

  /** The most characters of a text in UCS-2, counted in UTF-16 code units */
  ucs2: int32;
}

// A Workspace in its deletion window is addressed by its own id under a noun of its own: there is no second resource model to `@key`. The routes of its operations extend it.
@route("/workspace-deletions")
@tag("Site Workspaces")
namespace SiteWorkspaceDeletions {
  /** List the Workspaces in their deletion window that the authenticated User owns, with
   * the date their data will be erased. */
  @get
  op list():
    | {
        @statusCode statusCode: 200;
        @body body: SiteDeletedWorkspaceResource[];
      }
    | SiteErrorResponse;

  /** Restore a Workspace in its deletion window (Owner only): delete its deletion. It removes only
   * the pending-deletion freeze: a Workspace suspension or Staff hold stays. A deleted
   * Workspace is not exposed to anyone but its Owners, so a caller who is not an Owner
   * gets 404 as for an unknown one. A Workspace past its window, or already being
   * erased, answers 409; an erased one has no Owner left to ask, so it answers 404.
   * Recorded as an Audit entry. The Workspace's own paths answer 404 until then, and the
   * caller holds no live Membership of it, so what the caller may do is decided by owning it. */
  @delete
  @route("/{workspaceId}")
  @ofDeletedWorkspace
  op restore(@path workspaceId: EntityId):
    | SiteWorkspaceResource
    | SiteErrorResponse;
}
