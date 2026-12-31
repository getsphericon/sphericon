// The CSV export of a Segment's contacts, or of all of them (ADR 0138): /ui only. An Agent connection's
// contacts:export reaches the one-contact export of /api; bulk reads for a warehouse are Export
// streams.

using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;

namespace Sphericon;

/**
 * A choice of columns of the CSV export of contacts. A key or a core attribute is one column, under
 * its own name. `customFields` is a column per custom field of the workspace, `customFields.<key>`,
 * in the order of the keys. `tags` is one column holding the contact's tag names as one CSV record.
 * `email` is two columns: the address and `emailVerified`, `true` or `false` for whether it is a
 * Verified address, empty for a contact with no address (ADR 0428).
 * `firstSource` and `lastSource` are what brought the contact, a column per part: `<choice>.kind`
 * (`unknown` when no visit or lead was seen), `.occurredAt`, `.campaignId`, `.campaignName`, `.utmSource`,
 * `.utmMedium`, `.utmTerm`, `.utmContent`, `.referrer`, `.broadcastId` and `.automationId`.
 *
 * A channel (`email`, `sms`, `telegram`) is six columns of its state as a broadcast meets it:
 * `<channel>.state` (its `ChannelState`, with an empty cell for `none`), `<channel>.optedOutScopes` (one CSV record of the scopes opted out of:
 * `everything`, `broadcasts`, `automation:<id>`), `<channel>.optedOutAt` (the latest of them),
 * `<channel>.suppressionReason`, `<channel>.confirmation` (its provenance) and
 * `<channel>.confirmedAt`. Times are RFC 3339 in UTC. The headers are the import's own, so an
 * export maps onto an import by itself.
 */
enum ContactCsvColumn {
  ...ContactCoreField,
  subjectId,
  email,
  phone,
  createdVia,
  createdAt,
  updatedAt,
  customFields,
  tags,
  firstSource,
  lastSource,
  emailChannel,
  smsChannel,
  telegramChannel,
  whatsappChannel,
}

/** What to export: a segment's contacts, chosen ones, or all of them, with the columns chosen; the request's query narrows them as the Contacts list's does */
model SiteContactCsvExportInput {
  /** The segment whose contacts are exported, evaluated as the file is read; every contact of the workspace when absent */
  segmentId?: EntityId;

  /** The contacts chosen in the list, a page of it at most; one that is no longer in the workspace is left out of the file. Without it the export is not limited to chosen contacts */
  @minItems(1)
  @maxItems(100)
  contactIds?: EntityId[];

  /** The columns, in the order the file has them; a column named twice comes once. At least one. */
  @minItems(1)
  columns: ContactCsvColumn[];
}

/** A one-time link to the file: it works once, for the session that asked for it, within a minute */
model SiteContactCsvExportLink {
  /** The link to follow in the browser, a path of this server */
  url: string;

  /** When the link lapses */
  expiresAt: Timestamp;
}

/** The CSV file of the export, streamed as it is read */
model SiteContactCsvExportFile {
  @header contentType: "text/csv";
  @header("Content-Disposition") contentDisposition: string;
  @body body: bytes;
}

@tag("Site Contacts")
namespace SiteContactCsvExports {
  /**
   * Ask for the CSV export of a segment's contacts, of chosen ones, or of all of them, with the columns chosen.
   * The answer is a one-time link the browser follows to download the file, which is written as it
   * is read: no file is kept. The query takes the Contacts list's filter, which narrows the
   * contacts, the segment's when one is named. An unknown segment is a 404, no column a 400. Owners
   * and admins only.
   */
  @post
  @requiresPermissions(#[Permission.contactsExport])
  @action("csv-exports")
  @autoRoute
  op create(
    ...ResourceParameters<SiteWorkspaceResource>,
    ...SiteContactsListFilter,
    @body body: SiteContactCsvExportInput,
  ):
    | {
        @statusCode statusCode: 201;
        @body body: SiteContactCsvExportLink;
      }
    | SiteErrorResponse;

  /**
   * Download the CSV export a link was issued for. The link works once, for the session that asked
   * for it, within a minute of being issued; any other is a 400. The export is recorded in the
   * Audit log as it starts. Owners and admins only.
   */
  @get
  // A link a browser follows from a mail or a one-time download, which keeps its path (ADR 0036, ADR 0330).
  @route("/workspaces/{workspaceId}/csv-exports/{token}")
  @requiresPermissions(#[Permission.contactsExport])
  op download(
    @path workspaceId: EntityId,

    /** The token of the link */
    @path token: string,
  ): SiteContactCsvExportFile | SiteErrorResponse;
}
