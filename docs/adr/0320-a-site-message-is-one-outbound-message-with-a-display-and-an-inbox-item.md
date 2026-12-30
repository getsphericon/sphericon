---
build: [3822, 3826, 3827, 3839]
terms: [Site message, Inbox item]
---

# A Site message is one Outbound message with a Display and an Inbox item, addressed to the Contact

Builds on [[0074-one-integration-per-channel-and-integration-bound-destinations]].

A Broadcast or an Automation should reach a known Contact on the customer's own website, on a page
and in a list the person returns to (getsphericon/sphericon#3036, decided in
getsphericon/sphericon#3037). A marketer wants an offer on the home page that stays in that list
after it is closed, and an announcement that only goes to the list. Products split on this: some
make the on-page message and the list item two channels linked only by being sent together, others
keep one message with a setting that also saves it to the list.

## Decisions

- **A seventh Channel, `site`.** A **Site message** is an Outbound message on it, sent by a
  Broadcast or a send step like any other (ADRs 0079, 0080, 0081).
- **One Outbound message, one or two Presentations.** A Site message is shown as a **Display** (on a page of the
  site), an **Inbox item** (in the Contact's **Inbox**) or both. The Presentations are part of its Message
  content, with one title, text, image and link shared by them (a button is the label of that link,
  [[0371-a-site-message-is-plain-text-with-one-link-and-its-test-send-lives-for-an-hour]]), so a Broadcast's
  Variants may differ in them too (ADR 0152). The same offer across Presentations and devices is the same
  Outbound message: it counts once in reach, and each Presentation is measured on its own. Closing the Display
  leaves the Inbox item.
- **The Destination is the Contact itself.** No address and no Binding: the message waits for the person, and
  any browser that proves it is that Contact reads it (only with an Identity token,
  [[0321-a-browser-reads-a-contacts-site-messages-only-with-an-identity-token]]). Suppression and Unsubscribe
  are keyed by (`site`, Contact). A message sent while the person used a laptop is in the Inbox on their phone.
- **One Built-in provider Sender per Workspace.** The Send route, the Provider limit and holds work as on every
  Channel (ADR 0079). The Workspace creates the Sender when it sets up Site messages, and its Destinations are
  not bound to it. A Workspace with several sites has one Inbox per Contact; where a Display may appear is for
  its Page rules to say ([[0328-a-display-shares-the-page-with-on-site-forms-by-one-priority]]).
- **It collects nothing.** A Site message has no fields and never reaches an anonymous Visitor. Collecting data
  and consent stays an On-site form's, which stays outside the Channel model
  ([[0085-an-on-site-form-is-a-versioned-definition-and-its-publish-is-send-class]]); the two may share a
  renderer (ADR 0094).
- **The Test inbox stays email's** (ADR 0058). A Test send of a Site message goes to one Contact, on the real
  site ([[0371-a-site-message-is-plain-text-with-one-link-and-its-test-send-lives-for-an-hour]]).

## Considered options

- **Two Channels, a display and an Inbox.** An offer in both places would be two sends written
  twice (ADR 0078), count twice in reach and in the Send cap, and a close, a purchase or an expiry
  in one copy could not reach the other.
- **A shared versioned definition, like an On-site form.** It keeps no row per person, so it has no
  Liquid per recipient, no Send-eligibility, no Suppression and nothing to recall.
- **The `subject_id` as the Destination, as on mobile push.** An Identity token may name only the
  email, so a store whose customers have no `subject_id` would skip them.
- **A Binding per browser, as on web push.** The Inbox would not follow the person across devices.
- **A Sender per site.** A Contact would have one Inbox per site, for no need the decision found.
- **A copy in the Inbox of a message sent on another Channel**, as an option of a push (Customer.io) or
  one campaign of both (Airship, CleverTap). The copy would need an Expiry and End events, which a
  push does not have, and an opt-out and a report of its own. Braze has the author add a second message,
  and so do we: a `site` send step beside the push reaches a person with no push too, since a skipped
  step moves on (ADR 0081). A one-time send is two Broadcasts (ADR 0080). The two messages stay
  unlinked: a click on the push leaves the Inbox item as it is (getsphericon/sphericon#3053).

## Consequences

- ADR 0074's six Channels become seven.
- A message counts as sent once it is stored
  ([[0361-a-site-message-is-sent-when-it-is-stored-and-ends-when-its-source-is-stopped]]), and its report shows
  each Presentation beside the total
  ([[0364-a-site-messages-report-is-emails-with-views-and-its-split-test-reaches-everyone-at-once]]).
