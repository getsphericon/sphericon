---
status: accepted
build: done
terms: [Visitor, Tracker consent]
---

# The Visitor cookie is the site's, not the host's

> Amends [[0093-the-tracker-waits-for-storage-consent-when-asked]] (which cookie the tracker writes).

## Context

The cookie was set with no domain, so `www.example.com` and `shop.example.com` had a Visitor each: what a
person looked at on one was not joined to the purchase or the Identify on the other. Segment, RudderStack
and PostHog share it across subdomains by default. The scope cannot be widened later without losing the
Visitors that exist by then, since the tracker would start each of them anew.

## Decisions

- **The cookie is set on the widest domain the browser takes.** The browser refuses a public suffix
  (`co.uk`, `github.io`), so the first domain it accepts is the site's own; the tracker carries no list of
  suffixes. An address or a single name (`localhost`) keeps the cookie to its host.
- **A withdrawal removes it from every domain it may be on**, without a write to find out which. A person
  who withdraws on one subdomain is a new Visitor on the others too, if they allow tracking there.
- **The collect key stays in the name.** Two Workspaces on one site have a Visitor and a consent each.
- **The queue and the form history stay in `localStorage`**, which belongs to one origin: an Event waits on
  the subdomain it happened on, and a form closed on one may show on another.

## Considered options

- **A `cookieDomain` setting of the snippet** (left for later): nothing needs it yet, and it breaks no
  caller when it comes.
