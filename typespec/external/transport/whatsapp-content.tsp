// The pieces of a WhatsApp message's content (ADR 0078) the Automation step and the Broadcast share,
// and the templates it refers to, as Meta keeps them.

namespace Sphericon;

/** The kind of file a template's media header carries */
enum WhatsAppMediaKind {
  image,
  video,
  document,
}

/** The value of one variable of a template */
model WhatsAppVariable {
  /** What stands between the braces in the template's text, such as `1` or `first_name` */
  placeholder: string;

  /** The name the value is sent under, as the template list gives it: empty for a numbered variable, whose value goes by its place */
  parameterName: string;

  /** A Liquid expression the value is rendered from */
  @untrusted
  value: string;
}

/** The file of a template's media header */
model WhatsAppHeaderMedia {
  /** The kind of the file, as the template's header takes it */
  kind: WhatsAppMediaKind;

  /** A Liquid expression that renders to the file's https URL, which Meta downloads */
  @untrusted
  url: string;
}

/** The suffix of one URL button */
model WhatsAppButtonValue {
  /** The button's place among the template's buttons, from 0 */
  index: int32;

  /** The name of the URL's variable, empty for a numbered one */
  parameterName: string;

  /** The button's URL as the template list gives it, with its variable */
  @untrusted
  url: string;

  /** A Liquid expression appended to the button's URL. A full link here is tracked, and goes out as a short link, when the button's `tracksSuffix` is set */
  @untrusted
  suffix: string;
}

/** A WhatsApp message: a template Meta approved, by name and language, and the values it takes. Meta keeps the template's text, so it can change there. */
model WhatsAppContent {
  /** The template's name */
  templateName: string;

  /** The template's language code, such as `en_US` */
  templateLanguage: string;

  /** The body's variables, in the template's order */
  body: WhatsAppVariable[];

  /** The text header's variable, omitted when the header has none */
  headerText?: WhatsAppVariable;

  /** The file of a media header, omitted when the template has none */
  headerMedia?: WhatsAppHeaderMedia;

  /** The suffixes of the URL buttons that take one */
  buttons: WhatsAppButtonValue[];
}

/** The value of one variable, as stored */
model StoredWhatsAppVariable {
  ...WhatsAppVariable;
}

/** The file of a media header, as stored */
model StoredWhatsAppHeaderMedia {
  ...WhatsAppHeaderMedia;
}

/** The suffix of one URL button, as stored */
model StoredWhatsAppButtonValue {
  ...WhatsAppButtonValue;
}

/** A WhatsApp message as a Broadcast keeps it: its template and the values it takes */
model StoredWhatsAppContent {
  ...OmitProperties<
    WhatsAppContent,
    "body" | "headerText" | "headerMedia" | "buttons"
  >;

  /** The body's variables, in the template's order */
  body: StoredWhatsAppVariable[];

  /** The text header's variable, omitted when the header has none */
  headerText?: StoredWhatsAppVariable;

  /** The file of a media header, omitted when the template has none */
  headerMedia?: StoredWhatsAppHeaderMedia;

  /** The suffixes of the URL buttons that take one */
  buttons: StoredWhatsAppButtonValue[];
}

/** A variable of a template's text or button URL */
model WhatsAppTemplateVariable {
  /** What stands between the braces */
  placeholder: string;

  /** The name its value is sent under, empty for a numbered one */
  parameterName: string;
}

/** A template's header: a text, or a file of `mediaKind` */
model WhatsAppTemplateHeader {
  /** The header's text, empty for a media header */
  @untrusted
  text: string;

  /** The text's variable */
  variables: WhatsAppTemplateVariable[];

  /** The kind of file a media header takes, null for a text header */
  mediaKind: WhatsAppMediaKind | null;
}

/** A template's body */
model WhatsAppTemplateBody {
  /** The body's text */
  @untrusted
  text: string;

  /** Its variables, in the order their values are sent in */
  variables: WhatsAppTemplateVariable[];
}

/** What a template's button does */
enum WhatsAppButtonKind {
  url,
  phone_number,
  quick_reply,
  other,
}

/** One button of a template */
model WhatsAppTemplateButton {
  /** The button's place among the template's buttons, from 0 */
  index: int32;

  /** What the button does */
  kind: WhatsAppButtonKind;

  /** The button's label */
  @untrusted
  text: string;

  /** The URL of a URL button, else empty */
  @untrusted
  url: string;

  /** The number of a phone button, else empty */
  @untrusted
  phoneNumber: string;

  /** The URL's variable, whose value is the button's suffix */
  variables: WhatsAppTemplateVariable[];

  /** Whether a full link mapped to the suffix is tracked: the button's URL starts with the Workspace's Tracking domain */
  tracksSuffix: boolean;

  /** Whether a tap on the button unsubscribes the person: a quick reply whose label is the opt-out of a marketing template. A tap on any other button is an ordinary reply */
  optOut: boolean;

  /** Whether `{{ unsubscribe_url }}` in the suffix opens the unsubscribe page: the button's URL is the start of the unsubscribe link */
  opensUnsubscribeLink: boolean;

  /** Whether `{{ unsubscribe_url }}` in the suffix would make a broken link, which Schedule and Publish refuse: the button's URL is on the tracking domain and is not the start of the unsubscribe link. With this and `opensUnsubscribeLink` both false the whole link is added to the button's URL */
  breaksUnsubscribeLink: boolean;
}

/** An approved marketing template of a number's Messaging account */
model WhatsAppTemplate {
  /** The template's name */
  @untrusted
  name: string;

  /** Its language code */
  language: string;

  /** The header, null when it has none */
  header: WhatsAppTemplateHeader | null;

  /** The body */
  body: WhatsAppTemplateBody;

  /** The footer's text, empty when it has none */
  @untrusted
  footer: string;

  /** The buttons, in their order */
  buttons: WhatsAppTemplateButton[];
}

/** The templates a number's marketing messages can use, read from Meta now */
@example(#{
  items: #[
    #{
      name: "spring_sale",
      language: "en_US",
      header: null,
      body: #{
        text: "Hi {{1}}, the spring sale is on.",
        variables: #[#{ placeholder: "1", parameterName: "" }],
      },
      footer: "Reply STOP to opt out",
      buttons: #[],
    }
  ],
})
model WhatsAppTemplateList {
  /** The approved marketing templates whose every value a send can carry */
  items: WhatsAppTemplate[];
}

/** Request body for the Test send of a WhatsApp message */
@example(#{
  phone: "+14155550100",
  content: #{
    templateName: "spring_sale",
    templateLanguage: "en_US",
    body: #[
      #{ placeholder: "1", parameterName: "", value: "{{ first_name }}" }
    ],
    buttons: #[],
  },
})
model TestSendWhatsAppInput {
  /** Phone number to send to, in international format with its country code (+14155550100); a value that is no such number is a 400 */
  phone: string;

  /** The message to send */
  content: WhatsAppContent;
}
