using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.OpenAPI;

namespace Sphericon;

/** A Staff hold on the Workspace's outbound sending (ADR 0009), as the Workspace's
 * members see it. It is not a suspension: it is set from outside, carries its own
 * message, and lifts by itself at its expiry. */
model SiteWorkspaceHold {
  /** The setter's key, unique per Workspace */
  key: string;

  /** Machine reason code the setter gave */
  reasonCode: string;

  /** The setter's message for the Owner, to show as given */
  message: string;

  /** When the hold was set */
  since: Timestamp;

  /** Where an Owner or Admin can resolve the hold, as the setter gave it; null when none was given */
  actionUrl: string | null;
}

/** The saved Workspace and any advice about the submitted settings. */
model SiteWorkspaceUpdateResult {
  /** The Workspace after the successful save. */
  workspace: SiteWorkspaceResource;

  /** Localized advisory messages keyed by the submitted field path. */
  warnings: Record<string>;
}

/** Workspace the current user belongs to */
@resource("workspaces")
@segment("workspaces")
model SiteWorkspaceResource {
  /** The Workspace id: its short opaque public address and the route key for nested
   * workspace resources (ADR 0043) */
  @key("workspaceId")
  id: WorkspaceId;

  /** Display name */
  name: string;

  /** Per-workspace collect write-key (x-collect-key) for the tracking snippet */
  collectKey: string;

  /** Physical postal address printed in the marketing email footer (CAN-SPAM
   * 15 U.S.C. §7704(a)(5)). Null until the workspace sets one; while it is empty, marketing email
   * cannot be scheduled, sent or published (409 postal_address_required, ADR 0156). */
  postalAddress: PostalAddress | null;

  /** The Workspace time zone (ADR 0057): the IANA name every analytics report counts its days
   * in. UTC until an Owner or Admin sets it. */
  timezone: TimeZoneName;

  /** Whether email reaches an address only once it holds a Confirmation (confirmed opt-in, ADR
   * 0013). Off until an Owner or Admin turns it on in the console, which needs the confirmation
   * email set up. */
  requireConfirmedOptIn: boolean;

  /** The Engagement tracking default (ADR 0120): whether a Destination with no Engagement tracking
   * consent recorded has its opens and clicks tracked. `track` until an Owner or Admin changes it. */
  engagementTrackingDefault: EngagementTrackingDecision;

  /** Whether the click of a tracked link adds a Link identity token to a destination on one of
   * `linkIdentityHosts` (ADR 0160), so the tracker there binds the anonymous visitor to the
   * recipient's contact. Off until an Owner or Admin turns it on. */
  linkIdentityEnabled: boolean;

  /** The hostnames of the Workspace's own sites, where its tracker runs: only an `https` link to
   * one of them gets a Link identity token. Each is matched exactly, so a subdomain is listed on its
   * own. */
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

  /** The public origin an AI agent connects to as `<mcpUrl>/mcp`: SPHERICON_MCP_URL when MCP has its
   * own host, otherwise the app origin. */
  mcpUrl: string;

  /** The public origin the tracker snippet loads `/t.js` from and posts `/collect` to:
   * SPHERICON_TRACKER_URL when the tracker has its own host, otherwise the app origin. */
  trackerUrl: string;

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

  /** When an Owner or Admin switched on the Two-factor requirement (ADR 0020);
   * null while every member may work without a Second factor. */
  secondFactorRequiredAt: Timestamp | null;

  /** When the authenticated User's grace under the Two-factor requirement ends:
   * 7 days after the later of the requirement's start and their Membership's
   * creation. Absent without a requirement or once the User has a Second factor.
   * After it, every request to this Workspace answers 403 with code
   * second_factor_required until the User enrolls one. */
  secondFactorGraceEndsAt: Timestamp | null;

  /** When the grace of the members the Workspace had when its Two-factor requirement was
   * switched on ends: 7 days after `secondFactorRequiredAt`. A later member's grace counts
   * from their joining. Absent without a requirement. */
  secondFactorRequirementGraceEndsAt: Timestamp | null;

  /** The Send cap the platform set on the Workspace, with its sends over the last 24 hours; null
   * when no Send cap applies. Read-only: no operation lets the Workspace change it. */
  sendCap: SendCap | null;

  /** Whether the authenticated User may open the Account link: true only for an
   * Owner, and only on an installation configured for it. */
  accountLinkAvailable: boolean;

  /** Creation timestamp */
  createdAt: Timestamp;

  /** The revision of the Workspace this answer shows (ADR 0119): a change of its settings names it. What the service keeps about it for itself (the service feed's position, the abuse detector's notices, the Setup checklist's completion) lives beside it (ADR 0168) and does not move it */
  revision: Revision;
}

/** A short-lived signed token that proves who the Owner is to the external account
 * page, with the address of that page. */
model SiteAccountLinkResource {
  /** Address of the external account page */
  url: string;

  /** Signed token (a JWT, EdDSA) naming the user, the Workspace and the role; it
   * expires within minutes. Verify it with the key set published at
   * /.well-known/jwks.json. */
  token: string;

  /** When the token expires */
  expiresAt: Timestamp;
}

/** A replacement postal address. Its country determines the required fields. */
model PostalAddressInput {
  /** ISO 3166-1 alpha-2 country code */
  country?: string;

  /** First address line */
  line1?: string;

  /** Second address line */
  line2?: string;

  /** Third address line */
  line3?: string;

  /** District or neighborhood */
  sublocality?: string;

  /** City or town */
  locality?: string;

  /** Region code where the country lists regions, otherwise its name */
  region?: string;

  /** Postal code */
  postalCode?: string;
}

/** Update a workspace. The id is immutable (it is the route key); the display name and the CAN-SPAM postal address can change. */
model SiteUpdateWorkspaceInput {
  /** The Workspace's `revision` the change was made on (ADR 0119): the one it was read with */
  revision: Revision;

  /** New display name */
  name: Name;

  /** Omit to keep the address, send null to clear it, or replace its fields. Clearing an address
   * while marketing email is armed is refused (ADR 0156). */
  postalAddress?: PostalAddressInput | null;
}

/** Turn confirmed opt-in on or off (ADR 0013) */
model SiteSetConfirmedOptInInput {
  /** The Workspace's `revision` the change was made on (ADR 0119): the one it was read with */
  revision: Revision;

  /** On: email reaches an address only once it holds a Confirmation. Turning it on affirms that
   * the Workspace's current mailable list consented, and records a `grandfathered` Confirmation
   * for every address mailable now; off keeps every Confirmation. */
  enabled: boolean;
}

/** Set the Engagement tracking default (ADR 0120) */
model SiteSetEngagementTrackingDefaultInput {
  /** The Workspace's `revision` the change was made on (ADR 0119): the one it was read with */
  revision: Revision;

  /** `track`: a Destination with no consent recorded is tracked; `dont_track`: it is tracked only
   * once it grants its consent. It decides every message rendered from then on, and every open or
   * click recorded from then on. */
  engagementTrackingDefault: EngagementTrackingDecision;
}

/** Set the Link identity token settings (ADR 0160) */
model SiteSetLinkIdentityInput {
  /** The Workspace's `revision` the change was made on (ADR 0119): the one it was read with */
  revision: Revision;

  /** On: the click of a tracked link adds the recipient's Link identity token to an `https`
   * destination on one of `linkIdentityHosts`. It cannot be on with no host listed (422). */
  linkIdentityEnabled: boolean;

  /** The hostnames of the Workspace's own sites, such as `shop.example.com`: each is normalized as
   * a Sending domain is (lower case, IDN as punycode, no trailing dot), and one that is not a
   * domain name is refused with 422. The list replaces the one stored. */
  @maxItems(25)
  linkIdentityHosts: LinkIdentityHost[];
}

/** A hostname a Link identity token may be added to a link of */
@minLength(1)
@maxLength(253)
scalar LinkIdentityHost extends string;

/** The texts the confirmation email goes out with while the Workspace sets none of its own: the
 * Instance's defaults naming the Workspace */
model SiteConfirmationEmailDefaults {
  /** The From name: the Workspace's name */
  fromName: string;

  /** The subject */
  subject: string;

  /** The introductory paragraph */
  intro: string;
}

/** The confirmation email of the Workspace (ADR 0013): the email a Confirmation request sends,
 * whose link records a Confirmation when the person presses Confirm. The Workspace sets its From,
 * subject and introductory paragraph; the Confirm button, the line that nothing happens if the
 * person did not ask, and the postal address when there is one are fixed. */
model SiteConfirmationEmailResource {
  /** The From address, on a verified Sending domain when it was saved; null until the email is
   * set up, and confirmed opt-in cannot be turned on before */
  fromEmail: EmailAddress | null;

  /** The From name; null while it is the default */
  fromName: string | null;

  /** The subject; null while it is the default */
  subject: string | null;

  /** The introductory paragraph; null while it is the default */
  intro: string | null;

  /** What a null name, subject or intro goes out as */
  defaults: SiteConfirmationEmailDefaults;

  /** The Workspace's revision this answer shows (ADR 0119): a change of the confirmation email names it */
  revision: Revision;
}

/** Set up the confirmation email */
model SiteUpdateConfirmationEmailInput {
  /** The Workspace's `revision` the change was made on (ADR 0119): the one it was read with */
  revision: Revision;

  /** The From address: 422 unless its domain is a verified Sending domain of the Workspace */
  fromEmail: EmailAddress;

  /** The From name, trimmed; omitted or blank, the default */
  fromName?: string;

  /** The subject, trimmed; omitted or blank, the default */
  subject?: string;

  /** The introductory paragraph, trimmed; omitted or blank, the default */
  intro?: string;
}

/** Create a Workspace (ADR 0043) */
model SiteCreateWorkspaceInput {
  /** Display name: free text, not unique */
  name: Name;
}

/** Delete a Workspace (ADR 0043): the typed name must equal the stored name. */
model SiteDeleteWorkspaceInput {
  /** The Workspace's name, typed to confirm the deletion */
  name: string;
}

/** A Workspace in its deletion window, as an Owner of it sees it (ADR 0043): frozen and
 * hidden, restorable until its data is erased. */
model SiteDeletedWorkspaceResource {
  /** The Workspace id */
  id: WorkspaceId;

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

/** Set the Workspace time zone */
model SiteWorkspaceTimezoneInput {
  /** The Workspace's `revision` the change was made on (ADR 0119): the one it was read with */
  revision: Revision;

  /** An IANA time zone name such as `Europe/Berlin`; the zone database decides what is valid */
  timezone: TimeZoneName;
}

/** A whole number of days the Attribution window lasts: 1 to 90 (ADR 0064) */
@minValue(1)
@maxValue(90)
scalar AttributionWindowDays extends int32;

/** The Workspace's revenue settings (ADR 0064): the Reporting currency every revenue figure is
 * in, and the Attribution window an Order may follow a click by. Every member reads them. */
model SiteRevenueSettingsResource {
  /** The Reporting currency; the currency of the first Order Completed unless an Owner or Admin
   * chooses one, and null with no figure shown before either */
  reportingCurrency: CurrencyCode | null;

  /** The Attribution window in whole days: 5 until set. A change affects only Orders that
   * arrive afterwards. */
  attributionWindowDays: AttributionWindowDays;

  /** The Workspace's revision this answer shows (ADR 0119): a change of the revenue settings names it */
  revision: Revision;
}

/** Change the revenue settings; a field left out stays as it is */
model SiteUpdateRevenueSettingsInput {
  /** The Workspace's `revision` the change was made on (ADR 0119): the one it was read with */
  revision: Revision;

  /** The Reporting currency, an ISO 4217 code */
  reportingCurrency?: CurrencyCode;

  /** The Attribution window in whole days */
  attributionWindowDays?: AttributionWindowDays;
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

  /** The Workspace's revision this answer shows (ADR 0119): a change of the Control group names it */
  revision: Revision;
}

/** Change the Control group; a field left out stays as it is. Turning it on starts a period, and
 * turning it off, changing its share or resetting it ends the running one: each period keeps its
 * own figures in the report. */
model SiteUpdateControlGroupInput {
  /** The Workspace's `revision` the change was made on (ADR 0119): the one it was read with */
  revision: Revision;

  /** Turn the Control group on or off */
  enabled?: boolean;

  /** The percentage of the Contacts it holds back: the share to turn the group on with, or a new share
   * of a group that is on, which starts a new period. A group that stays off takes none. */
  share?: ControlGroupShare;

  /** Draw a new group and start a new period, the share staying as it is; only while the group is on */
  reset?: boolean;
}

/** The Workspace's sending rules as /site shows them (ADR 0134, ADR 0137), with the Workspace's
 * revision. Every member reads them. */
model SiteSendingRulesResource {
  ...SendingRules;

  /** The Workspace's revision this answer shows (ADR 0119): a replacement of the rules names it */
  revision: Revision;
}

/** A Frequency cap as a replacement of the rules names it */
model FrequencyCapInput is FrequencyCap;

/** A day's hours of a Sending window as a replacement of the rules names them */
model SendingWindowHoursInput is SendingWindowHours;

/** A Sending window as a replacement of the rules names it */
model SendingWindowInput {
  /** The Channel it holds */
  channel: SendingWindowChannel;

  /** The country of the numbers it is for; null for every number on the Channel */
  country: CountryCode | null;

  /** The hours it is open, at most one entry per day; it must open at least once a week */
  @maxItems(7)
  hours: SendingWindowHoursInput[];
}

/** Replace the Workspace's sending rules as a whole: a cap or a window left out is removed */
model SiteReplaceSendingRulesInput {
  /** The Workspace's `revision` the change was made on (ADR 0119): the one it was read with */
  revision: Revision;

  /** Every Frequency cap, at most one per Channel and country */
  @maxItems(300)
  frequencyCaps: FrequencyCapInput[];

  /** Every Sending window, at most one per Channel and country */
  @maxItems(300)
  sendingWindows: SendingWindowInput[];
}

@route("/workspaces")
@tag("Site Workspaces")
namespace SiteWorkspaces {
  /** List workspaces owned by the authenticated user */
  @get
  op list():
    | {
        @statusCode statusCode: 200;
        @body body: SiteWorkspaceResource[];
      }
    | Problem;

  /** Create a Workspace; the authenticated User becomes its Owner. Names are free text
   * and need not be unique. An Unverified User is refused with 403 and code
   * `email_verification_required`. The creation is recorded as an Audit entry. */
  @post
  op create(@body body: SiteCreateWorkspaceInput):
    | {
        @statusCode statusCode: 201;
        @body body: SiteWorkspaceResource;
      }
    | Problem;

  /** List the Workspaces in their deletion window that the authenticated User owns, with
   * the date their data will be erased. Answered while an acceptance is pending, for the
   * account deletion form (ADR 0062). */
  @get
  @route("/deleted")
  @allowedWhileAcceptancePending
  op listDeleted():
    | {
        @statusCode statusCode: 200;
        @body body: SiteDeletedWorkspaceResource[];
      }
    | Problem;

  /** Delete a Workspace (Owner only). The typed name must equal the Workspace's name,
   * else 422. The Workspace is frozen at once and hidden: it answers 404 on its paths
   * and leaves every Member's list; an Owner restores it within 30 days. Recorded as an
   * Audit entry. Answered while an acceptance is pending (ADR 0062), so a User who solely owns
   * a Workspace can delete it and then their account; the Two-factor requirement still
   * applies. */
  @post
  @route("/{workspaceId}/delete")
  @requiresPermissions(#[Permission.workspaceDelete])
  @allowedWhileAcceptancePending
  op delete(
    @path workspaceId: WorkspaceId,
    @body body: SiteDeleteWorkspaceInput,
  ): SiteDeletedWorkspaceResource | Problem;

  /** Restore a Workspace in its deletion window (Owner only). It removes only the
   * pending-deletion freeze: a Workspace suspension or Staff hold stays. A deleted
   * Workspace is not exposed to anyone but its Owners, so a caller who is not an Owner
   * gets 404 as for an unknown one. A Workspace past its window, or already being
   * erased, answers 409; an erased one has no Owner left to ask, so it answers 404.
   * Recorded as an Audit entry. */
  @post
  @route("/deleted/{id}/restore")
  op restore(@path id: WorkspaceId): SiteWorkspaceResource | Problem;

  /** Leave a Workspace (any Role): the caller's own Membership is removed at once, with no
   * Owner involved (Leaving, ADR 0050). 409 when the caller is the only Owner: another
   * Member must become Owner, or the Workspace be deleted, first. Recorded as an Audit
   * entry with the caller as actor. */
  @post
  @route("/{workspaceId}/leave")
  @requiresPermissions(#[])
  op leave(@path workspaceId: WorkspaceId): NoContentResponse | Problem;

  /** Read one Workspace the caller is a member of, as the list shows it: what its settings pages
   * edit, with its revision (ADR 0119). */
  @get
  @route("/{workspaceId}")
  @requiresPermissions(#[])
  op get(@path workspaceId: WorkspaceId): SiteWorkspaceResource | Problem;

  /** Rename a workspace or change its postal address (Owner and Admin only). The id
   * never changes. */
  @put
  @route("/{workspaceId}")
  @requiresPermissions(#[Permission.workspaceUpdate])
  op update(
    @path workspaceId: WorkspaceId,
    @body body: SiteUpdateWorkspaceInput,
  ): SiteWorkspaceUpdateResult | Problem;

  /** Turn confirmed opt-in on or off (Owner and Admin, ADR 0013); only a person does it, here:
   * neither `/api` nor MCP changes it. Turning it on records a `grandfathered` Confirmation for
   * every email address of a Contact that is mailable now (no Suppression, no opt-out of
   * everything, no Confirmation yet), each with its `marketing.confirmed` Event recorded as
   * history that starts no Automation and reaches no webhook, before the policy turns on. It is
   * refused with 409 `confirmation_email_required` while the confirmation email is not set up.
   * Turning it on while it is on, or off while it is off, changes nothing. A change is one Audit
   * entry carrying the number of Confirmations it recorded. */
  @put
  @route("/{workspaceId}/confirmed-opt-in")
  @requiresPermissions(#[Permission.workspaceUpdate])
  op setConfirmedOptIn(
    @path workspaceId: WorkspaceId,
    @body body: SiteSetConfirmedOptInInput,
  ): SiteWorkspaceResource | Problem;

  /** Set the Engagement tracking default (Owner and Admin, ADR 0120): whether a Destination with no
   * Engagement tracking consent recorded is tracked. Only a person changes it, here: neither `/api`
   * nor MCP does. It decides every message rendered from then on and every open or click recorded
   * from then on. Setting the value it has changes nothing. A change is recorded as an Audit entry. */
  @put
  @route("/{workspaceId}/engagement-tracking-default")
  @requiresPermissions(#[Permission.workspaceUpdate])
  op setEngagementTrackingDefault(
    @path workspaceId: WorkspaceId,
    @body body: SiteSetEngagementTrackingDefaultInput,
  ): SiteWorkspaceResource | Problem;

  /** Set the Link identity token settings (Owner and Admin, ADR 0160): the switch and the
   * hostnames of the Workspace's sites. Only a person changes them, here: neither `/api` nor MCP
   * does. Turning it on with no host is refused with 422. A change is recorded as an Audit entry. */
  @put
  @route("/{workspaceId}/link-identity")
  @requiresPermissions(#[Permission.workspaceUpdate])
  op setLinkIdentity(
    @path workspaceId: WorkspaceId,
    @body body: SiteSetLinkIdentityInput,
  ): SiteWorkspaceResource | Problem;

  /** Read the confirmation email's settings (Owner and Admin, ADR 0013) */
  @get
  @route("/{workspaceId}/confirmation-email")
  @requiresPermissions(#[Permission.workspaceUpdate])
  op getConfirmationEmail(@path workspaceId: WorkspaceId):
    | SiteConfirmationEmailResource
    | Problem;

  /** Set up the confirmation email (Owner and Admin, ADR 0013): its From, an address on a verified
   * Sending domain of the Workspace (422 otherwise), its name, the subject and the introductory
   * paragraph. A change is recorded as an Audit entry. */
  @put
  @route("/{workspaceId}/confirmation-email")
  @requiresPermissions(#[Permission.workspaceUpdate])
  op updateConfirmationEmail(
    @path workspaceId: WorkspaceId,
    @body body: SiteUpdateConfirmationEmailInput,
  ): SiteConfirmationEmailResource | Problem;

  /** Switch the Two-factor requirement on (owner and admin only): every User with a
   * Membership must then have a Second factor. Switching it on while it is already on keeps
   * the original start, so no one's grace restarts. A change is recorded as an Audit entry. */
  @put
  @route("/{workspaceId}/second-factor-requirement")
  @requiresPermissions(#[Permission.secondFactorManage])
  op requireSecondFactor(
    @path workspaceId: WorkspaceId,
    @body body: RevisionInput,
  ): SiteWorkspaceResource | Problem;

  /** Switch the Two-factor requirement off (owner and admin only). It is the one operation a
   * User withheld by the requirement may still perform in the Workspace, so an Owner or Admin
   * without a Second factor is never locked out of lifting it (ADR 0020). A change is recorded
   * as an Audit entry. */
  @delete
  @route("/{workspaceId}/second-factor-requirement")
  @allowedWhileWithheld
  @requiresPermissions(#[Permission.secondFactorManage])
  op liftSecondFactorRequirement(@path workspaceId: WorkspaceId):
    | SiteWorkspaceResource
    | Problem;

  /** Set the Workspace time zone (Owner and Admin only), the zone of every Report day (ADR 0057). 422 for
   * a name the zone database does not know. A change is recorded as an Audit entry and applies
   * to all history at once. */
  @put
  @route("/{workspaceId}/timezone")
  @requiresPermissions(#[Permission.workspaceTimezone])
  op setTimezone(
    @path workspaceId: WorkspaceId,
    @body body: SiteWorkspaceTimezoneInput,
  ): SiteWorkspaceResource | Problem;

  /** Mint an Account link token (Owner only). Answers 404 when the installation has no
   * Account link configured. */
  @post
  @route("/{workspaceId}/account-link")
  @requiresPermissions(#[Permission.accountLinkOpen])
  op accountLink(@path workspaceId: WorkspaceId):
    | SiteAccountLinkResource
    | Problem;

  /** Read the Workspace's revenue settings: the Reporting currency (null until set) and the
   * Attribution window. Open to every member. */
  @get
  @route("/{workspaceId}/revenue-settings")
  @requiresPermissions(#[])
  op getRevenueSettings(@path workspaceId: WorkspaceId):
    | SiteRevenueSettingsResource
    | Problem;

  /** Change the Reporting currency and the Attribution window (Owner and Admin only, Permission
   * `revenue:configure`, ADR 0061). 422 for a currency code that is not in ISO 4217 or a window
   * outside its bounds. Every change is recorded as an Audit entry naming who changed what. */
  @put
  @route("/{workspaceId}/revenue-settings")
  @requiresPermissions(#[Permission.revenueConfigure])
  op updateRevenueSettings(
    @path workspaceId: WorkspaceId,
    @body body: SiteUpdateRevenueSettingsInput,
  ): SiteRevenueSettingsResource | Problem;

  /** Read the Workspace's Control group (ADR 0163): whether it is on, its share and when its
   * period began. Open to every member. */
  @get
  @route("/{workspaceId}/control-group")
  @requiresPermissions(#[])
  op getControlGroup(@path workspaceId: WorkspaceId):
    | SiteControlGroupResource
    | Problem;

  /** Turn the Control group on or off, change its share or reset it (Owner and Admin only,
   * Permission `revenue:configure`). Turning it on, a new share and a reset start a new period with a
   * new group; turning it off ends the period. The console advises a period of at least 30 days.
   * 422 for a share outside 1 to 20, or for a reset or a share in the change that turns the group off;
   * 409 for a reset or a share of a group that is off and stays off. A change is recorded as an Audit
   * entry; one that changes nothing records none. */
  @put
  @route("/{workspaceId}/control-group")
  @requiresPermissions(#[Permission.revenueConfigure])
  op updateControlGroup(
    @path workspaceId: WorkspaceId,
    @body body: SiteUpdateControlGroupInput,
  ): SiteControlGroupResource | Problem;

  /** Read the Control group report (ADR 0163): per period, the Contacts of the Control group and of
   * the rest, their revenue per Contact, the share of them that ordered and their Orders per
   * Contact, with each difference and its 95% confidence interval. Open to every member. */
  @get
  @route("/{workspaceId}/control-group/report")
  @requiresPermissions(#[])
  op getControlGroupReport(@path workspaceId: WorkspaceId):
    | ControlGroupReport
    | Problem;

  /** Read the Workspace's sending rules (ADR 0134, ADR 0137): its Frequency caps and its Sending
   * windows. Open to every member. */
  @get
  @route("/{workspaceId}/sending-rules")
  @requiresPermissions(#[])
  op getSendingRules(@path workspaceId: WorkspaceId):
    | SiteSendingRulesResource
    | Problem;

  /** Replace the Workspace's sending rules as a whole (Owner and Admin only): its Frequency caps and
   * its Sending windows. Only a person changes them, here: neither `/api` nor MCP does. 422 for a
   * window that never opens in a week, a window on a Channel that has none, a country on a Channel
   * other than a phone's, a cap with a maximum and no period or the reverse, or two caps or windows
   * for one Channel and country. A change is recorded as an Audit entry; a replacement that changes
   * nothing records none. */
  @put
  @route("/{workspaceId}/sending-rules")
  @requiresPermissions(#[Permission.workspaceUpdate])
  op replaceSendingRules(
    @path workspaceId: WorkspaceId,
    @body body: SiteReplaceSendingRulesInput,
  ): SiteSendingRulesResource | Problem;
}

/** The longest text the SMS provider sends (Twilio: 1,600 characters in GSM-7, 700 in UCS-2) */
model SiteSmsLengthLimit {
  /** The most characters of a text in GSM-7, an extension character counting two */
  gsm7: int32;

  /** The most characters of a text in UCS-2, counted in UTF-16 code units */
  ucs2: int32;
}
