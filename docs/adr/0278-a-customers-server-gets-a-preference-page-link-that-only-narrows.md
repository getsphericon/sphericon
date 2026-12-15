---
status: accepted
build: [2857]
---

# A customer's server gets a Preference page link that only narrows

> **Amended by [[0279-the-token-of-a-mailed-link-is-sealed]]:**
> the token of the link is sealed.

> Amends [[0121-a-preference-page-per-destination-and-only-the-person-lifts-a-refusal]] (one more link to
> the page). It answers the option [[0270-the-customers-server-lifts-only-the-opt-outs-it-recorded]] left for
> later.

## Context

The Preference page is reached from a message. A person signed in to the customer's product has no way to it
but an old email, so each customer builds a settings screen of its own and keeps it in step with the Sending
sources. The customer's server knows who is signed in; it does not prove that the person reads the address.

## Decisions

- **An API token gets a link to the Preference page of one email Destination**, valid for 24 hours. It names
  no message and no source, so the page opens with nothing first.
- **The page it opens narrows at once.** Leaving a source takes no proof, from any link (ADR 0121).
- **It is never fresh proof of the address.** A return to a source, or from everything, sends the fresh link
  to the address, as from a message older than 7 days, and the person finishes there.
- **It is one address at a time, and no MCP tool.** An agent may already record an opt-out and has no one to
  hand the link to.
- **An opt-out made through it is the person's**: its `via` is `link`, and an API token does not lift it.

## Considered options

- **A link that also widens.** A session of the customer's would stand for the address, and one token could
  bring back everyone who left.
- **An embedded component.** It is the same page with a second way to authorize it and to style it.
- **A link that does not expire.** It leaves the customer's logs and the browser's history able to open the
  page for good.
