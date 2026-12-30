# Sending domains: sphericon-native DKIM, verified-domain required to send

To reach deliverability parity, mail must be authenticated (DKIM/SPF/DMARC) and sent from a domain the workspace
controls. When this was decided the From address was a free string, nothing was signed, and nothing verified the From
domain. We add a first-class, workspace-scoped **Sending domain** entity and gate sending on it.

**sphericon signs outbound mail itself (native DKIM)** rather than delegating to the provider: sphericon generates a
per-domain keypair, signs every message in the send path, and the user publishes one `selector._domainkey` TXT. This
makes the sending identity **independent of the Sender**: the same verified domain works identically across SMTP, SES,
and any future provider, with no re-verification when transport changes. Keys are stored encrypted; signing leans on a
maintained Go DKIM library, not hand-rolled.

**A verified Sending domain is required to send**, on all three surfaces (Broadcast, Automation, Transactional).

## Decisions

- **The gate is DKIM only.** Verification means that the DKIM TXT is published and matches our key. SPF and DMARC are shown
  and checked but do **not** block: SPF depends on the transport's sending IPs (which native signing deliberately
  abstracts), and aligned DKIM already yields a DMARC pass. Gate on the one thing we control end-to-end. SPF is of the
  envelope, so it is read from the provider of each email Sender and checked daily
  ([[0184-spf-is-the-integrations-and-is-shown-per-integration]]).
- **Verified is a live property, kept as moments, not a flag.** A background re-check re-validates the DKIM DNS; if the
  record disappears the domain records when it was lost (the moment it was verified stays) and its sends block, with the
  owner notified the instant it is lost. This prevents signing and sending for a domain whose DKIM receivers can no
  longer validate, which is silent deliverability rot, at the cost that a DNS edit can halt a live workspace (mitigated by
  the immediate notification and trivial re-verification).
- **A send does not start from a From on no verified Sending domain**: it is refused, on every surface
  ([[0233-a-send-starts-only-from-a-verified-sending-domain]]).
- **A domain that loses its verification after the start is a Hold, not a failure.** The gate runs once, inside Outbound
  send ([[0015-outbound-send-single-chokepoint]]), and reads what the re-check stored, with no live DNS lookup per message.
  A Broadcast pauses and resumes when the domain is verified again. Planning asks the same module.
- **A Broadcast's From is a verified Sending domain plus a local part, checked when it is saved.** There is no per-address
  entity and the domain match is exact. Setting or changing it to an address on any other domain is a 422 on every
  surface, by the check the send gate uses, so the two cannot drift. A From left empty means the Sender's default. The
  check does not depend on the Sender, as identity does not, so a Workspace with only a Test inbox and no Sending domain
  leaves it empty. A write that leaves the From unchanged is not re-checked, so a Broadcast held for a domain that lost
  verification after the save stays editable.
- **Under Reply handling a Sending domain names the one Sender whose inbound route receives its replies**; sending from it
  stays open to every Sender ([[0131-email-replies-arrive-through-the-providers-inbound-route]]).
- **A Sending domain is distinct from a Sending source** (the unsubscribe scope) despite the similar name: one is an
  authenticated identity, the other a consent boundary.

## Considered options

- **Provider-delegated verification (SES manages DKIM)**: less code, but per-provider, breaks for raw SMTP, and couples the
  domain to a specific Sender, fragmenting the model the moment a second provider lands. Native signing keeps one
  transport-independent story.
- **Soft enforcement (send unsigned with a warning)**: unsigned mail from arbitrary domains _is_ the deliverability hole; it
  defeats the feature.
- **Failing every remaining recipient when the domain is not verified**: it would lose them for good because a DKIM record
  blipped.
- **Only a hold at send time.** We did this and dropped it: the Workspace learned of the domain only after it had scheduled
  the send, from a held Broadcast.
- **One suggested SPF record on the Sending domain.** We did this and dropped it: SPF is checked on the envelope domain, which
  is the provider's, so the record did nothing.
