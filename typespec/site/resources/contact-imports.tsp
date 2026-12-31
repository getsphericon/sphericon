using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;

namespace Sphericon;

/** An alias key a column of an import fills, by the contract's name (ADR 0002) */
enum ContactImportKey {
  subjectId,
  email,
  phone,
}

/** A core attribute a column of an import writes, by the contract's name (ADR 0072) */
enum ContactImportAttribute {
  ...ContactCoreField,
}

/**
 * How a column writes its dates, which the Member chooses (ADR 0138): a date by the order of its
 * day, month and year and their separator, or `rfc3339` for a date and time with its offset. A date
 * without an offset is read in the Workspace time zone.
 */
enum ContactImportDateFormat {
  isoDate: "yyyy-mm-dd",
  dayMonthYearSlash: "dd/mm/yyyy",
  dayMonthYearDot: "dd.mm.yyyy",
  dayMonthYearDash: "dd-mm-yyyy",
  monthDayYearSlash: "mm/dd/yyyy",
  monthDayYearDot: "mm.dd.yyyy",
  monthDayYearDash: "mm-dd-yyyy",
  rfc3339: "rfc3339",
}

/** The character a file's numbers write their decimals after: a point (`.`) or a comma (`,`) */
enum ContactImportDecimalSeparator {
  point,
  comma,
}

/** The character a file's cells are separated by, detected at upload */
enum ContactImportDelimiter {
  comma,
  semicolon,
  tab,
}

/**
 * Where an import stands: `uploaded` until a mapping is saved, `ready` to run, `running` while its
 * job writes the rows, then `done`; `cancelled` and `failed` end it early, keeping what it wrote.
 */
enum ContactImportProgressState {
  uploaded,
  ready,
  running,
  cancelled,
  failed,
  done,
}

/** A column whose cells fill an alias key */
model ContactImportKeyColumn {
  kind: "key";

  /** The alias key the cells fill */
  key: ContactImportKey;
}

/** A column whose cells write a core attribute */
model ContactImportAttributeColumn {
  kind: "attribute";

  /** The attribute the cells write */
  attribute: ContactImportAttribute;

  /** How the cells write a date: required for `birthday`, null for any other attribute */
  dateFormat: ContactImportDateFormat | null;
}

/** A column whose cells write a Custom field the Workspace has, by its key */
model ContactImportCustomFieldColumn {
  kind: "customField";

  /** The Custom field's key */
  key: string;

  /** How the cells write a date: required for a `datetime` field, null for any other type */
  dateFormat: ContactImportDateFormat | null;
}

/**
 * A column whose cells write a Custom field the import creates (ADR 0138): its key, its label and
 * the type the Member chooses, created when the import runs. Mapping one needs
 * `custom_fields:manage`; a key the Workspace has already is refused.
 */
model ContactImportNewCustomFieldColumn {
  kind: "newCustomField";

  /** The new field's key, which a Contact's values and a Condition address it by */
  key: string;

  /** The new field's display name */
  label: Name;

  /** The type the cells are read in */
  type: CustomFieldType;

  /** How the cells write a date: required for a `datetime` field, null for any other type */
  dateFormat: ContactImportDateFormat | null;
}

/** A column whose cells name the Tags a row adds, separated by commas; a Tag holding a comma is quoted */
model ContactImportTagsColumn {
  kind: "tags";
}

/** A column skipped by the mapping */
model ContactImportIgnoreColumn {
  kind: "ignore";
}

/** A column whose mapping decision is still required */
model ContactImportUndecidedColumn {
  kind: "undecided";
}

/** The Channel of a refusal column: its Destination is the row's email address or phone, or on Telegram the users of the Contact's Bindings */
enum ContactImportRefusalChannel {
  ...SiteAnalyticsChannel,
}

/** The Channel of a consent or Engagement tracking column: its Destination is the row's email address or phone */
enum ContactImportConsentChannel {
  email,
  sms,
  whatsapp,
}

/**
 * What a value of a refusal column records: an Unsubscribe of `everything`, of `broadcasts`
 * (not on SMS, where a person stops everything) or of one Topic (`unsubscribeTopic`, email only,
 * ADR 0276: the Topic is the value's `topicId`), recorded as imported, which only the person can
 * lift; or a Suppression of the `manual` reason, which needs `suppressions:manage`
 */
enum ContactImportRefusal {
  unsubscribeEverything,
  unsubscribeBroadcasts,
  unsubscribeTopic,
  suppression,
}

/** A cell value of a refusal column and what it records */
model ContactImportRefusalValue {
  /** The value, matched ignoring case and the spaces around it, as a whole cell or as one item of a cell holding a comma-separated list */
  @minLength(1)
  @maxLength(255)
  value: string;

  refusal: ContactImportRefusal;

  /** The Topic an `unsubscribeTopic` refusal leaves: a Topic of the Workspace that is not archived. Null on any other refusal */
  topicId: EntityId | null;
}

/**
 * A column of the old platform's refusals: a row whose cell is one of the listed values records
 * that refusal at its Destination on the Channel, whether its Contact is new or not; any other
 * value records nothing
 */
model ContactImportRefusalColumn {
  kind: "refusal";
  channel: ContactImportRefusalChannel;

  /** The values that mean a refusal, each with what it records */
  @minItems(1)
  @maxItems(50)
  values: ContactImportRefusalValue[];
}

/**
 * The evidence of the consent a consent column records (ADR 0077): each part read from the column
 * it names on each row, or else given once for every row as text, trimmed. A write that names a
 * part's column ignores its text, which reads `''` then (ADR 0206). A proposal leaves a part it has
 * no source for blank with no column (the wording and brand of an export's Confirmations), and the
 * mapping is not saved until the Member gives it
 */
model ContactImportConsentEvidence {
  /** The consent wording the person was shown and agreed to; `''` when a column holds it */
  @maxLength(2000)
  wording: string;

  /** The column, counted from 0, whose cell is the wording; null when the wording is given */
  wordingColumn: int32 | null;

  /** Where the consent was collected; `''` when a column holds it */
  @maxLength(500)
  source: string;

  /** The column, counted from 0, whose cell is the source; null when the source is given */
  sourceColumn: int32 | null;

  /** The brand the person agreed to hear from; `''` when a column holds it */
  @maxLength(255)
  brand: string;

  /** The column, counted from 0, whose cell is the brand; null when the brand is given */
  brandColumn: int32 | null;
}

/**
 * A column of the consent the Workspace collected: a row whose cell is one of the listed values
 * records an imported Confirmation of its Destination on the Channel, which lifts no refusal; any
 * other value records nothing
 */
model ContactImportConsentColumn {
  kind: "consent";
  channel: ContactImportConsentChannel;

  /** The values that mean consent, matched ignoring case and the spaces around them */
  @minItems(1)
  @maxItems(50)
  values: string[];

  evidence: ContactImportConsentEvidence;
}

/**
 * A column of Engagement tracking consent (ADR 0120): a row whose cell is one of the granted values
 * records a grant at its Destination on the Channel, one of the denied values a refusal; any other
 * value records nothing
 */
model ContactImportEngagementTrackingColumn {
  kind: "engagementTracking";
  channel: ContactImportConsentChannel;

  /** The values that mean tracking is granted */
  @maxItems(50)
  granted: string[];

  /** The values that mean tracking is denied */
  @maxItems(50)
  denied: string[];
}

/**
 * A column of when the fact of a refusal, consent or Engagement tracking column occurred (ADR
 * 0154), so an older fact does not override a newer one: a time blank, unreadable or later than the
 * run is dropped and reported, and the fact recorded as occurring now
 */
model ContactImportTimeColumn {
  kind: "time";

  /** The refusal, consent or Engagement tracking column it times, counted from 0; required, null only while the Member has not chosen it */
  of: int32 | null;

  /** How the cells write their dates, a date without an offset read in the Workspace time zone; required, null only while the Member has not chosen it */
  dateFormat: ContactImportDateFormat | null;
}

/**
 * A column saying whether each row's email address is a Verified address (ADR 0428): a row whose
 * cell is one of the listed values verifies the address it names, with the origin `import`. Any other
 * value changes nothing: a new Contact stays unverified and a known one keeps what it had, since an
 * import takes no verified address back. A value on a row with no email address is dropped and
 * reported (`noDestination`). A mapping has at most one such column.
 */
model ContactImportEmailVerifiedColumn {
  kind: "emailVerified";

  /** The values that mean yes, matched ignoring case and the spaces around them */
  @minItems(1)
  @maxItems(50)
  values: string[];
}

model ContactImportEmailVerifiedColumnInput is ContactImportEmailVerifiedColumn;
model ContactImportConsentEvidenceInput is ContactImportConsentEvidence;
model ContactImportRefusalValueInput is ContactImportRefusalValue;

/** A column of the old platform's refusals, as a request writes it */
model ContactImportRefusalColumnInput {
  kind: "refusal";
  channel: ContactImportRefusalChannel;

  /** The values that mean a refusal, each with what it records */
  @minItems(1)
  @maxItems(50)
  values: ContactImportRefusalValueInput[];
}

/** A column of the consent the Workspace collected, as a request writes it */
model ContactImportConsentColumnInput {
  kind: "consent";
  channel: ContactImportConsentChannel;

  /** The values that mean consent, matched ignoring case and the spaces around them */
  @minItems(1)
  @maxItems(50)
  values: string[];

  evidence: ContactImportConsentEvidenceInput;
}

model ContactImportEngagementTrackingColumnInput
  is ContactImportEngagementTrackingColumn;
model ContactImportTimeColumnInput is ContactImportTimeColumn;

model ContactImportKeyColumnInput is ContactImportKeyColumn;
model ContactImportAttributeColumnInput is ContactImportAttributeColumn;
model ContactImportCustomFieldColumnInput is ContactImportCustomFieldColumn;
model ContactImportNewCustomFieldColumnInput
  is ContactImportNewCustomFieldColumn;
model ContactImportTagsColumnInput is ContactImportTagsColumn;
model ContactImportIgnoreColumnInput is ContactImportIgnoreColumn;
model ContactImportUndecidedColumnInput is ContactImportUndecidedColumn;

/** What a column of the file is, by `kind` */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union ContactImportColumn {
  key: ContactImportKeyColumn,
  attribute: ContactImportAttributeColumn,
  customField: ContactImportCustomFieldColumn,
  newCustomField: ContactImportNewCustomFieldColumn,
  tags: ContactImportTagsColumn,
  ignore: ContactImportIgnoreColumn,
  undecided: ContactImportUndecidedColumn,
  refusal: ContactImportRefusalColumn,
  consent: ContactImportConsentColumn,
  engagementTracking: ContactImportEngagementTrackingColumn,
  time: ContactImportTimeColumn,
  emailVerified: ContactImportEmailVerifiedColumn,
}

/** What a column of the file is, by `kind`, as a request writes it */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "kind" })
union ContactImportColumnInput {
  key: ContactImportKeyColumnInput,
  attribute: ContactImportAttributeColumnInput,
  customField: ContactImportCustomFieldColumnInput,
  newCustomField: ContactImportNewCustomFieldColumnInput,
  tags: ContactImportTagsColumnInput,
  ignore: ContactImportIgnoreColumnInput,
  undecided: ContactImportUndecidedColumnInput,
  refusal: ContactImportRefusalColumnInput,
  consent: ContactImportConsentColumnInput,
  engagementTracking: ContactImportEngagementTrackingColumnInput,
  time: ContactImportTimeColumnInput,
  emailVerified: ContactImportEmailVerifiedColumnInput,
}

/** How an import reads its file: what each column is, and the choices that hold for every row */
model ContactImportMapping {
  /** One per column of the file, in the file's order */
  columns: ContactImportColumn[];

  /** The character the file's numbers write their decimals after */
  decimalSeparator: ContactImportDecimalSeparator;

  /** The country a phone written without its country code is read in, when its row names no country; null for none */
  defaultCountry: CountryCode | null;

  /** A Tag given to every row, created on first use, trimmed; `''` for none */
  tag: string;

  /** Leave a Contact the Workspace has as it is, writing only new ones */
  onlyAddNew: boolean;

  /** Treat the rows as new sign-ups: their Events start what a sign-up starts (they enroll in Automations, fire Rules and reach Webhook endpoints), where an import otherwise starts nothing */
  asNewSignUps: boolean;

  /**
   * The Member's answer for the whole file to "are these email addresses verified?" (ADR 0428),
   * null while none is given. A mapping with an `email` key column and no `emailVerified` column is
   * not saved or run without it (400 naming this field); any other mapping ignores it and keeps
   * null. `true` verifies the address of every row that names one, with the origin `import`; `false`
   * changes nothing.
   */
  emailVerified: boolean | null;
}

/**
 * How an import reads its file, as a request writes it: the mapping as read (ADR 0206). A column's
 * date format is read only where the column writes a date, and a refused field of a column is named
 * by its place (`columns[1].dateFormat`, `columns[2].values[0].value`)
 */
model ContactImportMappingInput {
  /** One per column of the file, in the file's order: as many as the file has */
  @maxItems(200)
  columns: ContactImportColumnInput[];

  /** The character the file's numbers write their decimals after */
  decimalSeparator: ContactImportDecimalSeparator;

  /** The country a phone written without its country code is read in, when its row names no country; null for none */
  defaultCountry: CountryCode | null;

  /** A Tag given to every row, created on first use, trimmed; `''` for none */
  tag: string;

  /** Leave a Contact the Workspace has as it is, writing only new ones */
  onlyAddNew: boolean;

  /** Treat the rows as new sign-ups: their Events start what a sign-up starts (they enroll in Automations, fire Rules and reach Webhook endpoints), where an import otherwise starts nothing */
  asNewSignUps: boolean;

  /**
   * The Member's answer for the whole file to "are these email addresses verified?" (ADR 0428),
   * null while none is given. A mapping with an `email` key column and no `emailVerified` column is
   * not saved or run without it (400 naming this field); any other mapping ignores it and keeps
   * null. `true` verifies the address of every row that names one, with the origin `import`; `false`
   * changes nothing.
   */
  emailVerified: boolean | null;
}

/** What an import's run has written so far */
model ContactImportCounts {
  /** Rows read so far */
  processed: int32;

  /** Contacts created */
  created: int32;

  /** Contacts the rows updated, or left as they were with only new ones added */
  updated: int32;

  /** Rows refused: no alias key, a cell count other than the header's, or a row the Contact intake refused */
  refused: int32;

  /** Values dropped from rows that were written, because their column could not read them */
  dropped: int32;

  /** Opt-outs the refusal columns recorded */
  optedOut: int32;

  /** Suppressions the refusal columns recorded */
  suppressed: int32;
}

/** A CSV import of Contacts (ADR 0138): its file's facts, its mapping and how far its run is */
model SiteContactImport {
  /** Unique identifier */
  id: EntityId;

  progressState: ContactImportProgressState;

  /** The character the file's cells are separated by */
  delimiter: ContactImportDelimiter;

  /** The file's header, a name per column; a blank name stays blank */
  header: string[];

  /** The file's rows below its header */
  rows: int32;

  /** Rows whose number of cells differs from the header's, which the import refuses */
  malformedRows: int32;

  /** The saved mapping, or before one is saved the proposal read from the header and the first rows: a header that names a key, a core attribute or a Custom field is mapped to it, a date column gets the format its sample reads in when only one fits */
  mapping: ContactImportMapping;

  counts: ContactImportCounts;

  /** The name of the Member who gave the mapping's `emailVerified` answer, kept after they leave; null without an answer */
  emailVerifiedAnsweredBy: string | null;

  /** Rows of the refused rows' report, refused rows, rows with dropped values and written rows whose keys name two Contacts or whose email address looks like a typo: 0 when there is nothing to download */
  reportRows: int32;

  /** Upload timestamp */
  createdAt: Timestamp;

  /** When the run began; null before it */
  startedAt: Timestamp | null;

  /** When the run ended; null before it */
  endedAt: Timestamp | null;

  /** When a Member asked the running import to stop; it stops after the batch it is writing. Null when no one did */
  cancelRequestedAt: Timestamp | null;
}

/** Why a value or a row of an import is not written */
enum ContactImportIssueReason {
  /** The row names no alias key */
  noKey,

  /** The row has another number of cells than the header */
  cellCount,

  /** The Contact intake refused the row; the message says why */
  refused,

  /** The text is longer than the attribute takes */
  tooLong,

  /** Not a number with the file's decimal separator */
  notNumber,

  /** Not one of true/false, yes/no, 1/0, t/f, y/n */
  notBoolean,

  /** Not a date in the column's format */
  notDate,

  /** Not a phone number, or one without a country code where none is known */
  notPhone,

  /** Not an email address */
  notEmail,

  /** Not a time zone name */
  notTimeZone,

  /** Not a two-letter country code */
  notCountry,

  /** Not a language tag */
  notLocale,

  /** Not an https address of an image */
  notImageUrl,

  /** Not a Tag name */
  notTag,

  /** A time column's cell is blank on a row whose fact it times: the fact is recorded as occurring now */
  noTime,

  /** A time later than the run: the fact is recorded as occurring now */
  timeInFuture,

  /** A refusal, consent or tracking value, or a value saying an address is verified, on a row with no Destination on its Channel: nothing is recorded for it */
  noDestination,

  /** A consent value on a row whose evidence cell is blank or too long: no consent is recorded for it */
  noEvidence,

  /** A refusal the row names could not be recorded; the message says why */
  refusalNotRecorded,

  /** The row's alias keys name two Contacts: it was written to the one the keys' rank picks (subject ID, then email, then phone), without the keys of the other */
  keysNameTwoContacts,

  /** The row's email address looks like a typo of a big mailbox domain (ADR 0238): it is written with the address as given; the message names the likely address */
  emailTypo,
}

/** A value or a row of an import that is not written, or a row written with a warning, and why */
model ContactImportIssue {
  /** The column, counted from 0; null for an issue of the whole row */
  column: int32 | null;

  reason: ContactImportIssueReason;

  /** Why, in words */
  message: string;
}

/**
 * A trait of a previewed row worth a look; the row is written all the same. `disposable_email` and
 * `role_email` are ADR 0117's verdicts on its address. `email_typo` is an address whose domain
 * looks like a typo of a big mailbox domain (ADR 0238); it is never corrected, and `suggestedEmail`
 * holds the likely address.
 */
enum ContactImportWarning {
  disposable_email,
  role_email,
  email_typo,
}

/** A row of the file as the import would write it */
model ContactImportPreviewRow {
  /** The row's number below the header, from 1 */
  row: int32;

  /** The row's cells as the file writes them */
  cells: string[];

  /** Why the row would be refused; null when it would be written */
  refusal: ContactImportIssue | null;

  /** The values the row would drop */
  dropped: ContactImportIssue[];

  warnings: ContactImportWarning[];

  /** The address the row likely meant, set with the `email_typo` warning; null otherwise */
  suggestedEmail: EmailAddress | null;
}

/** What an import would do with its saved mapping (ADR 0138): its first rows, and counts over the whole file */
model SiteContactImportPreview {
  /** The first rows of the file */
  @maxItems(20)
  rows: ContactImportPreviewRow[];

  /** Rows of the file below its header */
  totalRows: int32;

  /** Rows that name no alias key, which the import refuses */
  rowsWithoutKey: int32;

  /** Rows whose number of cells differs from the header's, which the import refuses */
  malformedRows: int32;

  /** Distinct Tags the rows would add, the Tag for every row included */
  distinctTags: int32;

  /** Opt-outs the refusal columns would record over the whole file, at most: the rows with a Destination on the column's Channel whose value means an Unsubscribe (on Telegram, the rows that name a key, whose Contact may have no Binding to record it at). An imported Unsubscribe cannot be undone: only the person lifts it */
  optOuts: int32;

  /** Suppressions the refusal columns would record over the whole file, counted as the opt-outs are */
  suppressions: int32;

  /** Custom fields the run would create: the columns mapped to a new field */
  newCustomFields: int32;
}

/** A link a browser follows once, in the session that asked for it, within a minute */
model DownloadLink {
  /** Where the browser goes to download: a path of this Instance */
  url: string;

  /** When the link stops working */
  expiresAt: Timestamp;
}

@tag("Site Contact Imports")
namespace SiteContactImports {
  /**
   * Upload a CSV file of Contacts to import (ADR 0138): UTF-8 (a byte order mark allowed), its
   * cells separated by commas, semicolons or tabs, a header row first. It is refused whole when it
   * is not UTF-8, is larger than the Instance's import limit (413), has no header, has more than 200
   * columns or cannot be read as CSV. The answer proposes a mapping from the header.
   */
  @post
  @requiresPermissions(#[Permission.contactsImport])
  @action("contact-imports")
  @autoRoute
  op create(
    ...ResourceParameters<SiteWorkspaceResource>,
    @header contentType: "text/csv",
    @body body: bytes,
  ): SiteContactImport | SiteErrorResponse;

  /** Read an import: its progress state, its mapping and how far its run is */
  @get
  // A Contact import is a stored job addressed by `{importId}`, with no resource model carrying a `@key`.
  @route("/workspaces/{workspaceId}/contact-imports/{importId}")
  @requiresPermissions(#[Permission.contactsImport])
  op get(@path workspaceId: EntityId, @path importId: EntityId):
    | SiteContactImport
    | SiteErrorResponse;

  /**
   * Save how the import reads its file, one entry per column; it is then `ready`. Refused before it
   * runs only: a running or ended import keeps its mapping (409). A column mapped to a new Custom
   * field needs `custom_fields:manage` (403), and its key must be new to the Workspace (409); a
   * refusal column recording a Suppression needs `suppressions:manage` (403).
   */
  @put
  // A Contact import is a stored job addressed by `{importId}`, with no resource model carrying a `@key`.
  @route("/workspaces/{workspaceId}/contact-imports/{importId}/mapping")
  @requiresPermissions(#[Permission.contactsImport])
  op saveMapping(
    @path workspaceId: EntityId,
    @path importId: EntityId,
    @body body: ContactImportMappingInput,
  ): SiteContactImport | SiteErrorResponse;

  /** Preview the saved mapping over the file, writing nothing */
  @get
  // A Contact import is a stored job addressed by `{importId}`, with no resource model carrying a `@key`.
  @route("/workspaces/{workspaceId}/contact-imports/{importId}/preview")
  @requiresPermissions(#[Permission.contactsImport])
  op preview(@path workspaceId: EntityId, @path importId: EntityId):
    | SiteContactImportPreview
    | SiteErrorResponse;

  /**
   * Run a `ready` import: its job writes the rows through the Contact intake, acting as the Member,
   * and starts nothing (its Events are history). An import with no mapping saved is refused
   * (409), and so is one that started: an import runs once. A mapping whose refusal column records
   * a Suppression needs `suppressions:manage` (403).
   * The new Custom fields its mapping names are created first, which needs `custom_fields:manage`
   * again (403); a key the Workspace has taken since the mapping was saved is refused (409); so is
   * a run while another import of the Workspace runs (409): one runs at a time. A run resumes from
   * its last batch after a restart, and ends `failed` when its job's tries are spent.
   */
  @post
  // A Contact import is a stored job addressed by `{importId}`, with no resource model carrying a `@key`.
  @route("/workspaces/{workspaceId}/contact-imports/{importId}/run")
  @requiresPermissions(#[Permission.contactsImport])
  op run(@path workspaceId: EntityId, @path importId: EntityId):
    | SiteContactImport
    | SiteErrorResponse;

  /**
   * Stop a running import: its job stops after the batch it is writing and it ends `cancelled`,
   * keeping the Contacts it wrote and its report; its file is deleted. An import not running, or
   * asked to stop already, is refused (409).
   */
  @post
  // A Contact import is a stored job addressed by `{importId}`, with no resource model carrying a `@key`.
  @route("/workspaces/{workspaceId}/contact-imports/{importId}/cancel")
  @requiresPermissions(#[Permission.contactsImport])
  op cancel(@path workspaceId: EntityId, @path importId: EntityId):
    | SiteContactImport
    | SiteErrorResponse;

  /** A link to the refused rows' report, good once, for this session, for a minute */
  @post
  // A Contact import is a stored job addressed by `{importId}`, with no resource model carrying a `@key`.
  @route("/workspaces/{workspaceId}/contact-imports/{importId}/report-links")
  @requiresPermissions(#[Permission.contactsImport])
  op createReportLink(@path workspaceId: EntityId, @path importId: EntityId):
    | DownloadLink
    | SiteErrorResponse;

  /**
   * Download the refused rows' report the link names: the file's header and each reported row's
   * original cells, with a column saying why. It is deleted once downloaded whole; the link works
   * once, in the session that asked for it, within a minute (400 otherwise).
   */
  @get
  // A link a browser follows from a mail or a one-time download, which keeps its path (ADR 0036, ADR 0330).
  @route("/workspaces/{workspaceId}/contact-imports/{importId}/report/{token}")
  @requiresPermissions(#[Permission.contactsImport])
  op report(
    @path workspaceId: EntityId,
    @path importId: EntityId,
    @path token: string,
  ):
    | {
        @header contentType: "text/csv";
        @header("Content-Disposition") contentDisposition: string;
        @body body: bytes;
      }
    | SiteErrorResponse;
}
