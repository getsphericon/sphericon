---
build: [2437, 2438, 2439, 2440]
---

# An Integration may take no events, and what counts is decided when a notice arrives

An SES Integration could not be saved without the SNS topic of its events: "an SES Integration without a topic could
never receive a bounce". The create form does not ask for the topic, and an SES-compatible service without SNS has none
to name. The rule held at creation only: an edit could drop the source of events, and an SMTP Integration never had one.

## Decision

- **An Integration may have no Inbound adapter.** One is chosen when the Integration is edited, once its Ingest hook
  has a URL to subscribe. A provider the app points at the Ingest hook itself needs no choice.
- **An email Integration without an Inbound adapter Needs attention.** An enabled one is a degraded item: its mail goes
  out, but no bounce or complaint of it comes back. The Test inbox is not one.
- **What counts is decided when a notice arrives.** A notice of any kind is stored. Whether it counts in the Complaint
  rate ([[0185-the-complaint-rate-counts-mail-to-providers-that-report-complaints]]) or in a Soft bounce run
  ([[0186-a-run-of-soft-bounces-suppresses-a-destination]]) is read from the Integration's Inbound adapter at that moment
  and kept on its Event. A later change of the adapter changes no past figure.

## Considered options

- **Require the topic only for AWS (no endpoint), with the topic on the create form.** It tells a vendor by its
  endpoint, the list ADR 0067 rejected, and asks for a topic before the Ingest hook it subscribes to exists.
- **What a source reports read when a figure is read.** Turning deliveries on would count a month of notices that
  arrived before.
- **A `generic` source that declares which of complaints and deliveries it sends.** We did this and dropped it with
  `generic` itself (ADR 0293).

## Consequences

- The Complaint rate reads the mark each Event carries.
- An Ingest hook that goes quiet is caught by Needs attention, not here (ADR 0209).
