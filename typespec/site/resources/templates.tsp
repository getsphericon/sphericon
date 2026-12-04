using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.OpenAPI;

namespace Sphericon;

/**
 * Request body for creating a template from the console: the fields its form holds, a blank text
 * `''` and no document `null` (ADR 0206). A template is written in the editor (`doc`) or as HTML
 * (`body`, with a null `doc`); the server reads the one its kind uses and ignores the other.
 */
model SiteCreateTemplateInput {
  /** Template name */
  name: Name;

  /** Default subject line */
  subject?: string;

  /** HTML body with Liquid merge tags. While `doc` is set the server renders the body from it and does not read this one. */
  body?: string;

  /** The editor's JSON document, an opaque object checked by the server against the schema `email_schema` returns; null when the body is written as HTML. The server renders the body from it in the same save; a document that cannot be rendered is a 422 with the reason and nothing is stored. */
  doc?: EditorDocument | null;
}

/**
 * Request body for updating a template from the console: a field left out keeps its value, and a
 * console write names no `revision` (ADR 0205). It takes what a create takes, and the read's other
 * members are taken and ignored (ADR 0206).
 */
@takesTheRead(SiteEmailTemplateResource)
model SiteUpdateTemplateInput {
  /** Template name */
  name?: Name;

  /** Default subject line */
  subject?: string;

  /** HTML body with Liquid merge tags. While `doc` is set the server renders the body from it and does not read this one; written beside a null or absent `doc`, it clears the stored document. */
  body?: string;

  /** The editor's JSON document, an opaque object checked by the server against the schema `email_schema` returns; null when the body is written as HTML. The server renders the body from it in the same save; a document that cannot be rendered is a 422 with the reason and nothing is stored. */
  doc?: EditorDocument | null;
}

/** Reusable email template used by the site UI */
@resource("templates")
@segment("templates")
@parentResource(SiteWorkspaceResource)
model SiteEmailTemplateResource {
  /** Unique identifier */
  @key
  id: EntityId;

  /** Template name */
  name: string;

  /** Default subject line */
  @untrusted
  subject: string;

  /** HTML body with Liquid merge tags */
  @untrusted
  body: string;

  /** The editor's JSON document the body was built from; null when the body was written as HTML */
  @untrusted
  doc: EditorDocument | null;

  /** Version of the editor that rendered the document; null with it */
  editorVersion: string | null;

  /** Every author of a change to the template's name or content since it was made, earliest first (ADR 0132): a template is never approved, so its authors outlast the Schedules of the broadcasts that copy it */
  authors: Author[];

  /** Warnings of the lint over the stored content (ADR 0040); set on the single read and on the response of a save, never block it */
  warnings?: LintFinding[];

  /** The revision of the state this answer shows (ADR 0119): an update may carry it, and it is ignored (ADR 0205) */
  revision: Revision;

  /** Creation timestamp */
  createdAt: Timestamp;

  /** Last update timestamp */
  updatedAt: Timestamp;
}

@tag("Site Templates")
interface SiteTemplates
  extends WorkspaceCrud<
      SiteEmailTemplateResource,
      SiteCreateTemplateInput,
      SiteUpdateTemplateInput,
      #[],
      #[],
      #[],
      SiteListSearch
    > {}
