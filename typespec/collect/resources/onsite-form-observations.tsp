import "../transport/onsite-form-display.tsp";

using TypeSpec.Http;

namespace Sphericon;

enum OnsiteFormObservationKind {
  shown,
  closed,
  clicked,

  /** A Form step was reached: sent once per step per filling */
  reached,
}

enum OnsiteFormObservationDevice {
  desktop,
  mobile,
  `unknown`,
}

/** A live form interaction sent only with Tracker consent. */
model OnsiteFormObservationInput {
  formId: EntityId;
  versionId: EntityId;

  @minLength(1)
  @maxLength(255)
  visitorId: string;

  /** Generate one ID per observation and reuse it on retries. */
  clientEventId: ClientEventId;

  /** `shown` and `closed` name the start step only; `clicked` and `reached` any step the version
   * holds. `reached` is only counted by step: its `context` is not kept */
  kind: OnsiteFormObservationKind;

  /** The id of a Form step the version holds: `capture` or `success` */
  @minLength(1)
  @maxLength(64)
  step: string;

  device: OnsiteFormObservationDevice;
  context?: FormResponseContext;

  /** The code that sent the request, so that an Instance can tell an old caller from a new one */
  library?: CollectLibrary | null;

  /** The client's clock as this request is sent, set again on every attempt. The observation is
   * counted at the server's time of receipt less its age, `sentAt` less `occurredAt`, so a clock
   * that is wrong moves nothing and none is in the future */
  sentAt: Timestamp;

  /** When it happened, by the client's clock; later than `sentAt`, it happened when it was received,
   * and one older than the version's publication counts as of the publication */
  occurredAt: Timestamp;
}

// An ingestion path: the tracker and the Telegram bot post to a fixed URL, with no resource id.  The routes of its operations extend it.
@route("/onsite-form-observations")
@tag("Collect")
namespace CollectOnsiteFormObservations {
  @post
  op create(@body body: OnsiteFormObservationInput):
    | NoContentResponse
    | Problem;
}
