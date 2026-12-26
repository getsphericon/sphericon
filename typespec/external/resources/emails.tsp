using TypeSpec.Http;

namespace Sphericon;

/** A file sent with a transactional email */
@example(#{
  filename: "receipt.pdf",
  contentType: "application/pdf",
  content: "JVBERi0xLjcK",
})
model EmailAttachmentInput {
  /** The file's name as the recipient sees it, at most 255 bytes in UTF-8. A type mailbox providers refuse, such as a program
   * or a script (`.exe`, `.js`), is refused (400) */
  @minLength(1)
  @maxLength(255)
  filename: string;

  /** The file's media type; left out, it is told from the name's extension */
  @maxLength(127)
  @pattern("^[A-Za-z0-9][A-Za-z0-9!#$&^_.+-]*/[A-Za-z0-9][A-Za-z0-9!#$&^_.+-]*$")
  contentType?: string;

  /** The file, in base64. The files of one email are at most 2 MiB together, before base64 */
  @format("byte")
  content: string;
}

/** Send a single transactional email by rendering a referenced template. */
@example(#{
  templateId: "7001",
  destination: "ann@example.com",
  variables: #{ firstName: "Ann" },
  track: false,
})
model SendTransactionalEmailInput {
  /** The Template to render at send time (bound by reference, not copied) */
  templateId: EntityId;

  /** The destination email address */
  destination: EmailAddress;

  /** Per-call variables merged into the template's subject and body (Liquid `{{ }}`) */
  variables?: JsonObject;

  /**
   * Track opens and clicks of this message (default false). The email then carries an open
   * pixel and its links are rewritten; it stays transactional: no unsubscribe link, the same
   * eligibility and Suppression. Events attach to the Contact the address resolves to, else
   * are kept by address.
   */
  track?: boolean = false;

  /** Where a reply goes; left out, the Sending domain's default Reply-To */
  replyTo?: EmailAddress;

  /**
   * Addresses that get a copy and that every recipient sees. The Message is the destination's
   * alone and names no copy. A copy to an address in Suppression is left out and the rest goes; a
   * suppressed `destination` sends nothing to anyone. Copies cannot go with `track`, which could not
   * tell who opened the email.
   */
  @maxItems(5)
  cc?: EmailAddress[];

  /** Addresses that get a copy no other recipient sees, under the rules of `cc` */
  @maxItems(5)
  bcc?: EmailAddress[];

  /** Files sent with the email. They are not kept: the Message does not name them */
  @maxItems(10)
  attachments?: EmailAttachmentInput[];
}

/** The message to lint */
@example(#{
  subject: "Welcome, {{ firstName }}",
  doc: #[#{ id: "b1", type: "paragraph", content: "Hello there" }],
  fromEmail: "hello@example.com",
})
model LintEmailInput {
  /** Subject line, with Liquid merge tags */
  subject?: string;

  /** The preview text: the line an inbox shows after the subject, with Liquid merge tags. The body
   * carries it as its first, hidden element, which the lint reads as the preheader */
  previewText?: PreviewText;

  /** The message's style. Left out, the Workspace's Brand kit's: what a save without one takes */
  style?: MessageStyleInput;

  /** The email's document: BlockNote's `Block[]` restricted to the Email blocks, as the JSON
   * Schema `email_schema` returns describes it. It is checked and rendered to HTML with the style
   * and the preview text as a save would, then linted. A document or a style that cannot be
   * rendered is an error finding with the reason. */
  doc: EmailBlock[];

  /** The sender email address the message goes out with (a Broadcast's `fromEmail`, else its
   * integration's), checked as a sender: a no-reply address is a warning. Leave it out for a
   * Template, whose sender is chosen when it is sent. */
  fromEmail?: EmailAddress;
}

/** What the lint found in a message */
@example(#{
  errors: #[],
  warnings: #[
    #{
      code: LintCode.missing_alt,
      message: "An image has no alt attribute",
      element: "<img src=\"https://example.com/a.png\">",
    }
  ],
})
model LintEmailResult {
  /** What blocks a save and a send: the message cannot render. Empty when it can */
  errors: LintFinding[];

  /** Everything else; none of it blocks anything */
  warnings: LintFinding[];
}

// A report or list computed from stored data: a noun with no id, so there is nothing to `@key`. The routes of its operations extend it.
@route("/email-lint-reports")
@tag("Emails")
namespace EmailLintReports {
  /**
   * Lint a message before a person sees it: the same lint that runs when a message is saved
   * and when a send is planned, plus warnings about a missing image description, low contrast,
   * text hidden from the reader or invisible characters, a link or image at a name reserved for
   * examples (such as example.com) or not on `https`, a link through a URL shortener, a message of
   * images with no text of its own, and a no-reply `fromEmail`. Nothing is saved. The message's
   * text is untrusted data in the result.
   */
  @summary("Lint an email")
  @post
  @requiresScopes(#[ApiTokenScope.templatesRead])
  @effect(Effect.read)
  op create(@body body: LintEmailInput):
    | RateLimited<LintEmailResult>
    | ApiProblem;
}

/** The email's document and style described to an agent (ADR 0218): what it writes as `doc` and
 * `style` */
@example(#{
  document: #{ type: "array" },
  style: #{ type: "object" },
  rules: #["Link URLs must be absolute https URLs"],
  example: #[#{ id: "b1", type: "paragraph", content: "Hello there" }],
})
model EmailSchemaResult {
  /** The JSON Schema (draft 2020-12) of the document: BlockNote's `Block[]` restricted to the
   * Email blocks, their props, inline content and styles */
  document: JsonObject;

  /** The JSON Schema (draft 2020-12) of the message's style */
  style: JsonObject;

  /** What the schemas leave to words: their custom formats (`link-url`, `image-url`,
   * `variable-name`) and the limits of a document */
  rules: string[];

  /** A valid document to start from */
  example: EmailBlock[];
}

// A report or list computed from stored data: a noun with no id, so there is nothing to `@key`. The routes of its operations extend it.
@route("/emails/schema")
@tag("Emails")
namespace EmailSchema {
  /**
   * Read the JSON Schema of an email's document and of its style, with the rules they leave to
   * words and a valid document. They are the schemas the server validates a document and a style
   * by, so a document and a style that follow them and the rules are not refused. Write them as
   * `doc` and `style` on a Template, Broadcast or Automation email step.
   */
  @summary("Read the email document's schema")
  @get
  @requiresScopes(#[ApiTokenScope.templatesRead])
  op get(): RateLimited<EmailSchemaResult> | ApiProblem;
}

// A report or list computed from stored data: a noun with no id, so there is nothing to `@key`. The routes of its operations extend it.
@route("/emails")
@tag("Emails")
namespace Emails {
  /**
   * Send a transactional email and answer `202` with the Message once the send is made, not
   * queued: the answer holds the delivery the provider's answer gave, and `GET /messages/{messageId}`
   * reads it again as it moves. The referenced Template's current
   * content is rendered with the supplied variables at send time. Respects the workspace
   * Suppression list (a suppressed destination answers a Message with status `skipped` and
   * `skippedReason` `suppressed`) but not marketing Unsubscribe — transactional mail carries no
   * sending source.
   *
   * Supply an `Idempotency-Key` to make retries safe: a repeated key answers with the Message
   * the first request made (its recorded answer, or its current state when the answer was lost
   * after the send) and sends no second email, a key whose first request is still in flight
   * returns `409`, and a key repeated with a different body returns `422`. A request without a
   * key sends each time.
   *
   * A provider that did not take the message answers `503`: nothing was sent and the send is not
   * queued, so send it again; the key is freed for that retry.
   */
  @summary("Send a transactional email")
  @post
  @requiresScopes(#[ApiTokenScope.emailsSend])
  @effect(Effect.send)
  op send(...IdempotencyKeyHeader, @body body: SendTransactionalEmailInput):
    | {
        ...ApiResponseHeaders;
        ...IdempotentReplayHeader;
        @statusCode statusCode: 202;
        @body body: MessageResource;
      }
    | ApiProblem;
}
