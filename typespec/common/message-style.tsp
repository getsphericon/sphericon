// The style of an email message (ADR 0218): /site and /api write the same.

namespace Sphericon;

/** A color written `#rrggbb` */
@pattern("^#[0-9a-fA-F]{6}$")
scalar HexColor extends string;

/** A CSS font-family list of web-safe families: letters, digits, spaces, commas and hyphens only. Surrounding spaces are trimmed before it is stored (ADR 0206). */
@pattern("^ *[A-Za-z0-9][A-Za-z0-9 ,-]*$")
@maxLength(200)
scalar FontFamily extends string;

/** The style of an email message (ADR 0218): its colors, fonts and button radius, the Brand kit's
 * message fields copied when the message is authored and changed for that message alone, held to
 * the Brand kit's rules. A write without one takes the Workspace's Brand kit. Every field is
 * required. */
model MessageStyle {
  /** Color behind the message, `#rrggbb` */
  backgroundColor: HexColor;

  /** Color of text, `#rrggbb` */
  textColor: HexColor;

  /** Color of buttons and links, `#rrggbb` */
  accentColor: HexColor;

  /** Color of the text on a button, `#rrggbb` */
  buttonTextColor: HexColor;

  /** Font of headings: a CSS font-family list of web-safe families */
  headingFont: FontFamily;

  /** Font of body text: a CSS font-family list of web-safe families */
  bodyFont: FontFamily;

  /** Corner radius of a button in pixels, 0 to 32 */
  @minValue(0)
  @maxValue(32)
  buttonRadius: int32;
}

/** The style of an email message as a request writes it: a model of its own beside MessageStyle,
 * which a response gives (ADR 0148) */
model MessageStyleInput is MessageStyle;
