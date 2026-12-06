using TypeSpec.Http;
using TypeSpec.OpenAPI;

namespace Sphericon;

// A Telegram Broadcast's own contract (ADR 0210): its resource, create and update. Telegram has no
// Test send: the author would need a Binding of their own (ADR 0080). What every Channel shares (the
// list, Segment, Schedule, Cancel, the review, the report, archiving) stays on `/broadcasts/{id}`.

/** A Telegram broadcast */
model TelegramBroadcastResource {
  ...BroadcastOf<TelegramBroadcastContent>;
}

/** Request body for creating a Telegram broadcast: an omitted field takes its default */
model CreateTelegramBroadcastInput {
  ...CreateBroadcastFields;

  /** What the broadcast says; omitted is an empty text with no image, no buttons, the link preview on and no unsubscribe button */
  content?: TelegramBroadcastContentInput;
}

/** Request body for updating a draft Telegram broadcast: an omitted field keeps its value, null clears it */
model UpdateTelegramBroadcastInput {
  ...UpdateBroadcastFields;

  /** What the broadcast says; an omitted field of it keeps its value. Omitted keeps the content. */
  content?: TelegramBroadcastContentInput;
}

/**
 * A Telegram broadcast's create, read and update (ADR 0210). A broadcast of another Channel is not
 * found through them (404), as one that does not exist.
 */
@route("/broadcasts/telegram")
@tag("Broadcasts")
interface BroadcastsTelegram {
  /** Create a draft Telegram broadcast, which sends on Telegram from then on */
  @post
  @requiresScopes(#[ApiTokenScope.broadcastsWrite])
  @effect(Effect.create)
  create(@body body: CreateTelegramBroadcastInput):
    | {
        @statusCode statusCode: 201;
        @body body: TelegramBroadcastResource;
      }
    | Problem;

  /** Read a Telegram broadcast */
  @get
  @route("/{id}")
  @requiresScopes(#[ApiTokenScope.broadcastsRead])
  get(@path id: EntityId): TelegramBroadcastResource | Problem;

  /** Update a draft Telegram broadcast. An archived broadcast is a 409, and so is one past draft. */
  @put
  @route("/{id}")
  @requiresScopes(#[ApiTokenScope.broadcastsWrite])
  @effect(Effect.change)
  update(@path id: EntityId, @body body: UpdateTelegramBroadcastInput):
    | TelegramBroadcastResource
    | Problem;
}
