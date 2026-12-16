---
status: accepted
build: [2880]
---

# An Ingest hook that goes quiet Needs attention

> Amends [[0073-the-overview-leads-with-what-needs-attention]] (one more item) and closes the gap
> [[0232-an-integration-may-take-no-events-and-a-generic-source-declares-what-it-sends]] names in its consequences.

## Context

An email Integration with no Inbound adapter Needs attention. One with an adapter whose notices stopped does
not: an SNS subscription never confirmed, an event type the provider turned off, a forwarder that died. Its mail
goes out, its bounces are lost, and its rates look perfect.

## Decisions

- **The Integration's page shows when its last Delivery notice arrived**, or that none has.
- **A silent Ingest hook is a degraded item.** An enabled email Integration whose source reports deliveries has
  one when at least 20 of its emails were sent between 7 days and 24 hours ago, and no notice of any kind
  arrived in the last 7 days. It ends with the next notice.
- **Only a source that reports deliveries is judged**: where only bounces are reported, silence is good news.
- **The item names both causes**: the callbacks do not arrive, or delivery events are turned off at the
  provider, which the adapter cannot tell apart.
- **Email only.** On SMS a delivery report depends on the carrier.
- **The limits are fixed, and ours.** A day is longer than providers take to report a delivery.

## Considered options

- **Asking the provider whether the subscription exists.** It needs rights the credentials may not have, and a
  confirmed subscription may still deliver nothing.
- **Judging by a fall against the past.** It misses the hook that never worked, the commonest case.
