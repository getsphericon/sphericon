---
status: accepted
build: [2584, 2585, 2586, 2587, 2588]
---

# An email address is a typed value in its Email case, its domain in ASCII

> Extends the Email case, and with it [[0051-a-workspace-admits-users-by-a-verified-join-domain]] and
> [[0071-a-tracking-domain-is-the-workspaces-own-not-a-sending-domains]], which already hold a domain
> lower case with IDN as punycode, to every stored email address. Applies
> [[0107-a-domain-module-checks-every-input-to-its-writes]] to the address.

## Context

A Sending domain is stored in its ASCII form (`domainname.Normalize`, IDNA `Registration.ToASCII`).
A stored email address is only trimmed and lower-cased (`emailcase.Of`, the Email case), and the
contract's `EmailAddress` (`format: email`) checks the local part only. A From such as
`info@пример.рф` is accepted, `messaging.DomainOf` reads its domain as `пример.рф`, and every
comparison with the verified `xn--e1afmkfd.xn--p1ai` misses (#2023): the Broadcast is refused with
`ErrFromNotVerified`, the message gets no DKIM key, the removal check does not count the send, and the
Outbound message records the Unicode form as its `sending_domain`. So a Workspace that verified an
internationalized domain cannot send from it, and the refusal names a domain it did verify.

The gap is not the From's alone. A Contact typed as `anna@пример.рф` and imported as
`anna@xn--e1afmkfd.xn--p1ai` is two rows, though the Email case promises one row per address, and the
Destinations of Suppressions and opt-outs miss each other the same way.

Nothing makes a write go through the Email case: `emailcase.Of` and `validation.Email` are called by
convention, on about 80 call sites, and seven places split an address at its `@` by hand (DKIM,
the address check, the email lint, the sign-in provider's domain, notice delivery, a validation rule,
the mailbox provider SQL).

How others do it:

- **Notifuse** stores the address as typed and converts its domain with `idna.Lookup.ToASCII` when it
  sends, on SMTP and SES. For DKIM it normalises both sides the same way before comparing them. It does
  not negotiate SMTPUTF8.
- **Mautic** stores the address as typed and does no IDN handling of its own. Symfony Mime converts the
  domain with UTS 46 when the message is encoded (`IdnAddressEncoder`), and Symfony Mailer asks for
  SMTPUTF8 only for a non-ASCII local part. Mautic has no Sending domain to compare with.
- **Amazon SES**'s docs say nothing on an IDN From; the domain of a verified identity is its ASCII
  form.

Both convert the domain to ASCII on the wire and neither sends a Unicode domain. They differ from this
app in when: they keep what was typed and must normalise every comparison, which Notifuse does for DKIM
only.

## Decisions

- **The Email case of an address is its canonical form**: trimmed, lower-cased, and its domain in
  ASCII, mapped and converted by UTS 46 (`idna.Lookup.ToASCII`, the profile for a name someone else
  registered; `domainname.Normalize` keeps `Registration` for the domains a Workspace registers). The
  local part is left as it is after lower-casing. An address whose domain does not convert, or whose
  ASCII form is longer than the contract's `EmailAddress` allows, is refused at its field.
- **An address is one typed value.** A kernel package `emailaddress` holds `Address`, a string type
  made only by `Parse`, which puts the address in its Email case and refuses what the rule of a stored
  address refuses (blank, too long, no single bare address, a domain that does not convert).
  `Address.Local()` and `Address.Domain()` replace every split at `@`, and `Domain()` is the ASCII
  domain that a Sending domain, a Join domain and a mailbox provider are compared with.
  `emailcase.Of`, `validation.Email`'s own normalisation and `messaging.DomainOf` go.
- **The schema holds the type.** Every ent field that holds one email address declares
  `GoType(emailaddress.Address(""))`: a Contact's, an Event's, a User's, an Invitation's, a Staff
  member's and invitation's, a pending sign-up's, an auth and a tracking attempt's, a Broadcast's and a
  captured message's `from_email`, and a Workspace's `confirmation_from_email`. A write of a string that
  did not go through `Parse` does not compile. A Destination column that holds several Channels' keys
  stays a string; an email Destination is written from an `Address`.
- **The domain module parses, the contract stays a string.** `EmailAddress` stays a string scalar in
  the contract. The module that writes an address parses it (ADR 0107) and refuses it at the request
  field, as `validation.Email` does today; a response renders `Address.String()`.
- **The stored form is what the API answers.** An address typed with a Unicode domain is answered in
  its ASCII form. Showing the Unicode form in the console is not decided here.
- **No SMTPUTF8 for a domain.** Every header, envelope and DKIM `d=` carries the ASCII domain, and no
  provider has to accept SMTPUTF8 for it. A non-ASCII local part is not decided here: it is accepted
  as before.

## Consequences

- #2023 is built by this ADR: a From on an internationalized domain matches its verified Sending
  domain, signs with its DKIM key and is counted by the removal check.
- The project is greenfield: no stored row is rewritten.
- `mailboxproviders`' SQL compares the stored domain as it is, since it is already in ASCII.

## Considered options

- **Keep the address as typed and convert at send** (Notifuse, Mautic through Symfony). One address
  is then two rows, and every comparison must normalise both sides; Notifuse does it in DKIM only, and
  this app compares an address's domain in five places.
- **Send the Unicode form with SMTPUTF8** (RFC 6531, RFC 6532). Not every provider or relay accepts
  it, so whether a send works would depend on the provider.
- **Refuse a non-ASCII domain at the contract.** The person would have to convert the domain by hand,
  and both competitors accept it.
- **Keep `emailcase.Of` as a convention and add the IDNA step to it.** It fixes the comparisons but
  leaves the ~80 call sites to remember it, and a write that forgets it is caught by nothing.
