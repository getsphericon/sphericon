---
build: [1753, 1754, 1755]
---

# Marketing email is armed only with a postal address

## Context

A marketing email carries the Workspace's postal address beside the unsubscribe link: the author's `{{
postal_address }}`, or the address the system appends when the author wrote none
([[0056-marketing-email-is-always-html-with-a-derived-text-part]],
[[0255-the-author-writes-the-footer-and-the-system-supplies-what-it-lacks]]). A Workspace with no address would
send without one.

CAN-SPAM requires a valid physical postal address in every commercial email: a street address, a PO
box registered with the Postal Service, or a mailbox at a commercial mail receiving agency. Email platforms require the address before a business can send (when its
audience or account is set up) and put it in every footer. An agent driving an email platform is
expected to block a send without the address, as a gate it cannot edit its way around.

DMARC is a warning and not a gate (ADR 0012) because it is a readiness signal about the domain. A
missing address is a fault in the email itself.

## Decisions

- **Arming marketing email needs a postal address.** Schedule and Send of an email Broadcast, and
  Publish and Activate of an Automation with an email send Step, are refused with 409
  `postal_address_required` while the Workspace has none. The check is made where the send is armed, so
  nothing stops halfway through a send and no Hold reason is added.
- **The address can be changed but not cleared while marketing email is armed.** Saving an empty address
  is refused with 409, naming them, while an email Broadcast is `scheduled` or `sending` or an Automation
  with an email send Step is active. With nothing armed it may be cleared.
- **It holds on every Instance and for every Workspace**, whatever the recipients' country: the core
  picks no rule by jurisdiction (ADR 0062), and it does not know the recipients'. It concerns marketing
  email only, not Transactional email and not the other Channels.
- **An address is fields, not text**: a country (ISO 3166-1 alpha-2) and the lines its format names (three address
  lines, sublocality, locality, region, postal code). "No address" is none at all, and clearing it makes it none; a
  field the country's format does not use is refused. A PO box or a commercial mail receiving agency's mailbox is an
  address line. Nothing is geocoded or checked against a postal service.
- **A country's format decides what is required and how it is written**, from `github.com/bojanz/address`
  (Google's libaddressinput data, the CLDR country list): its required fields and its region list are checked on
  save, and a missing one is refused on its own field. The first address line is required in every country, over
  the format (four formats leave it optional), so a city and a country alone never pass. A postal code that does
  not match the country's pattern is a warning, not a refusal: the data may lag a real code, and a sender must
  never be left unable to send.
- **Arming checks only that an address is there** and never re-validates it: a newer release of the format data does
  not stop a send.
- **The console reads the formats through a typed `/site` operation** and renders the form of the chosen country
  from it.
- **The email writes the address in its country's local layout**, one line per line of the format, the fields as
  typed and the country named in its own language, for every country, and the same lines in the text part (ADR 0255).
- **The earlier signs help, they do not decide**: a Content check (ADR 0130) shows the missing address in
  the editor before Schedule or Publish; Needs attention (ADR 0209) shows it while the Workspace has an
  email Integration and no address; the external `GET /workspace` returns `postalAddress`, read-only, so
  an agent sees the gap before it asks for a send. Only a person sets the address, in the console: an
  agent has no address of the business to give.
- **A Test send needs none.** It goes to the sender (ADR 0132), not to recipients, and its Content check
  still shows the gap.

## Rejected

- **Free text, any that is not empty.** We decided this and dropped it: it arms a send with "Berlin,
  Germany", which is no address. A heuristic warning beside it (no digit, one line) would be a guess about every
  country's addresses.
- **Verification with a postal service**: no service covers every country, and email platforms do not
  do it.
- **The address in Latin script with the country's name in English.** We decided this and dropped it when the
  footer became the author's, in the sender's own language (ADR 0255).
- **A warning only**: an agent or a hurried person sends past it, and the mail goes out unlawful in the
  one place the law names.
- **A Hold reason**: it would stop a send already going out and make the problem known after the fact,
  and add a reason to the contract for a fault that can be refused before anything is armed.
- **A rule by recipients' country**: the app does not know it, and the address costs a sender nothing to
  give.
