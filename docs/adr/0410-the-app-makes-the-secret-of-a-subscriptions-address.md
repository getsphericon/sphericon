---
status: accepted
build: done
---

# The app makes the secret of a subscription's address

Amends [[0388-a-topic-subscription-keeps-what-its-service-made-and-is-applied-again]].

## Context

Many services sign a webhook with a secret given to them, or sign nothing, so that a secret in the address has
to prove a callback. The adapter made that secret during the call and returned it. An answer that was lost took
the secret with it: the webhook was at work, every callback failed verification until the next apply, and the
service could turn the webhook off meanwhile. The reception form showed a field for the secret that the Member
was told to leave empty.

## Decision

- **The app makes the secret and seals it on the subscription's row before the first call for the address**, as
  it does the callback key. The manifest names the setting (`address_secret_setting`).
- **The secret lives as long as the address.** Every apply passes the same one, so a webhook found at the
  address was made with it.
- **The Member neither sees nor enters it.** The reception form of such a Provider has no field for it.
- **A secret that the service makes itself is still returned and kept** as ADR 0388 says, as is one that
  the Member chooses in the form.
