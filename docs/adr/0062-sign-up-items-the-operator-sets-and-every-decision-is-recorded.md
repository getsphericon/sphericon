---
status: accepted
---

# Sign-up items: the operator sets what a person accepts, and every decision is recorded

> **Amended by [[0407-a-sign-up-item-is-one-line-of-text-and-the-app-keeps-no-document]]:** an item has no title and
> no Legal document. It is one line of text with the operator's own links, a save of a changed line is its next
> version, and a Consent record is a decision on a version of the line.

Sign-up asked for nothing and recorded nothing: `/register` and a Sign-in provider's first login
([[0048-sign-in-providers-prove-an-email-and-replace-only-the-password]]) created the User and its
first Workspace at once. What a person must accept or may agree to depends on the market an Instance
serves (terms and a privacy notice in one, a separate consent to the processing of personal data or to
advertising mail in another), and an open-core Instance can run in any of them, so the core cannot
know the rules. It gives the operator a mechanism instead: **Sign-up items**, each with a versioned
**Legal document**, and a **Consent record** of every decision.

## Decisions

- **The market is the Instance's.** One Instance serves one market, in one language. The core ships
  no legal text, names no jurisdiction and has no Sign-up item until a Staff member adds one in the
  Staff console ([[0063-every-instance-has-a-staff-console-and-sign-up-is-always-open]]); with
  none, sign-up behaves as before.
- **A Sign-up item** has a key, a title and a kind: a **required acceptance** (a checkbox without
  which no User is created), an **optional consent** (an unticked checkbox that sign-up never
  depends on) or a **notice** (a link, nothing to tick). An item may be marked as consent to the
  operator's mailings.
- **A Legal document** is the item's text, Markdown kept in the Instance's database and served on a
  fixed public page of the app. A draft is edited freely; publishing makes an immutable version that
  takes effect at once. A new text is a new version, never an edit of a published one. A version
  records the Staff member who published it and when; the per-Workspace Audit log is not the place.
- **The app asks, the server checks.** The sign-up form, the Invitation form and the screen after a
  Sign-in provider show the items, and the server refuses a sign-up that lacks a required
  acceptance; the browser's checkbox is never the only check.
- **A Sign-in provider creates no User before the items are answered.** When the decision of ADR 0048
  would create a User, or take over an Unverified User holding the address, and the Instance has
  Sign-up items, the callback keeps a short-lived pending sign-up on the server and the app shows the
  items; the User (created, or taken over), its Linked identity, its first Workspace and the Consent
  records are written together on submit, and declining changes nothing. A
  known Linked identity signs in as before.
- **Whoever proves the address answers the items.** With email verification required, the answers
  given on the sign-up form are stored before anyone proved the address is theirs. So a Sign-up
  completed outside the Sign-up browser
  ([[0358-a-sign-up-browser-stands-for-the-password-entered-in-it]]), through the verification link
  or a password reset link, asks the items in effect with the new password. A required acceptance
  not ticked refuses the completion and leaves the link standing, and the answers given there
  become the User's current ones, an optional consent left out as declined. In the Sign-up browser
  nothing is asked. A reset asks only after its link stood, so it says nothing of an address to
  anyone else, and a Verified User's reset asks nothing.
- **A new version asks nothing of the Users who signed up before.** Sign-up asks for the version
  in effect, and the Consent records keep which version each User accepted. Telling the Users of a
  new text is the operator's, by their own mail (the feed of Users below), and what continued use
  means is said in the operator's own terms. The same holds for an item added to an Instance that
  already has Users, and for an Owner made by the CLI.
- **Optional consents are the User's to change** in their account settings. A User who signed up
  before an optional item existed is not asked.
- **A Consent record** is one decision of a User on one version: accepted, declined or withdrawn, or
  shown for a notice, with the time, where it was made (sign-up form, provider screen, Invitation,
  verification link, password reset, account settings), the IP address and the user agent. Records are only ever added; the latest per item is
  the current state. They belong to the User, not to a Workspace, so a User who joins another
  Workspace answers nothing again, and they are deleted with the User
  ([[0050-a-user-deletes-themself-at-once-and-the-audit-log-keeps-their-name]]).
- **The Staff surface feeds the operator's mailing list**: a cursor feed of Users (created, renamed,
  changed address, deleted) with their current consent to the operator's mailings, under a scope of its
  own. The Consent records themselves stay in the Instance.

## Considered options

- **Operator-configured URLs instead of texts**: the operator wanted the documents in the app, and a
  record could not show what a URL served on the day; rejected.
- **A fixed set (terms, privacy notice, marketing)**: fits one market only; rejected for items.
- **A notice under the button ("by signing up you agree")**: the weakest form of acceptance and
  absent from the record; rejected.
- **Create the User, then gate it** for a Sign-in provider: leaves Users who never accepted, and the
  gate becomes the only check; rejected for the pending sign-up, as Discourse and Ory Kratos do.
- **A flag or a version column on the User**: loses which version was accepted and when it changed;
  rejected for the records.
- **A market per User**: one Instance serving several markets needs countries, sets per country and
  rules for a move; rejected while one Instance serves one market.
- **Stop a User who has not accepted a new version** at an accept-or-sign-out screen on their next
  request, with their Connections and Personal tokens refused until they accept: every request pays
  a query, the contract keeps a list of what a stopped User may still call, the app needs a screen
  and a handler that sends any refused request to it, and a User in the middle of their work loses
  it. Services that publish their terms (GitHub, Slack) give notice of a change and take continued
  use as acceptance; rejected.

## Consequences

- An operator states in their own privacy notice that IP address and user agent are kept with each
  decision.
- An operator who publishes a new text tells their Users of it themselves, and their own terms say
  that continued use accepts it.
- Keeping records after a User is deleted needs a purpose and a limited period; it is not done.
