# Bulk-sender compliance: RFC 8058 one-click unsubscribe & DMARC readiness

Gmail, Yahoo and Microsoft enforce bulk-sender requirements as the **receiving** side: any mail landing in those
inboxes, whatever transport it was sent through (SES, SMTP, …), must be authenticated and come from a domain
with a published DMARC record. Gmail and Yahoo also require a **one-click unsubscribe** (RFC 8058) and a
spam-complaint rate under 0.3%. Non-compliant mail is spam-foldered or rejected. Each provider's own page, as of
December 2026:

- **Google** counts mail to personal Gmail accounts: "A bulk sender is any email sender that sends close to
  5,000 messages or more to personal Gmail accounts". The status is permanent: "Senders who meet the above
  criteria at least once are permanently considered bulk senders." "Starting November 2025, Gmail is ramping up
  its enforcement on non-compliant traffic", and "If senders don't meet these requirements, messages might be
  rejected or delivered to recipients' spam folders" ([Email sender guidelines
  FAQ](https://support.google.com/a/answer/14229414); the [sender
  guidelines](https://support.google.com/a/answer/81126) name the `5.7.26` rejection).
- **Yahoo** states no volume threshold for a bulk sender, only "Keep your spam rate below 0.3%", a
  list-unsubscribe header that "supports one-click unsubscribe for marketing and subscribed messages" and
  "Publish a valid DMARC policy with at least p=none" ([sender best
  practices](https://senders.yahooinc.com/best-practices/)).
- **Microsoft** covers "domains sending more than 5,000 emails per day" to its consumer mailboxes (Outlook.com
  and its sibling domains) and asks for SPF and DKIM to pass and a DMARC record of "at least p=none" aligned
  with SPF or DKIM. It only recommends a way to opt out: "Provide an easy, clearly visible way for recipients to
  opt out of further messages". Its post says non-compliant mail goes to Junk or is rejected, and gives no
  settled date, so this ADR states neither ([Microsoft Defender for Office 365 blog, April 2025 and its
  updates](https://techcommunity.microsoft.com/blog/microsoftdefenderforoffice365blog/strengthening-email-ecosystem-outlook%E2%80%99s-new-requirements-for-high%E2%80%90volume-senders/4399730)).

The transport does not do this for us: SES ships whatever MIME we hand it and adds no `List-Unsubscribe`
headers. So sphericon builds the headers itself, in the message, before handing it to any provider.

This ADR covers one-click unsubscribe and the DMARC posture; ADR 0010 covers DKIM and ADR 0011 the complaint
rate. All are table-stakes deliverability that a self-hoster sending bulk to Gmail needs as much as anyone, so
they are **core**.

## Decisions

### Both headers are inside the DKIM signature

**`List-Unsubscribe` and `List-Unsubscribe-Post` are in the DKIM-signed header list (`h=`), not merely
emitted.** RFC 8058 §5 requires the one-click headers to be covered by the DKIM signature (so a forwarder or
attacker cannot inject a forged unsubscribe URL); Gmail and Yahoo honor one-click **only** when the headers are
within the signed scope. Headers added _outside_ `h=` produce mail that looks correct, emits no error, and
silently fails one-click. The `Feedback-ID` sphericon writes is signed in the same list
([[0130-deliverability-is-observed-through-feedback-ids-gmails-postmaster-data-and-content-checks]]).

### Headers on Broadcast + Automation only, never Transactional

The two headers go on the two **marketing** surfaces, **Broadcast** and **Automation**, and **never** on
**Transactional**. Marketing messages have a Sending source, carry the unsubscribe link and run the full
Send-eligibility stack; Transactional has no Sending source, skips the opt-outs and respects only Suppression.
You cannot (and per the RFC must not) offer to unsubscribe from a password reset or an OTP. The confirmation
email is not a marketing send either and carries none. Prior art for the trap: Listmonk ships one-click headers
on opt-in mails pointing at an all-zero placeholder campaign, so a provider's one-click "succeeds" and changes
nothing.

### Built by Outbound send, and fail-closed

The unsubscribe link, both headers and their `h=` coverage are part of the single Outbound send module
([[0015-outbound-send-single-chokepoint]]), identical for Broadcast and Automation. A marketing message that
cannot get them is a failed send, never sent without them. A message without a `Feedback-ID` is still sent.

### The header and the footer link carry one source-scoped token, never `everything`

The header's HTTPS URI carries the **same source-scoped token** as the link in the body: the Topic of the
message's sender when it has one ([[0276-a-topic-is-an-optional-sending-source-over-several-senders]]), else
`automation:<id>` for an Automation, `series:<id>` for an issue of a Broadcast series, a scope inside
`broadcasts` ([[0135-a-broadcast-series-makes-an-ordinary-broadcast-at-each-occurrence]]), and `broadcasts` for
any other Broadcast. The token's claims are sealed, so the link shows no address
([[0279-the-token-of-a-mailed-link-is-sealed]]).

The reserved **`everything`** scope stays reachable only by a deliberate human act on the Preference page: a
mailbox provider's one-click button must never silently detach the whole contact.

The link in the body is the author's `{{ unsubscribe_url }}`, and the system appends a line with it only when
the author wrote none ([[0255-the-author-writes-the-footer-and-the-system-supplies-what-it-lacks]]).

### Endpoint: `GET` shows the page (no state change), `POST` performs

- `GET /e/u/{token}` leads to the Preference page
  ([[0121-a-preference-page-per-destination-and-only-the-person-lifts-a-refusal]]) and records **nothing**.
- `POST /e/u/{token}` **performs** the opt-out of the message's source.

The RFC 8058 header points at this URL; a compliant mailbox provider POSTs `List-Unsubscribe=One-Click` and the
opt-out happens immediately with no landing page.

Recording a state change on `GET` would violate HTTP safe-method semantics, and email link scanners and security
proxies (Mimecast, Barracuda, Gmail Safe Links, corporate gateways) routinely `GET` every link in a message,
silently unsubscribing legitimate subscribers. RFC 8058's `POST` requirement exists for exactly this reason. The
cost is one extra click on the footer path; the mailbox one-click path, what most users actually use, skips it.

### The HTTPS URI always, a `mailto:` only where replies are received

`List-Unsubscribe` carries the HTTPS URI, with `List-Unsubscribe-Post: List-Unsubscribe=One-Click`. That
combination **is** RFC 8058-compliant and satisfies the Gmail and Yahoo mandate. A `mailto:` is added beside it
only under Reply handling, which brings the inbound mail it needs
([[0131-email-replies-arrive-through-the-providers-inbound-route]]): a `mailto:` nobody acts on is worse than
none.

### DMARC = warn-not-block bulk-readiness signal; send-gate stays DKIM-only

The send-gate is **DKIM-only** (ADR 0010): a valid published DKIM record is what lets a domain send. DMARC is a
**distinct bulk-readiness signal** on the Sending domain. A domain with valid aligned DKIM but **no** `_dmarc`
record still fails Gmail's policy for bulk senders, and the mail is **rejected (a Sender rejection, ADR 0267) or
spam-foldered**. Because Google's bulk status never lapses, that matters to every sender that has ever reached
the volume, not only to one sending at it today. So a missing DMARC record raises a **prominent warning before
the blast** but does **not** block sending.

sphericon generates the suggested `_dmarc` TXT (`v=DMARC1; p=none; …`), checks its presence, and guides toward
stricter policies over time, but never mandates them: they live on the organizational domain and can break the
sender's unrelated mail streams. A domain that stays at `p=none` indefinitely is discouraged by the Spamhaus and
M3AAWG guidelines, while RFC 9989 section 7.4 says a domain whose users may post to mailing lists "SHOULD NOT"
publish `p=reject`.

DMARC is RFC 9989 (May 2026), which obsoletes RFC 7489: the DNS Tree Walk finds the policy instead of a Public
Suffix List, the `pct` tag is gone (the `t` tag, `y` or `n`, replaces part of its use), and aggregate reports go
only where `rua` points, so `rua=` names a report processor the owner chooses.

## Considered options

- **Rely on SES/provider list-management to add List-Unsubscribe** (rejected): couples the header
  to one provider, breaks for raw SMTP, and fragments the model the moment a second transport
  lands (same reasoning as ADR 0010's native-signing choice). sphericon owns the MIME.
- **Recording the opt-out on the footer link's `GET`, with an undo.** We did this and dropped it: a scanner's
  `GET` unsubscribed people. A separate POST-only one-click endpoint beside it would have left that bug in the
  footer.
- **A `mailto:` on every message** (rejected): without inbound mail it is a dead unsubscribe mailbox, which
  hurts more than its absence.
- **Hard-gate sending on DMARC** (rejected): contradicts ADR 0010's deliberate DKIM-only gate and
  risks halting a live domain over a policy that affects the org's unrelated mail.
- **A new `everything`-scoped one-click** (rejected): a mailbox provider's automated button must
  never detach the whole contact; `everything` stays a deliberate human escalation.
