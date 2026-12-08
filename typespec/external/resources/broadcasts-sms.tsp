using TypeSpec.Http;
using TypeSpec.OpenAPI;

namespace Sphericon;

// An SMS Broadcast's own contract (ADR 0210): its resource, create, update and Test send. What every
// Channel shares (the list, Segment, Schedule, Cancel, the review, the report, archiving) stays on
// `/broadcasts/{id}`.

/** An SMS broadcast */
model SmsBroadcastResource {
  ...BroadcastOf<SmsBroadcastContent>;
}

/** Request body for creating an SMS broadcast: an omitted field takes its default. A Workspace with no SMS integration is refused with 422. */
model CreateSmsBroadcastInput {
  ...CreateBroadcastFields;

  /** What the broadcast says; omitted is an empty text with link tracking on */
  content?: SmsBroadcastContentInput;
}

/** Request body for updating a draft SMS broadcast: an omitted field keeps its value, null clears it */
model UpdateSmsBroadcastInput {
  ...UpdateBroadcastFields;

  /** What the broadcast says; an omitted field of it keeps its value. Omitted keeps the content. */
  content?: SmsBroadcastContentInput;
}

/** Request body for the Test send of an SMS broadcast */
model TestSendSmsBroadcastInput {
  /** Phone number to send the rendered text to, in international format with its country code (+14155550100); a value that is no such number is a 422 */
  phone: string;
}

/**
 * An SMS broadcast's create, read, update and Test send (ADR 0210). A broadcast of another Channel
 * is not found through them (404), as one that does not exist.
 */
@route("/broadcasts/sms")
@tag("Broadcasts")
interface BroadcastsSms {
  /** Create a draft SMS broadcast, which sends on SMS from then on */
  @post
  @requiresScopes(#[ApiTokenScope.broadcastsWrite])
  @effect(Effect.create)
  create(@body body: CreateSmsBroadcastInput):
    | {
        @statusCode statusCode: 201;
        @body body: SmsBroadcastResource;
      }
    | Problem;

  /** Read an SMS broadcast */
  @get
  @route("/{id}")
  @requiresScopes(#[ApiTokenScope.broadcastsRead])
  get(@path id: EntityId): SmsBroadcastResource | Problem;

  /** Update a draft SMS broadcast. An archived broadcast is a 409, and so is one past draft. */
  @put
  @route("/{id}")
  @requiresScopes(#[ApiTokenScope.broadcastsWrite])
  @effect(Effect.change)
  update(@path id: EntityId, @body body: UpdateSmsBroadcastInput):
    | SmsBroadcastResource
    | Problem;

  /** Send the rendered text of an SMS broadcast with sample merge data to the phone number given, through the broadcast's Integration. Never sends to the audience, and leaves no message and no figure. Through an Agent connection without mcp:send it is refused with 422: such an Agent connection sends a Test send only to the email address of the User it acts for, never to a phone (ADR 0132). */
  @post
  @route("/{id}/test-send")
  @requiresScopes(#[ApiTokenScope.broadcastsWrite])
  @effect(Effect.create)
  testSend(@path id: EntityId, @body body: TestSendSmsBroadcastInput):
    | NoContentResponse
    | Problem;
}
