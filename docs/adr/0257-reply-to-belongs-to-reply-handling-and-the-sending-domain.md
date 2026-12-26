---
status: accepted
build: [2685, 2710, 2711]
---

# Reply-To belongs to Reply handling and the Sending domain, never the Integration

> **Amended by [[0397-a-transactional-email-carries-copies-a-reply-address-and-files]]:**
> a Transactional request may name its own `Reply-To`, which comes before the Sending domain's default.

> Amends [[0131-email-replies-arrive-through-the-providers-inbound-route]]: with Reply handling off,
> the Integration's default `Reply-To` no longer applies. Greenfield: an Integration's `Reply-To`
> config is removed, not kept as a fallback.

## Context

ADR 0131 said an email's `Reply-To` is an Integration's default, and that with Reply handling off
that default applies. An Integration is the transport; the address replies go to is a property of
who the mail is from, so it belongs with the Sending domain.

## Decision

- **Integration configs carry no `Reply-To`.**
- **The System sender sets its own `Reply-To` from the Instance's configuration.**
- **A Sending domain has an optional default `Reply-To`.**
- **Precedence**: Reply handling's token address (`r-<reply token>@reply.<domain>`), then the Sending
  domain's default `Reply-To`, then none.

## Consequences

- With Reply handling off, a mail carries the Sending domain's default `Reply-To`, or none.
- Glossary: **Default Reply-To** (a Sending domain's); **Reply mailbox** keeps its meaning and its
  _Avoid_ list now names it as distinct.
