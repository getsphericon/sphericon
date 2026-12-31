---
build: [2685, 2710, 2711]
---

# Reply-To belongs to the Sending domain, never the Integration

## Context

An email's `Reply-To` was an Integration's default. An Integration is the transport; the address replies go to
is a property of who the mail is from, so it belongs with the Sending domain.

## Decision

- **Integration configs carry no `Reply-To`.**
- **The System sender sets its own `Reply-To` from the Instance's configuration.**
- **A Sending domain has an optional default `Reply-To`.**
- **Precedence**: the `replyTo` a Transactional request names
  ([[0397-a-transactional-email-carries-copies-a-reply-address-and-files]]), then the Sending domain's default `Reply-To`, then none.
