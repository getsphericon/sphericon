---
status: accepted
build: [2437, 2438, 2439, 2440]
---

# An Integration may take no events, and a generic source declares what it sends

> **Amended by [[0284-an-ingest-hook-that-goes-quiet-needs-attention]]:**
> an Ingest hook that goes quiet Needs attention.

> Amends [[0037-inbound-provider-callbacks-are-presets-on-an-integration]] (an Integration may have
> no Preset), [[0185-the-complaint-rate-counts-mail-to-providers-that-report-complaints]] and
> [[0186-a-run-of-soft-bounces-suppresses-a-destination]] (what a source reports is decided when its
> notice arrives, and for `generic` the source declares it).

An SES Integration saved without a Preset was given the `ses` Preset, which requires the SNS topic
of the events, so a save without one was refused: "an SES Integration without a topic could never
receive a bounce". The create form never asks for the topic, so no SES Integration could be created
from it, and an SES-compatible service without SNS (Yandex Cloud Postbox publishes its events only
to a stream) could never name one. The rule held at creation only: an edit could drop the Preset,
and an SMTP Integration never had one.

`generic` is the entry for a source with no Preset of its own, but it declared bounces only, so the
complaints and deliveries it carried counted in neither the Complaint rate nor a Soft bounce run.
What `generic` carries is known only to whoever forwards it.

## Decision

- **An Integration may have no Preset.** No provider gets a Preset by default; only one the app
  points at the Ingest hook itself (Telegram, Twilio) has a fixed one. A Preset is chosen when the
  Integration is edited, once its Ingest hook has a URL to subscribe.
- **An email Integration without a Preset Needs attention.** An enabled email Integration without
  a Preset is a degraded item: its mail goes out, but no bounce or complaint of it comes back. The
  Test inbox is not one. The item leads to the Integration's Preset.
- **`generic` is the entry for any source without a Preset of its own.** A provider that posts its
  own events gets a Preset of its own format. A source that cannot (a provider that only publishes
  to a stream, a mail server of one's own) converts its events to Delivery notices and posts them
  to `generic`, signed with Standard Webhooks. No Preset is added for one vendor's forwarder.
- **A Preset's `reports` may name a param.** The source then declares through that param which of
  complaints and deliveries it sends; bounces are always reported. `generic` does so, with neither
  declared by default. A Preset's tests still prove every kind it can carry. The format change is
  additive: a `version: 1` file stays valid.
- **What counts is decided when a notice arrives.** A notice of any kind is stored. Whether it
  counts in the Complaint rate or in a Soft bounce run is read from the Integration's Preset and its
  declaration at that moment and kept on its Event, as a run's order already is. A later change of
  a Preset or a declaration changes no past figure.
- **A partial declaration is no Needs attention item.** It is a setting; the Complaint rate already
  shows the share of mail it covers.

## Considered options

- **Keep the `ses` default only for AWS (no endpoint), with the topic on the create form.** It
  tells a vendor by its endpoint, the list ADR 0067 rejected, and asks for a topic before the Ingest
  hook it subscribes to exists.
- **A built-in Preset for SES events without the SNS envelope.** Postbox's events look like SES
  event publishing, so a forwarder would only sign and post them; but it ties the core to one
  vendor's format a second vendor follows unstated. A forwarder converts to Delivery notices
  instead.
- **`generic` declares every kind.** A source that sends deliveries but no complaints shows a
  Complaint rate of zero, and one that sends no deliveries lets five soft bounces suppress a
  Destination its mail reaches.
- **The declaration as a field of the Integration.** It means something only with `generic`, needs
  a column, a contract field and a form control, while params already have all three.
- **The declaration read when a figure is read.** Turning deliveries on would count a month of
  notices that arrived undeclared.

## Consequences

- The Complaint rate stops reading which Presets report complaints when the app starts, and reads
  the mark each Event carries.
- A Preset of the Self-hoster's may let its source declare too.
- An Ingest hook that goes quiet after its Preset is set is not caught by this decision.
