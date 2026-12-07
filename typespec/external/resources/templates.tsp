using TypeSpec.Http;
using TypeSpec.Rest;

namespace Sphericon;

/** Reusable email template */
@resource("templates")
@segment("templates")
model TemplateResource {
  /** Unique identifier */
  @key
  id: EntityId;

  /** Template name */
  name: string;

  /** Default subject line */
  @untrusted
  subject: string;

  /** HTML body with Liquid merge tags: the server's render of `doc`, empty while it is null */
  @untrusted
  body: string;

  /** The editor's JSON document the body is built from; null while nothing is written */
  @untrusted
  doc: EditorDocument | null;

  /** Version of the editor that rendered the document; null with it */
  editorVersion: string | null;

  /** Every author of a change to the template's name or content since it was made, earliest first (ADR 0132): a template is never approved, so its authors outlast the Schedules of the broadcasts that copy it */
  authors: Author[];

  /** The revision of the state this answer shows (ADR 0119): an update names it */
  revision: Revision;

  /** Creation timestamp */
  createdAt: Timestamp;

  /** Last update timestamp */
  updatedAt: Timestamp;
}

@tag("Templates")
interface Templates
  extends ExternalCrud<
      TemplateResource,
      CreateTemplateInput,
      UpdateTemplateInput,
      ApiTokenScope.templatesRead,
      ApiTokenScope.templatesWrite,
      ApiTokenScope.templatesWrite
    > {}
