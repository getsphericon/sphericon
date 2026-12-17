---
status: superseded in part by ADR 0071 (the Tracking domain is the Workspace's own, so a Workspace without mail has one)
---

# A Tracking domain also serves the first-party tracker

> **Amended by [[0296-the-browser-refreshes-tracker-consent-and-on-site-forms-together]]:**
> The Form host serves the SDK and the Tracking domain receives tracking calls.

ADR 0038 left the first-party tracker (`/t.js`, `/collect`) as a separate decision and made the
customer's Tracking host serve link paths only. A customer who installs the snippet on their site
loads the script from and posts events to the Instance's host, a name a blocklist can list by
hostname. The Tracking domain already is a name under the customer's own domain with a CNAME to the
Edge target, a verification, a recheck job and an edge tenant, so the tracker reuses it instead of
adding a second host.

## Decisions

- **The Tracking domain serves the Collect API.** On a verified Tracking host (`dns_verified`
  or `serving`, ADR 0038) the gate also answers `/collect/*`. The customer's existing CNAME to the Edge
  target carries Collect requests alongside link requests.
- **A customer host accepts only its own Workspace's collect key.** The gate knows the Workspace that
  owns the host (ADR 0038 does the same for link tokens). `/collect` on that host refuses a collect key of
  another Workspace as it refuses a wrong one (401, counted against the failed-authentication limit of
  ADR 0025), so a verified host is never an ingestion path for someone else's key.
- **The Instance's own tracker host stays the default.** `SPHERICON_TRACKER_URL` defaults to the app origin
  and supplies the tracking endpoint in the snippet and the test command. A Workspace with a
  Tracking domain in `serving` uses that domain for those requests. The snippet loads the SDK from
  the Form host in both cases (ADR 0296).
- **It is a core feature with no license gate**, like the Tracking domain. A limit on how many a
  Workspace may add belongs to the platform that hosts the Instance. The core holds no edge-specific
  code, and the edge forwards `/collect` without caching it.
- **First-party tracking requests can avoid hostname-based blocklists.** An endpoint under the site's own
  registrable domain can avoid lists that name the Instance's tracker host. Browsers that uncloak a CNAME, and
  cookie limits on responses from such hosts, are not promised away: this ADR does not rely on them, and
  the documentation does not either.
- **First-party needs the same registrable domain.** `track.news.example.com` is same-site with
  `www.example.com`; a Workspace that sends from an unrelated domain gets no benefit from it. The app
  does not know the customer's site, so the site owner chooses the domain.

## Consequences

The edge routes `POST /collect/*` on the customer host with the same rate limits and filtering as
the Instance's tracker host.
