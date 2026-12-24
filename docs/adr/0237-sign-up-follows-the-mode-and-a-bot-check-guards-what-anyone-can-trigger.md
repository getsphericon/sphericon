---
status: accepted
build: [2485, 2486, 2487, 2488, 2489, 2490, 2491]
---

# Sign-up follows the Mode, and a bot check guards what anyone can trigger

> **Amended by [[0317-the-team-page-admits-people-by-invitations-a-join-link-and-join-domains]]:** a Join link also opens a closed sign-up, behind the bot check.

> Amends [[0063-every-instance-has-a-staff-console-and-sign-up-is-always-open]]: sign-up is open by
> default only in `saas`; a Staff member opens or closes it on any Instance. Amends
> [[0048-sign-in-providers-prove-an-email-and-replace-only-the-password]] and
> [[0051-a-workspace-admits-users-by-a-verified-join-domain]]: a closed sign-up refuses a new User
> again, except an Invitation and a provider-proven address on a Join domain. Amends
> [[0025-rate-limiting-hybrid-store-workspace-key]]: Sign-up gets a per-IP limit of its own.

ADR 0063 kept sign-up always open because "only the SaaS faces the internet". It does not hold: the
Tracking domain and the Form host must answer the customer's sites, and the Form host defaults to the
Instance's own host, so a self-hosted Instance faces the internet as well. On such an Instance anyone
can sign up and, with no verification in `selfhosted` (ADR 0030), get a Verified User and a
Workspace at once. Self-hosted apps of this kind mostly create accounts by invitation or keep
sign-up off by default. And nothing on any Instance stopped a bot from signing up in bulk or making
the Instance mail addresses it does not own: the per-IP and per-address limits slow it, they do not
tell a person from a script.

## Decisions

- **Sign-up is a setting of the Instance, defaulted by the Mode.** The Staff console holds one
  switch, sign-up open. It is open by default in `saas` and closed by default in `selfhosted`, and a
  Staff member turns it either way in both Modes. While the Instance has no User, sign-up is open
  whatever the switch, so the first run is unchanged. A closed switch admits that first User only:
  the transaction that creates it holds a lock while the Instance has no User, so of two first
  sign-ups one is refused. `sphericon user create-owner` works whatever
  the switch.
- **A closed sign-up admits only what an Owner already allowed.** An Invitation still creates its
  User. A Sign-in provider creates a new User only for an address on a verified Join domain whose
  Workspace has the Domain join switch on; the provider proves the address at once, so the Domain
  join happens in the same transaction (ADR 0051). Any other new address, and a password sign-up on a
  Join domain, is refused with `signup_closed`, which tells the person to ask for an Invitation or to
  use a Sign-in provider.
- **The Mode alone still decides verification.** An open `selfhosted` Instance creates Verified
  Users at once, as before (ADR 0030); the console says so next to the switch. ADR 0170 already drops
  what a squatter set up when the real owner first proves the address.
- **A bot check guards Sign-up, the verification resend and the password recovery request**: the
  three public requests that create a User or make the Instance mail an address the caller may not
  own. Login, the Second factor and Passkeys take no bot check: the Login throttle (ADR 0025) and the
  second factor answer guessing, and a challenge on every login costs every User.
- **The bot check is Cloudflare Turnstile, with the operator's keys.** The operator sets a site key
  and a secret key in the environment; without them the check is off. The server calls Turnstile's
  `siteverify` for every guarded request. When `siteverify` fails or does not answer, the request is
  refused with a retryable error (fail closed); refusals and vendor failures are counted apart in the
  metrics, not recorded as Events. Turnstile receives the visitor's IP address and browser signals,
  so an operator who sets the keys names Cloudflare in their privacy notice.
- **A Sign-in provider sign-up takes no bot check and no address check.** The provider has proven
  the address and run its own checks when the account was made.
- **Sign-up checks the address.** The address check of ADR 0117 refuses a disposable domain and a
  domain without an MX record. A role address such as `admin@` is accepted.
- **Sign-up gets its own per-IP limit**, 5 an hour, configurable like the other limits, in place of
  the human-endpoint limit of 60 a minute. The password reset and the Invitation lookup move under
  the human-endpoint limit. No Instance-wide cap: a bot would spend it and close sign-up for everyone.

## Considered options

- **Keep sign-up always open and guard it**: a self-hosted Instance would accept strangers it was
  never set up for, with Verified Users and no mail; rejected.
- **An environment variable for the switch** (ADR 0042's `SPHERICON_SIGNUP_OPEN`): the Instance's
  settings live in the Staff console (ADR 0063), and a Staff member needs to close sign-up during an
  attack without a redeploy; rejected.
- **Verification turned on by an open sign-up in `selfhosted`**: the Mode would no longer be the one
  thing that decides it, and opening sign-up would depend on a configured mail provider; rejected.
- **Proof-of-work (ALTCHA, as On-site forms use, ADR 0088)**: no keys and no vendor, but a Sign-up
  yields a Workspace that can send, which is worth a few seconds of CPU to a bot farm; proof-of-work
  raises the cost without telling a person from a script. Rejected for these requests.
- **hCaptcha**: the same shape (operator keys, server-side verify); Turnstile is free and shows most
  people nothing. Rejected, not excluded later.
- **Fail open while Turnstile is down**: a bot waits for the outage; rejected.
- **A bot check on login**: rejected, see above.

## Consequences

- `signup_closed` comes back to the Sign-up and provider-callback contracts, and the console's
  Instance settings gain the switch and its `selfhosted` warning.
- The three guarded requests carry a Turnstile token in their contracts, required only when the keys
  are set.
- The glossary's **Sign-up** and **Mode** entries no longer say that sign-up is always open.
