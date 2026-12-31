---
build: [1812, 1813, 1815, 1816, 1817, 1818, 1819, 4438]
terms: [Preference page, Public name]
---

# A Preference page per Destination, and only the person lifts a refusal

A person who receives mail from a Workspace wants to see what they are opted out of, to leave one source or
everything, to decide on tracking (ADR 0120), and to come back. Commercial senders give one page for all of it,
reached from the unsubscribe link.

Coming back is the one hard part. An opt-out narrows reach and is safe whoever makes it; lifting a refusal
undoes what the person said, so it must be the person's own act, on proof that the address is theirs. Consent a
customer collected elsewhere (an imported Confirmation, ADR 0077; an imported tracking grant, ADR 0120) is
different: it is recorded where no refusal stands, and it lifts none.

## Decision

### The page and its links

- **One Preference page per (Workspace, Channel, Destination)** serves the unsubscribe link, the opt-out of
  everything and the tracking consent. It shows that Destination only: a link proves that someone reads that
  address, nothing about the Contact's other addresses.
- **An email's footer carries one link to it**: the author's `{{ unsubscribe_url }}`, or the line the system
  adds when the author wrote none ([[0255-the-author-writes-the-footer-and-the-system-supplies-what-it-lacks]]).
  The signed link names the Workspace, the Channel, the Destination, the message and its Sending source. A
  Transactional email has no link to the page: its content may not use the tag.
- **A customer's server gets a link of its own** for a person signed in to its product. It names no source and
  only narrows ([[0278-a-customers-server-gets-a-preference-page-link-that-only-narrows]]).
- **The first action from a marketing message is one press**, opting out of the message's source, as the link
  promised, with no form and no pre-ticked box. A link without a source opens the same page with nothing first.
- **Each change is its own `POST`**; `GET` changes nothing, so a link scanner changes nothing, and a closed tab
  loses no choice already made. The `List-Unsubscribe` one-click `POST` still opts out of the message's source
  with no page (ADR 0012), and refuses a link without a source.
- **The page is in the browser's language**
  ([[0381-a-recipient-reads-the-browsers-language-and-the-interface-is-in-the-instances]]) **and in the
  Workspace's Brand kit**, read live: it is the sender's page, not sphericon's.
- **The address is masked** (`j***@example.com`; on Telegram the bot's name), so a forwarded message does not
  hand the whole address to whoever opens it. The masked address is a type of its own in the contract, so the
  page's read cannot return a raw one.

### What it lists

- **Everything, then each Topic with its senders under it, then the senders with no Topic**
  ([[0276-a-topic-is-an-optional-sending-source-over-several-senders]]), with the Engagement tracking consent
  and, on email and Telegram, the Personal frequency cap
  ([[0190-a-person-may-cap-their-own-destination-at-one-message-a-week]]).
- **Every Topic that is not archived is listed**, since its name is written for the person. An Automation
  is listed only when the Destination received from it or left it: listing every one would
  publish how the Workspace works. The sources are those of the Destination's Outbound messages still held and
  of its Unsubscribes; one whose Automation no longer exists is not listed.
- **An Automation is listed by its Public name**, a name written for the person. One with a Send step cannot be
  published without it; the internal name is never filled in for it.
- **What a standing opt-out covers shows as covered and offers no return of its own**: the senders of a Topic.

### Narrowing and widening

- **Narrowing takes effect at once, from any link however old**: opting out of a source or of everything,
  refusing tracking, setting a Personal frequency cap.
- **Widening is the person's act on fresh proof of the address**: returning to a source, returning from
  `everything`, granting tracking, clearing a Personal frequency cap. A link from a message sent no more than 7
  days ago (the lifetime of a confirmation link, ADR 0013) acts on the page's `POST`.
- **A link's age is its message's.** The link names its Outbound message, and it is fresh when that message was
  sent no more than 7 days ago. A link that names no message, or one whose message is gone, counts as older. The
  link itself never expires, so an old message still leads to the page.
- **From an older link a fresh link goes to the Destination on the same Channel**, and the person acts on the
  page it opens:
  - **A return from `everything` on email is a Confirmation request the person makes** (ADR 0013): pressing
    Confirm in the confirmation email lifts the opt-out and records the Confirmation. That email is the proof
    already; a second message with the same meaning would only be a second way to get it wrong.
  - **Every other widening sends a `preference` message**, an Outbound message kind of its own (ADR 0130), on
    email or Telegram. Its link is valid 7 days and names no action, so the person chooses on the page. On
    Telegram it goes through the Integration of the link's message, or, when that is gone, through the
    Destination's oldest Binding. On email it uses the confirmation email's From, and its subject and
    introduction where the Workspace wrote them; the button and the explanation are fixed. A Workspace that has
    not set that email up cannot send it, and the person cannot return from an older link until it does.
- **The fresh link is sent only because the person asked for it on the page**, never by the sender to ask
  whether they changed their mind. So `everything` does not stop it; Suppression and a Channel stop do. It
  shares the confirmation emails' limit, at most 3 messages a person asked for per Destination per Workspace in
  24 hours. Over the limit the page answers as if the message went, so it says nothing about an address.
- **Proof is a type.** Each writer that widens takes a proof value that only the page's and the confirmation
  link's verification construct, so a widening without proof does not compile, and a static check refuses the
  constructor anywhere else. No link binds an identity (ADR 0160).

### Who lifts a refusal

- **Only the person lifts a refusal.** Members, the API and MCP record opt-outs and refusals, and the consent a
  customer collected where no refusal stands; none of them lifts the person's opt-out or their `denied`. Members
  and agents have one rule here. The person never loses the way back: any message they kept leads to the page.
- **One exception: an API token lifts an email opt-out that an API token recorded**, never one the person, a Member or an
  import made ([[0270-the-customers-server-lifts-only-the-opt-outs-it-recorded]]).
- **A return** deletes the Unsubscribe of its source and records `<channel>.resubscribed` with that source and
  how it was made: `page`, or `confirmation` for a confirmation link's lift. The Event is kept as long as the
  Channel's `unsubscribed`, since a Destination's consent history reads both (ADR 0141), and its time is ordered
  with the other consent observations (ADR 0154).
- **A return from `everything` on email also records a Confirmation** with the provenance `double_opt_in` and
  verifies the address ([[0428-marketing-email-goes-only-to-a-verified-address]]), since the proof is the same:
  a person acting on a fresh link delivered to it. Its `email.confirmed` starts what a Workspace triggers on it,
  a welcome Automation included.
- **A return enrolls nobody again** in what the opt-out ended, and a Broadcast's unsubscribe count does not
  change: attribution is its own fact (ADR 0115).
- **When no Contact holds the Destination**, the page offers narrowing only: a return would keep the address of
  someone erased, for nothing they asked.
- **A suppressed Destination** narrows as any other, and a widening from a link of the last 7 days is recorded,
  since consent and delivery are separate facts (ADR 0154). From an older link no message goes, and the page
  says neutrally that the sender cannot deliver to the address now, without the cause. The page never lifts a
  Suppression; its owner does.
- **A Personal frequency cap travels on a Merge as a refusal does** (ADR 0128): it is a narrowing, recorded again on the
  Destination the survivor keeps, with the provenance `merge`.

### The other Channels

- **A Channel stop is shown with how to undo it in the Channel**: START to the number on SMS and WhatsApp,
  `/start` to the bot, the site's own button on web push. Twilio refuses to send to a number that texted STOP
  until it texts START, and a blocked bot cannot write until the person unblocks it, so a return made on a page
  could not be honoured. A Telegram opt-out of one source, which only a link makes, is returned on the page like
  an email one.
- **A WhatsApp source can be restored from a link sent in the last 7 days**, while no Channel stop
  stands. The page records one `whatsapp.resubscribed` with the source and `page`, and no Confirmation.
  An older link offers no return and explains how to text START to the number to restore every source.
  START, UNSTOP and START with a Start token lift each earlier opt-out independently, including the
  Channel stop. A resume in the app lifts only the Channel stop (ADR 0077).
- **On SMS and web push the first action is the Channel stop**, since every opt-out from a link there is
  Channel-wide (ADR 0077, ADR 0179). On WhatsApp it is the message's source, as on Telegram.
- **SMS, WhatsApp and web push send no fresh link.** On a paid Channel, a message that anyone holding a link
  could ask the Workspace to pay for would be a bombing vector. A tracking grant there acts only from a link of
  the last 7 days; a tracking refusal acts as anywhere.

## Considered options

- **A member lifts an opt-out on the person's request.** It lets a Workspace undo a refusal with no trace of the
  person's will, and the person needs no one: their old mail leads to the page.
- **Every link acts at once, however old.** A forwarded or leaked message would let anyone resubscribe
  the address and record it as the person's consent.
- **Every widening sends a fresh link.** It sends mail to someone who just acted on mail they
  received this week, for no extra proof.
- **A page of all the Contact's addresses.** The link proves one of them.
- **A return to everything on SMS or Telegram from the page.** The provider and the platform would
  refuse the sends the page promised.
- **A confirmation page for the opt-out and a second page for tracking.** We did this and dropped it: neither
  let the person see what they are opted out of, or come back.
