---
status: accepted
build: [4065]
---

# A Sign-up item is one line of text with the operator's links, and the app keeps no document

> Amends [[0062-sign-up-items-the-operator-sets-and-every-decision-is-recorded]]: a Sign-up item no longer has a
> title and a Legal document. It has one line of text, with links to the documents the operator publishes itself.

## Context

ADR 0062 gave each Sign-up item a title beside the box and a Markdown document that the app stored and served.

- An operator usually publishes its documents on its own website. The app then held a second copy that drifts, or a
  page whose only content was a link.
- The title was not versioned. A Consent record pointed at the document's version, so it could not show the words
  that stood beside the box.
- How many documents there are, and in what words a person accepts them, differs by country. One item could name
  one document only.

## Decisions

- **An item is one line of Markdown, of text and links only.** It holds any number of links, or none. A link is
  `https` and opens in a new tab, so that a half-filled form is not lost. The server refuses anything else (another
  scheme, a relative link, emphasis, an image, HTML, a line break) and says why, rather than cleaning it: what was
  saved is what a person sees and what a record proves. A line is at most 1,000 characters, addresses included.
- **The app knows no kinds of document**, no number of them and no address.
- **The Staff console has a plain list, create, edit and delete.** Creating an item takes its key, kind and line, and
  sign-up asks it at once. There is no draft and no step that publishes: the form shows the line as people will see
  it, and says that new sign-ups see a change at once.
- **A save that changes the line makes the next version**, numbered 1, 2, 3 within the item, with the Staff member
  and the time. A version is never edited or deleted. The number replaces the label a Staff member made up, also
  where a form names the version it showed.
- **A Consent record is a decision on one version of the line**, so it leads to the exact words and links, after the
  line has changed too.
- **The key names an item where its line is too long**: the Instance audit log, and the item's own page. There is no second,
  Staff-only name. A refusal of an unticked box stands under the box and names nothing.
- **Account settings show the version the User accepted** while the consent stands. Once it is withdrawn they show
  the current one, the only one that can be accepted. The current line beside a consent given to an earlier one would show the User as agreeing to
  words they never saw.
- **An item is asked where an account is made, and nowhere else** (ADR 0062 lists the forms). A feature that needs
  a person's word asks for it itself, as marketing email
  ([[0268-marketing-email-on-a-saas-instance-is-armed-after-a-person-states-the-list-consented]]) and an Ad audience
  ([[0402-an-ad-audience-holds-the-people-of-a-segment-version]]) do. The app writes that text, since only it knows what
  the feature does, and the statement belongs to the Workspace, while a Consent record belongs to a User and is
  deleted with them.
- **Nothing of the documents is carried over** ([[0200-until-1-0-a-migration-keeps-no-data-of-earlier-releases]]).
  An item from before has no line: the console lists it so, and sign-up does not ask it until a Staff member writes
  one. The documents and the Consent records made on them are no longer read, and were removed a release later
  ([[0368-a-removal-takes-two-releases]]).

## Considered Options

- **Keep the documents in the app** (ADR 0062). It rejected the operator's own addresses, because a record could
  not show what a URL served on the day. That is still true, and the trade is accepted: the record proves the line
  and its links, and what a link served is the operator's to show. The console advises an address that carries a
  date and is never edited.
- **A terms URL and a privacy URL as settings.** Assumes how many documents there are and what they are; rejected.
- **Store what a link served, or a hash of it.** The server would fetch the operator's addresses, and a hash
  shows only that a page changed; rejected.
- **A saved draft and a Publish step.** Made for a long document. For one line the preview does the same with one
  step less; rejected.
- **HTML, or a rich text editor.** HTML has to be cleaned, and an editor is much for one sentence; rejected.
- **Turn an earlier title into the line.** People would accept terms they have no link to; rejected.
- **One mechanism for sign-up and for features.** The two differ in who writes the text and whose decision it is;
  rejected. An operator's own terms for one feature would need a record of the Workspace: it waits for an operator who asks.

## Consequences

- A mistake in a line is seen by new sign-ups as soon as it is saved, and correcting it is another version.
- On an Instance that has items, sign-up stops asking them after the Upgrade, the required ones too, until a Staff
  member writes their lines, and the consents to the operator's mailings given before no longer count. The
  Upgrade note says so. Not every Self-hoster reads it, so while an item has no line every page of the Staff console
  names it and says that sign-up does not ask it.
- An operator without a website needs a page of its own for a document it wants accepted: the app no longer hosts one.
- On a closed network without `https` a line cannot link to a document. It can still say in words where it is.
- `/legal/{key}` and its API are gone.
