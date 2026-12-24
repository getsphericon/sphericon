using TypeSpec.Http;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;

namespace Sphericon;

/** One header line of a Captured message */
model CapturedMessageHeader {
  @untrusted
  name: string;

  @untrusted
  value: string;
}

/** What a Captured message list shows of each message: everything but the content */
model CapturedMessageFields {
  /** The Test inbox (Integration) that captured the message */
  integrationId: EntityId;

  /** The Outbound message of the send; null for a Test send, which records none */
  outboundMessageId: EntityId | null;

  /** The surface that asked for the send */
  surface: CapturedMessageSurface;

  /** The Sending source of a Broadcast or Automation send; null for a Transactional or Test send */
  sendingSource: SendingSource | null;

  /** Normalized (lower-cased) recipient address */
  recipient: string;

  /** The From address as it was, not rewritten */
  from: string;

  /** The From name; null when the message has none */
  @untrusted
  fromName: string | null;

  /** The subject */
  @untrusted
  subject: string;

  /** True when the From is not on a verified Sending domain: the message would not pass the Sending-domain gate at a provider that delivers outside */
  fromUnverified: boolean;

  /** When the message was captured */
  createdAt: Timestamp;
}

/** A Captured message as the list shows it: without the content */
model CapturedMessageSummary {
  /** Unique identifier */
  id: EntityId;

  ...CapturedMessageFields;
}

/** A message a Test inbox kept instead of sending it out: what the recipient would have received */
@example(#{
  id: "9001",
  integrationId: "4420",
  outboundMessageId: "8101",
  surface: CapturedMessageSurface.transactional,
  sendingSource: null,
  recipient: "ann@example.com",
  from: "hello@example.com",
  fromName: "Acme",
  subject: "Welcome, Ann",
  fromUnverified: false,
  createdAt: "2026-03-14T09:30:00Z",
  html: "<p>Hello Ann</p>",
  text: "Hello Ann",
  headers: #[#{ name: "Subject", value: "Welcome, Ann" }],
  links: #["https://example.com/start"],
})
@resource("captured-messages")
@segment("captured-messages")
model CapturedMessageResource {
  /** Unique identifier */
  @key("capturedMessageId")
  id: EntityId;

  ...CapturedMessageFields;

  /** The HTML part */
  @untrusted
  html: string;

  /** The text part */
  @untrusted
  text: string;

  /** The header lines the message would carry on the wire, in order */
  headers: CapturedMessageHeader[];

  /** The URLs of the links of the HTML part, tracker links as the recipient would get them */
  @untrusted
  links: string[];
}

/** A page of the Captured messages, without their content, newest first, with the exact totals of the list (ADR 0342) */
@example(#{
  items: #[
    #{
      id: "9001",
      integrationId: "4420",
      outboundMessageId: "8101",
      surface: CapturedMessageSurface.transactional,
      sendingSource: null,
      recipient: "ann@example.com",
      from: "hello@example.com",
      fromName: "Acme",
      subject: "Welcome, Ann",
      fromUnverified: false,
      createdAt: "2026-03-14T09:30:00Z",
    }
  ],
  totalItems: 1,
  totalPages: 1,
})
model CapturedMessagePage is NumberedPage<CapturedMessageSummary>;

/** Captured messages: what the Workspace's Test inbox kept instead of sending out (ADR 0058). Reading needs the `captured_messages:read` scope, deleting `captured_messages:write`. */
@tag("Captured Messages")
interface CapturedMessages {
  /** List the Captured messages, newest first, without their content (read one for it) */
  @summary("List Captured messages")
  @list
  @listsResource(CapturedMessageResource)
  @get
  @autoRoute
  @requiresScopes(#[ApiTokenScope.capturedMessagesRead])
  list(
    ...ResourceCollectionParameters<CapturedMessageResource>,
    ...NumberedQuery,
  ): RateLimited<CapturedMessagePage> | ApiProblem;

  /** Read one Captured message in full: headers, HTML, text and links */
  @summary("Read a Captured message")
  @readsResource(CapturedMessageResource)
  @get
  @autoRoute
  @requiresScopes(#[ApiTokenScope.capturedMessagesRead])
  get(...ResourceParameters<CapturedMessageResource>):
    | RateLimited<CapturedMessageResource>
    | ApiProblem;

  /** Delete one Captured message */
  @summary("Delete a Captured message")
  @deletesResource(CapturedMessageResource)
  @delete
  @autoRoute
  @requiresScopes(#[ApiTokenScope.capturedMessagesWrite])
  @effect(Effect.remove)
  delete(...ResourceParameters<CapturedMessageResource>):
    | NoContentRateLimited
    | ApiProblem;

  /** Delete every Captured message of the Workspace. Needs a person: hidden from MCP. */
  @summary("Delete every Captured message")
  @delete
  // A `DELETE` of a whole collection has no resource operation in TypeSpec, so `@autoRoute` cannot build it.
  @route("/captured-messages")
  @requiresScopes(#[ApiTokenScope.capturedMessagesWrite])
  @effect(Effect.remove)
  deleteAll(): NoContentRateLimited | ApiProblem;
}
