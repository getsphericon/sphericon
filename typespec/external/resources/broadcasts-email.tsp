using TypeSpec.Http;
using TypeSpec.OpenAPI;

namespace Sphericon;

// An email Broadcast's own contract (ADR 0210): its resource, create, update and Test send. What
// every Channel shares (the list, Segment, Schedule, Cancel, the review, the report, archiving) stays
// on `/broadcasts/{id}`.

/** An email broadcast */
model EmailBroadcastResource {
  ...BroadcastOf<EmailBroadcastContent>;
}

/** Request body for creating an email broadcast: an omitted field takes its default */
model CreateEmailBroadcastInput {
  ...CreateBroadcastFields;

  /** What the broadcast says; omitted is an empty subject and body from the integration's default sender */
  content?: EmailBroadcastContentInput;
}

/** Request body for updating a draft email broadcast: an omitted field keeps its value, null clears it */
model UpdateEmailBroadcastInput {
  ...UpdateBroadcastFields;

  /** What the broadcast says; an omitted field of it keeps its value. Omitted keeps the content. */
  content?: EmailBroadcastContentInput;
}

/** Request body for the Test send of an email broadcast */
model TestSendEmailBroadcastInput {
  /** Address to send the rendered preview to */
  email: EmailAddress;
}

/**
 * An email broadcast's create, read, update and Test send (ADR 0210). A broadcast of another
 * Channel is not found through them (404), as one that does not exist.
 */
@route("/broadcasts/email")
@tag("Broadcasts")
interface BroadcastsEmail {
  /** Create a draft email broadcast, which sends on email from then on */
  @post
  @requiresScopes(#[ApiTokenScope.broadcastsWrite])
  @effect(Effect.create)
  create(@body body: CreateEmailBroadcastInput):
    | {
        @statusCode statusCode: 201;
        @body body: EmailBroadcastResource;
      }
    | Problem;

  /** Read an email broadcast */
  @get
  @route("/{id}")
  @requiresScopes(#[ApiTokenScope.broadcastsRead])
  get(@path id: EntityId): EmailBroadcastResource | Problem;

  /** Update a draft email broadcast. An archived broadcast is a 409, and so is one past draft. */
  @put
  @route("/{id}")
  @requiresScopes(#[ApiTokenScope.broadcastsWrite])
  @effect(Effect.change)
  update(@path id: EntityId, @body body: UpdateEmailBroadcastInput):
    | EmailBroadcastResource
    | Problem;

  /** Send a rendered preview of an email broadcast with sample merge data to the address given, through the broadcast's Integration. Never sends to the audience, and leaves no message and no figure. The answer names the From address the preview went out from, and whether a Test inbox captured it. Through an Agent connection without mcp:send, only to the email address of the User the Agent connection acts for: another address is refused with 422 (ADR 0132). */
  @post
  @route("/{id}/test-send")
  @requiresScopes(#[ApiTokenScope.broadcastsWrite])
  @effect(Effect.create)
  testSend(@path id: EntityId, @body body: TestSendEmailBroadcastInput):
    | TestSendEmailBroadcastResult
    | Problem;
}
