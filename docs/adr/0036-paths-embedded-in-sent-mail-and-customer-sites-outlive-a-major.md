---
status: accepted
---

# Paths embedded in sent mail and customer sites outlive a Major

> **Browser SDK deployment (ADR 0296):** the published SDK path is `/t.js` on the Form host.
> Tracking requests use `/collect` on the tracking endpoint. The path guarantees below apply to
> both origins.

An Instance puts its own paths where it cannot update them: the tracker snippet (`/t.js`) and
`/collect` on customer sites, the signed unsubscribe, confirm and tracking links in mail that is
already delivered, and the inbound URLs pasted into a provider's or a customer data platform's
settings: an Integration's hook (`/hooks/{key}`, ADR 0037) and an Event source's intake
(`/sources/<platform>`, ADR 0236). A Major may remove what earlier releases added (ADR 0033), but
removing one of these paths breaks pages, inboxes and integrations the Self-hoster does not control,
long after the Upgrade.

## Decisions

- **The paths of the tracker (`/t.js`, `/collect`), of the signed links and of the inbound hooks
  (`/hooks/`, `/sources/`) keep working for at least one Major after the release that replaces
  them.** A Major may add the new path and stop advertising the old one; it may not remove the old
  one. Only the next Major after that does.
- **Signed link tokens stay verifiable across Majors** while their own expiry has not passed.
- **`SPHERICON_APP_URL` is part of every link already sent.** Changing it is supported only with a
  redirect from the old origin to the new one at the reverse proxy, and the upgrade and self-hosting
  guides say so.

## Consequences

A Major's release notes name any path it stops advertising, and the removal is a breaking commit one
Major later. The Instance cannot enforce the `APP_URL` rule: it is documentation, with `sphericon
doctor` warning when the configured origin differs from the one in recent sent mail.
