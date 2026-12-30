import "../../lib/main.tsp";

// The author and review vocabulary shared by /ui and /api (ADR 0132).

namespace Sphericon;

/** What wrote a change to an authored object (ADR 0132) */
enum AuthorKind {
  /** A User in the app, in their own session */
  user,

  /** An API token: the Workspace's own, or a User's Personal token, shown with its User */
  api_token,

  /** An Agent connection: an agent's client acting for a User, shown with that User and the client */
  agent_connection,
}

/** The User an author is or acts for */
model AuthorUser {
  /** The User's id; absent once the User was deleted */
  id?: EntityId;

  /** The User's name as it was at the author's last write */
  name: string;
}

/** The token an author wrote with: an API token, a Personal token or an Agent connection */
model AuthorToken {
  /** The token's id; absent once the token was deleted */
  id?: EntityId;

  /** The token's name as it was at the author's last write */
  name: string;
}

/** An Agent connection's client as it declared itself at the author's last write: nothing in it is checked */
model AuthorClient {
  /** The client's self-declared name */
  @untrusted
  name: string;

  /** The host of the client's id, known only when that id is the URL of a Client ID Metadata Document; null for a client that declared none (a dynamically registered one) */
  @untrusted
  host: string | null;
}

/** Who wrote a change to an authored object (ADR 0132) */
model Author {
  /** What wrote it */
  kind: AuthorKind;

  /** The User: a User in the app, the User of a Personal token or of an Agent connection; absent for the Workspace's API token */
  user?: AuthorUser;

  /** The token: absent for a User in the app */
  token?: AuthorToken;

  /** The client of an Agent connection; absent for any other kind */
  client?: AuthorClient;

  /** The author's first write since the object was last approved, or since it was made for an object never approved (a segment, a template) */
  firstWriteAt: Timestamp;

  /** The author's last write */
  lastWriteAt: Timestamp;
}

/** What a review warns of (ADR 0272) */
enum ReviewWarningCode {
  /** A finding of the email lint over the message as it would go out; `finding` is it */
  content,

  /** The workspace's send cap will not let the broadcast out in full: the recipients are more than it lets broadcasts send in a day, or, with the Provider limit holding it back too, what is left of it is too little for longer. The broadcast goes out over several days */
  send_cap,

  /** What broadcasts may use of the Provider limit per 24 hours of the Connection the broadcast goes through will not let it out in full when it starts, with what is already counted and what goes out before it: the broadcast goes out over several days. A broadcast both limits hold back has one warning, `send_cap` or this one, for the limit that ends it later */
  provider_limit,

  /** An email broadcast of more than 1,000 recipients, and more than twice the most its sending domain sent in one day over the last 90 days */
  volume_jump,

  /** More than two Variants on an audience under `smallAudience` */
  split_test_variants,
}

/** The figures behind a warning; each is present for the warnings it is about */
model ReviewWarningFigures {
  /** The recipients the broadcast would take now (`send_cap`, `provider_limit`, `volume_jump`, `split_test_variants`) */
  recipients?: int32;

  /** The messages per 24 hours the send cap or the Provider limit lets broadcasts send (`send_cap`, `provider_limit`) */
  perDay?: int32;

  /** About when the broadcast would have gone out in full (`send_cap`, `provider_limit`) */
  finishesAt?: Timestamp;

  /** The sending domain the broadcast goes out from (`volume_jump`) */
  sendingDomain?: string;

  /** The most messages the sending domain sent in one day over the last 90 days, in the workspace's time zone, test sends left out; zero without history (`volume_jump`) */
  busiestDay?: int32;

  /** How many Variants the broadcast has (`split_test_variants`) */
  variants?: int32;

  /** The recipients under which so many Variants are warned of (`split_test_variants`) */
  smallAudience?: int32;

  /** The Connection whose Provider limit it is (`provider_limit`) */
  connection?: ReviewWarningConnection;
}

/** The Connection a review warning is about */
model ReviewWarningConnection {
  id: EntityId;

  /** The Connection's name */
  name: string;
}

/** One thing a review warns of (ADR 0272). A warning never blocks a schedule or a send. */
@example(#{
  code: ReviewWarningCode.volume_jump,
  message: "This broadcast goes to 5,000 recipients, more than twice the most example.com sent in one day lately (800). Start with a smaller segment.",
  figures: #{ recipients: 5000, sendingDomain: "example.com", busiestDay: 800 },
})
model ReviewWarning {
  /** What the warning is */
  code: ReviewWarningCode;

  /** What to know, in the server's words */
  message: string;

  /** The lint finding behind a `content` warning */
  finding?: LintFinding;

  /** The figures behind the warning */
  figures: ReviewWarningFigures;
}

/** What a person approves when they publish an automation (ADR 0132): who wrote its draft since it was last published, and the hosts it reaches. It warns and never blocks. */
@example(#{
  revision: 3,
  authors: #[reviewAuthorExample],
  hosts: #[#{ host: "example.com", new: true, uses: #[HostUse.link] }],
})
model AutomationDraftReview {
  /** The automation's revision the review was computed on (ADR 0119): Publish names the revision it approves */
  revision: Revision;

  /** Every author of a change to the automation's draft since it was last published, earliest first; none when it has no draft */
  authors: Author[];

  /** Every host the links and images of the draft's messages reach (the live version's when it has no draft), and the host of every HTTP step URL the draft adds against the live version, each once and by name, then the links whose host is decided per recipient. An HTTP step shows only its host, never its URL */
  hosts: ReviewHost[];

  /** Structural warnings of the definition this review would publish. A warning alone never blocks Publish. */
  structuralWarnings?: AutomationStructuralWarning[];
}

/** What a person approves when they publish a rule (ADR 0132): who wrote its draft since it was last published, and the hosts its HTTP Actions call. It warns and never blocks. */
@example(#{
  revision: 2,
  authors: #[reviewAuthorExample],
  hosts: #[#{ host: "hooks.example.com", new: true, uses: #[HostUse.http] }],
})
model RuleDraftReview {
  /** The rule's revision the review was computed on (ADR 0119): Publish names the revision it approves */
  revision: Revision;

  /** Every author of a change to the rule's draft since it was last published, earliest first; none when it has no draft */
  authors: Author[];

  /** The host of every HTTP Action URL the draft adds against the live version, each once and by name; none when it has no draft. Only the host is shown, never the URL */
  hosts: ReviewHost[];
}

/** One author as a review shows it: a User who wrote in the app */
const reviewAuthorExample: Author = #{
  kind: AuthorKind.user,
  user: #{ id: "usr_01HZX8K2M4N6P8Q0R2S4T6V8W0", name: "Ann Lee" },
  firstWriteAt: "2026-03-14T09:30:00Z",
  lastWriteAt: "2026-03-14T10:05:00Z",
};
