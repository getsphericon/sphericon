import "../transport/signup-survey.tsp";

using TypeSpec.Http;

namespace Sphericon;

/** The answers to the Sign-up survey, sent once after its last screen. `role`, `companySize`
 * and `mainGoal` are required; `heardFrom` is optional, absent or `null` when skipped. Each
 * `…Other` text is kept only with its question's `other` choice and ignored otherwise; it is
 * trimmed, and a blank one is none (ADR 0206). `recommendedBy` is kept the same way with
 * `heardFrom` `recommendation`, and is never required. */
model SiteSignupSurveyInput {
  /** What the User does */
  role: SignupRole;

  /** What the User does, when `role` is `other` */
  @maxLength(100)
  roleOther?: string;

  /** How many people work at the User's organization */
  companySize: SignupCompanySize;

  /** The company size, when `companySize` is `other` */
  @maxLength(100)
  companySizeOther?: string;

  /** What the User wants to do first with the product */
  mainGoal: SignupGoal;

  /** The main goal, when `mainGoal` is `other` */
  @maxLength(100)
  mainGoalOther?: string;

  /** How the User first heard about the product, `null` when the question was skipped */
  heardFrom?: SignupSource | null;

  /** How the User first heard about the product, when `heardFrom` is `other` */
  @maxLength(100)
  heardFromOther?: string;

  /** Who recommended the product (a person, a company or a site), when `heardFrom` is
   * `recommendation`; optional */
  @maxLength(100)
  recommendedBy?: string;
}

// A singleton of the signed-in caller (`/me`, `/session`) or a sign-in step: it has no id to `@key`, so `@autoRoute` cannot build it. The routes of its operations extend it.
@route("/me/sign-up-survey-answers")
@tag("Site User")
namespace SiteSignUpSurveyAnswers {
  /** Answer the Sign-up survey. It belongs to the User, so it takes no Workspace. The answers
   * are stored and the User stops owing the survey in one transaction (204). 409 when the User
   * does not owe the survey: it was answered already, or the User was never asked (the
   * Instance has it off, or the User joined by an Invitation). 400 for a missing required
   * answer, a value outside the lists or an `…Other` text or `recommendedBy` over its length. Nothing is stored for
   * a refused request. */
  @post
  op create(@body body: SiteSignupSurveyInput):
    | NoContentResponse
    | SiteErrorResponse;
}
