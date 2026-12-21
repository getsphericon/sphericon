import "../transport/onsite-form-display.tsp";

using TypeSpec.Http;

namespace Sphericon;

enum OnsiteFormObservationKind {
  shown,
  closed,
  clicked,
}

enum OnsiteFormObservationStep {
  capture,
  success,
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

  kind: OnsiteFormObservationKind;
  step: OnsiteFormObservationStep;
  device: OnsiteFormObservationDevice;
  context?: FormResponseContext;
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
