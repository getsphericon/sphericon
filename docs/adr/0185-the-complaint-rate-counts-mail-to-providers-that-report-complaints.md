---
build: [1749, 1750, 1751, 1752]
---

# The Complaint rate counts only mail to mailbox providers that report complaints

## Context

Gmail sends senders no complaint per message: a complaint there never reaches the numerator, while mail delivered to Gmail
would fill the denominator. The more of a list is at Gmail, the lower a rate over all delivered mail reads, and automated
decisions read that rate. Amazon SES computes its own complaint rate "on mail sent to domains that send complaint
feedback"; marketing platforms that divide by all delivered mail tell their users that Gmail is missing from it.

## Decision

- **A recipient domain has a Mailbox provider**, read from its MX hosts against a fixed table of the providers'
  mail-exchanger names: Gmail and Google Workspace, Microsoft's consumer mail (Outlook.com, Hotmail), Microsoft 365, the
  Yahoo family (Yahoo, AOL and the domains Yahoo hosts), Apple iCloud, and "other". No maintained library or open dataset
  maps mail exchangers to providers.
- **Only Microsoft's consumer mail and the Yahoo family count as reporting.** They are the two feedback loops every email
  provider the app sends through receives. Gmail and Google Workspace send aggregates only, Apple sends none, Microsoft 365
  tenants are outside Microsoft's loop, and the smaller loops depend on each provider's own enrollment, which the app
  cannot see.
- **The Complaint rate is complaints / deliveries, both to reporting providers**, on email: the same mail on both sides, so
  the rate stays in [0, 1]. It also counts only what came through a source that reported both when the notice arrived
  ([[0232-an-integration-may-take-no-events-and-what-counts-is-decided-when-a-notice-arrives]]). A complaint from elsewhere
  still suppresses its address; it is just not in the rate.
- **The provider is read when the rate is read**, from an Instance-wide record per recipient domain that no Workspace owns.
  A job looks up the domains that delivery Events name and refreshes them. A domain not yet looked up is not counted, and is
  counted once it is, so a new list of custom domains heals within the job's period. The record holds a domain and its
  provider only, with no link to a person or a Workspace, and is never deleted.
- **The rate shows how much mail it covers**: the share of the window's deliveries it counts, beside it. Where the Workspace
  has connected Postmaster Tools, Gmail's own spam rate is shown beside too, labelled as Gmail's
  ([[0130-deliverability-is-observed-through-feedback-ids-gmails-postmaster-data-and-content-checks]]).
- **The rate is undefined under 1,000 counted deliveries in the window.** A Workspace whose mail is mostly at Gmail or in
  Microsoft 365 may not reach it: neither the warning nor the freeze then reads its complaints, and Gmail's own rate is the
  signal there. The limits of both, 0.1% and 0.3%, are the reporting providers' own thresholds for bulk senders, read on the
  mail they are about.
- **A Broadcast's report and the deliverability figures split by Mailbox provider**: delivered, bounced, clicked and
  complaints, and a row for the domains not yet looked up. A problem at one provider hides in a total. The complaint rate
  shows "—", not zero, where the provider reports no complaints. Each rate is beside its denominator, with no volume floor:
  a small row reads as small. The split is for display: no warning or freeze reads a provider's complaint or bounce rate.

## Considered options

- **Keep all delivered mail**, with a warning: the number automated decisions read stays wrong in the direction that hides a
  problem.
- **The recipient address's domain alone** (`gmail.com`): misses every business domain whose mail Google hosts.
- **Every provider but Gmail as reporting**: Apple and Microsoft 365 send nothing, and the rest depend on enrollments the
  app cannot see, so the rate would still read low.
- **The provider stamped on the delivery Event when it is recorded**: a domain the job has not looked up yet would stay
  unknown for good.
