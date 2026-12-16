---
status: accepted
build: [2873]
---

# The token of a mailed link is sealed

> Amends [[0012-bulk-sender-compliance-one-click-unsubscribe]], [[0013-double-opt-in-confirmation]]
> and [[0278-a-customers-server-gets-a-preference-page-link-that-only-narrows]] (what a link's token shows).

## Context

The unsubscribe, confirmation and Preference page links carry a signed token whose claims name the
recipient's address. A signature stops a forged link and hides nothing: the claims are base64url, so the
address is read by anyone who sees the link, in a proxy's log, a browser's history or a forwarded mail.
M3AAWG's Sender Best Common Practices ask for no address in a URL, nor one in an encoding easily reversed.

Links in delivered mail outlive a Major ([[0036-paths-embedded-in-sent-mail-and-customer-sites-outlive-a-major]]),
so a later change of the format keeps two decoders for good. There are no production users yet.

## Decisions

- **The claims of a token that names a Destination are sealed**, with authenticated encryption under the
  Instance's Tink keyset, which already seals stored credentials. The token proves its origin and shows
  nothing.
- **One format.** The signed form of these tokens is removed, with no decoder kept for it.
- **What a link names and how long it lives do not change**: the unsubscribe link has no expiry, the
  confirmation link and the fresh Preference page link keep theirs.
- **A retired key still opens old links.** A key is rotated by adding one to the keyset; removing a key
  ends every link sealed with it.
- **The open and click tokens stay signed.** They name an Outbound message and, for a click, the link the
  author wrote: no address.

## Considered options

- **An id in place of the address.** An Erasure clears the address behind every id
  ([[0021-gdpr-erasure-and-export]]), and a person who was erased must still be able to opt out from an old mail.
- **Leaving it signed.** It is enough against forgery, and the cost of changing it only grows.

## Consequences

- Losing the keyset ends the unsubscribe links already sent, as losing the signing secret does today. The
  self-hosting guide says so.
