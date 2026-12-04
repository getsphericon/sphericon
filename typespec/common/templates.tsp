// The Template write bodies of /api; /site takes its own (site/resources/templates.tsp).

namespace Sphericon;

/** Request body for creating a template */
model CreateTemplateInput {
  /** Template name */
  name: Name;

  /** Default subject line */
  subject?: string;

  /** HTML body with Liquid merge tags. Write this or `doc`, not both. */
  body?: string;

  /** The editor's JSON document, an opaque object checked by the server against the schema `email_schema` returns. The server renders the
   * body from it in the same save; a document that cannot be rendered is a 422 with the reason and nothing is stored. */
  doc?: EditorDocument;
}

/** Request body for updating a template */
model UpdateTemplateInput {
  /** The template's `revision` the edit was made on (ADR 0119): the one it was read with */
  revision: Revision;

  /** Template name */
  name?: Name;

  /** Default subject line */
  subject?: string;

  /** HTML body. Writing only a body clears the stored document. Write this or `doc`, not both. */
  body?: string;

  /** The editor's JSON document, an opaque object checked by the server against the schema `email_schema` returns. The server renders the
   * body from it in the same save; a document that cannot be rendered is a 422 with the reason and nothing is stored. */
  doc?: EditorDocument;
}
