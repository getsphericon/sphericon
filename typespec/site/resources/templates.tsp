using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.OpenAPI;

namespace Sphericon;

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
  doc?: EditorDocument | null;

  /** Version of the editor that rendered the document; null with it */
  editorVersion?: string | null;

  /** Warnings of the lint over the stored content (ADR 0040); set on the single read and on the response of a save, never block it */
  warnings?: LintFinding[];

  /** The revision of the state this answer shows (ADR 0119): an update names it */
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
      CreateTemplateInput,
      UpdateTemplateInput,
      #[],
      #[],
      #[]
    > {}
