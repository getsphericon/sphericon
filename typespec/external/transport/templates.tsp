// The Template write bodies of /api; /site takes its own (site/resources/templates.tsp).

namespace Sphericon;

/** What an email Template is for, chosen when it is created and never changed (ADR 0255) */
enum TemplatePurpose {
  /** Copied by a Broadcast or an Automation's email step; carries the footer */
  marketing,

  /** Referenced by a Transactional send; has no footer */
  transactional,
}

/** Request body for creating a template */
@example(#{
  name: "Welcome email",
  purpose: TemplatePurpose.marketing,
  subject: "Welcome, {{ firstName }}",
  previewText: "Here is how to get started",
})
model CreateTemplateInput {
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

  /** The message's document of Email blocks (ADR 0218). The server checks it and the style and renders the body from them, the subject and the preview text in the same save; an invalid document or style is a 400 with every reason and nothing is stored. */
  doc?: EmailBlock[];
}

/** Request body for updating a template */
@example(#{ subject: "Welcome aboard, {{ firstName }}" })
model UpdateTemplateInput {
  /** Template name */
  name?: Name;

  /** Default subject line */
  subject?: string;

  /** The line an inbox shows after the subject; empty for none */
  previewText?: PreviewText;

  /** The message's style; left out, the stored style stays */
  style?: MessageStyleInput;

  /** The message's document of Email blocks (ADR 0218). The server checks it and the style and renders the body from them, the subject and the preview text in the same save; an invalid document or style is a 400 with every reason and nothing is stored. */
  doc?: EmailBlock[];
}
