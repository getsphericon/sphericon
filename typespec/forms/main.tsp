import "@typespec/http";
import "@typespec/openapi";
import "../common/scalars.tsp";
import "../common/errors.tsp";
import "../common/onsite-form-display.tsp";

using TypeSpec.Http;
using TypeSpec.OpenAPI;

@service(#{ title: "Sphericon Form API" })
@doc("Browser SDK configuration, public form content, private eligibility and form submissions.")
@info(#{ version: "1.0.0" })
@server("http://localhost:3000/forms", "Local development Form API")
@everyOperationDeclares("problem")
namespace Sphericon;

enum FormPublicAudience {
  everyone,
  anonymous,
  personalized,
}

model PublishedForm {
  id: EntityId;
  version: EntityId;
  format: SiteOnsiteFormFormat;
  publishedAt: Timestamp;
  audience: FormPublicAudience;
  rules: FormDisplayRules;

  /** The display window resolved in the Workspace zone. */
  startsAt?: Timestamp;

  endsAt?: Timestamp;
}

model FormCacheHeaders {
  @header("Cache-Control") cacheControl: string;
  @header("ETag") etag: string;
}

model FormConfigResponse {
  ...FormCacheHeaders;
  @header("Access-Control-Expose-Headers") exposeHeaders: string;
  @body body: FormConfig;
}

model FormConfig {
  requireTrackerConsent: boolean;
  forms: PublishedForm[];
}

model FormContent {
  title: string;
  description?: string;
  email?: boolean;
  firstName?: boolean;
  permissionStatement?: string;
}

model FormContentResponse {
  ...FormCacheHeaders;
  @body body: PublishedFormContent;
}

model PublishedFormContent {
  id: EntityId;
  version: EntityId;
  content: FormContent;
}

model FormLookup {
  /** Public Workspace collect key from the snippet. */
  key: string;

  id: EntityId;
  version: EntityId;
}

model FormFilling {
  ...FormLookup;
  submissionId: string;
}

model FormAudienceInput {
  key: string;
  visitorId: string;
  granted: boolean;
  versions: EntityId[];
}

model FormProof {
  algorithm: string;
  salt: string;
  challenge: string;
  signature: string;
  number: int64;
}

model FormChallenge {
  algorithm: string;
  salt: string;
  challenge: string;
  signature: string;
  maxNumber: int64;
}

model FormSubmitInput {
  ...FormFilling;
  proof: FormProof;
  email?: EmailAddress;

  @maxLength(255)
  firstName?: string;

  visitorId?: string;
  permission?: boolean;
}

/** The current Tracker policy and published display rules. */
@route("/config")
@get
op formConfigRead(
  @query key: string,
  @header("If-None-Match") ifNoneMatch?: string,
): FormConfigResponse | NotModifiedResponse | Problem;

/** The content of a live On-site form version. */
@route("/content")
@get
op formContentRead(
  @query key: string,
  @query id: EntityId,
  @query version: EntityId,
  @header("If-None-Match") ifNoneMatch?: string,
): FormContentResponse | NotModifiedResponse | Problem;

/** Resolve eligible forms for this Visitor and the versions the browser received. */
@route("/audience")
@post
op formAudienceRead(@body body: FormAudienceInput): EntityId[] | Problem;

/** Issue a signed ALTCHA challenge for a filling of one version of a form. */
@route("/challenge")
@get
op formChallengeCreate(
  @query key: string,
  @query id: EntityId,
  @query version: EntityId,
  @query submissionId: string,
): FormChallenge | Problem;

/** Accept answers against the displayed version once per filling. */
@route("/submit")
@post
op formSubmitCreate(@body body: FormSubmitInput): NoContentResponse | Problem;

model NotModifiedResponse {
  @statusCode statusCode: 304;
  ...FormCacheHeaders;
}
