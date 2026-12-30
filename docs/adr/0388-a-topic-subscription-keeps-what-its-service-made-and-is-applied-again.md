---
status: accepted
build: done
---

# A topic subscription keeps what its service made and is applied again

Amends [[0336-data-sources-receive-events-independently-of-imports]] and
[[0350-each-subscription-and-import-stream-keeps-its-own-state-and-runs-in-the-background]].

> **Amended by [[0410-the-app-makes-the-secret-of-a-subscriptions-address]].** The app makes the secret of an
> address where the service takes one, and the adapter returns only what the service made.

## Context

Some services make the signing secret of a webhook themselves and say it once, in the answer that registers it.
A service removes or disables a registration on its own, and nothing told the app: asking for an unchanged active
topic did nothing. An adapter keeps no state, so it cannot tell which earlier registrations a change of parameters
left behind, and a credential that reaches several accounts does not say which one a Connection is.

## Decision

- **The verification settings a service made are sealed on the subscription's row**, also when they come beside an
  issue. They stand over the Connection's reception settings, for the callbacks to that address and for every later
  call of the subscription. A setting the Member then changes in the form replaces the made one of the same name.
  No screen, API, log or trace shows them.
- **A Provider that asks the person for no reception setting needs no saved form** to subscribe.
- **One verification secret at a time.** The contract has a callback verified with one set of settings, so the old
  secret verifies until the answer with the new one is recorded, and nothing signed with it verifies after.
- **The row keeps each distinct set of parameters asked for since the last confirmed change**, that one's
  included, and sends them. They take at most half of a request; past it the oldest unconfirmed sets are dropped,
  and the newest is always kept. An adapter that removes by the sets it is told leaves at the service what only a
  dropped one named, also when the subscription is removed.
- **A confirmed subscription is applied again every six hours** by a periodic job that spreads the calls, under
  the share of workers and the breakers of [[0351-a-failing-provider-is-paused-and-never-takes-every-worker]].
  Paused, removed and unauthorized Connections are left alone. It keeps its state while it is asked, fails only
  when the service says why, and is asked again in 15 minutes when the service could not answer or throttles. A
  change the Member asked for that got no answer is applied again as soon, where the subscription was in effect.
  A job killed while it runs counts as queued until the job runner rescues it, about an hour later: the runner
  does not let unique work leave running jobs out. The interval
  bounds how long a removed registration stays silent against four checks and changes a day of each subscription.
- **Every check of a credential-based Connection names the account it is bound to**, so that a credential reaching
  several accounts answers for that one. A check of an OAuth Connection names none: the grant already names its
  account, and no check of it ever returned an `account_id` to repeat.

## Amendment: a replaced authorization is applied at the next run

Some services sign their webhooks with the account's own API key, which the adapter returns as a made setting. After
a Member replaced the key, every event was refused until the next apply, up to six hours later.

- **A Member's new authorization makes every subscription of the Connection due**, in the transaction that saves it,
  by the account's form or by OAuth. The periodic job applies those in effect at its next run. A service that does not
  answer leaves the authorization saved and is asked again as before.
- **An answer to a call made with the authorization that was replaced leaves the subscription due**, since it may
  name the old key.
- **A token the app refreshes, or gets anew by the same keys, replaces nothing.** An edit of the name or the limits
  does not either.
