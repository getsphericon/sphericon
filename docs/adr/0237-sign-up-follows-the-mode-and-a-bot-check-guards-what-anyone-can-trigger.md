---
build: [2485, 2486, 2487, 2488, 2489, 2490, 2491]
---

# Sign-up follows the Mode, and a bot check guards what anyone can trigger

Sign-up was once always open ([[0063-every-instance-has-a-staff-console-and-sign-up-is-always-open]]), because "only
the SaaS faces the internet". It does not hold: the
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
  sign-ups one is refused.
- **`sphericon user create-owner <email> <name...>` makes an Owner from a shell**, whatever the switch, so a
  Self-hoster can take the first Workspace before anyone who reaches the fresh Instance does. It creates a
  Verified User with their Organization and its first Workspace (the same transaction as a sign-up with the
  verification gate off) and a generated password it prints once. The bootstrap token does not do it: it mints an
  API token on the oldest Workspace and creates no User.
- **A closed sign-up admits only what an Owner already allowed.** An Invitation still creates its User. So does
  a Join link, behind the bot check, since it names no address and anyone holding it can trigger it
  ([[0317-the-team-page-admits-people-by-invitations-a-join-link-and-join-domains]]). A Sign-in provider creates
  a new User only for an address on a verified Join domain whose Workspace has the Domain join switch on; the
  Domain join happens in the transaction that creates the User
  ([[0051-a-workspace-admits-users-by-a-verified-join-domain]]). Any other new address, and a password sign-up
  on a Join domain, is refused with `403` `signup_closed` and creates nothing. The refusal tells the person to
  ask for an Invitation or to use a Sign-in provider. A provider that does not run the mailbox (GitHub) proves
  the address by a link mailed to it first
  ([[0048-sign-in-providers-prove-an-email-and-replace-only-the-password]]).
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
- **Sign-up has its own per-IP limit**, 5 an hour, in place of the human-endpoint limit of 60 a minute, under
  which the password reset and the Invitation lookup are ([[0025-rate-limiting-hybrid-store-workspace-key]]). It
  has no variable ([[0392-a-variable-is-for-what-an-operator-knows-better-than-the-product]]). No Instance-wide
  cap: a bot would spend it and close sign-up for everyone.

## Considered options

- **Sign-up always open, in both Modes.** We did this and dropped it: a self-hosted Instance faces the internet too.
- **Keep it always open and guard it**: a self-hosted Instance would accept strangers it was
  never set up for, with Verified Users and no mail; rejected.
- **An environment variable for the switch** (`SPHERICON_SIGNUP_OPEN`). We did this and dropped it: the Instance's
  settings live in the Staff console (ADR 0063), and a Staff member needs to close sign-up during an
  attack without a redeploy.
- **Closed from the first run**: safer for a public host, but every first run needs a CLI step before the UI
  works, against the try-it-in-a-minute path; rejected.
- **A one-time setup page for the first Owner** (as Gitea and Mattermost have): the same race, moved
  to the setup page, unless it is guarded by a token; rejected for the CLI step.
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
