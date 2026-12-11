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

/** What a person approves when they schedule or send a broadcast (ADR 0132): who wrote it since it was last scheduled or sent, and who last changed its segment. It refuses what Schedule and Send would refuse for the audience and the From: a draft whose audience is not chosen, or an email broadcast whose From is on no verified sending domain, has none. */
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
