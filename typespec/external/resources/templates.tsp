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

  /** The line an inbox shows after the subject; empty for none */
  @untrusted
  previewText: string;

  /** The message's style, copied from the Brand kit when the template was made */
  style: MessageStyle;

  /** HTML body with Liquid merge tags: the server's render of `doc` in `style` with `previewText` as its preheader, empty while `doc` is null */
  @untrusted
  body: string;

  /** The message's document of Email blocks the body is rendered from (ADR 0218); null while nothing is written */
  @untrusted
  doc: EmailDocument | null;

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
