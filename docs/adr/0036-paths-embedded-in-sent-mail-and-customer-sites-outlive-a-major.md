---
status: accepted
---

# Paths embedded in sent mail and customer sites outlive a Major

> **Browser SDK deployment (ADR 0296):** the published SDK path is `/t.js` on the Form host.
> Tracking requests use `/collect` on the tracking endpoint. The path guarantees below apply to
> both origins.

> **Amended by [[0362-links-and-inbound-addresses-have-origins-of-their-own]]:** links and inbound
> addresses may have origins of their own, and the rule on `SPHERICON_APP_URL` below holds for each of them.

> **Amended by [[0390-the-consoles-own-apis-are-under-ui-and-ui-staff]]:** the sign-in callback is
> under `/ui`, and the path under `/site` is not kept.

An Instance puts its own paths where it cannot update them: on customers' sites, in mail and messages
already delivered, and in the settings of providers, stores, data platforms and agents. A Major may
remove what earlier releases added (ADR 0033), but removing one of these paths breaks pages, inboxes
and integrations the Self-hoster does not control, long after the Upgrade.

## Decisions

- **These paths keep working for at least one Major after the release that replaces them.** A Major may
  add the new path and stop advertising the old one; it may not remove the old one. Only the next Major
  after that does. `TestEveryPermanentPathIsServed`
  and `TestThePermanentLinksKeepTheirPaths` (`internal/server`) spell each of them out, so a change that
  moves one fails there.

  | Where it is written                               | Paths                                                                                                                                                                             |
  | ------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
  | Customers' sites                                  | `/t.js`, `/collect/*`, `/forms/*` with `/forms/display.js` and `/forms/solver.js`                                                                                                 |
  | Delivered mail and messages                       | `/e/o/`, `/e/c/`, `/e/u/`, `/e/confirm/`, `/c/`, `/media/`, and the pages `/invitations/{token}` and `/join/{token}`                                                              |
  | A provider's, store's or data platform's settings | `/hooks/{key}` (ADR 0037), `/hooks/connections/{key}` (ADR 0294), `/sources/{platform}` (ADR 0236)                                                                                |
  | An application registered with a provider         | `/oauth/provider`, `/ui/sign-in-providers/{provider}/callback`                                                                                                                    |
  | An agent's or a script's settings                 | `/mcp`, `/api/*`, `/oauth/register`, `/oauth/authorize`, `/oauth/token`, `/.well-known/oauth-protected-resource` (and `/mcp` under it), `/.well-known/oauth-authorization-server` |

- **So do the names a customer's page holds**: the queue `window._spq` and its commands, the `sph_*` URL
  parameters, cookies and storage keys, and the `data-sphericon-*` attributes.
- **Signed link tokens stay verifiable across Majors** while their own expiry has not passed.
- **`SPHERICON_APP_URL` is part of every one of them.** Changing it is supported only while the old
  origin goes on serving the Instance: the reverse proxy passes its requests on, with the path
  unchanged, and does not redirect them. A redirect is enough for a link a person opens and for nothing
  else: a service that delivers a callback, or a mail client that unsubscribes in one click, sends a
  `POST`, which few of them send again to the address of a redirect.

## Consequences

A path written where the Instance cannot update it joins the table and the test in the change that adds
it. A Major's release notes name any path it stops advertising, and the removal is a breaking commit one
Major later. The Instance cannot enforce the `APP_URL` rule: it is documentation, with `sphericon
doctor` warning when the configured origin differs from the one in recent sent mail.
