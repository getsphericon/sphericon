using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;

namespace Sphericon;

/**
 * The fields of a Contact the frontend edits, each as its input holds it (ADR 0203): a text the
 * contact has none of is `''`, an unchosen time zone, country or birthday is `null`. They are a new
 * contact's defaults. The server checks the address, the locale and the photo URL, and refuses one
 * at its path.
 */
model SiteContactFields {
  /** Email address, an alias key */
  @maxLength(320)
  email: string = "";

  /** Phone number, an alias key, stored in E.164 (`+14155550100`). A number without a country code
   * is read with the contact's `country`; one that does not parse is refused on `phone` */
  phone: string = "";

  /** First name */
  @maxLength(255)
  firstName: string = "";

  /** Last name */
  @maxLength(255)
  lastName: string = "";

  /** IANA time zone identifier */
  @untrusted
  timeZone: TimeZoneName | null = null;

  /** ISO 3166-1 alpha-2 country code */
  @untrusted
  country: CountryCode | null = null;

  /** BCP 47 language tag of the language the contact reads in (`de`, `pt-BR`) */
  @maxLength(35)
  @untrusted
  locale: string = "";

  /** Date of birth */
  @untrusted
  birthday: plainDate | null = null;

  /** City */
  @maxLength(255)
  @untrusted
  city: string = "";

  /** https URL of the contact's photo */
  @maxLength(2048)
  @untrusted
  avatar: string = "";

  /** The labels the contact carries, ordered by name: a write sets the complete set, a new tag created on first use */
  tags: string[] = #[];
}

/** The fields of a Contact the frontend edits, as a response and an update carry them: every one given */
@withoutDefaultValues
model SiteContactFieldsAsIs {
  ...SiteContactFields;
}

/** How and when a contact's email address was verified (ADR 0428). It says nothing about consent */
model SiteEmailVerification {
  /** How it was verified */
  via: EmailVerifiedVia;

  /** When it was verified */
  verifiedAt: Timestamp;

  /** Whether the person confirmed it through a link of a Captured message: it then counts only for sends that a Test inbox captures */
  captured: boolean;
}

/** Contact resource used by the site UI */
@resource("contacts")
@segment("contacts")
@parentResource(SiteWorkspaceResource)
model SiteContactResource {
  /** Unique identifier */
  @key("contactId")
  id: EntityId;

  /** The customer's own user id — an alias key. May be null. The tracker and /api write it */
  @untrusted
  subjectId: string | null;

  ...SiteContactFieldsAsIs;

  /** How and when the email address was verified; null while it is not, and without an address. The frontend does not write it (ADR 0428) */
  emailVerification: SiteEmailVerification | null;

  /** Typed custom field values keyed by the field's machine key. The tracker and /api write them, and an update the ones a Member changed */
  customFields: JsonObject | null;

  /** What brought the contact first: its earliest visit seen or ad lead, a direct visit included. Null
   * when unknown: no visit or lead was seen, as of an imported contact or one that refused tracking, which is not `direct` */
  firstSource: ContactSource | null;

  /** What brought the contact last: its latest visit or ad lead that was not direct, and a direct one only
   * when there is no other. Null when unknown. A change of the sources alone does not move `updatedAt` or `revision` */
  lastSource: ContactSource | null;

  /** The revision of the state this answer shows (ADR 0119): an update may carry it, and it is ignored (ADR 0205). Every write of the contact moves it: an update, an Identify or import that changes it, a tag applied or removed */
  revision: Revision;

  /** Creation timestamp */
  createdAt: Timestamp;

  /** Last update timestamp */
  updatedAt: Timestamp;
}

/**
 * Site request body for creating a contact: the fields the frontend edits, each from its default
 * (ADR 0203). /api creates a contact with its subject id and custom fields, and tags it through its
 * own operations. A field left out takes its default.
 */
model SiteCreateContactInput {
  ...OptionalProperties<SiteContactFields>;
}

/**
 * Site request body for updating a contact: the fields the frontend edits, written whole (ADR 0203).
 * A `''` text clears it, a `null` time zone, country or birthday clears it, and the tags are the
 * complete set. Of the custom fields it takes the changed ones alone (ADR 0415). The subject id is the
 * tracker's and /api's: an update keeps it. The read's other members are taken and ignored (ADR 0206).
 */
@takesTheRead(SiteContactResource)
model SiteUpdateContactInput {
  ...SiteContactFieldsAsIs;

  /**
   * The custom field values the Member changed, keyed by the field's machine key. A key left out
   * keeps its value; a `null` or a blank text clears it. A value the field's type does not read is
   * refused at `customFields.<key>`, and so is a key the workspace has no custom field of. A value
   * sent as it is stored is kept as it is, whatever the field's type
   */
  customFields?: JsonObject | null;
}

/** How a Privacy request lookup read the address typed: as an email address, or as a phone number */
enum SiteHoldingsAddressKind {
  email_address,
  phone_number,
}

/**
 * What a Workspace holds for one email address or phone number (a Privacy request lookup): counts,
 * and the refusals that still stand for it, which outlive an Erasure (ADR 0141). Nothing held is all
 * zeros, empty lists and `contactHeld: false`. A phone number is matched as it is and by its hash,
 * the form an Erasure keeps it in, and is never in the answer.
 */
model SiteContactHoldings {
  /** How the address typed was read */
  addressKind: SiteHoldingsAddressKind;

  /** Whether a Contact holds the address or number */
  contactHeld: boolean;

  /** Events of the Contact holding the address or number, or carrying it */
  events: int32;

  /** Delivery records (outbound messages) to the address or number */
  deliveryRecords: int32;

  /** WhatsApp user ids kept for the number, or for the Contact holding the address or number */
  whatsappUserIds: int32;

  /** Unsubscribes on the address or number */
  unsubscribes: int32;

  /** Suppressions on the address or number, lifted ones included */
  suppressions: int32;

  /** Captured messages (Test inbox) sent to the address, a count, never their content; 0 on a phone number */
  capturedMessages: int32;

  /** Business event deliveries that wait or have failed and name the address or number, a count, never their content */
  unsettledDeliveries: int32;

  /** The opt-outs that stand for the address or number, oldest first */
  standingOptOuts: SiteHeldOptOut[];

  /** The Suppressions that stand for the address or number (not lifted), oldest first */
  activeSuppressions: SiteHeldSuppression[];

  /** The Engagement tracking refusals (`denied`) that stand for the address or number, in the order they were first recorded */
  trackingRefusals: SiteHeldTrackingRefusal[];
}

/** An opt-out that stands for a looked-up address or number: what it is of, how and when the person stopped */
model SiteHeldOptOut {
  /** The Channel the opt-out is on */
  channel: ChannelStateChannel;

  /** The Sending source opted out of */
  sendingSource: SendingSource;

  /** The name of the Automation of an `automation` source, archived or not; null on every other kind */
  automationName: string | null;

  /** The name of the Topic of a `topic` source, archived or not; null on every other kind */
  topicName: string | null;

  /** How the person stopped; null on an opt-out recorded before every opt-out said how */
  via: OptOutVia | null;

  /** When the opt-out was recorded */
  optedOutAt: Timestamp;
}

/** A Suppression that stands for a looked-up address or number */
model SiteHeldSuppression {
  /** The Channel the Suppression is on */
  channel: SuppressionChannel;

  /** Why the destination is suppressed */
  reason: SuppressionReason;

  /** When the Suppression was recorded */
  suppressedAt: Timestamp;
}

/**
 * An Engagement tracking refusal that stands for a looked-up address or number (ADR 0120). It
 * carries no time: its row is rewritten when its Destination changes form (an Erasure keeps a
 * number by its hash), so the time it holds is not the refusal's.
 */
model SiteHeldTrackingRefusal {
  /** The Channel the refusal is on */
  channel: EngagementTrackingChannel;

  /** Who recorded the refusal */
  provenance: EngagementTrackingProvenance;
}

/**
 * Narrows the Contacts list. Each parameter takes the values the list's filter of that name picks:
 * the list's state is its query as it is.
 */
model SiteContactsListFilter {
  /** Keeps the contacts whose email address, first name or last name contains this text, ignoring case */
  @query search?: string;

  /** Keeps the contacts that carry any of these Tags, by exact name */
  @query(#{ explode: true }) tags?: string[];

  /** Keeps the contacts in any of these countries */
  @query(#{ explode: true }) country?: CountryCode[];

  /** The Channel `channelState` is asked on; any Channel when absent. It narrows nothing by itself */
  @query channel?: ChannelStateChannel;

  /** Keeps the contacts whose `ChannelState` on `channel` is one of these; every state when absent. Without `channel`, a contact is kept by its state on any one Channel, but by `none` only when it has no Destination on any Channel */
  @query(#{ explode: true }) channelState?: ChannelState[];

  /** Keeps the contacts whose email address has left one of these Topics (ADR 0276): an opt-out of exactly it, so a contact that left another Topic, an Automation, all Broadcasts or everything is not kept. A Topic of another Workspace keeps nobody; every contact when absent */
  @query(#{ explode: true }) leftTopic?: EntityId[];

  /** Keeps the contacts created at this time or later */
  @query createdAfter?: Timestamp;

  /** Keeps the contacts last changed at this time or later */
  @query updatedAfter?: Timestamp;
}

/** A contact as the site's list shows it: with its `ChannelState` on each Channel (ADR 0213), which the list filters by */
model SiteContactListItem {
  ...SiteContactResource;

  /** The contact's `ChannelState` on email */
  emailState: ChannelState;

  /** The contact's `ChannelState` on sms */
  smsState: ChannelState;

  /** The contact's `ChannelState` on Telegram */
  telegramState: ChannelState;

  /** The contact's `ChannelState` on WhatsApp */
  whatsappState: ChannelState;
}

/**
 * A trait of a new contact's email address worth a look; the contact is created all the same.
 * `email_typo`: the address's domain looks like a typo of a big mailbox domain. The address is
 * never corrected, and `suggestedEmail` holds the address it likely meant.
 */
enum SiteContactCreateWarning {
  email_typo,
}

/** A created contact, with what of its email address is worth a look */
model SiteCreatedContact {
  ...SiteContactResource;

  /** What of the email address is worth a look, empty when nothing is */
  warnings: SiteContactCreateWarning[];

  /** The address the contact likely meant, set with the `email_typo` warning; null otherwise */
  suggestedEmail: EmailAddress | null;
}

/** What the Contacts list is ordered by */
enum SiteContactsSort {
  createdAt,
  email,
}

/** Filter and order of the Contacts list. The order is the list's alone: an action on everything the list matches takes the filter only */
model SiteContactsListQuery {
  ...SiteContactsListFilter;

  /** What the list is ordered by; the default is the id, ascending (ADR 0342). Contacts equal in it are ordered by id, and by email a Contact without one comes last, in both directions */
  @query sort?: SiteContactsSort;

  /** The direction of the order; the default is asc by id or by email, desc, the newest first, by a time */
  @query direction?: SortDirection;
}

@tag("Site Contacts")
interface SiteContacts
  extends WorkspaceCrud<
      SiteContactResource,
      SiteCreateContactInput,
      SiteUpdateContactInput,
      #[],
      #[],
      #[Permission.contactsErase],
      SiteContactsListQuery,
      SiteContactListItem,
      SiteCreatedContact
    > {}

@@doc(
  SiteContacts.delete,
  "Erase a contact (GDPR Art. 17): its personal data is removed, delivery records are anonymized and its opt-outs survive. Owner or admin only."
);

/** The email address a Privacy request names. It travels in the body, never in a URL (ADR 0330). */
model SitePrivacyRequestInput {
  /**
   * The email address, as typed. The schema checks no format: the server trims and lowercases it,
   * and refuses it (400) unless it is a single plain address.
   */
  @minLength(1)
  @maxLength(320)
  email: string;
}

/** The email address or phone number a Privacy request lookup names */
model SitePrivacyLookupInput {
  /**
   * The email address or the phone number, as typed. The schema checks no format: the server
   * reads a value with an `@` as an email address, trimmed and lowercased, and any other as a
   * phone number with its country code, and refuses it (400) unless it is a single plain address
   * or a valid number.
   */
  @minLength(1)
  @maxLength(320)
  address: string;
}

/** The person a Privacy request erases. The address travels in the body, never in a URL (ADR 0330). */
model SitePrivacyErasureInput {
  ...SitePrivacyLookupInput;
}

@tag("Site Contacts")
namespace SitePrivacyLookups {
  /**
   * Look up what the Workspace holds for one email address or phone number (a Privacy request):
   * counts, and the opt-outs, Suppressions and tracking refusals that still stand for it. An address
   * nothing holds answers with zeros and empty lists, not 404. The address travels in the body, so
   * that no personal data is in a URL. It reads and stores nothing. Owner or admin only.
   */
  @post
  @requiresPermissions(#[Permission.contactsErase])
  @effect("read")
  @action("privacy-lookups")
  @autoRoute
  op create(
    ...ResourceParameters<SiteWorkspaceResource>,
    @body body: SitePrivacyLookupInput,
  ): SiteContactHoldings | SiteErrorResponse;
}

@tag("Site Contacts")
namespace SitePrivacyErasures {
  /**
   * Erase by email address or phone number (GDPR Art. 17, a Privacy request), the same Erasure as
   * deleting a contact: personal data is removed, delivery records to the address
   * are anonymized and opt-outs survive, those of a number by its hash. It needs no contact and
   * succeeds also when nothing holds the address. Owner or admin only.
   */
  @post
  @requiresPermissions(#[Permission.contactsErase])
  @action("privacy-erasures")
  @autoRoute
  op create(
    ...ResourceParameters<SiteWorkspaceResource>,
    @body body: SitePrivacyErasureInput,
  ): NoContentResponse | SiteErrorResponse;
}

@tag("Site Contacts")
namespace SitePrivacyDataExports {
  /**
   * Export everything held about the contact that holds one email address (a Privacy request) as a
   * streamed JSON download, as the export of a contact by id does. Owners and admins only.
   */
  @post
  @requiresPermissions(#[Permission.contactsExport])
  @action("privacy-data-exports")
  @autoRoute
  op create(
    ...ResourceParameters<SiteWorkspaceResource>,
    @body body: SitePrivacyRequestInput,
  ): ContactExportDownload | SiteErrorResponse;
}

@tag("Site Contacts")
namespace SiteContactDataExports {
  /**
   * Export everything held about one contact as a streamed JSON download. Owners and admins only.
   */
  @post
  @requiresPermissions(#[Permission.contactsExport])
  @action("data-exports")
  @autoRoute
  op create(...ResourceParameters<SiteContactResource>):
    | ContactExportDownload
    | SiteErrorResponse;
}

/** Keep the contact in the path. Where both contacts have a key, choose whose value to keep. */
model SiteContactMergeChoice {
  otherId: EntityId;
  takeEmail: boolean;
  takePhone: boolean;
  takeSubjectId: boolean;
}

/** A refusal on a dropped destination that follows the person to the kept destination. */
model SiteMergeRefusal {
  channel: string;
  scope: string;
  sourceId: string;
}

/** The effects of a merge. A change to either profile or these effects invalidates the token. */
model SiteContactMergePreview {
  token: string;
  droppedKeys: string[];
  refusals: SiteMergeRefusal[];
  endingEnrollments: EntityId[];
  events: int32;
  orders: int32;
  messages: int32;
  enrollments: int32;
}

/** Confirm the exact preview, with the choices that produced it. */
model SiteContactMergeInput {
  choice: SiteContactMergeChoice;
  token: string;
}

@tag("Site Contacts")
namespace SiteContactMerges {
  /** Preview a merge into this contact without changing either contact. */
  @post
  @requiresPermissions(#[Permission.contactsMerge])
  @effect("read")
  @action("merge-previews")
  @autoRoute
  op preview(
    ...ResourceParameters<SiteContactResource>,
    @body body: SiteContactMergeChoice,
  ): SiteContactMergePreview | SiteErrorResponse;

  /** Move the other contact's history into this contact and delete the other contact permanently. */
  @post
  @requiresPermissions(#[Permission.contactsMerge])
  @action("merges")
  @autoRoute
  op create(
    ...ResourceParameters<SiteContactResource>,
    @body body: SiteContactMergeInput,
  ): NoContentResponse | SiteErrorResponse;
}
