---
status: accepted
---

# History arrives as a Backfill, and a live Event never claims to be old

> **Amended by [[0399-what-a-stream-reads-after-its-connection-is-live-and-a-phone-names-a-person]]:** an Event of a
> reconciled stream is live when it happened after the stream's first import began.

> **Amended by [[0392-a-variable-is-for-what-an-operator-knows-better-than-the-product]]:** the live window is 72 hours and has no
> variable.

> **Amended: Contacts are backfilled too.** Moving from an earlier system brings its Contacts first,
> and each new one published a live `contact.created`, which enrolls a welcome Automation: the very
> mailing this decision prevents for Events. `POST /contacts/batch` takes the same `backfill: true`.
> The Contacts, Tags and consent are written as ever; the Events the rows record are history. The
> batch's `contact.import` Audit entry is not: it says what the token did now. The flag stays off by
> default, since the same endpoint takes new sign-ups from the customer's server.

> **Amended by [[0215-facts-are-never-deleted-by-age]]:** Events are never deleted by age, so a Backfilled history is kept like any other.

A new setup has to bring the Events of its earlier system with it, and an Event that happened last
year must not enroll an Automation or reach a webhook endpoint: a load of history would mail
every Contact again. Marketing tools split here: Customer.io decides by the Event's age (older
than 72 hours never triggers a campaign), Segment leaves it to each call (`integrations`), Mixpanel
has a separate `/import` endpoint. We make it explicit and keep the age as a guard: a **Backfill**
(`backfill: true` on `POST /events/batch`) is recorded and visible to segments but triggers
nothing, requires `occurredAt` and refuses a time in the future; a live Event on the external API
whose `occurredAt` is older than the live window (`SPHERICON_EVENT_LIVE_WINDOW_HOURS`, default 72,
at least 1, never off) is refused with a reason that names `backfill`. A client that forgets the
flag gets an error instead of a mailing.

`clientEventId` (unique per Workspace, own namespace from `/collect`) makes a resent load a no-op.
So a Backfill on the external API requires it, as `/collect` requires it of every Event (ADR 0356):
one without is refused as an item, with the field error `required`. A load of history may outlast its
request, and the client then sends the Events left again (ADR 0222); without the ids it could not do
that safely.
The system's own actions (`email.*`, `marketing.*`, `contact.*`) are refused from every customer
Event, `/collect` included: they are the evidence behind consent and suppression (ADR 0013, 0019),
so a load of history cannot write them.

## Considered options

- **Decide by age alone, like Customer.io** (rejected): a live Event that arrives late (an app
  syncing offline) is silently dropped as a trigger, and the cut-off is a constant nobody sees.
- **A separate `/import` endpoint, like Mixpanel** (rejected): a second primitive beside
  `/events/batch` for the same record; the flag keeps one.
- **Refuse old Events in `/collect` too** (rejected): browsers and apps queue Events offline and
  send them late, which is real data, not history.

## Consequences

- Retention counts from when an Event is stored, not from `occurredAt` (ADR 0019), so a Backfill
  is not pruned at once and old history is kept for the full window.
- An Event whose subject matches no Contact is stored anonymously and is not linked later: load
  the Contacts first.
- Past engagement (opens, clicks) of an earlier provider cannot be backfilled as `email.*` Events.
