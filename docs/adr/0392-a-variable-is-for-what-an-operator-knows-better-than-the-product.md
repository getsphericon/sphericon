---
status: accepted
build: done
---

# A variable is for what an operator knows better than the product

Amends [[0172-the-configuration-is-the-process-environment-read-by-one-library]] (which settings have a
variable, and what the start refuses), [[0026-operator-console-and-abuse-detector]],
[[0030-email-verification-gates-access]], [[0031-no-endpoint-confirms-an-address-is-taken]] and
[[0044-history-arrives-as-a-backfill-and-a-live-event-never-claims-to-be-old]] (the variables they name).

## Context

Every bound of the product had a variable: the rates at which the abuse detector suspends a Workspace,
the limits on failed logins, the size of a request body, the age at which a live Event is history. An
operator has no better value for any of them, and a wrong one does harm without a sign. `0` turned one
limit off, meant "none allowed" for the next, and made the abuse detector suspend every Workspace it
judged. Each variable was also a line of the reference to read before finding the ones that matter.

Meanwhile the common case, system mail through an SMTP server, took a Provider ID and a JSON object in a
variable, and a misspelled name was ignored in silence.

## Decisions

- **A setting has a variable when the operator knows something the product does not**: an address, a
  secret, a public origin, the size of the machine and of Postgres, the traffic the Instance serves. A
  bound the product chooses is a constant in the `config` package, or, of the Enterprise Edition, in
  its `wiring.Settings` (ADR 0393).
- **Constants now**: the abuse detector's limits and the Complaint rate's floor; the rate limits that guard
  credentials, Sign-up, password recovery, the public human endpoints and the service endpoints; the body
  limits other than an upload's; the live window, the retention of Unverified Users and of the Test inbox;
  the Analytics store's lag and timeout; the lifetime of a Staff member session and the longest Staff hold,
  now 32 days so that it covers any month. The database pool keeps as many idle connections as it may open.
- **The budgets of traffic keep their variables** (`/api`, `/collect`, the Event sources, opens and
  clicks), and so do the sizes of an uploaded CSV file and picture.
- **`SPHERICON_RATE_LIMITS=false` turns every rate limit off**, for a load test or a test suite, in place of a
  zero in each.
- **`SPHERICON_CORS_ORIGINS` is removed.** The consoles are served from the app's own origin, so nothing
  else sends their cookies. The surfaces with a token or a key keep answering any origin, without credentials.
- **`SPHERICON_SYSTEM_EMAIL_URL` configures system mail through an SMTP server** in one
  line, a URL with the server, the port and the login. Its scheme is the ID of a catalog Provider and its
  parts are fields of that Provider's account, so the app holds no code for SMTP (ADR 0335). `SPHERICON_SYSTEM_EMAIL_PROVIDER` with its credentials stays for a
  Provider's API; setting both stops the start, since one of them would be ignored.
- **`SPHERICON_BIND_ADDRESS` is the address the public server listens on**, every interface when it is
  empty, so an Instance behind a proxy on the same host can listen on loopback alone.
- **Two names say what they hold**: `SPHERICON_PROVIDER_OAUTH_SECRETS`, which also carries client ids, is
  `SPHERICON_PROVIDER_OAUTH_APPS`; `SPHERICON_RIVER_DB_MAX_CONNS` is `SPHERICON_DB_QUEUE_MAX_CONNS`, beside
  the other settings of the database and without the library's name.
- **A `SPHERICON_` variable nothing reads is a warning**, in the log at the start and in `sphericon doctor`. It
  does not stop the start: an environment may be shared with another process.

## Considered Options

- **Keep the variables and leave them out of the reference**: a hidden setting is still a contract, and
  still takes a harmful value; rejected.
- **Refuse to start on an unknown variable**: a release that removes one would then stop every Instance that
  still sets it; rejected.
- **Accept the old names for a while**: the project is greenfield and keeps no compatibility; the warning
  names what to change; rejected.

## Consequences

- Changing one of the constants takes a release.
- A test sets the same bounds through the fields of `config.Config` or `wiring.Settings`, which no
  variable reaches.
