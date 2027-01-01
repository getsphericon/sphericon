import "@typespec/http";
import "@typespec/openapi";
import "./transport/scalars.tsp";
import "./transport/errors.tsp";
import "./transport/onsite-form-display.tsp";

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

/** Public display rules. Conditions from Segments and Visitor attributes stay private.
 * The triggers are combined with OR: the first that fires shows the form, and a form with no
 * trigger shows as soon as its conditions hold. The conditions are combined with AND: a trigger
 * shows the form only while they all hold. An embedded form ignores the triggers. */
model FormDisplayRules is FormDisplayRulesOf<
  SiteOnsiteFormURLRule,
  FormEntryCampaign
>;

model PublishedForm {
  id: EntityId;
  version: EntityId;
  format: SiteOnsiteFormFormat;
  publishedAt: Timestamp;

  /** Condition (AND): whom the form shows to; the server decides it. */
  audience: FormPublicAudience;

  rules: FormDisplayRules;

  /** Condition (AND): the display window resolved in the Workspace zone. */
  startsAt?: Timestamp;

  endsAt?: Timestamp;

  /** Whether the Workspace sends marketing email only to a Verified address (ADR 0428): the success
   * step then shows its "check your inbox" blocks. It says nothing about any address. */
  requireVerifiedAddress: boolean;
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

  /** The hostnames of the Workspace's own sites, each matched exactly. The tracker hands a Visitor over
   * in an `https` link to one of them on another domain (ADR 0431). Anyone who has the collect key can
   * read them, and it is in the page. */
  sites: string[];

  forms: PublishedForm[];
}

model FormContentResponse {
  ...FormCacheHeaders;
  @body body: PublishedFormContent;
}

model PublishedFormContent {
  id: EntityId;
  version: EntityId;

  /** The exact document approved for this version. */
  content: unknown;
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

/** A Visitor's Tracker consent is granted: the personal audiences of these versions are resolved. */
model FormAudienceGrantInput {
  key: string;
  visitorId: string;
  versions: EntityId[];
}

/** A Visitor's Tracker consent is refused: no personal audience is resolved. */
model FormAudienceRefusalInput {
  key: string;
  visitorId: string;
}

/** The signed times of a challenge, in Unix milliseconds. */
model FormChallengeData {
  issuedAt: int64;
  expiresAt: int64;
}

/** The parameters of an ALTCHA v2 challenge, as ALTCHA names them. */
model FormChallengeParameters {
  algorithm: string;
  nonce: string;
  salt: string;
  cost: integer;
  keyLength: integer;
  keyPrefix: string;
  data: FormChallengeData;
}

/** An ALTCHA v2 challenge. */
model FormSignedChallenge {
  parameters: FormChallengeParameters;
  signature: string;
}

model FormChallenge {
  ...FormSignedChallenge;

  /** Seconds from its issue until the challenge expires. */
  expiresIn: int64;
}

model FormSolution {
  counter: integer;
  derivedKey: string;
}

/** A solved challenge: an ALTCHA v2 payload. */
model FormProof {
  challenge: FormSignedChallenge;
  solution: FormSolution;
}

/**
 * Milliseconds from a form being shown to its submit, no fewer than a person takes (ADR 0315).
 * An autofilled one-field form takes about as long, so the minimum stays at the low end.
 */
@minValue(2000)
scalar FormFillMilliseconds extends int32;

model FormSubmitInput {
  ...FormFilling;
  proof: FormProof;
  email?: EmailAddress;

  /** The exact email the visitor explicitly chose after reviewing a suggestion. */
  reviewedEmail?: EmailAddress;

  @maxLength(255)
  firstName?: string;

  visitorId?: string;
  permission?: boolean;
  device?: SiteOnsiteFormDevice;

  /** Page context collected only with Tracker consent. */
  context?: FormResponseContext;

  /**
   * The value of the form's hidden field, which a person never sees and leaves empty. A submit that
   * fills it gets the answer any other would; where that is accepted, it records nothing but the
   * form's spam count.
   */
  honeypot?: string;
}

/** The current Tracker policy and published display rules. */
// A path the embedded form script calls on the public forms host, with no resource id.
@route("/config")
@get
op formConfigRead(
  @query key: string,
  @header("If-None-Match") ifNoneMatch?: string,
): FormConfigResponse | NotModifiedResponse | Problem;

/** The content of a live On-site form version. */
// A path the embedded form script calls on the public forms host, with no resource id.
@route("/content")
@get
op formContentRead(
  @query key: string,
  @query id: EntityId,
  @query version: EntityId,
  @header("If-None-Match") ifNoneMatch?: string,
): FormContentResponse | NotModifiedResponse | Problem;

/** Resolve eligible forms for this Visitor and the versions the browser received. */
// A path the embedded form script calls on the public forms host, with no resource id.
@route("/audience-grants")
@post
op formAudienceGrantCreate(@body body: FormAudienceGrantInput):
  | EntityId[]
  | Problem;

/** Record that the Visitor refused Tracker consent; the answer holds no personal audience. */
// A path the embedded form script calls on the public forms host, with no resource id.
@route("/audience-refusals")
@post
op formAudienceRefusalCreate(@body body: FormAudienceRefusalInput):
  | EntityId[]
  | Problem;

/**
 * Issue a signed ALTCHA challenge for a filling of one version of a form. Ask for it when the form
 * is shown: it lives for an hour, and a submit sent within a few seconds of its issue is taken for
 * a bot's: it gets the answer any other would, and where that is accepted it is only counted as spam.
 */
// A path the embedded form script calls on the public forms host, with no resource id.
@route("/challenge")
@get
op formChallengeCreate(
  @query key: string,
  @query id: EntityId,
  @query version: EntityId,
  @query submissionId: string,
): FormChallenge | Problem;

enum FormSubmissionOutcome {
  accepted,
  emailSuggestion,
}

model FormSubmission {
  outcome: FormSubmissionOutcome;

  /** Set with `emailSuggestion`: the address the visitor may review and confirm. */
  suggestedEmail?: EmailAddress;
}

/** Accept answers against the displayed version once per filling, or offer an email suggestion
 * (the outcome of one `200`), or refuse the email as typed with a field error (an address new to
 * the Workspace at a domain that cannot receive mail). */
// A path the embedded form script calls on the public forms host, with no resource id.
@route("/submissions")
@post
op formSubmissionCreate(@body body: FormSubmitInput): FormSubmission | Problem;

model NotModifiedResponse {
  @statusCode statusCode: 304;
  ...FormCacheHeaders;
}

/** A temporary draft reference and the Workspace collect key from the page. */
model FormPreviewInput {
  key: string;

  @secret
  token: string;
}

model FormPreviewContent {
  format: SiteOnsiteFormFormat;

  /** The saved capture and success document. */
  content: unknown;

  /** Whether the success step shows its "check your inbox" blocks, as `PublishedForm` has it. */
  requireVerifiedAddress: boolean;
}

/** Read a saved draft with a valid preview reference, without caching. */
// A path the embedded form script calls on the public forms host, with no resource id.
@route("/preview")
@post
op formPreviewRead(@body body: FormPreviewInput): FormPreviewContent | Problem;
