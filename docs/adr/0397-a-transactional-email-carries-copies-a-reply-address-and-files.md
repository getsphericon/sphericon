---
status: accepted
build: done
---

# A Transactional email carries copies, a reply address and files, and the Message keeps none of them

Amends [[0005-transactional-send-surface]] (a Transactional send had one recipient),
[[0257-reply-to-belongs-to-reply-handling-and-the-sending-domain]] (no surface let a message name its
own `Reply-To`) and [[0365-a-person-approves-what-an-agent-sends]]
(what a Persistent approval covers).

## Context

`POST /emails` took a Template, a destination and variables. A receipt with its PDF, a copy to the
customer's accountant and a reply that goes to the support desk of the order are what applications send
through a transactional API, and an application that needs one of them kept a second provider for it.

## Decision

- **A request may name `replyTo`, `cc`, `bcc` and `attachments`.** They belong to the call, not to the
  Template, which stays the same for every recipient.
- **The request's `replyTo` comes first** in the precedence of ADR 0257, then the Sending domain's
  default.
- **It is one email and one Message.** The destination and the copies are recipients of one handoff to the
  provider, so it takes all of them or none. The Message is the destination's: its status, its Contact
  and its Events. A bounce or a complaint of a copy is recorded for that address, which Suppression then
  holds, and does not move the Message. The provider's notice has to name that address alone (see Consequences).
- **Suppression holds for each address.** A suppressed copy is left out and the rest goes; a suppressed
  destination sends nothing to anyone. An address named twice gets the email once.
- **At most five `cc` and five `bcc`.** A Transactional email is to one person, and a copy is for the few
  who must see it. A list of people is a Broadcast's audience, with its consent and its unsubscribe
  link.
- **Copies cannot go with `track`.** A tracked link names one Message, so a click by the holder of a copy
  would be the destination's in the Events, in Segments and against its consent.
- **Files are at most ten and 2 MiB together.** The provider executor takes 3 MiB of built message, and
  base64 makes 2.7 MiB of those 2. The body limit of the operation is 4 MiB; `/mcp` keeps its own.
- **File types Gmail refuses are refused** (programs, scripts, disk images). The message would bounce, and
  the bounce would count against the Sending domain. The name's extension decides; content is not read.
- **A file's name is at most 255 bytes**, as on a filesystem: a longer one outside ASCII makes a header line
  over the 998 characters RFC 5322 takes.
- **Nothing of it is kept.** The Message holds provenance and outcome, never what was sent (ADR 0005), so a
  file or a copy's address needs no retention and no Erasure of its own. A Test inbox keeps the headers,
  `Cc` and `Reply-To` among them, and an Erasure deletes the Captured messages that name the subject's address
  in either.
- **Over MCP the question names every copy, the reply address and every file in full**, cutting none, and a
  Persistent approval, which is of mail to one address, does not cover an email with copies.

## Considered options

- **A handoff per copy**, each with its own answer. A copy refused after the destination's was taken would
  need a place in the Message to say so, and a relay takes the envelope of several recipients as it is.
- **A Message per copy.** Every read of messages and figures would count one email several times.
- **Refuse a request with a suppressed copy.** The customer would lose the receipt because the accountant's
  address bounced once.
- **Files by URL**, fetched at send time. It makes the send wait for another server and opens a request to an
  address the caller picks. Large files are linked from the email.
- **Files kept in the image library or beside the Message.** They are receipts and contracts of people: a
  store of them needs a retention, an Erasure and an access rule for a file the application already has.

## Consequences

- One refused address in the envelope can fail the whole email at a relay that checks recipients one by
  one; the Message is then `failed` and nobody got it.
- Amazon SES tells of a complaint without telling whose it is: it lists every recipient of the email at
  the domain that complained. A complaint by the holder of a copy at the Destination's own domain is then
  recorded for the Destination too: the Message is complained and Suppression holds both. Nothing in the
  notice separates them, and an address suppressed without need is a lesser harm than mail to one that
  complained. A bounce names its own address.
- The DKIM signature covers `Reply-To` and `Cc` of every email that carries them, so neither can be changed on
  the way.
- The Provider limit counts each address. The Send cap and the usage figures count Messages, so an email
  with copies counts once there.
- An email over 2 MiB of files is sent with a link instead.
