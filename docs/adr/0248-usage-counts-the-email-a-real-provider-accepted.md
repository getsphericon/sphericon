---
status: accepted
build: [2606, 2611]
---

# Usage counts the email a real provider accepted

> Amends [[0009-usage-metering-and-operator-holds]] and
> [[0027-usage-period-close-and-peak-maintenance]]: which messages `emails_sent` counts, and how the
> peak of Contacts and a closed period are written.

## Context

`emails_sent` counts every sent Outbound message: SMS and Telegram ones (the email-only rule decided
on 2026-12-08 was never applied), Confirmation requests, and messages captured by a Test inbox. Its
definition names three send surfaces, which a Confirmation request is not. The Send cap counts the
Test inbox on purpose (ADR 0067), so a test shows what real sending would do. A refresh of the peak
writes a value it computed earlier and can lower a peak a Contact write raised meanwhile.

## Decisions

- **`emails_sent` is every email Outbound message a provider outside accepted**, whatever its surface
  or Sending source: Broadcast, Automation, Transactional, a Confirmation request. A Captured message
  is not counted (`captured` is stamped on the message), nor is an Unconfirmed one (ADR 0245). Live
  usage's in-flight figure counts the same set while pending.
- **The Send cap keeps counting the Test inbox and every Channel.** It protects the platform's
  reputation per rolling day; Usage measures what a provider was given. The two are different
  figures by design.
- **The peak only rises.** Every write of `contacts`, a refresh and a close included, keeps the
  greater of the stored and the new value, and every write of an open period is guarded by its not
  being finalized.
