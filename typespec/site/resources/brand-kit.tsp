using TypeSpec.Http;
using TypeSpec.OpenAPI;

namespace Sphericon;

/** A color written `#rrggbb` */
@pattern("^#[0-9a-fA-F]{6}$")
scalar HexColor extends string;

/** A CSS font-family list of web-safe families: letters, digits, spaces, commas and hyphens only. Surrounding spaces are trimmed before it is stored (ADR 0206). */
@pattern("^ *[A-Za-z0-9][A-Za-z0-9 ,-]*$")
@maxLength(200)
scalar FontFamily extends string;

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

  /** Plain text printed under the starter messages, at most 500 characters; empty for none */
  @maxLength(500)
  footerText: string;
}

@route("/workspaces/{workspaceId}/brand-kit")
@tag("Site Brand Kit")
namespace SiteBrandKit {
  /** Read the Brand kit. Every member may read it. */
  @get
  @requiresPermissions(#[])
  op get(@path workspaceId: EntityId): BrandKitResource | Problem;

  /** Save the Brand kit (owner and admin only). The first save also creates the starter
   * Templates (a welcome, a receipt, a digest and a one-button message) in its brand; a later
   * save creates none and changes no message already written. A change is recorded as an Audit
   * entry. */
  @put
  @requiresPermissions(#[Permission.brandKitManage])
  op save(@path workspaceId: EntityId, @body body: SiteSaveBrandKitInput):
    | BrandKitResource
    | Problem;

  /** Create the starter Templates again from the saved Brand kit (owner and admin only). It adds
   * new Templates and never touches one that exists or a message already written. Answers 422
   * until the Brand kit has been saved. */
  @post
  @route("/starter-templates")
  @requiresPermissions(#[Permission.brandKitManage])
  op recreateStarterTemplates(@path workspaceId: EntityId):
    | {
        @statusCode statusCode: 201;
        @body body: SiteEmailTemplateResource[];
      }
    | Problem;
}
