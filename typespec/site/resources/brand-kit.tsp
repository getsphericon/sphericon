using TypeSpec.Http;
using TypeSpec.OpenAPI;
using TypeSpec.Rest;
using TypeSpec.Rest.Resource;

namespace Sphericon;

/** Save the Brand kit: the first save creates it and the starter Templates, a later one replaces
 * its values. The fonts, the logo and the website are taken as typed and stored trimmed (ADR 0206). */
@takesTheRead(BrandKitResource)
model SiteSaveBrandKitInput {
  /** Brand color of buttons and links */
  accentColor: HexColor;

  /** Color of text */
  textColor: HexColor;

  /** Color of the message background */
  backgroundColor: HexColor;

  /** Font of headings */
  headingFont: FontFamily;

  /** Font of body text */
  bodyFont: FontFamily;

  /** Address (http or https) of the logo image; empty for none */
  @maxLength(2048)
  logoUrl: string;

  /** Absolute https address of the business's website, where the starter Templates' buttons link; empty for none */
  @maxLength(2048)
  websiteUrl: string;

  /** Color of the text on a button */
  buttonTextColor: HexColor;

  /** Corner radius of a button in pixels, 0 to 32 */
  @minValue(0)
  @maxValue(32)
  buttonRadius: int32;

  /** The footer a new message starts with, as paragraphs of Email blocks (ADR 0255): the server checks it as a message's `doc` and refuses an invalid one on this field. Empty for none: the Workspace then has the default footer */
  footer: EmailBlock[];
}

@tag("Site Brand Kit")
namespace SiteBrandKit {
  /** Read the Brand kit. Every member may read it. */
  @get
  @requiresPermissions(#[])
  @action("brand-kit")
  @autoRoute
  op get(...ResourceParameters<SiteWorkspaceResource>):
    | BrandKitResource
    | SiteErrorResponse;

  /** Save the Brand kit (owner and admin only). The first save also creates the starter
   * Templates (a welcome, a receipt, a digest and a one-button message) in its brand; a later
   * save creates none and changes no message already written. A change is recorded as an Audit
   * entry. */
  @put
  @requiresPermissions(#[Permission.brandKitManage])
  @action("brand-kit")
  @autoRoute
  op save(
    ...ResourceParameters<SiteWorkspaceResource>,
    @body body: SiteSaveBrandKitInput,
  ): BrandKitResource | SiteErrorResponse;

  /** Create the starter Templates again from the saved Brand kit (owner and admin only). It adds
   * new Templates and never touches one that exists or a message already written. Answers 400
   * until the Brand kit has been saved. */
  @post
  // A noun two levels under its owner: `@action` names one segment, so `@autoRoute` cannot build it.
  @route("/workspaces/{workspaceId}/brand-kit/starter-templates")
  @requiresPermissions(#[Permission.brandKitManage])
  op recreateStarterTemplates(@path workspaceId: EntityId):
    | {
        @statusCode statusCode: 201;
        @body body: SiteEmailTemplateResource[];
      }
    | SiteErrorResponse;
}
