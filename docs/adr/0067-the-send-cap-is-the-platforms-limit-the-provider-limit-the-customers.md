# The Send cap is the platform's limit, the Provider limit is the customer's

[[0023-send-rate-limit-per-integration]] gave sending a ceiling that mirrors the customer's own provider
account, and the app showed it as a "Send limit" the customer edits. It read as a limit the platform sets, which
it is not: it protects the customer's provider account. The SaaS needs a limit of its own that the customer
cannot change, because tenants who bring their own SES or SMTP still put the platform's reputation at risk. The
links of every message sent without a serving Tracking domain are built on the Instance's host, and a blocklist
such as Spamhaus DBL lists a domain found in message bodies together with all its subdomains. So there are two
limits with two owners, and each gets its own name. A third one, the Frequency cap, protects the person and not
capacity ([[0137-a-frequency-cap-limits-marketing-messages-per-destination]]).

## Decisions

- **Provider limit** (GLOSSARY) is the ceiling of ADR 0023. It is the customer's self-protection and exists on
  every Instance; the app says so: "the limits of your provider account, so a large send does not trip them". It
  belongs to the Connection, as does what the provider says about the account, and every Sender through the
  Connection shares it ([[0327-a-connection-owns-its-accounts-standing-and-its-provider-limit]]).
  It works the same on every Channel, with these starting values:
  - Telegram: 30 a second, the platform's documented constant, filled in when the bot is connected; the user may
    lower it.
  - WhatsApp: read from the provider's API like SES's quota, the phone number's throughput as the per-second
    value, which is that number's own, and the messaging limit as the 24-hour value, which its Connection's
    numbers share ([[0403-a-whatsapp-number-has-a-limit-and-a-standing-of-its-own-under-its-connections]]). Meta
    counts unique people, not messages, which a send of one message per Contact makes nearly the same.
  - SMS: the user's value only, optional: the limits vary by provider and are rarely readable.
  - Web push and mobile push: none by default.
- **Send cap** (GLOSSARY): the most messages a Workspace may send per rolling 24 hours, across all its Senders.
  A Staff member sets it in the Staff console, and the Workspace cannot change it.
  - **`saas` only.** A self-hosted Instance does not limit what its Workspaces send: its operator
    and its senders are usually the same organization. The Mode decides it (ADR 0060), not the
    License key: on `selfhosted`, even with Enterprise features, there is no Send cap in the
    console, the app or the send path.
  - **Per Workspace, per day only.** Per Sender, a second Sender would get round it. The platform's risk is
    volume, not speed: the speed belongs to the Provider limit.
  - **One cap counts every Channel**, each message once: spam by SMS or messenger harms the platform as much as
    spam by email.
  - **It follows the rule of the Provider limit's maximum per 24 hours**, and with both the stricter decides: a
    rolling count by the hour, whose last tenth a Broadcast leaves free
    ([[0406-broadcasts-leave-a-tenth-of-a-maximum-per-24-hours-free]]). A spent Send cap is a **Deferral**, not
    a Hold: sending slows, it does not stop. A Broadcast shows its ETA and that the platform's Send cap is the
    cause, and the Workspace's settings show the cap read-only. A Broadcast larger than the cap is not refused:
    its author is warned before it starts
    ([[0272-a-broadcasts-review-answers-all-that-schedule-would-say]]) and it goes out over several
    days, faster within minutes of Staff raising the cap.
  - **No exceptions.** Transactional sends count against it and, as in ADR 0023, are never delayed by it. The
    Test inbox counts like any Sender, so a test shows what real sending would do.
  - **Set by hand, no expiry.** A Staff member sets a default for new Workspaces, which belongs to `suspension`
    beside the Send cap itself ([[0146-the-send-cap-a-workspace-starts-with-belongs-to-suspension]]), and a
    value per Workspace. Every change is recorded with its author: of the default in the Instance audit log, of
    a Workspace's value in its Audit log. The console warns while no default is set. The abuse detector (ADR 0026) does not change it. Unlike a Staff hold, it has no expiry: the operator sets it directly, and no
    outside service has to renew it.
- **The Send cap is not an allowance.** ADR 0009 says the core keeps no allowance of its own: what a
  Workspace's commercial terms allow is managed outside and acts through Staff holds. The Send cap is
  reputation protection, like Workspace suspension (ADR 0007), and holds no commercial meaning; its
  name and copy carry none.
- **Warmup is email's alone.** It is a notion of sender reputation; its SMS counterpart (10DLC registration and
  carrier tiers) lives at the provider, as it does for messengers.
- **What the provider says about the account counts too:**
  - Where the provider tells no quota (an SMTP server, an SES-compatible service without the call), the limit is
    the one a user sets, or none, as many SMTP servers have no limit.
  - For SES, the hourly quota read also reads `EnforcementStatus` and production access:
    - `SHUTDOWN` is a **Hold** (the provider has stopped the customer's account) that lifts when the
      status recovers.
    - `PROBATION` and the sandbox are warnings on the Connection.
  - A failed read still never blocks sending. It does not lift a `SHUTDOWN` read before it either:
    the last answer stands until a read succeeds, as sending into a stopped account fails anyway.
    New credentials may name another account, so saving them clears it.

## Considered options

- **No Send cap, only Staff hold and suspension**: a stop is all or nothing, so a new tenant sends at
  its provider's full rate or not at all; rejected.
- **A Send cap set by the external service, with an expiry like a Staff hold**: on the SaaS only the
  platform's own Staff run the console, so there is nothing to mediate, and an expiring cap fails
  open; rejected.
- **The core derives the cap from the Tracking domain's state**: policy of the hosted offering
  written into the core; rejected.
- **A Send cap per Sender**: spread over as many Senders as the Workspace adds; rejected.
- **A Send cap per Channel**: six numbers for Staff to keep by hand; rejected.
- **A Send cap on every Instance with the Enterprise features**: the self-hosted operator does not
  need to limit its own sending, and an Instance default it could not override per Workspace
  without the key would be a trap; rejected.
- **A built-in default per known provider endpoint** (Postbox → 1/200): a vendor list in the core that goes
  stale; rejected.
- **Requiring both values for an SES-compatible endpoint.** We did this and dropped it: a read that succeeds
  with no quota is an answer, so the limit is the user's, or none.
- **A default Send cap from an environment variable that `saas` requires at start**: it is a value
  the operator changes as it runs, not one only the deployment can give; rejected.
- **Exempting the Test inbox**: a test would no longer show what real sending does; rejected.

## Consequences

- Fairness between Workspaces in the shared broadcast queue is not addressed here: a Send cap
  bounds a Workspace's volume, not its share of the workers.
