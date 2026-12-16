import "../lib/main.tsp";

// The Authors of an authored object and the review that shows them before it is approved (ADR 0132):
// /site and /api show the same.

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

/** One reason Schedule and Send would refuse a broadcast now (ADR 0272): the code, the message and the field at fault they refuse with */
@example(#{
  code: ProblemCode.unverifiedFrom,
  message: "from email must be on a verified sending domain: news@example.com",
  field: "/content/fromEmail",
})
model ReviewRefusal {
  /** The code Schedule refuses with */
  code: ProblemCode;

  /** What is wrong, as Schedule words it */
  message: string;

  /** A JSON Pointer (RFC 6901) to the field of the broadcast's body at fault; absent when the refusal is about no one field */
  field?: string;
}

/** What a review warns of (ADR 0272) */
enum ReviewWarningCode {
  /** A finding of the email lint over the message as it would go out; `finding` is it */
  content,

  /** The recipients are more than the workspace's send cap lets out in a day: the broadcast goes out over several days */
  send_cap,

  /** An email broadcast of more than 1,000 recipients, and more than twice the most its sending domain sent in one day over the last 90 days */
  volume_jump,
}

/** The figures behind a warning; each is present for the warnings it is about */
model ReviewWarningFigures {
  /** The recipients the broadcast would take now (`send_cap`, `volume_jump`) */
  recipients?: int32;

  /** The messages per 24 hours the send cap lets out (`send_cap`) */
  perDay?: int32;

  /** When the send cap would have let the broadcast out in full (`send_cap`) */
  finishesAt?: Timestamp;

  /** The sending domain the broadcast goes out from (`volume_jump`) */
  sendingDomain?: string;

  /** The most messages the sending domain sent in one day over the last 90 days, in the workspace's time zone, test sends left out; zero without history (`volume_jump`) */
  busiestDay?: int32;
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

/** What a person approves when they schedule or send a broadcast (ADR 0132, ADR 0272): who wrote it since it was last scheduled or sent, who last changed its segment, how many recipients it would take and every reason Schedule would refuse it now. It is answered for any broadcast that can be read, ready or not, and sends nothing. */
@example(#{
  revision: 4,
  authors: #[
    #{
      kind: AuthorKind.user,
      user: #{ id: "us_01HZX3K8M2Q7V4N9P5R6T1WYAD", name: "Ann Lee" },
      firstWriteAt: "2026-03-14T09:30:00Z",
      lastWriteAt: "2026-03-19T16:00:00Z",
    }
  ],
  segmentAuthor: #{
    kind: AuthorKind.user,
    user: #{ id: "us_01HZX3K8M2Q7V4N9P5R6T1WYAD", name: "Ann Lee" },
    firstWriteAt: "2026-03-14T09:30:00Z",
    lastWriteAt: "2026-03-14T09:40:00Z",
  },
  hosts: #[#{ host: "example.com", new: false, uses: #[HostUse.link] }],
  recipients: 1204,
  refusals: #[],
  warnings: #[],
})
model BroadcastReview {
  /** The broadcast's revision the review was computed on (ADR 0119): Schedule and Send name the revision they approve */
  revision: Revision;

  /** Every author of a change to the broadcast since it was last scheduled or sent, earliest first */
  authors: Author[];

  /** Who last changed the segment the broadcast is sent to: its author with the latest write. Absent while no segment is chosen or when nobody wrote the segment */
  segmentAuthor?: Author;

  /** Every host the broadcast's links and images reach, each once and by name, then the links whose host is decided per recipient */
  hosts: ReviewHost[];

  /** The recipients the broadcast would take now, the count Schedule answers (ADR 0149): absent while no audience is chosen or the audience cannot be counted */
  recipients?: int32;

  /** Every reason Schedule and Send would refuse the broadcast now, each with the code Schedule refuses with; empty for a broadcast that is ready */
  refusals: ReviewRefusal[];

  /** Everything the broadcast would go out with that deserves a look and blocks nothing (ADR 0272): the content checks of an email, the send cap, a jump in the sending domain's volume. Empty for a broadcast with none, and always for a channel other than email beyond the send cap */
  warnings: ReviewWarning[];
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
