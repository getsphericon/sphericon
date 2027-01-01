# Tracking domains are a core feature; the edge that terminates their TLS is not

Customers want the links in their mail on their own hostname (a CNAME). Links were built from the one
`SPHERICON_APP_URL`. The SaaS deployment left the edge open: its ALB holds 25 certificates by default, a quota
AWS lists as adjustable with no stated maximum, so the quota is not what decides this. What decides it is that
an ALB certificate needs a DNS validation record in the customer's zone as well as the CNAME, while a CloudFront
multi-tenant distribution validates over HTTP and renews on its own.

## Decisions

- **A Tracking domain is a hostname of the Workspace's own**, tied to no Sending domain
  ([[0071-a-tracking-domain-is-the-workspaces-own-not-a-sending-domains]]). The core has no license gate; a
  limit on how many a Workspace may add belongs to the platform that hosts the Instance.
- **Two states, because a certificate takes time.** `dns_verified`: a live DNS check finds the CNAME pointing at
  the Instance's edge host (`SPHERICON_TRACKING_CNAME_TARGET`, which the core only compares with the answer) and
  a TXT record with the ownership token of this Workspace's Tracking domain
  ([[0173-a-tracking-domain-is-held-by-the-workspace-its-txt-names]]); the edge may now provision and the `ask`
  endpoint answers 200. `serving`: an HTTPS request through the SSRF-guarded client to a well-known path on the
  domain succeeds; only a developer's own build also reaches the hosts of `SPHERICON_OUTBOUND_ALLOW`, for an edge
  on loopback. New mail uses the domain only when it is `serving`, so no message carries a link that fails
  TLS. A periodic job rechecks both and a regression falls back to the Instance's host. The core holds no
  edge-specific code.
- **A host belongs to one Workspace.** The tracking host is unique across the Instance among rows in
  `dns_verified` or `serving`; unverified claims do not block anyone, and only whoever controls the DNS can
  verify.
- **The customer's host serves link paths, and no page.** Click, open and the one-click unsubscribe POST. The
  page links (unsubscribe, confirm) redirect, with an absolute URL and the same token, to the Instance's own
  host, where the SPA renders them; everything else (the SPA, `/api`, `/site`, `/mcp`, sign-in) is a 404, and a
  token that belongs to another Workspace is a 404 too.
- **Links degrade, they do not break.** Links already sent keep working on the Instance's host (ADR 0036) and on the customer's host while the CNAME points at us. The Owner is told when a domain fails.
- **The core reads the customer's host from a configured header**, set by the edge and trusted only on
  requests that come from it; how a given edge sets it is the edge's concern. The `ask` endpoint is on
  the internal listener only, so it cannot be used to list customers' domains.
- **The domains read is a change log, so a removal is reported.** A state filter alone would let a host that
  leaves `dns_verified` and `serving` vanish without a word, and the edge could never tear it down. The read
  pages an append-only log (`GET /service/domains/changes`) whose entries say a host became `dns_verified`,
  became `serving` or was `removed` (its records stopped resolving, or the Workspace gave it up). A host that
  was replaced goes on serving the links already sent on it, so it is `removed` only when it goes (ADR 0071).
  The entries are written in the transaction of the change, so a write from any path (the recheck job, the
  console, a delete) is logged, and an advisory lock taken in that transaction makes positions commit in the
  order they were taken. A caller applies entries in order and starts from an empty cursor to rebuild the set.
- **The host also takes the calls of the first-party tracker**, for its own Workspace's collect key only
  ([[0059-a-tracking-domain-also-serves-the-first-party-tracker]]).
- **The edge is outside the core.** On the hosted service a service outside the core
  reads the domains that are `dns_verified` through a new `domains:read` scope of the service surface
  (like the Workspace feed: an opaque cursor, at-least-once) and creates and removes CloudFront multi-tenant distribution tenants with
  ACM certificates; the ALB keeps serving the platform's own four hosts. A Self-hoster runs their own
  proxy, and the core's `ask` endpoint lets Caddy's on-demand TLS decide with no logic of theirs.

## Considered options

Caddy on-demand TLS as the hosted edge: one mechanism for every deployment, but the hosted service would run
certificate storage and live inside Let's Encrypt's per-domain weekly limits, where issuing for arbitrary
customer names can block renewals of its own certificates. ALB with ACM per domain: cheapest for a few domains,
but a second DNS record for the customer and a certificate quota to watch. Neither was chosen.

The fixed name `track.<sending domain>`, a record of each Sending domain. We did this and dropped it: a
Workspace that only tracks its site has no Sending domain, so it could not have its own host, and a link host
takes no part in DMARC alignment, which the name was to serve.

## Consequences

Removing the CNAME leaves links already in inboxes pointing at a host that no longer reaches us: the Instance's
own host keeps serving them, the customer's does not, and the documentation says so.
