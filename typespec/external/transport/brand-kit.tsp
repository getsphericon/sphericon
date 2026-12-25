// The Workspace's Brand kit: /site and /api show the same.

namespace Sphericon;

/** The Workspace's Brand kit (ADR 0040): its colors, fonts, logo, website, button style and footer (the paragraphs a new message starts with, ADR 0255).
 * It sets the style a message starts with (ADR 0218): a message written without a `style` takes
 * its colors, fonts and button style.
 * Its values are copied into a message when the message is authored, so saving it never changes a
 * message already written. A Workspace that has not saved one has the defaults and `saved` false. */
@example(#{
  saved: true,
  accentColor: "#2563eb",
  textColor: "#18181b",
  backgroundColor: "#f4f4f5",
  headingFont: "Georgia, serif",
  bodyFont: "Arial, Helvetica, sans-serif",
  logoUrl: "https://example.com/logo.png",
  websiteUrl: "https://example.com",
  buttonTextColor: "#ffffff",
  buttonRadius: 6,
  footer: #[
    #{
      id: "footer-1",
      type: "paragraph",
      props: #{},
      content: #[
        #{ type: "text", text: "Acme, ", styles: #{} },
        #{ type: "variable", props: #{ name: "postal_address" } }
      ],
      children: #[],
    }
  ],
  defaultFooter: #[],
  footerWarnings: #[],
  updatedAt: "2026-03-14T09:30:00Z",
  revision: 2,
})
model BrandKitResource {
  /** False until the Brand kit is first saved; the values are then the defaults */
  saved: boolean;

  /** Brand color of buttons and links, `#rrggbb` */
  accentColor: string;

  /** Color of text, `#rrggbb` */
  textColor: string;

  /** Color of the message background, `#rrggbb` */
  backgroundColor: string;

  /** Font of headings: a CSS font-family list of web-safe families */
  @untrusted
  headingFont: string;

  /** Font of body text: a CSS font-family list of web-safe families */
  @untrusted
  bodyFont: string;

  /** Address (http or https) of the logo image; empty for none */
  @untrusted
  logoUrl: string;

  /** Address (https) of the business's website, where the starter Templates' buttons link; empty for none. Link a message there rather than to a placeholder */
  @untrusted
  websiteUrl: string;

  /** Color of the text on a button, `#rrggbb` */
  buttonTextColor: string;

  /** Corner radius of a button in pixels, 0 to 32 */
  buttonRadius: int32;

  /** The footer a new message and a new marketing Template start with (ADR 0255): paragraphs of Email blocks, as a message's `doc`, carrying `{{ unsubscribe_url }}` and the Postal address, `{{ postal_address }}` in its country's layout or `{{ postal_address_line }}` on one line, as variables. The default footer while the Workspace has set none */
  @untrusted
  footer: EmailBlock[];

  /** The lint's warnings over the footer (ADR 0255): the tag it lacks, which the send would add to a message that starts from it. Never blocks a save */
  footerWarnings: LintFinding[];

  /** The default footer, in the Instance's language: what `footer` is while none is set, and what a save restores it to */
  @untrusted
  defaultFooter: EmailBlock[];

  /** When the Brand kit was last saved; null while it is not saved */
  updatedAt: Timestamp | null;

  /** The revision of the state this answer shows (ADR 0119): a save names it. A Brand kit not saved yet is revision 1 */
  revision: Revision;
}
