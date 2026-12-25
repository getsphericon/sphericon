---
status: accepted
build: [2686, 2700, 2701, 2702, 2703, 2704]
---

# The author writes the footer and the system supplies what it lacks

> Amends [[0121-a-preference-page-per-destination-and-only-the-person-lifts-a-refusal]],
> [[0218-an-email-is-written-in-blocknote-and-rendered-to-html-in-go]],
> [[0012-bulk-sender-compliance-one-click-unsubscribe]] (the footer link) and
> [[0183-a-postal-address-is-structured-by-its-country]] (the address's layout and language).
> Greenfield: the system-only footer is replaced, not kept beside this one.

> **Amended by [[0381-a-recipient-reads-the-browsers-language-and-the-interface-is-in-the-instances]]:** the lines the
> system supplies and the default footer are in English on every Instance.

## Context

The email footer was the system's: it was appended to every marketing send, with an unsubscribe link
and the Postal address in the Instance's language. The author never wrote it, so it could not be
edited out, and it could not be in the sender's own language, wording or look. Mailchimp, HubSpot,
Kit, Klaviyo, Brevo and Postmark let the author own the footer's wording and language with required
tags, and insert a fallback when one is missing. A blocking check would make compliance depend on a
check.

## Decision

- **Email gets the merge tags `{{ unsubscribe_url }}` and `{{ postal_address }}`**, as SMS and Telegram
  already have `unsubscribe_url`. The footer is ordinary paragraphs in the message, with no special
  block.
- **The address has a second tag, `{{ postal_address_line }}`**, the same Postal address on one line:
  the fields in the same order of the country's format and the country in its own language, the lines
  joined by a comma and a space. It is for an author who writes something on the same line, such as the
  company's name, as text around it. The tags take no parameter and a filter typed in the message text
  does not render, so a second tag is how a second layout is asked for. A message that uses either
  address tag carries the address.
- **The Brand kit's footer is formatted content carrying the unsubscribe link and the address.** It is copied into a new message
  and a Template when authored, as the Brand kit's other values are (ADR 0218), so changing it never
  changes a written message. A Workspace that sets none has a default footer.
- **At send, the system supplies only what is missing.** A marketing email without `unsubscribe_url`
  gets a system unsubscribe line appended; one with neither `postal_address` nor
  `postal_address_line` gets the Postal address appended, in the country's layout. Each is in the
  Instance's language; localizing the fallback waits for the app's second language.
- **A content check warns in the editor** (ADR 0188) that the system will add the line or the address.
  It never blocks.
- **`List-Unsubscribe` and its one-click `POST` are unchanged** (ADR 0012).
- **A Template has a purpose, marketing or transactional, chosen when it is created.** The Brand kit's
  footer is copied into a marketing Template and into Broadcast and Automation messages, never into a
  transactional Template. A Transactional send references only a transactional Template; a Broadcast
  or an Automation step copies only a marketing one. A transactional Template that uses any of these tags is
  refused when it is saved, the one case the footer blocks: it has no Sending source and no footer.
  This replaces ADR 0121's page link with no source for an email.
- **The Postal address is written in its country's local layout** in the footer, the fields as the
  person typed them (no transliteration of a region picked from a list), and the country named in its
  own language, for every country. This replaces ADR 0183's Latin script and English country name.

## Considered options

- **A system-only footer** (as before): cannot be in the sender's language or wording.
- **Block sending until the footer holds both tags**: compliance would rest on a check, and a
  forgotten tag would stop a send. The fallback makes the send correct regardless.
- **A special footer block**: a second kind of content for what paragraphs and two tags express.
- **One kind of Template for both surfaces**, the tags checked when a Transactional send renders: a
  check at save cannot know how a Template will be used, so a password reset would fail at send.
  Postmark and Customer.io keep transactional templates apart in the same way.

## Consequences

- ADR 0218's note that the unsubscribe link of a marketing send is the footer's now means the
  author's footer, or the system's line when it is missing.
- Glossary: **Brand kit**, **Postal address**, **Template** (its purpose).
