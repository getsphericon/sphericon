// The style of an email message (ADR 0218): /site and /api write the same.

namespace Sphericon;

/** The style of an email message (ADR 0218): its colors, fonts and button radius, the Brand kit's
 * message fields copied when the message is authored and changed for that message alone. A write
 * without one takes the Workspace's Brand kit. Every field is required; a value outside the rules
 * `email_schema` gives is refused with the field and the reason. */
model MessageStyle {
  /** Color behind the message, `#rrggbb` */
  backgroundColor: string;

  /** Color of text, `#rrggbb` */
  textColor: string;

  /** Color of buttons and links, `#rrggbb` */
  accentColor: string;

  /** Color of the text on a button, `#rrggbb` */
  buttonTextColor: string;

  /** Font of headings: a CSS font-family list of web-safe families */
  headingFont: string;

  /** Font of body text: a CSS font-family list of web-safe families */
  bodyFont: string;

  /** Corner radius of a button in pixels, 0 to 32 */
  buttonRadius: int32;
}

/** The style of an email message as a request writes it: a model of its own beside MessageStyle,
 * which a response gives (ADR 0148) */
model MessageStyleInput is MessageStyle;
