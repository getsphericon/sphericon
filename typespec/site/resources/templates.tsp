using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.OpenAPI;

namespace Sphericon;

/**
 * Request body for creating a template from the console: the fields its form holds, a blank text
 * `''` and no document `null` (ADR 0206). A template is written in the editor (`doc`, ADR 0216); the
 * server renders its body.
 */
model SiteCreateTemplateInput {
  /** Template name */
  name: Name;

  /** What the template is for; it cannot be changed afterwards */
  purpose: TemplatePurpose;

  /** Default subject line */
  subject?: string;

  /** The line an inbox shows after the subject; empty for none */
  previewText?: PreviewText;

  /** The message's style; without one the template takes the Workspace's Brand kit */
  style?: MessageStyleInput;

  /** The message's document of Email blocks (ADR 0218). The server checks it and the style and renders the body from them, the subject and the preview text in the same save; an invalid document or style is a 400 with every reason and nothing is stored. Null is as omitted: a template made without one is empty. */
  doc?: EmailBlock[] | null;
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

  /** The line an inbox shows after the subject; empty for none */
  previewText?: PreviewText;

  /** The message's style; left out, the stored style stays */
  style?: MessageStyleInput;

  /** The message's document of Email blocks (ADR 0218). The server checks it and the style and renders the body from them, the subject and the preview text in the same save; an invalid document or style is a 400 with every reason and nothing is stored. Null is as omitted: the stored one stays. */
  doc?: EmailBlock[] | null;
}

/** Reusable email template used by the site UI */
@resource("templates")
@segment("templates")
@parentResource(SiteWorkspaceResource)
model SiteEmailTemplateResource {
  /** Unique identifier */
  @key("templateId")
  id: EntityId;

  /** Template name */
  name: string;

  /** What the template is for, fixed when it was created */
  purpose: TemplatePurpose;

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
  doc: EmailBlock[] | null;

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

/** The filters of the Templates list */
model SiteTemplatesListFilter {
  /** Text contained in the name or identifying text of a record */
  @query search?: string;

  /** Keeps the templates made for any of these purposes; every purpose when absent */
  @query(#{ explode: true }) purpose?: TemplatePurpose[];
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
      SiteTemplatesListFilter
    > {}
