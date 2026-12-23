using TypeSpec.Http;
using TypeSpec.Rest;

namespace Sphericon;

const ExampleTemplate: TemplateResource = #{
  id: "7001",
  name: "Welcome email",
  purpose: TemplatePurpose.marketing,
  subject: "Welcome, {{ firstName }}",
  previewText: "Here is how to get started",
  style: #{
    backgroundColor: "#ffffff",
    textColor: "#222222",
    accentColor: "#0a66c2",
    buttonTextColor: "#ffffff",
    headingFont: "Arial, sans-serif",
    bodyFont: "Arial, sans-serif",
    buttonRadius: 4,
  },
  body: "<p>Hello {{ firstName }}</p>",
  doc: #[#{ id: "b1", type: "paragraph", content: "Hello" }],
  authors: #[
    #{
      kind: AuthorKind.user,
      user: #{ id: "11", name: "Ann Lee" },
      firstWriteAt: "2026-03-01T10:00:00Z",
      lastWriteAt: "2026-03-14T09:30:00Z",
    }
  ],
  revision: 2,
  createdAt: "2026-03-01T10:00:00Z",
  updatedAt: "2026-03-14T09:30:00Z",
};

/** Reusable email template */
@example(ExampleTemplate)
@resource("templates")
@segment("templates")
model TemplateResource {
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

  /** The revision of the state this answer shows (ADR 0119, 0222), which is also the answer's `ETag`: an update names it in `If-Match` */
  revision: Revision;

  /** Creation timestamp */
  createdAt: Timestamp;

  /** Last update timestamp */
  updatedAt: Timestamp;
}

/** A Template in the list; its get answers the document */
@example(ExampleTemplateSummary)
model TemplateSummary is OmitProperties<
  TemplateResource,
  "doc" | "body" | "style"
>;

const ExampleTemplateSummary: TemplateSummary = #{
  id: "7001",
  name: "Welcome email",
  purpose: TemplatePurpose.marketing,
  subject: "Welcome, {{ firstName }}",
  previewText: "Here is how to get started",
  authors: #[
    #{
      kind: AuthorKind.user,
      user: #{ id: "11", name: "Ann Lee" },
      firstWriteAt: "2026-03-01T10:00:00Z",
      lastWriteAt: "2026-03-14T09:30:00Z",
    }
  ],
  revision: 2,
  createdAt: "2026-03-01T10:00:00Z",
  updatedAt: "2026-03-14T09:30:00Z",
};

/** A page of the Workspace's Templates, ascending by id, with the exact totals of the list (ADR 0342) */
@example(#{ items: #[ExampleTemplateSummary], totalItems: 1, totalPages: 1 })
model TemplatePage is NumberedPage<TemplateSummary>;

/** The filters of the Templates list */
model TemplatesListFilter {
  /** Keeps the templates made for any of these purposes; every purpose when absent */
  @query(#{ explode: true }) purpose?: TemplatePurpose[];
}

@tag("Templates")
interface Templates
  extends ExternalCrudConditional<
      TemplateResource,
      "a Template",
      "Templates",
      CreateTemplateInput,
      UpdateTemplateInput,
      ApiTokenScope.templatesRead,
      ApiTokenScope.templatesWrite,
      ApiTokenScope.templatesWrite,
      TemplatesListFilter,
      TemplatePage
    > {}

@@doc(
  Templates.list,
  "List Templates, a page at a time, each without its document and style, which the get answers"
);
