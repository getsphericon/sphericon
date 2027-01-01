---
build: [4531]
---

# The console is a site of the Activity Workspace

> Builds on [[0225-staff-choose-a-workspace-for-instance-activity-events]] and
> [[0231-instance-activity-follows-a-workspaces-ordinary-rules]] (the Activity Workspace, and a User as an ordinary
> Contact), [[0093-the-tracker-waits-for-storage-consent-when-asked]] (Tracker consent),
> [[0171-an-identify-through-the-collect-key-is-a-claim-until-the-customers-server-proves-it]] (the Identity token) and
> [[0425-the-tracker-records-the-start-of-a-visit-and-a-contact-keeps-its-first-and-last-source]] (the Source).

## Context

The server records what a User does in the Activity Workspace. What brought the person there is missing: Staff see
visits to their site and see activation, and cannot tell which campaign led to which. Nor can they show a form or a
message to a User inside the console, as a customer does in an app of its own.

The Instance uses the Activity Workspace as any customer uses theirs (ADR 0231). So the console is one more site of that
Workspace, and this decision adds only what such a site has to settle for itself.

## Decisions

- **The console runs the ordinary browser SDK** with the collect key of the Workspace Staff selected, which it gets from
  its own Instance. The selection is the one switch: with a Workspace selected, both the server's facts and the visits
  are recorded, and with none the SDK is not loaded and nobody is asked for consent.
- **It identifies a signed-in User with an Identity token** the Instance signs under the Workspace's Identity secret,
  making the secret if there is none. The token names the keys of ADR 0231, the `user:<id>` and the proved email. This
  happens in every browser the User signs in on, so a mail opened on a phone loses nothing. Nothing is identified at the
  Sign-up form, where the address is not proved yet.
- **The console asks first, and asks everyone.** Tracker consent starts as `pending` whatever the Workspace's default,
  and a banner offers Accept and Reject with equal weight. There is no rule by country: the Instance does not know where
  a person is, and the strictest answer is right everywhere. The choice can be changed on the sign-in page and in the
  user menu. It is one choice for all analytics storage of the console, so other code of a build reads it and never asks
  again.
- **Without a session there is no User's Visitor.** Sign-out calls `reset()`, in every tab
  (getsphericon/sphericon#3823). So does the console when it finds that the session has ended by itself, expired or
  revoked, before it records anything more. The next person on the browser starts as a Visitor of their own.
- **An address is sent as the origin and the route**: `https://example.com/workspaces/$workspaceId/broadcasts`. An
  address of the console holds ids, and some hold a secret (an Invitation, a Join link). The entry of a visit and a
  referrer inside the console are written the same way. The campaign parameters and click IDs of ADR 0425 stay, and the
  rest of the query goes.
- **Visits and the opening of a section are recorded**: `visit.started` by itself, and a `page.view` for a section, not
  for each page of it. What a User achieves comes from the server.
- **An allowed list of pages**: sign-in, Sign-up and the sections of a Workspace. The SDK is not loaded in the Staff
  console, on the pages a recipient of a message opens, and on those reached by a link with a token. A new page is not
  tracked until somebody adds it.
- **Forms and messages show by their ordinary rules.** A form with no rule about the page shows in the console as on any
  other site of the Workspace, and to people who refused analytics too (ADR 0093). Staff who want it on one site only
  say so in its rules.

## Considered options

- **Bind the Visitor by a request of the session**, with no Identity token, to a Contact of a special kind. We wrote
  this down first. It was a second way to do what Identify does, and ADR 0231 no longer has that kind of Contact.
- **A switch for visits apart from the selection.** Two settings for one intent, and half of the picture when one is
  off.
- **Track only, and keep forms and messages out of the console.** It needs a mode of the SDK that no customer asked for,
  and the Instance would not use what it offers.
- **Only hand the Visitor over at the Sign-up, with no SDK in the console.** The Visitor cookie is not readable on
  another domain, and a campaign that leads straight to the Sign-up page would be lost.
- **Paste the snippet into the console by configuration.** It would know neither the route nor the session, and the
  Workspace would be chosen in two places.
- **Ask only where the law demands it.** It needs the person's country, and a wrong guess stores without consent.

## Consequences

- People who refuse have Instance activity and the Source `unknown`, so reports by campaign cover only those who agreed.
- A person who signs up and never proves the address stays an anonymous Visitor.
- A User who came by an Invitation, and whose address another Contact holds by the time it is proved, stays apart from that
  Contact (ADR 0231). The earlier visits and their Source stay there until a Member merges the two.
- The data lives on the Instance it describes, and fails with it. It does not replace the monitoring of the Instance.
- A site on another registrable domain needs its Visitor carried over (getsphericon/sphericon#4530). On the same one the
  cookie is shared already ([[0359-the-visitor-cookie-is-the-sites-not-the-hosts]]).
- The tracker has to let a page say how its address is written (getsphericon/sphericon#4532). Until then it does not
  run in the console.
