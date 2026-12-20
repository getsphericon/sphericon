---
status: accepted
build: [2196, 2197, 2198, 2199, 2200, 2201, 2202, 2203]
---

# A Broadcast's pages and contract are per Channel

> **Amended by [[0330-every-url-follows-resource-routing]]:** the per-Channel paths become
> `…/<channel>-broadcasts/{broadcastId}` (the split by Channel is kept), and the console pages become
> `<channel>-broadcasts/$broadcastId/edit` and `…/report`.

> **Amended by [[0287-a-channel-is-compared-exhaustively-wherever-channels-mix]]:**
> Automation steps, Integrations and Suppressions are not split, and stop being exceptions of the
> check.

> Amends [[0080-a-broadcast-has-one-channel]] (one Broadcast entity, shown and written through one
> representation), [[0203-a-console-form-edits-the-site-resource-as-it-is]] and
> [[0206-the-site-contract-takes-a-console-forms-values-as-they-are]] (the form of a Broadcast edits
> the resource of its Channel).

## Context

A Broadcast's Channel is fixed when it is created (ADR 0080), so every page and every operation on
one Broadcast knows it. Yet the console and the contract carry a union of every Channel: one edit
route and one report route, a form whose values are any Channel's content, a resource with fields
only email has (`editorVersion`, lint `warnings`, opens, bounces, complaints, mailbox providers) and
fields only SMS has (delivered, undelivered), each null on the others, and a Test send that takes
`email?` and `phone?` and answers `from?` and `captured` that are absent or false off email.

Each layer then asks again which Channel it holds: the per-Channel editors return nothing unless
the content is theirs, the page picks the Test send's field with a ternary, the preview, the report
and the subject line branch on the content, and the server's boundary switches on the union before
the domain sees a typed content. A ternary or an `if` chain makes its last branch the default, so a
new Channel falls into one of the existing ones without an error. ADR 0078 names six Channels
(email, SMS, Telegram, web push, mobile push, WhatsApp), and every one of them would add a branch to
each of these places.

## Decisions

- **Where the Channel is known from the context, the page and the contract are per Channel; a union
  is left only where Channels mix** (a list, a reference, the activity feed). This ADR applies the
  principle to the Broadcast. A Broadcast series and a Split test's Variants follow it when they are
  built; Automation steps and Integrations are decided on their own.
- **The entity stays one.** One Broadcast table, one lifecycle, planner, holds, deferrals,
  Recipients and figures for every Channel (ADR 0080). A switch on the Channel inside that shared
  lifecycle (the figures, the planner, opens) is the Channel's behaviour and stays, under rule 19.
  Only the representation is split.
- **Pages per Channel.** `/broadcasts/<channel>/$broadcastId/edit` and `…/report`, one route file
  per Channel, the Channel written as a hyphenated segment (`web-push`). The list and the navigation
  entry stay at `/broadcasts`, one list for every Channel (the glossary's Broadcast). A Channel's
  page owns its form, its editor, its Test send and its preview; the parts every Channel shares (the
  checklist, the audience, the schedule, Send, the Integration) take props or are field groups and
  name no Channel. A page whose Broadcast is of another Channel is a 404: every link the app builds
  comes from the Channel its data carries, so a wrong one is a bug, not a legacy link to rescue.
- **The contract per Channel, on `/site` and `/api` alike.** Create is `POST /broadcasts/<channel>`,
  read and save are `GET` and `PUT /broadcasts/<channel>/{id}`, and a Test send is
  `POST /broadcasts/<channel>/{id}/test-send`. Each Channel has its own resource, create, update and
  figures models and its own Test send input and result, with no field that is null only because of
  the Channel. A Channel with no Test send (Telegram, push) has no such endpoint. A path whose
  Broadcast is of another Channel is a 404. The server's handler builds its Channel's domain input
  directly, so the boundary switch on the union goes.
- **What every Channel shares stays on `/broadcasts`**: Send, Schedule, Cancel and the review
  (`/broadcasts/{id}/…`), whose input and result do not depend on the Channel, and the list and
  `GET /broadcasts/{id}`, which answer a summary without content: its id, name, Channel, status,
  times and the figures every Channel has.
- **Every reference to a Broadcast carries its Channel**: the activity feed's, Needs attention's
  objects and the link owners of click analytics, so the console builds the page's path from it,
  through one table of Channel to route.
- **The console checks it.** Outside a Channel's own folder, the console compares no Channel with a
  literal, by a ternary or an `if`: a value per Channel is a table typed as a full record of the
  Channel, and a branch is a `switch` with no `default`, which the exhaustiveness lint checks. A
  static check enforces it across `src/`; the places not yet decided (Automation steps, Integrations,
  Suppressions) are its listed exceptions until they are.

## Considered options

- **One page with exhaustive switches and tables**: rejected, it makes a forgotten Channel an error
  but keeps a branch per Channel in every shared component, and the Broadcast's form keeps narrowing
  a union it already knows the answer to.
- **A section per Channel** (`/email-broadcasts`, `/sms-broadcasts`): rejected, it reads as an entity
  per Channel, which ADR 0080 rejected, leaves the shared list without a parent and needs a match per
  Channel to light the navigation entry.
- **A Channel route that redirects** (`/broadcasts/$id` reading the Broadcast to find its Channel, or
  a wrong Channel redirected to the right one): rejected, a request and a flash on every link to
  guess what the reference can carry.
- **A per-Channel schema composed in the console** from the union's generated schemas: rejected once
  the contract has a model per Channel, which the form takes as it is (ADR 0206).
- **One Test send with a `destination` field**, or a union discriminated by Channel: rejected, the
  Test send of each Channel is a different operation (its input, its rules under ADRs 0041 and 0132,
  its result), and a discriminator repeats the Channel the resource already fixes.
