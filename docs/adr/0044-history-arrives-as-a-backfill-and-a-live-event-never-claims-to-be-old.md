# History arrives as a Backfill, and a live Event never claims to be old

A new setup has to bring the Events of its earlier system with it, and an Event that happened last
year must not enroll an Automation or reach a webhook endpoint: a load of history would mail
every Contact again. Marketing tools split here: Customer.io decides by the Event's age (older
than 72 hours never triggers a campaign), Segment leaves it to each call (`integrations`), Mixpanel
has a separate `/import` endpoint. We make it explicit and keep the age as a guard:

- **A Backfill** (`backfill: true` on `POST /events/batch`) is recorded and visible to Segments but triggers
  nothing, requires `occurredAt` and refuses a time in the future.
- **A live Event on the external API whose `occurredAt` is older than the live window**, 72 hours for every Instance
  ([[0392-a-variable-is-for-what-an-operator-knows-better-than-the-product]]), is refused with a reason that names
  `backfill`. A client that forgets the flag gets an error instead of a mailing.
- **Contacts are backfilled too.** Moving from an earlier system brings its Contacts first, and each new one would
  publish a live `contact.created`, which enrolls a welcome Automation: the very mailing this decision prevents for
  Events. `POST /contacts/batch` takes the same `backfill: true`: the Contacts, Tags and consent are written as
  ever, and the Events the rows record are history. The batch's `contact.import` Audit entry is not: it says what
  the token did now. The flag is off by default, since the same endpoint takes new sign-ups from the customer's
  server.
- **`clientEventId`** (unique per Workspace, own namespace from `/collect`) makes a resent load a no-op.
  So a Backfill on the external API requires it, as `/collect` requires it of every Event (ADR 0356):
  one without is refused as an item, with the field error `required`. A load of history may outlast its
  request, and the client then sends the Events left again (ADR 0222); without the ids it could not do
  that safely.
- **The system's own actions** (`email.*`, `contact.*` and the other reserved names) are refused from every customer
  Event, `/collect` included: they are the evidence behind consent and Suppression (ADR 0013),
  so a load of history cannot write them.

Who else reads history decides by the same window: an Event source records an older Event as a Backfill instead of
refusing it ([[0236-a-customer-data-platform-forwards-through-an-event-source-of-its-own]]), and what a Connection's
reconciled stream reads is live from the start of the stream's first import on
([[0399-what-a-stream-reads-after-its-connection-is-live-and-a-phone-names-a-person]]).

## Considered options

- **Decide by age alone, like Customer.io** (rejected): a live Event that arrives late (an app
  syncing offline) is silently dropped as a trigger, and the cut-off is a constant nobody sees.
- **A separate `/import` endpoint, like Mixpanel** (rejected): a second primitive beside
  `/events/batch` for the same record; the flag keeps one.
- **Refuse old Events in `/collect` too** (rejected): browsers and apps queue Events offline and
  send them late, which is real data, not history.

## Consequences

- A Backfilled history is kept like any other: no Event is deleted by age (ADR 0215).
- A backfilled Event whose subject matches no Contact is stored anonymously and is not linked later: load
  the Contacts first.
- Past engagement (opens, clicks) of an earlier provider cannot be backfilled as `email.*` Events.
