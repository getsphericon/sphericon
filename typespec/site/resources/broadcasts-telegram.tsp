using TypeSpec.Http;
using TypeSpec.OpenAPI;

namespace Sphericon;

// A Telegram Broadcast's own contract (ADR 0210): its resource, create, update and figures.
// Telegram has no Test send: the author would need a Binding of their own (ADR 0080). What every
// Channel shares (Send, Schedule, Cancel, the review, archiving) stays on `/broadcasts/{broadcastId}`.

/**
 * The delivery figures of a Telegram broadcast: those every Channel reports, and what it earned.
 * Telegram gives only the acceptance of a message, and cannot tell an open or a delivery.
 */
model SiteTelegramBroadcastFigures {
  ...SiteBroadcastFigures;
}

/** A Telegram broadcast as its editor and its report read it (ADR 0210) */
model SiteTelegramBroadcastResource {
  ...SiteBroadcastStateOf<SiteTelegramBroadcastFigures>;
  ...SiteBroadcastFieldsOf<SiteTelegramBroadcastContent>;
}

/** Request body for creating a Telegram broadcast: an omitted field takes its default. A Workspace with no Telegram integration is refused with 400. */
model SiteCreateTelegramBroadcastInput {
  ...SiteCreateBroadcastFields;

  /** What the broadcast says; omitted is an empty text with no image, no buttons, the link preview on and no unsubscribe button */
  content?: TelegramBroadcastContentInput;
}

/** Request body for updating a draft Telegram broadcast: every field its editor writes, as the editor holds them (ADR 0203) */
@takesTheRead(SiteTelegramBroadcastResource)
model SiteUpdateTelegramBroadcastInput {
  ...SiteBroadcastFieldsOf<SiteTelegramBroadcastContentInput>;
}

/**
 * A Telegram broadcast's create, read and save (ADR 0210). A broadcast of another Channel is not
 * found through them (404), as one that does not exist.
 */
@route("/workspaces/{workspaceId}/broadcasts/telegram")
@tag("Site Broadcasts")
interface SiteTelegramBroadcasts {
  /** Create a draft Telegram broadcast, which sends on Telegram from then on */
  @post
  @requiresPermissions(#[])
  create(
    @path workspaceId: EntityId,
    @body body: SiteCreateTelegramBroadcastInput,
  ):
    | {
        @statusCode statusCode: 201;
        @body body: SiteTelegramBroadcastResource;
      }
    | Problem;

  /** Read a Telegram broadcast, its progress included while it is sending */
  @get
  @route("/{broadcastId}")
  @requiresPermissions(#[])
  get(@path workspaceId: EntityId, @path broadcastId: EntityId):
    | SiteTelegramBroadcastResource
    | Problem;

  /** Save a draft Telegram broadcast whole (ADR 0203). An archived broadcast is a 409, and so is one past draft. */
  @put
  @route("/{broadcastId}")
  @requiresPermissions(#[])
  update(
    @path workspaceId: EntityId,
    @path broadcastId: EntityId,
    @body body: SiteUpdateTelegramBroadcastInput,
  ): SiteTelegramBroadcastResource | Problem;
}
