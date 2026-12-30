---
build: [2196, 2197, 2198, 2199, 2200, 2201, 2202, 2203]
---

# A Broadcast's pages and contract are per Channel

## Context

A Broadcast's Channel is fixed when it is created ([[0080-a-broadcast-has-one-channel]]), so every page and
every operation on one Broadcast knows it. Yet the console and the contract carried a union of every Channel:
one edit route and one report route, a form whose values are any Channel's content, a resource with fields only
email has (`editorVersion`, lint `warnings`, opens, bounces, complaints, mailbox providers) and fields only SMS
has (delivered, undelivered), each null on the others, and a Test send that takes `email?` and `phone?` and
answers `from?` and `captured` that are absent or false off email.

Each layer then asked again which Channel it held: the page picked the Test send's field with a ternary, the
preview, the report and the subject line branched on the content, and the server's boundary switched on the
union before the domain saw a typed content. A ternary or an `if` chain makes its last branch the default, so a
new Channel falls into one of the existing ones without an error. Every new Channel would add a branch to each
of these places.

## Decisions

- **Where the Channel is known from the context, the page and the contract are per Channel; a union is left only
  where Channels mix** (a list, a reference, the activity feed). This ADR applies the principle to the
  Broadcast. A Broadcast series follows it when it is built. Automation steps, Integrations and Suppressions are
  where Channels do mix, so they are not split
  ([[0287-a-channel-is-compared-exhaustively-wherever-channels-mix]]).
- **The entity stays one.** One Broadcast table, one lifecycle, planner, holds, deferrals,
  Recipients and figures for every Channel (ADR 0080). A switch on the Channel inside that shared
  lifecycle (the figures, the planner, opens) is the Channel's behaviour and stays, under rule 19.
  Only the representation is split.
- **Pages per Channel.** `<channel>-broadcasts/$broadcastId/edit` and `…/report`, one route file per Channel,
  the Channel hyphenated (`web-push`) ([[0330-every-url-follows-resource-routing]]). The list and the navigation
  entry stay at `/broadcasts`, one list for every Channel (the glossary's Broadcast). A Channel's page owns its
  form, its editor, its Test send and its preview; the parts every Channel shares (the checklist, the audience,
  the schedule, Send, the Integration) take props or are field groups and name no Channel. A page whose
  Broadcast is of another Channel is a 404: every link the app builds comes from the Channel its data carries,
  so a wrong one is a bug, not a legacy link to rescue.
- **The contract per Channel, on `/site` and `/api` alike**: create, read, save and Test send are at
  `…/<channel>-broadcasts`. Each Channel has its own resource, create, update and figures models and its own
  Test send input and result, with no field that is null only because of the Channel. A Channel with no Test
  send (Telegram, push) has no such endpoint. A path whose Broadcast is of another Channel is a 404. The
  console's form edits its Channel's resource as it is
  ([[0203-a-console-form-edits-the-site-resource-as-it-is]],
  [[0206-the-site-contract-takes-a-console-forms-values-as-they-are]]).
- **What every Channel shares stays on `/broadcasts`**: Send, Schedule, Cancel and the review
  (`/broadcasts/{id}/…`), whose input and result do not depend on the Channel, and the list and
  `GET /broadcasts/{id}`, which answer a summary without content: its id, name, Channel, status,
  times and the figures every Channel has.
- **Every reference to a Broadcast carries its Channel**: the activity feed's, Needs attention's
  objects and the link owners of click analytics, so the console builds the page's path from it,
  through one table of Channel to route.
- **The console checks it.** Outside a Channel's own folder, the console compares no Channel with a literal, by
  a ternary or an `if`: a value per Channel is a table typed as a full record of the Channel, and a branch is a
  `switch` with no `default`, which the exhaustiveness lint checks. A static check enforces it across `src/`,
  with no exceptions.

## Considered options

- **One page with exhaustive switches and tables**: rejected, it makes a forgotten Channel an error
  but keeps a branch per Channel in every shared component, and the Broadcast's form keeps narrowing
  a union it already knows the answer to.
- **A section per Channel, each with its own list and navigation entry**: rejected, it reads as an entity per
  Channel, which ADR 0080 rejected, and leaves the shared list without a parent. Only the addresses name a
  Channel's Broadcasts (`email-broadcasts`), by the one rule of every URL (ADR 0330).
- **A Channel route that redirects** (`/broadcasts/$id` reading the Broadcast to find its Channel, or
  a wrong Channel redirected to the right one): rejected, a request and a flash on every link to
  guess what the reference can carry.
- **A per-Channel schema composed in the console** from the union's generated schemas: rejected once
  the contract has a model per Channel, which the form takes as it is (ADR 0206).
- **One Test send with a `destination` field**, or a union discriminated by Channel: rejected, the
  Test send of each Channel is a different operation (its input, its rules under ADRs 0041 and 0132,
  its result), and a discriminator repeats the Channel the resource already fixes.
