---
build: [4531]
---

# The console records its own visits in the Activity Workspace

> Builds on [[0225-staff-choose-a-workspace-for-instance-activity-events]] and
> [[0231-instance-activity-follows-a-workspaces-ordinary-rules]] (the Activity Workspace and the Internal Contact),
> [[0093-the-tracker-waits-for-storage-consent-when-asked]] (Tracker consent),
> [[0171-an-identify-through-the-collect-key-is-a-claim-until-the-customers-server-proves-it]] (what a proof allows) and
> [[0425-the-tracker-records-the-start-of-a-visit-and-a-contact-keeps-its-first-and-last-source]] (the Source).

## Context

The server records what a User does in the Activity Workspace, under the User's Internal Contact. What brought the
person there is missing. A site tracked into the same Workspace gives its visits to an anonymous Visitor, and nothing
joins that Visitor to the Internal Contact: it has no `subject_id` on purpose, so an Identify from the browser would
make a second Contact. Staff see visits and see activation, and cannot tell which campaign led to which.

## Decisions

- **The console runs the tracker into the Activity Workspace.** It gets the collect key of the Workspace Staff selected
  from its own Instance, so the choice is made once and a change of it reaches the console by itself. With no Workspace
  selected there is no tracker.
- **A switch of its own, off by default.** An Instance that records Instance activity today would otherwise start to ask
  its Users for consent after an upgrade.
- **The console asks first, and asks everyone.** The tracker starts as `pending` whatever the Workspace's own default,
  and a banner offers Accept and Reject with equal weight. There is no rule by country: the Instance does not know
  where a person is, and the strictest answer is right everywhere. The choice can be changed on the sign-in page and in
  the user menu. It is one choice for all analytics storage of the console, so other code of a build reads it and never
  asks again.
- **The Instance binds the Visitor, once the User has a session.** The browser names its Visitor on a request that
  carries the session, and the server binds it to the User's Internal Contact with the force of a proven Identify. The
  session is the proof: no Identity token is issued, and no alias key is written. This happens in every browser the User
  signs in on, so a mail opened on a phone loses nothing. The Internal Contact then gets its Source by the ordinary
  rules.
- **Not at the Sign-up form.** Anyone can sign up with another person's address
  ([[0030-email-verification-gates-access]]). A Visitor bound there would leave the stranger's visits with the one who
  later proves the address.
- **Pages are named by their route, never by their address**: `/workspaces/$workspaceId/broadcasts`. An address of the
  console holds ids, and some hold a secret (an Invitation, a Join link). The address of an entry and of a referrer
  inside the console is written the same way.
- **An allowed list of pages**: sign-in, Sign-up and the sections of a Workspace. The Staff console, the pages a
  recipient of a message opens, and the pages reached by a link with a token are never on it, so a new page is not
  tracked until somebody adds it. Nothing on the screen is recorded.
- **Sign-out calls `reset()`**, so the next person on the browser starts as a Visitor of their own.
- **What the server records does not depend on the choice.** Instance activity reads nothing from the browser, and goes
  on after a refusal.

A User's deletion erases the Internal Contact and, with it, its Visitors and their Events, as an Erasure does for any
Contact.

## Considered options

- **Only hand the Visitor over at the Sign-up, with no tracker in the console.** The Visitor cookie is not readable on
  another domain, and a campaign that leads straight to the Sign-up page would be lost.
- **Give the Internal Contact a `subject_id` and let the browser Identify it.** ADR 0231 keeps the two apart, since a
  customer's `subject_id` can equal a User ID, and an Identify without a token is only a claim.
- **Issue an Identity token for the User.** It proves alias keys, and an Internal Contact has none.
- **Paste the tracker's snippet into the console by configuration.** It would know neither the route nor the session,
  and the Workspace would be chosen in two places.
- **Ask only where the law demands it.** It needs the person's country, and a wrong guess stores without consent.

## Consequences

- People who refuse have Instance activity and the Source `unknown`, so reports by campaign cover only those who agreed.
- A person who signs up and never proves the address stays an anonymous Visitor.
- The data lives on the Instance it describes, and fails with it. It does not replace the monitoring of the Instance.
- A site on another registrable domain needs its Visitor carried over (getsphericon/sphericon#4530). On the same one the
  cookie is shared already ([[0359-the-visitor-cookie-is-the-sites-not-the-hosts]]).
- The tracker has to let a page say how its address is written (getsphericon/sphericon#4532). Until then it does not
  run in the console.
